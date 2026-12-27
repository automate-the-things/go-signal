# Messaging API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413` with an empty body. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | implemented |
| gRPC | Only `MessagesAnonymous.SendMultiRecipientMessage` is implemented. The other message calls return `Unimplemented`. |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | `Send`, `Receive`, `SendReaction`, `SendReceipt`, `SendTyping`, `RemoteDelete`, `SendContacts` (`sdk/go/messaging.go`) |

## Capabilities

| Capability | REST | gRPC |
|---|---|---|
| Send to one account | `PUT /v1/messages/{destination}` | `Messages.SendMessage`, `MessagesAnonymous.SendSingleRecipientMessage`: not implemented |
| Send to many accounts | `PUT /v1/messages/multi_recipient` | `MessagesAnonymous.SendMultiRecipientMessage` |
| Send a sync message | missing | `Messages.SendSyncMessage`: not implemented |
| Send a story | missing | `MessagesAnonymous.SendStory`, `SendMultiRecipientStory`: not implemented |
| Fetch pending messages | `GET /v1/messages` | missing |
| Delete a message | `DELETE /v1/messages/uuid/{guid}` | missing |
| Report spam | `POST /v1/messages/report/{source}/{messageGuid}` | missing |
| Get a sender certificate | `GET /v1/certificate/delivery` | missing |

## REST routes

| Route | Success | Errors |
|---|---|---|
| `PUT /v1/messages/{destination}` | `200 {"needsSync": bool}` | `400`, `401`, `403`, `404`, `409`, `410`, `413`, `428`, `429`, `500` |
| `PUT /v1/messages/multi_recipient` | `200 {"uuids404": []}` | `400`, `401`, `403`, `409`, `410`, `413`, `429`, `500`, `503` |
| `GET /v1/messages` | `200` | `401`, `500` |
| `DELETE /v1/messages/uuid/{guid}` | `204` | `400`, `401`, `500` |
| `POST /v1/messages/report/{source}/{messageGuid}` | `200`, empty body | `400`, `401`, `500` |
| `GET /v1/certificate/delivery` | `200 {"certificate", "certificateExpiry"}` | `400`, `401`, `500` |

Handlers are in `pkg/api/rest/handlers_messages.go`, `handlers_messages_multi.go` and `handlers_certificates.go`.

### PUT /v1/messages/{destination}

Takes Basic or an `Unidentified-Access-Key` header (sealed sender). `destination` is an account UUID (ACI).

```json
{
  "messages": [
    {"type": 1, "destinationDeviceId": 1, "content": "<base64>", "registrationId": 1234}
  ],
  "timestamp": 1760000000000,
  "online": false,
  "urgent": true
}
```

- At most 1000 messages, with one message per device. Device `0` means the primary device.
- `type` is 1, 3, 5, 6 or 8. `content` must not be empty.
- `registrationId` is optional. Without it the stale-device check is skipped.
- `online` has no effect.
- With sealed sender the stored type is always 6 and no sender is recorded.

| Status | Meaning |
|---|---|
| `400` | Bad UUID, body, type, content or timestamp, or a duplicate device |
| `401` | Missing or wrong credentials, or the destination has no unidentified access key |
| `403` | The message was blocked |
| `404` | No such account |
| `409` | `{"missingDevices": [], "extraDevices": []}` |
| `410` | `{"staleDevices": []}` |
| `428` | A challenge is required; `options` is the string `captcha` |
| `508` | Reserved for a delivery loop. The server does not return it: every send gets a new GUID. |

### PUT /v1/messages/multi_recipient

Takes Basic. There are two body forms.

**JSON:** at most 5000 recipients. Unknown accounts are returned in `uuids404`. The envelopes carry the sender's UUID and device.

```json
{
  "recipients": [
    {"uuid": "<uuid>", "deviceIds": [1], "registrationIds": [1234]}
  ],
  "commonPayload": "<base64>",
  "timestamp": 1760000000000
}
```

**Binary:** `Content-Type: application/vnd.signal-messenger.mrm`, with the multi-recipient ciphertext as the body and a required `X-Signal-Timestamp` header in milliseconds. It needs `cache.backend: redis`; with the memory cache it returns `500`. It returns `400` when the ciphertext is invalid or has no recipients. `503` means that the server has no MRM cache; `signald` always sets one.

In the JSON form, device mismatches return `409` and `410` as for a single recipient.

### GET /v1/messages

```json
{
  "messages": [
    {
      "type": 1,
      "timestamp": 1760000000000,
      "source": "<uuid>",
      "sourceDevice": 1,
      "content": "<base64>",
      "serverTimestamp": 1760000000100,
      "guid": "<uuid>",
      "urgent": true
    }
  ],
  "more": false
}
```

There is no pagination. The route returns every pending message, and `more` is always `false`. Fetching does not delete; call the delete route for each `guid`.

### POST /v1/messages/report/{source}/{messageGuid}

The server logs the report. It does not store it: `signald` sets no report store.

### GET /v1/certificate/delivery

`includeE164` is an optional boolean query parameter, default `true`. Any other value returns `400`. The certificate is the one a sealed-sender message carries.

## gRPC

`SendMultiRecipientMessage` returns `Unavailable` without an MRM cache, `InvalidArgument` for a bad payload and `Internal` otherwise. It needs `cache.backend: redis`; with the memory cache it returns `Internal`. The success response is empty: it does not list unknown recipients. `ephemeral` has no effect.

## CLI

`signal send`, `receive`, `sendReaction`, `sendReceipt`, `sendTyping`, `remoteDelete` and `sendContacts`.
