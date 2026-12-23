# Messaging engineering

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The package is `pkg/messages`. Routes are in [api.md](api.md) and the delivery flow in [architecture.md](architecture.md).

## Envelope types

`EnvelopeType` identifies the cryptographic message format:

| Type | Value | Description |
|---|---|---|
| Ciphertext | 1 | Standard Signal protocol message within an established session |
| KeyExchange | 2 | Declared, but the send route rejects it and `MarshalEnvelope` has no wire value for it (`pkg/messages/wire.go`) |
| PrekeyBundle | 3 | Pre-key bundle for asynchronous session establishment |
| Receipt | 5 | Delivery or read receipt |
| UnidentifiedSender | 6 | Sealed-sender message with encrypted sender identity |
| PlaintextContent | 8 | Plaintext protocol messages (e.g., sender key distribution) |

## Envelope

`Envelope` (`pkg/messages/types.go`) is one encrypted message waiting for one device. It holds the type, source, destination, client and server timestamps, content, server GUID, the `Urgent` and `Story` flags, the report-spam token and the two MRM fields.

`ServerTimestamp` is always assigned by the server at insertion. `ServerGUID` is assigned at insertion unless the caller already set one. `DestinationIdentityType` records whether `DestinationUUID` is an ACI or a PNI; the zero value is ACI. No REST send route sets it. `SharedMrmKey` and `SharedMrmRecipientView` reference a shared multi-recipient payload in the MRM cache; `Content` is empty for such an envelope until it is rehydrated on read.

The package also declares `IncomingMessage`, `IncomingMessageList`, `OutgoingMessage` and `SendMessageResponse`. The REST routes do not use them as wire types; they use the entities in `pkg/api/rest/types.go`.

## MessagesManager

`MessagesManager` wraps a `MessageStore` and assigns the server metadata.

| Method | Description |
|---|---|
| `Insert` | Rejects a nil envelope. Assigns a server GUID (v4 UUID) unless one is already set, and a server timestamp (Unix millis), then persists the envelope. Fires the delivery callback on success. |
| `GetMessagesForDevice` | Returns all pending envelopes for a destination device, in insertion order for the memory, Postgres and qrdb stores. The KV store keys messages by server GUID, so it does not keep insertion order. When an MRM cache is set (`SetMRMCache`), rehydrates envelopes that carry a `SharedMrmKey`; envelopes whose shared data is gone are dropped and deleted from the store. |
| `HasMessagesForDevice` | Reports whether the device has at least one pending envelope without loading them. |
| `Delete` | Removes a single envelope by its server GUID; an empty GUID is rejected. |
| `DeleteForDevice` | Removes all pending envelopes for a specific device. |
| `DeleteForAccount` | Removes all pending messages across all devices for an account. |
| `RemoveExpired` | Removes envelopes whose `expires_at` is before a cutoff; returns the count. Used by the remove-expired-messages worker. `Insert` never sets `expires_at`, so nothing expires. |

`SetDeliveryCallback` registers one function that runs after each successful insert. Its signature is `func(uuid string, deviceID uint64, envelope *Envelope)`. It runs synchronously, so it must return quickly.

## MessageStore

`MessageStore` is the storage contract. Its methods match the manager operations above, and `Insert` returns the envelope's numeric ID.

Implementations are in `pkg/storage/memory/`, `pkg/storage/postgres/`, `pkg/storage/qrdb/` and `pkg/messages/store_kv.go` (used by the `file` backend). Only Postgres has an expiry column; `RemoveExpired` returns `0, nil` in the others.

| Backend | Order returned | `RemoveExpired` |
|---|---|---|
| memory | insertion | `0, nil` |
| Postgres | insertion (`seq`) | deletes rows whose `expires_at` has passed; `Insert` leaves it `NULL` |
| qrdb | insertion | `0, nil` |
| KV (`file` backend) | server GUID | `0, nil` |

signald's `qrdb` backend uses an in-process store (`NewFakeKVStore`). Its messages are lost on restart.

## Send checks

- `ValidateDeviceSet` compares the devices in a send with the enabled devices of the destination. It reports missing, extra and stale devices. A registration ID of 0 skips the stale check.
- The loop detector counts sends in a 5 minute window, in memory, per instance.
