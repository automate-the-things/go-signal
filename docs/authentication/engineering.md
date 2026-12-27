# Authentication: engineering

> **Status: NORMATIVE** · Scope: request authentication · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

go-signal authenticates API requests using HTTP Basic Auth. On a route that takes Basic, middleware validates the credentials before the handler runs.

The wire rules clients depend on are in [api.md](api.md). Accounts are created by [account registration](../account-registration/api.md) and devices are linked through [multi-device](../multi-device/api.md).

## Basic Auth Format

The `Authorization` header carries base64-encoded credentials in one of two forms:

```
Authorization: Basic base64(uuid.deviceId:password)
Authorization: Basic base64(uuid:password)
```

- **Username**: The account UUID, optionally suffixed with `.deviceId` (e.g., `550e8400-e29b-41d4-a716-446655440000.1`). The UUID selects the account; the `.deviceId` suffix selects which device's credential to verify. When the suffix is absent the credential targets the primary device (`accounts.PrimaryDeviceID`). An invalid or zero device suffix is rejected as bad credentials.
- **Password**: The auth token of the *specific device* named in the username, set when the device was registered or linked.

The `authMiddleware` function in `pkg/api/rest/middleware.go` extracts credentials via `r.BasicAuth()`, looks up the account through `AccountService.Get()`, then verifies the password against the addressed device's stored token hash — `device.AuthTokenHash.Verify(password)` — not the primary device's. The check is made per device, but a linked device [cannot sign in yet](../multi-device/api.md), because linking does not return its credentials. The authenticated device ID is available to downstream handlers via `deviceIDFromContext()`. On success the account is stored in context with `contextWithAccount()` and the device ID with `contextWithDevice()`; handlers read them back through `accountFromContext()` and `deviceIDFromContext()`.

Auth tokens are never compared in plaintext. Each device stores a `*auth.SaltedTokenHash` (a salted HKDF-SHA256 digest, `pkg/auth/token.go`); `Verify` re-derives the digest and compares it in constant time. To prevent a UUID-existence or device-existence timing oracle, three failure paths perform a dummy `SaltedTokenHash.Verify`: unknown account, missing or credential-less device, and invalid device suffix. A request with no Basic credentials is rejected before any lookup.

If authentication fails at any step, the middleware returns `401 Unauthorized` with a `WWW-Authenticate: Basic realm="signal"` header.

### gRPC parity

The gRPC interceptor `AuthenticatedUnary` in `pkg/api/grpc/interceptors/auth.go` uses the same credential model: it parses `uuid.deviceId:password` (standard padded base64) from a single `authorization` metadata entry, verifies it against the addressed device's `AuthTokenHash`, performs the same dummy verification, and exposes the principal through `interceptors.AccountFromContext` / `interceptors.DeviceIDFromContext`. The REST and gRPC layers use distinct, layer-private context keys. `AnonymousUnary` rejects any request that carries an `authorization` entry, for services that must only be reached by unauthenticated (sealed-sender / group-send-credentialed) callers.

### gRPC server

`cmd/signald/start.go` starts the gRPC server when `server.grpcListen` is set. The legacy key `server.grpcPort` is folded into `server.grpcListen` when no layer sets the latter (`pkg/config/defaults.go`).

`grpcapi.New` (`pkg/api/grpc/server.go`) registers the services and one routing interceptor. The interceptor picks the rule by service name:

| Services | Rule |
|---|---|
| `*Anonymous`: Accounts, Messages, Keys, Profile, Backups, ExternalServiceCredentials | `AnonymousUnary` |
| `RegistrationService`, `KeyTransparencyQueryService`, `DirectoryService` | service-to-service calls; the service handles them itself |
| every other `org.signal.chat.*` service | `AuthenticatedUnary` |

Implemented in `signald`: `Backups`, `BackupsAnonymous`, `MessagesAnonymous.SendMultiRecipientMessage` and `DirectoryService`. The other registered calls return `UNIMPLEMENTED`: Accounts, Messages, Keys, Profile, Devices, Calling, CallQuality, ExternalServiceCredentials, Payments and `KeyTransparencyQueryService`. `RegistrationService` runs only in `registration-service`.

A new anonymous or service-to-service service must be added to the matching prefix list in `server.go`. The protos are in `pkg/api/grpc/proto/`; `make proto` writes the generated code to `pkg/api/grpc/genproto/`.

## Implementation Details

The auth middleware is defined in `pkg/api/rest/middleware.go`. Key behaviors:

- Username parsing splits on `.` to separate the UUID from the device ID. The UUID drives the `AccountService.Get()` lookup; the device ID selects which device credential is verified.
- Password comparison runs through `device.AuthTokenHash.Verify()` (HKDF-SHA256, constant-time). It targets the addressed device, so device-scoped authorization is enforceable downstream via `deviceIDFromContext()`. The primary device's token is the Basic password the client sent on `POST /v1/registration`; a linked device's token is a random UUID the server generates in `DevicesManager.LinkDevice`.
- An unknown account, a missing or credential-less device and an invalid device suffix each cost a dummy hash verification.
- `optionalAuthMiddleware` additionally accepts the sealed-sender path: a request with no Basic credentials but a valid `Unidentified-Access-Key` header (constant-time compared against the destination account's stored key) is admitted and marked as an unidentified sender.
- The middleware does not handle FIDO2 assertion validation. That is performed separately when the `fido2` build tag is active, through the FIDO2 accounts manager. A FIDO2 login [does not complete yet](../fido2-webauthn/api.md).

## gRPC errors

The gRPC interceptor (`pkg/api/grpc/interceptors/auth.go`) answers `Unauthenticated` when metadata is missing or credentials are invalid. An anonymous method answers `PermissionDenied` when the caller sends credentials.

## Logging

The REST server writes one info line, `request`, for each request, with method, path, status and duration. A rejected login shows there as status `401`. Listed credential parts of the path and query are redacted (`credentialPathPrefixes` and `redactQueryParams` in `pkg/api/rest/middleware.go`).

## Tests

- `pkg/auth/*_test.go` covers token hashes, the registration lock, group send tokens and the S3 post policy. `pkg/auth/external/*_test.go` covers the external service credentials.
- `pkg/api/rest/middleware_test.go`, `middleware_auth_regression_test.go`, `middleware_uak_test.go` and `middleware_redaction_test.go` cover Basic auth, the unidentified access key and log redaction. `middleware_redaction_fido2_test.go` needs the `fido2` tag.
- `pkg/api/grpc/interceptors/*_test.go` covers the interceptors. `auth_integration_test.go` there uses a real `AccountsManager` on the memory store and needs no tag.
- The suites in `test/integration/api/` include requests without credentials. They need the `integration` tag; see [testing](../deployment/testing.md).
