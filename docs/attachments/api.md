# Attachments API

> **Status: NORMATIVE** · Scope: `pkg/attachments`, the CDN routes and the static files of the REST listener · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies, body limits and rate limits follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

A client asks for an upload form, uploads the encrypted attachment to the location in the form, and sends the key in a message.

## Transports

| Transport | State |
|---|---|
| REST | Provided |
| gRPC, QUIC, MCP, Unix socket | Not provided |
| Embedded Go | the `attachments.Store` interface in `pkg/attachments` |

## Upload form

`GET /v4/attachments/form/upload` takes Basic and returns `200`, or `401`, `429`, `500`:

```json
{"cdn": 3, "key": "attachments/<uuid>", "headers": {}, "signedUploadLocation": "https://chat.example.com/cdn3/attachments/<uuid>"}
```

| `attachments.tusUri` and `attachments.tusSharedSecret` | `signedUploadLocation` | `headers` |
|---|---|---|
| both set | `<tusUri>/attachments` | `Authorization` and `Upload-Metadata` for the TUS server |
| otherwise | the `/cdn3/` route of this server | empty |

The `/cdn3/` URL uses the `Host` of the request, and `http` when the request did not arrive over TLS.

## CDN routes

The prefixes `/cdn/`, `/cdn2/` and `/cdn3/` behave the same. The body limit is 10 MB. The `attachments` limiter applies; see [rate limiting](../rate-limiting/engineering.md).

| Route | Purpose | Success | Errors |
|---|---|---|---|
| `POST /cdn3/{key}` | Get an upload location. The body is discarded, and a TUS upload to the location does not complete yet. | `201` with a new `/cdn3/upload/<uuid>` in `Location`, `Tus-Resumable: 1.0.0` and `Upload-Offset: 0` | `500` |
| `PATCH /cdn3/{key}` | Upload the whole file | `204` with the new `Upload-Offset` | `400` invalid key, `409` key exists, `500` |
| `HEAD /cdn3/{key}` | Placeholder: does not look at the stored file | `200`; `Upload-Offset` and `Upload-Length` repeat the request's `Upload-Length`, or are 0 | none |
| `PUT /cdn3/{key}` | Upload in one request | `200` | `400` invalid key, `409` key exists, `500` |
| `GET /cdn3/{key}` | Download | `200 application/octet-stream` | `400` invalid key, `404` |

**TUS uploads to these routes do not complete yet, resumable or not.** Send the whole file in one `PUT`. For resumable upload, configure a TUS server with `attachments.tusUri`.

`attachments.storageDir` is the directory of the stored files. Without it the server stores nothing: an upload is accepted and discarded, and a download returns `404`.

## Static files

`GET /resources/{path}` and `GET /updates/{path}` serve files from `staticResources.resourcesDir`. They exist only when that directory is set. They return `200`, `400` for an empty path, `403` for an invalid path, `404` when the file or the directory does not exist, or `500` when the directory cannot be opened for another reason.

Handlers are in `pkg/api/rest/handlers_attachments.go` and `handlers_static.go`.
