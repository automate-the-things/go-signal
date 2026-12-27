# FIDO2 / WebAuthn: API

> **Status: NORMATIVE** · Scope: FIDO2 credential enrollment and management · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

These routes exist only in a binary built with the `fido2` tag and with `fido2.enabled: true`. They store and manage WebAuthn credentials. They do not create an account, and signing in with FIDO2 is not implemented: requests are authenticated with Basic. Credentials are held in memory and are lost when signald restarts.

## Transports

| Capability | gRPC | Embedded Go (`pkg/fido2`, `FIDO2AccountsManager`) |
|---|---|---|
| Capabilities | not provided | not provided |
| Registration ceremony | not provided | `BeginRegistration`, `CompleteRegistration` |
| Enrollment ceremony | not provided | `BeginEnrollment`, `CompleteEnrollment` |
| Login ceremony | not provided | `BeginLogin`, `CompleteLogin` |
| Manage credentials | not provided | `ListCredentials`, `DeleteCredential`, `RenameCredential` |

QUIC, MCP and Unix socket: not provided.

## REST

signald registers these routes only when it is built with the `fido2` tag and FIDO2 is enabled with a valid configuration. Otherwise the routes do not exist, and there is no FIDO2 error body.

| Route | Request | Success | Errors |
|---|---|---|---|
| `GET /v1/fido2/capabilities` | | 200 [capabilities](#capabilities) | |
| `POST /v1/fido2/session` | `{username}` | 200 `{session, options}` | 400 |
| `GET /v1/fido2/session/{id}` | | 200 session | 400, 404, 500 |
| `POST /v1/fido2/session/{id}/complete` | The authenticator's attestation | 200 credential | 400, 404, 409, 410, 500 |
| `POST /v1/fido2/enroll` | Basic; `{credentialName}` | 200 `{session, options}` | 400 |
| `POST /v1/fido2/enroll/{id}/complete` | Basic; the authenticator's attestation | 200 credential | 400, 404, 409, 410, 500 |
| `POST /v1/fido2/auth/begin` | Basic; `{accountUuid}` | 200 `{session, options}` | 400; 404 no credentials |
| `POST /v1/fido2/auth/complete` | `{sessionId}` | None: login is not implemented and no token is issued | 400 bad JSON, no `sessionId`, or a session that has not expired; 404; 410; 500 |
| `GET /v1/fido2/credentials` | Basic | 200 `{credentials}` | 500 |
| `DELETE /v1/fido2/credentials/{id}` | Basic | 204 | 400, 404, 500 |
| `PUT /v1/fido2/credentials/{id}/name` | Basic; `{name}` | 204 | 400, 404, 500 |

| Status | Cause |
|---|---|
| 400 | Bad body, a missing field, a failed ceremony, or a session of another type |
| 404 | No such session or credential |
| 409 | The credential is already stored |
| 410 | The session expired |

`options` is the WebAuthn options object to hand to the browser or platform API. A session is `{sessionId, type, expiresAt}`. A credential is `{credentialId, name, attestationType, transport, createdAt, lastUsedAt}`. Times are Unix seconds. The default name of an enrolled credential is `FIDO2 Key`; a credential from `POST /v1/fido2/session` has an empty name.

### Enroll a credential

1. Register an account the [standard way](../account-registration/api.md).
2. `POST /v1/fido2/enroll` and pass `options` to the authenticator.
3. `POST /v1/fido2/enroll/{id}/complete` with its answer.

### Capabilities

`{enabled, rpId, rpName, allowFido2Only, requireMfa, attestation, userVerification}` repeats the server's configuration. For the state of the last four see [engineering.md](engineering.md#configuration).
