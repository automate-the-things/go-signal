# Pluggable storage engineering

> **Status: NORMATIVE** · Scope: pluggable-storage · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The store contracts, the key layouts and the Postgres tables. Which backend is durable, and which binary uses which store, is in [architecture.md](architecture.md). Settings are in [the configuration reference](../layered-bind-addresses/user.md).

## Domain stores

The memory implementations are in `pkg/storage/memory` unless noted, the qrdb ones in `pkg/storage/qrdb`, and the Postgres ones in `pkg/storage/postgres`. KV implementations are in the domain package, in `store_kv.go` (`report_kv.go` for reports).

| Interface | KV | Errors |
|---|---|---|
| `accounts.AccountStore` | Yes | `AccountAlreadyExistsError`, `AccountNotFoundError`, `VersionConflictError` |
| `keys.PreKeyStore` | Yes | `PreKeyNotFoundError` from KV and Postgres; the error code `ErrPreKeyNotAvailable` (`pkg/errors`) from memory and qrdb |
| `messages.MessageStore` | Yes | `MessageNotFoundError` |
| `messages.ReportStore` | Yes | |
| `profiles.ProfileStore` | Yes | `ProfileNotFoundError` |
| `verification.VerificationSessionStore`; memory store in its own package | Yes | `SessionNotFoundError` |
| `fido2.FIDO2AccountsStore` (build tag `fido2`); memory store in its own package | Yes | `CredentialExistsError`, `CredentialNotFoundError`, `SessionNotFoundError` |
| `usernames.UsernameStore` | No | `UsernameHashConflictError`, `InvalidReservationTokenError`, `UsernameNotFoundError`, `UsernameLinkNotFoundError` |
| `devices.ProvisioningStore` | No | `InvalidProvisioningCodeError` |
| `securestorage.ManifestStore` | No | `ManifestNotFoundError`, `ManifestVersionConflictError`, `StorageItemNotFoundError` |
| `groups.GroupStore` | No | `GroupNotFoundError`, `GroupAlreadyExistsError`, `GroupVersionConflictError` |
| `backups.Store`, `backups.RedeemedReceiptsStore` | No | |
| `recoverypassword.Store` | No | |
| `remoteconfig.Store`; memory store in its own package | No | |
| `jobs.Store` | No | `jobs.ErrJobNotFound` |

The `...Error` names are struct types in the domain package. Match them with `errors.As`.

### Rules for every implementation

- The memory, qrdb and Postgres stores for accounts and groups use optimistic locking on `Version` and `Revision`: the submitted number must be the stored number plus one.
- A storage manifest is accepted only when its version is greater than the stored one.
- `PreKeyStore.TakeEC` and `TakeKEM` remove the key they return and never give one key to two callers. The qrdb and Postgres stores take the lowest key ID first. The KEM last-resort key is read, never consumed.
- `ProfileStore.Set` makes the version it stores the latest one. `Delete` removes every version.
- `UsernameStore.ReserveHash` holds the first free candidate for 5 minutes and returns a token. `ConfirmHash` needs that token.
- `AccountStore.ListAll` promises no order.
- Memory stores return copies, so callers cannot change stored state.

## KVClient

`store.KVClient` (`pkg/store/kv.go`) is the interface under the `file` backend.

| Method | Behavior |
|---|---|
| `Put` | Stores a value and overwrites any earlier one |
| `Get` | Returns `KeyNotFoundError` if the key is absent |
| `Delete` | Returns `KeyNotFoundError` if the key is absent |
| `DeleteIfPresent` | Removes the key and reports whether this call removed it. Of several racing calls, exactly one gets `true`. One-time pre-keys rely on it. |
| `List` | Returns the keys with a prefix |
| `Scan` | Calls a function for each key with a prefix, and stops at the first error |
| `Exists` | Reports whether the key is present |

`KeyExistsError` is defined, but no implementation returns it.

| Implementation | Use |
|---|---|
| `FileKVClient` (`kv_file.go`) | The `file` backend. A key is a file path under the root. Each write goes to a temporary file that is then renamed. `List` walks the whole tree. |
| `MemoryKVClient` (`kv_memory.go`) | Tests. The `memory` backend uses `pkg/storage/memory` instead. |
| `FailingKVClient` (`kv_failing.go`) | Fault injection in tests |

The stores in `pkg/storage/qrdb` use a second interface, `qrdb.KVStore`, where a missing key is a nil value and not an error. `KVClientAdapter` provides it over a `KVClient`.

Several keys cannot be written in one transaction. `KVAccountStore` therefore undoes the earlier writes when a later index write fails.

## Key layout of the KV stores

| Prefix | Content |
|---|---|
| `signal/accounts/` | Accounts, with the indexes `by-number/` and `by-pni/` |
| `signal/keys/` | Pre-keys, under `ec/`, `signed/`, `kem/` and `kem_last_resort/` |
| `signal/messages/{uuid}/{device}/{guid}` | Queued messages |
| `signal/profiles/` | Profiles |
| `signal/reports/`, `signal/reports-by-reporter/` | Spam reports and their index |
| `signal/verification/` | Verification sessions |
| `signal/fido2/creds/`, `signal/fido2/sessions/` | FIDO2 credentials, with the index `by-account/`, and sessions |

## Key layout of the qrdb stores

Values are JSON unless noted. The `file` backend uses the usernames, storage, backups, recovery-password, remote-config and jobs keys below.

| Key | Value |
|---|---|
| `account:_primary:{uuid}` | Account |
| `account:by-number:{e164}`, `account:by-pni:{pni}` | Account UUID, plain text |
| `prekeys:ec:{uuid}:{device}:{keyID}`, `prekeys:kem:{uuid}:{device}:{keyID}` | One-time pre-key. The key ID is padded to 20 digits so that keys sort by ID. |
| `prekeys:signed:{uuid}:{device}`, `prekeys:kem-lastresort:{uuid}:{device}` | Signed and last-resort pre-key |
| `msg:{uuid}:{device}:{seq}` | Envelope. The sequence is padded to 20 digits and is counted per store instance. |
| `msg:byguid:{uuid}:{guid}` | Full key of the envelope |
| `profile:{uuid}:{version}`, `profile:{uuid}:_latest` | Profile, written to both keys |
| `username:confirmed:{hash}` | Account UUID, plain text. The hash is in hex. |
| `username:byuuid:{uuid}` | Hash in hex |
| `username:reservation:{uuid}` | Reservation with its expiry |
| `username-link:{handle}`, `username-link:byuuid:{uuid}` | Link; its handle |
| `ss:{uuid}:manifest` | Storage manifest |
| `ss:{uuid}:item:{key}` | Storage item. The client's key is in unpadded URL-safe base64, because it can hold any bytes. |
| `signal:backup:{id}`, `signal:backup:pending:`, `signal:backup:receipt:` | Backups, pending deletions, redeemed receipts |
| `signal:rrp:{pni}` | Recovery password |
| `remoteconfig:{name}` | Remote-config row |
| `scheduledjobs:{id}` | Scheduled job |
| `verification:{sessionID}` | Verification session |
| `provisioning:{code}` | Provisioning session |
| `group:{id}` | Group |
| `report:{reporterUUID}:{reportID}` | Spam report |
| `fido2:cred:{credentialID}`, `fido2:session:{sessionID}` | FIDO2 credential and session |
| `fido2:cred-by-account:{uuid}:{credentialID}` | Empty; the key is the index |

A record and its index keys are not written atomically, and nothing repairs an index after a crash between two writes.

## Postgres tables

The migrations define the columns, types and indexes:

| Migration | Tables |
|---|---|
| [0001_initial](../../pkg/storage/postgres/migrations/0001_initial.up.sql) | The tables listed below |
| [0002_recovery_passwords](../../pkg/storage/postgres/migrations/0002_recovery_passwords.up.sql) | `registration_recovery_passwords` |
| [0003_backups](../../pkg/storage/postgres/migrations/0003_backups.up.sql) | `backups`, `backups_pending_deletion`, `backup_redeemed_receipts` |
| [0004_call_quality_surveys](../../pkg/storage/postgres/migrations/0004_call_quality_surveys.up.sql) | `call_quality_surveys`, not linked to an account |
| [0005_remote_config](../../pkg/storage/postgres/migrations/0005_remote_config.up.sql) | `remote_config` |
| [0006_scheduled_jobs](../../pkg/storage/postgres/migrations/0006_scheduled_jobs.up.sql) | `scheduled_jobs`; `status` is 1 pending, 2 running, 3 failed |
| [0007_scheduled_jobs_claimed_at](../../pkg/storage/postgres/migrations/0007_scheduled_jobs_claimed_at.up.sql) | Adds `scheduled_jobs.claimed_at` |

| Table | How the store uses it |
|---|---|
| `accounts` | `aci`, `pni`, `e164`, `username_hash` and `username_link_handle` are unique. A conflict returns `AccountAlreadyExistsError`. |
| `prekeys_ec_onetime`, `prekeys_kem_onetime` | A take is one `DELETE ... RETURNING` of the lowest `key_id`. Storing a batch replaces all of the device's keys in one transaction. |
| `prekeys_ec_signed`, `prekeys_kem_lastresort` | One row per device |
| `profiles` | A partial unique index allows one `is_latest` row per account. `Set` clears the old one and upserts in one transaction. |
| `messages` | Read in `seq` order. `server_guid` is unique. `expires_at` is not set. |
| `usernames_reserved`, `usernames_confirmed`, `username_links` | One row per account in each. Each reserve, confirm or delete is one transaction. |
| `storage_manifests`, `storage_items` | `PutManifest` locks the stored row with `SELECT ... FOR UPDATE` before it compares versions |
| `verification_sessions` | Used by `registration-service` only. The verification code is not stored, so a verification cannot be completed. |
| `provisioning_sessions`, `groups`, `spam_reports`, `fido2_credentials`, `fido2_sessions` | Created by the migration, but no binary constructs their stores |

### Table design

- In a table with a JSONB `data` or `envelope` column, that column holds the whole struct. Promoted columns such as `version` are copies that the store writes at the same time. No trigger keeps them in step.
- A new struct field needs no migration unless a query or constraint uses it.
- The four pre-key tables and `profiles` reference `accounts(aci)` with `ON DELETE CASCADE`. Other tables that hold an account UUID have no foreign key, and their stores have their own delete methods.
- `verification_sessions` has no account column, because a session exists before the account does.

### Expiry

| Rows | Removed by |
|---|---|
| `usernames_reserved` | The `remove-expired-username-holds` [worker](../background-workers/engineering.md), and the next reservation |
| `verification_sessions` | A goroutine in `registration-service` |
| `registration_recovery_passwords`, `backup_redeemed_receipts` | The next read of an expired row |
| `scheduled_jobs` | Deleted when the job completes. A row running for more than 5 minutes returns to pending. |

### Writing a store

- Check the interface at compile time: `var _ accounts.AccountStore = (*AccountStore)(nil)`.
- Use `Client.WithTx` for several statements that must succeed together. It opens a read-committed transaction on the pool, so it does not join one that is already open.
- Turn constraint violations into the domain's typed errors with `IsUniqueViolation` and the other helpers in `pkg/storage/postgres/client.go`.

## Migrations

`pkg/storage/postgres/migrate.go` embeds the files in `migrations/` and applies them when a binary opens the database.

- Files are named `NNNN_name.up.sql` and `NNNN_name.down.sql`. Only `up` files are applied. A rollback is a manual step.
- A Postgres advisory lock lets one instance migrate at a time.
- Each migration runs in its own transaction, which also records it in `schema_migrations`.
- Only versions above the highest recorded one are applied. Never edit or renumber a released migration. Add a new one.

## Logging

`signald`, `registration-service`, `storage-service` and `svr2` log the chosen storage backend at info level when they start.

## Tests

- `test/integration/storage/` runs one contract suite per domain, except recovery passwords, against the memory, qrdb and Postgres stores.
- `make test-storage-postgres` runs the Postgres store tests. These tests and the Postgres half of the contract suites are skipped unless `TEST_POSTGRES_URL` is set.
- qrdb stores are tested on `NewFakeKVStore`.
