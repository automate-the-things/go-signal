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
| `GetMessagesForDevice` | Returns all pending envelopes for a destination device, in insertion order for the memory, Postgres and qrdb stores. The KV store keys messages by server GUID, so it does not keep insertion order. When an MRM cache is set (`SetMRMCache`), rehydrates envelopes that carry a `SharedMrmKey`; envelopes whose shared data cannot be read, because it is gone or the cache fails, are dropped and deleted from the store. |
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

- `ValidateDeviceSet` compares the devices in a send with the enabled devices of the destination. It reports missing and extra devices (`MismatchedDevicesError`).
- `ValidateRegistrationIDs` reports stale devices (`StaleDevicesError`). A registration ID of 0 skips the check.
- The loop detector remembers the server GUID of each authenticated send for 5 minutes, in memory, per instance, with at most 10,000 GUIDs per direction between two accounts. It rejects a GUID that it already holds for the opposite direction. The send handler makes a new GUID for every envelope, so this does not happen today.

## Send errors

`PUT /v1/messages/{destination}` maps its own failures as follows. [api.md](api.md) lists every status of the route.

| Status | Cause |
|---|---|
| `400` | invalid body, content, message type or timestamp, or more than 1000 messages |
| `403` | the spam check blocked the message |
| `404` | no such destination account |
| `409` | `MismatchedDevicesError`; the body lists missing and extra devices |
| `410` | `StaleDevicesError`; the body lists the stale devices |
| `428` | the spam check asks for a challenge |
| `500` | the spam check or the store failed |
| `508` | the loop detector rejected the message; does not happen today, see [send checks](#send-checks) |

The manager wraps an insert failure as `ErrInternal`. A nil envelope or an empty GUID in `Delete` is `ErrInvalidArgument`.

## Configuration

The send rate and the spam threshold come from `limits.messages`; see [rate limiting](../rate-limiting/engineering.md). The 1000-message cap, the loop detector's 5-minute window and the 7-day MRM lifetime are constants.

## Logging

The manager logs a warning when it drops an envelope that it cannot rehydrate. The send handler logs decode, spam-check and store failures as errors and a detected loop as a warning. No messaging metric exists.

## Tests

- `pkg/messages/*_test.go` covers the manager, the KV store, device validation, the loop detector, the wire format and the MRM cache. `store.NewFailingKVClient` injects storage errors, miniredis backs the MRM cache tests, and the loop detector takes a test clock.
- `queue_test.go` and `persister_test.go` in the same package cover types that no binary constructs.
- `pkg/api/rest/handlers_messages*_test.go` covers the send, read, delete, multi-recipient and spam-report routes.
- `test/integration/storage/messages_contract_test.go` and `reports_contract_test.go` hold the storage contract suites.
- `test/integration/api/` has `messages_test.go`, `messages_multi_test.go`, `websocket_test.go`, `e2e_flow_test.go` and `signal_cli_messaging_test.go`; `test/integration/cli/` has `messaging_test.go`. All need the `integration` tag.

The message contract suite runs against memory, qrdb and Postgres. The KV store has only its own unit tests.
