# Pluggable storage architecture

> **Status: NORMATIVE** · Scope: pluggable-storage · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

go-signal has to run on a laptop with no dependencies and in production on a database. The domain packages therefore never name a database. Each one declares the store interface it needs, and the binary picks the implementation at startup.

The contracts, key layouts and tables are in [engineering.md](engineering.md). The decisions behind them are [ADR-0001](../architecture/decisions/0001-pluggable-storage.md) and [ADR-0005](../architecture/decisions/0005-postgres-storage-schema.md).

## Backends

`storage.backend` is required. `cmd/signald/start.go` switches on it:

| Value | Implementation | Survives a restart |
|---|---|---|
| `postgres` | `pkg/storage/postgres`, SQL written directly against the domain interfaces. Migrations run at startup. | Yes |
| `file` | `store.FileKVClient` (`pkg/store/kv_file.go`) under `storage.file.dataDir`, default `data` | Yes |
| `memory` | `pkg/storage/memory` | No |
| `qrdb` | `pkg/storage/qrdb` over an in-process fake (`NewFakeKVStore`). Nothing connects to a real qrdb. | No |

Any other value, including `dynamodb`, runs on `memory`. With `mode: production` the configuration accepts only `postgres` and `file`.

Only one process may own a `file` data directory: its lock is in process. Run more than one replica on `postgres`.

The other binaries support fewer values:

| Binary | `postgres` | `qrdb` | Anything else, including `file` |
|---|---|---|---|
| `storage-service` | Durable | In-process fake | Memory |
| `registration-service` | Durable, but without the verification code | In-process fake, without the verification code | Memory |
| `svr2` | Memory | In-process fake | Memory |
| `key-transparency` | Memory | Memory | Memory |

## What each backend stores in signald

| Domain | `postgres` | `file` |
|---|---|---|
| Accounts, pre-keys, messages, profiles | Tables | `store_kv.go` implementations, `signal/` keys |
| Usernames, recovery passwords, remote config, scheduled jobs, storage manifest and items | Tables | `pkg/storage/qrdb` stores through `KVClientAdapter` |
| Backup metadata and redeemed receipts, when backups are enabled | Tables | `pkg/storage/qrdb` stores through `KVClientAdapter` |
| Call quality surveys | Logged when `callQualitySurvey.backend` is empty or `log`; a table for `postgres` or an unknown value; `pubsub` is not implemented and stops startup | Logged; `postgres` and `pubsub` stop startup |

These are in memory on every backend and are lost on restart:

- device provisioning sessions
- verification sessions that signald runs in process (a remote `registration-service` holds its own)
- captcha state
- sticker pack metadata
- FIDO2 credentials and sessions (build tag `fido2`)

Stores for groups and spam reports exist for the memory, Postgres and qrdb backends. The file backend has none, and no binary constructs any of them.

## Files outside the domain stores

- Attachments are files under `attachments.storageDir`, written by `attachments.NewFileStore`. Without a directory, uploads are discarded and a warning is logged.
- Backup blobs go through `pkg/storage/blob`. signald accepts only the `filesystem` driver, with root `data/backups` by default. There is no S3 blob driver: `pkg/storage/blob/s3` only signs S3 upload forms, for sticker packs.

## Boundaries

- Domain packages depend on their own interface, never on a storage package.
- Stores hold what the domain gives them. Message content, storage items and usernames in links arrive encrypted by the client and are kept as opaque bytes.
- Database credentials come from the configuration as sealed strings. See [the configuration reference](../layered-bind-addresses/user.md).
- Short-lived state shared between replicas is not in these stores. It is in the [cache](../cache/engineering.md).

## Rejected alternatives

- **One key-value interface for every backend.** Postgres would lose atomic statements, unique constraints and indexes, and each compound operation would become several round trips.
- **A fully relational schema.** Every new field on a domain struct would need a migration. The Postgres tables promote only the columns that queries and constraints use and keep the struct as JSONB.
- **JSONB with no promoted columns.** A lookup by phone number would have no index or unique constraint to rely on.
- **A third-party migration library.** The migrator needs ordering, a lock and a version table, which is less code than the dependency.

## What this feature does not do

- It does not copy data from one backend to another.
- It does not expire messages. No backend stores an expiry with a message.
- It does not run a transaction across domains. Each store commits its own writes.
