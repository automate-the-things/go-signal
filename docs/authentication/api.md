# Authentication: API

> **Status: NORMATIVE** · Scope: credentials and the REST and gRPC rules every feature shares · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

These rules hold for every feature API. Each feature's `api.md` lists only what it adds. How the server checks a credential is in [engineering.md](engineering.md).

## Transports

| Transport | State |
|---|---|
| REST (HTTPS) | Provided |
| WebSocket | Provided: a frame other than the built-in ones is run through the REST handlers, so REST paths and statuses apply. See [../websocket-delivery/api.md](../websocket-delivery/api.md) |
| gRPC | Partly implemented; each feature page names its calls |
| QUIC, MCP, Unix socket | Not provided |
| Embedded Go | The manager types in `pkg/`; each feature page names its methods |

## REST credentials

```
Authorization: Basic base64(<account-uuid>.<device-id>:<password>)
Authorization: Basic base64(<account-uuid>:<password>)
```

Without a device ID the credential is for the primary device, ID 1. The password belongs to that one device.

`POST /v1/registration` uses Basic differently: the username is the E.164 number and the password is the one the client chooses for its new primary device. See [account registration](../account-registration/api.md).

| Case | Status | Body |
|---|---|---|
| No Basic header on a route that takes Basic | 401 | `{"error":"missing credentials"}` |
| Unknown account or device, bad device ID, wrong password | 401 | `{"error":"invalid credentials"}` |

Both send `WWW-Authenticate: Basic realm="signal"`.

### Unidentified access

Some routes take either Basic or the target account's unidentified access key:

```
Unidentified-Access-Key: <base64, standard alphabet, padded or not>
```

Basic wins when both are sent. A header that is not base64 is `401` with `invalid unidentified access key encoding`. A key that does not match is `401` with `invalid unidentified access key`.

## REST rules

**Errors.** An error body is `{"error":"<text>"}` unless the feature page says otherwise. The text is for people; branch on the status.

**Body size.** The limit is 256 KB. It is 10 MB under `/cdn/`, `/cdn2/`, `/cdn3/`, `/v4/attachments/` and `/v1/archives/upload/`. A larger body is `413` with an empty response body.

**Phone numbers.** A number is E.164: `+` followed by 1 to 15 digits.

**TLS.** The minimum version is TLS 1.3 when the server holds a certificate and key.

**Timeouts.** Reading headers 10 s, reading a request 30 s, writing a response 60 s, idle connection 120 s.

**Response headers.** Responses carry `Strict-Transport-Security: max-age=31536000; includeSubDomains`, `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Content-Security-Policy: default-src 'none'`, `X-XSS-Protection: 0`, `Cache-Control: no-store` and `Referrer-Policy: no-referrer`. A handler can replace one, such as the cache rule of a static file.

**Logs.** The request log hides the `login` and `password` query values and the ID or handle after `/v1/verification/session/`, `/v1/accounts/username_link/`, `/v1/fido2/session/` and `/v1/fido2/enroll/`.

### Client version

`pkg/api/rest` can refuse old or blocked client versions. `signald` has no setting for it, so it refuses none; a program that embeds the package sets `ClientVersion`.

The check reads `Signal-Client-Version`, else `User-Agent` (`Signal-Android/`, `Signal-iOS/`, `Signal-Desktop/`, `Signal-FOSS/`, or a bare semantic version).

| Case | Status | Body |
|---|---|---|
| Version is on the block list | 403 | `{"error":"client version is blocked"}` |
| Version is older than the configured deprecation version | 499 | `{"minimum_version":"<version>"}` |
| Version is missing or cannot be parsed | request continues | |

### Rate limits

A route over its limit answers `429` with `{"error":"rate limit exceeded"}` and `Retry-After` in seconds. [Rate limiting](../rate-limiting/engineering.md#where-the-rest-limits-apply) lists the limits and their routes.

## gRPC rules

signald starts the gRPC server when `server.grpcListen` is set, or its legacy form `server.grpcPort`. Terminate TLS in front of the gRPC listener.

| Services | Credential | Failure |
|---|---|---|
| `org.signal.chat.*` without the `Anonymous` suffix | One `authorization` metadata entry: `Basic` plus the padded standard base64 of `<uuid>.<device-id>:<password>` or `<uuid>:<password>` | `UNAUTHENTICATED` |
| `org.signal.chat.*Anonymous` | None. A call that sends `authorization` is refused | `PERMISSION_DENIED` |

A call that is registered but not implemented returns `UNIMPLEMENTED`. The feature pages name those calls.
