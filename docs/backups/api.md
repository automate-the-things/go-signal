# Backups API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413` with an empty body.

## Transports

| Transport | Status |
|---|---|
| REST | implemented |
| gRPC | implemented: `Backups` and `BackupsAnonymous` (`pkg/api/grpc/services/backups.go`) |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | missing |

signald serves backups only when `backups.enabled`, `zkConfig.serverSecret` and `callingZkConfig.serverSecret` are all set. Otherwise these REST routes return `501` and the gRPC calls return `Unimplemented`.

## Credentials

- **Account:** Basic.
- **Backup:** the headers `X-Signal-ZK-Auth` (presentation) and `X-Signal-ZK-Auth-Signature`, both standard base64. A missing header returns `401`; bad base64 returns `400`.

A backup credential is for `messages` or `media`, and has a free or a paid level.

## Capabilities

Account credential:

| REST route | Success | Errors | gRPC |
|---|---|---|---|
| `PUT /v1/archives/backupid` | `204` | `400`, `401`, `403` | `Backups.SetBackupId` |
| `GET /v1/archives/backupid/limits` | `200` | `401` | missing |
| `POST /v1/archives/redeem-receipt` | `204` | `400`, `401`, `409` | `Backups.RedeemReceipt` |
| `GET /v1/archives/auth` | `200` | `400`, `401`, `404` | `Backups.GetBackupAuthCredentials` |

Backup credential:

| REST route | Success | Errors | gRPC (`BackupsAnonymous`) |
|---|---|---|---|
| `GET /v1/archives` | `200` | `401`, `403`, `404` | `GetMessageBackupInfo`, `GetMediaBackupInfo` |
| `POST /v1/archives` | `204`; refreshes the expiry | `401`, `403`, `404` | `Refresh` |
| `DELETE /v1/archives` | `204` | `401`, `403`, `404` | `DeleteAll` |
| `PUT /v1/archives/keys` | `204` | `400`, `401`, `409` | `SetPublicKey` |
| `GET /v1/archives/upload/form` | `200` | `401`, `403` | `GetUploadForm` |
| `GET /v1/archives/media/upload/form` | `200` | `401`, `403` | `GetUploadForm` |
| `PUT /v1/archives/media` | `200 {"cdn"}` | `400`, `401`, `403`, `410`, `413` | `CopyMedia` |
| `PUT /v1/archives/media/batch` | `207` | `400`, `401`, `403` | `CopyMedia` |
| `GET /v1/archives/media` | `200` | `400`, `401`, `403` | `ListMedia` |
| `POST /v1/archives/media/delete` | `204` | `400`, `401`, `403` | `DeleteMedia` |
| `GET /v1/archives/auth/read` | `200 {"headers"}` | `400`, `401`, `403` | `GetCdnCredentials` |
| `GET /v1/archives/auth/svrb` | not implemented | `401`, `403`, `500` | `GetSvrBCredentials`: not implemented |

Every route also returns `501` when backups are not configured (after `401` for a missing backup credential header) and `500` on a server fault. A route that takes a backup credential returns `401` when no public key is set for the backup, which includes an unknown backup. It returns `404` only when the backup disappears during the request.

**SVRB credentials are not implemented.** signald has no generator for them, so `auth/svrb` always fails with `500` for a valid credential.

**Clients cannot upload or download backup objects.** The only blob store is the server's file system. The upload form holds a location that is usable only on the server itself, and no route serves the objects. `PUT /v1/archives/media` and its batch form read the source from the same directory and not from `attachments.storageDir`, so an attachment uploaded through `/cdn3/` is not found.

Handlers are in `pkg/api/rest/handlers_archives.go`.

## Status mapping

| Cause | REST | gRPC |
|---|---|---|
| Level or device not permitted | `403` | `PermissionDenied` |
| Wrong credential type | `401` | `PermissionDenied` |
| Credential does not verify | `401` | `Unauthenticated`, or a failed-authentication outcome in the response |
| Public key already set to another value | `409` | a failed-authentication outcome in the response |
| No such backup | `404` | `NotFound` |
| Bad argument | `400` | `InvalidArgument` |
| Bad receipt | `400` | the outcome `invalid_receipt`; `InvalidArgument` for an unknown receipt level |
| Limit on setting a backup ID or on media upload forms | `500` | `Internal` |
| No media backup ID committed | `409` | the outcome `account_missing_commitment` |
| Other | `500` | `Internal` |

The streaming call `DeleteMedia`, and `CopyMedia` once it has started copying, return `Unknown` for an error from the backup service instead of the status in the gRPC column.

## Bodies

### PUT /v1/archives/backupid

`{"messagesBackupAuthCredentialRequest": "<base64>", "mediaBackupAuthCredentialRequest": "<base64>"}`. At least one field is required. A field left out keeps its stored value. Only the primary device may call it.

### GET /v1/archives/backupid/limits

`{"messagesNextRotationAllowedAt", "mediaNextRotationAllowedAt"}`. This is a placeholder. Both values are always `-62135596800` and carry no information.

### POST /v1/archives/redeem-receipt

`{"receiptCredentialPresentation": "<base64>"}`. The receipt must be for the paid level and can be used once. The account must have committed a media backup ID; otherwise the route returns `409`.

### GET /v1/archives/auth

The query parameters `redemptionStartSeconds` and `redemptionEndSeconds` must be aligned to a UTC day. The end must be after the start, and at most 7 days later. The route returns `404` unless both the messages and the media backup ID are committed. The reply is `{"credentials": [{"credentialType": "messages", "redemptionTime": 1760000000, "credential": "<base64>"}]}`.

### GET /v1/archives

`{"cdn", "backupDir", "mediaDir", "messageBackupKey", "usedSpace"}`. `usedSpace` is present only for a media credential. `cdn` is always 3, whatever `backups.blob.cdnNumber` is.

### PUT /v1/archives/keys

`{"backupIdPublicKey": "<base64>"}`.

### Upload forms

`{"cdn", "key", "headers", "signedUploadLocation"}`. The message form needs a messages credential. The media form needs a paid media credential.

### PUT /v1/archives/media

```json
{
  "sourceAttachment": {"cdn": 3, "key": "<key>"},
  "objectLength": 1024,
  "mediaId": "<base64url>",
  "hmacKey": "<base64>",
  "encryptionKey": "<base64>"
}
```

| Status | Failure |
|---|---|
| `400` | the source has another length |
| `410` | the source attachment does not exist |
| `413` | the media quota is used up |

### PUT /v1/archives/media/batch

The body is `{"items": [...]}` with the objects above. The reply is `{"responses": [{"status", "mediaId", "cdn", "failure"}]}`, with one status for each item.

### GET /v1/archives/media

The query parameters are `cursor` and `limit`. `limit` defaults to 1000. A larger value is reduced to 1000; zero, a negative number or text returns `400`. The reply is `{"storedMediaObjects": [{"cdn", "mediaId", "objectLength"}], "cursor"}`. There is no `cursor` on the last page.

### POST /v1/archives/media/delete

`{"mediaToDelete": [{"cdn", "mediaId"}]}`.

### GET /v1/archives/auth/read

The query parameter `cdn` is required. An unsupported CDN number returns `400`.

## Limits and storage

| Setting | Value |
|---|---|
| Largest `objectLength` in a media copy | 101 MiB; a larger one returns `400` |
| Media quota (`backups.maxTotalMediaSize`) | 100 GiB by default |
| CDN number (`backups.blob.cdnNumber`) | 3 by default |

Objects are stored on the file system, under `data/backups` by default. No other blob backend is implemented, and startup fails if one is set. Metadata follows `storage.backend`; the `memory` and `qrdb` backends lose it on restart.
