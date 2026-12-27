# Messaging architecture

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The messaging feature stores, forwards and delivers encrypted envelopes. Content is opaque to the server: it is stored and forwarded without being decrypted.

## Delivery flow

1. A client sends with `PUT /v1/messages/{destination}`.
2. The handler checks the device set, builds one `Envelope` per device and calls `MessagesManager.Insert`.
3. `Insert` stores the envelope, then calls the registered `DeliveryCallback` synchronously.
4. The callback set in `cmd/signald/start.go:865` calls `SessionManager.DeliverMessage`. If this instance holds a live session for the device and the envelope is queued on it, delivery ends here.
5. Otherwise it calls `NotifyMessageAvailable`, which wakes a session on another instance through the cache, and schedules a push notification in a goroutine. Push goes only to devices that have an APNs or FCM registration and do not fetch messages themselves.
6. The recipient removes the envelope from the store with `DELETE /v1/messages/uuid/{guid}`. Fetching it, or acknowledging it on the WebSocket, does not delete it.

WebSocket framing and session rules are in [../websocket-delivery/api.md](../websocket-delivery/api.md).

## Multi-recipient messages

A binary multi-recipient message (MRM) is stored once in the cache, under a key that is unique to the message, for 7 days (`pkg/messages/mrm.go`). Each recipient's envelope holds `SharedMrmKey` and `SharedMrmRecipientView` instead of content. `GetMessagesForDevice` rebuilds the content on read. Live delivery does not: a device that is connected to the same instance when the message arrives gets an envelope with the key and no content, and must fetch the message with `GET /v1/messages`. An envelope whose shared payload cannot be read, because it is gone or the cache fails, is dropped and deleted.

This needs `cache.backend: redis`. The memory cache does not run the script that stores the payload, so a binary multi-recipient send fails on it.

## What it does not do

- **Message expiry is not implemented.** No store sets an expiry time, so the `remove-expired-messages` worker removes nothing.
- **There is no Redis message queue.** `NewCacheQueue` and `NewMessagePersister` exist in `pkg/messages`, but no binary constructs them. The message persister worker is registered without a persister and does nothing (`pkg/workers/jobs.go:833`).
- **Sending to a PNI is not implemented.** See [../prekey-distribution/engineering.md](../prekey-distribution/engineering.md#message-addressing).
- **The `online` flag has no effect.** The message is stored either way.
