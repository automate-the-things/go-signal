# Pre-key and identity engineering

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The packages are `pkg/keys` and `pkg/accounts`. Routes are in [api.md](api.md).

## Account identifiers

An account has two identifiers:

- **ACI** — the Account Identity. A stable UUID assigned at account creation and never regenerated. Stored in `Account.UUID`. Used for account authentication, message queues and the ACI pre-key namespace.
- **PNI** — the Phone Number Identity. A UUID tied to the account's phone number, regenerated on phone-number change so contacts who only know a phone number can reach a newly-numbered account without the original ACI being exposed. Stored in `Account.PNI`.

Pre-key routes accept both identifiers. Message sending accepts the ACI only.

## Account lifecycle

1. **Create**: `AccountsManager.Create` assigns a random UUID to `Account.PNI` when the caller does not supply one; a supplied PNI is kept.
2. **Phone number change**: `AccountsManager.ChangeNumber` generates a new PNI. The PNI secondary index follows the account update.
3. **Account delete**: the PNI index entry is removed with the account.

## Storage

Every `AccountStore` implementation can look an account up by PNI (`GetByPNI`):

| Backend | Primary | PNI lookup |
|---|---|---|
| `memory` | `byUUID[uuid]` | `byPNI[pni] → uuid` |
| `qrdb` | `account:_primary:{uuid}` | `account:by-pni:{pni} → uuid` |
| KV (`store.KVClient`) | `signal/accounts/{uuid}` | `signal/accounts/by-pni/{pni} → uuid` |
| `postgres` | `accounts` row | `accounts.pni` column (`UUID NOT NULL UNIQUE`) |

See [../pluggable-storage/engineering.md](../pluggable-storage/engineering.md) for the full layouts.

## Manager API

```go
acctByACI, _ := manager.Get(ctx, aciUUID)
acctByPNI, _ := manager.GetByPNI(ctx, pniUUID)
acctByE164, _ := manager.GetByNumber(ctx, number)
```

## Key namespacing

Pre-keys, signed pre-keys and KEM keys live in separate ACI and PNI keyspaces. The key stores are identifier-agnostic: the namespace is the UUID string passed in. `KeysManager` exposes `*ForIdentity` variants (`StoreKeysForIdentity`, `GetPreKeysForIdentity`, `GetPreKeyCountForIdentity`, `StoreSignedPreKeyForIdentity`, `GetSignedPreKeyForIdentity`, `StoreKEMPreKeysForIdentity`, `StoreKEMLastResortPreKeyForIdentity`) that take an `accounts.Account` and an `accounts.IdentityType` and resolve the right UUID before calling the store. See `pkg/keys/identity.go`.

## Key bundles

- `GetPreKeys` consumes one EC one-time key and one KEM one-time key per device.
- When no KEM one-time key is left it returns the last-resort KEM key, which is not consumed.
- A missing EC one-time key is not an error; the bundle omits it.
- `ErrIdentityNotSet` is returned when the account has no UUID for the requested identity.
- `SetLowKeyCallback` runs when a device is at or below the threshold (25, `DefaultLowKeyThreshold`). signald only logs it, at debug level. It does not notify the device.

The KV store keeps keys under `signal/keys/signed/`, `signal/keys/ec/`, `signal/keys/kem/` and `signal/keys/kem_last_resort/`.

## Message addressing

`messages.IncomingMessage` and `messages.Envelope` carry `DestinationIdentityType` (`accounts.IdentityType`). The zero value is ACI, and no send route sets another value. `ResolveDestinationAccount` (`pkg/messages/identity.go`) can resolve a PNI, but no route calls it: `PUT /v1/messages/{destination}` takes a UUID, looks it up as an ACI, and stores the message under the account's ACI. A PNI destination returns `404`. Sending to a PNI is not implemented.
