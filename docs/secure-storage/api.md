# Secure storage API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

signald errors are JSON, `{"error": "..."}`; `storage-service` errors are plain text. "Basic" means the account's Basic credentials. A body over 256 KB returns `413` with an empty body.

## Transports

| Transport | Status |
|---|---|
| REST | implemented |
| gRPC | not implemented: `ExternalServiceCredentials.GetExternalServiceCredentials` returns `Unimplemented`; there is no storage service |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | missing |

There are two servers. signald stores manifests and items in process. The separate `storage-service` binary has its own JSON API.

## signald routes

| Route | Success | Errors |
|---|---|---|
| `GET /v1/storage/auth` | `200 {"username", "password"}` | `401`, `500` |
| `GET /storage/v1/storage/manifest` | `200`, or `204` when there is no manifest | `401`, `500` |
| `GET /storage/manifest` | same | same |
| `GET /storage/v1/storage/manifest/version/{version}` | `200`, or `204` when the stored version is not newer | `401`, `500` |
| `GET /storage/manifest/version/{version}` | same | same |
| `PUT /storage/v1/storage/manifest` | `200` | `400`, `401`, `409`, `413`, `500` |
| `PUT /storage/manifest` | same | same |
| `PUT /storage/{rest...}` | `200`; a read when the path ends in `/read`, else a write | `400`, `401`, `409` (write), `413`, `500` |
| `GET /storage/{rest...}` | reads the manifest when the path contains `manifest`, else `204` | `401`, `500` |

All routes take Basic. Bodies are protobuf, `application/x-protobuf` (`pkg/securestorage/storagepb`):

| Operation | Request | Reply |
|---|---|---|
| Get manifest | none | `StorageManifest` |
| Write | `WriteOperation` | empty; on `409`, the current `StorageManifest` |
| Read | `ReadOperation` | `StorageItems`; missing keys are left out |

A write must carry a manifest version greater than the stored one. `clearAll` deletes all items first.

Handlers are in `pkg/api/rest/handlers_storage_manifest.go` and `handlers_securestorage.go`.

### Configuration

- `storageService.sharedSecret` makes `/v1/storage/auth` return an HMAC-SHA256 of the account UUID, in hex. `storage-service` accepts this when both use the same secret. Without the secret the password is a random placeholder.
- `storageService.remoteUrl` turns the in-process store off: the `/storage` routes then return `204`. signald does not forward requests to that URL.
- The store follows `storage.backend`. The `memory` and `qrdb` backends are in process and lose their data on restart.

## storage-service routes

The default listen address is `0.0.0.0:8096` (`storageService.httpListen`). `storageService.sharedSecret` is required. All routes take the credentials that `/v1/storage/auth` returns. Routes are registered in `cmd/storage-service/start.go:122-127`.

| Route | Success | Errors |
|---|---|---|
| `GET /v1/storage/manifest` | `200 {"version", "value"}` | `401`, `404`, `500` |
| `PUT /v1/storage/manifest` | `204` | `400`, `401`, `409`, `500` |
| `GET /v1/storage/item/{key}` | `200 {"key", "value"}` | `400`, `401`, `404`, `500` |
| `PUT /v1/storage/item/{key}` | `204` | `400`, `401`, `500` |
| `DELETE /v1/storage/item/{key}` | `204`, also when absent | `400`, `401`, `500` |
| `DELETE /v1/storage` | `204`; deletes all data of the account | `401`, `500` |

`value` and the `key` in a reply are standard base64. `{key}` in the path is unpadded base64url; a key that does not decode is read as percent-encoded text. `400` for a key means that it is neither. The stores are memory (default), Postgres and `qrdb`. Memory and `qrdb` lose their data on restart.
