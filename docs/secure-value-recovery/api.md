# Secure value recovery API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies and body limits of the signald routes follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

## Transports

| Transport | Status |
|---|---|
| REST | signald routes are placeholders |
| gRPC | not implemented: `ExternalServiceCredentials.GetExternalServiceCredentials` and `ExternalServiceCredentialsAnonymous.CheckSvrCredentials` return `Unimplemented` |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | missing |

**Secure value recovery is not implemented end to end.** The credentials signald returns are placeholders that the `svr2` binary does not accept, and `svr2` has no durable store.

## signald routes

| Route | Success | Errors | Status |
|---|---|---|---|
| `GET /v2/svr/auth` | `200 {"username", "password"}` | `401`, `500` | placeholder |
| `GET /v2/backup/auth` | same | same | placeholder |
| `POST /v2/svr/auth/check` | `200 {"matches": {"<password>": "no-match"}}`, the same answer for every password | `400`, `401`, `413`, `500` | placeholder |
| `POST /v2/backup/auth/check` | same | same | placeholder |

All four take Basic. The check routes take `{"passwords": ["..."]}`. The code is `pkg/securevaluerecovery/manager.go`.

## svr2 routes

`svr2.sharedSecret` is required.

| Route | Listener | Success | Errors |
|---|---|---|---|
| `GET /v1/ws` | `svr2.wsListen`, default `0.0.0.0:8092` | `101` | `401` |
| `DELETE /v1/delete` | `svr2.httpListen`, default `0.0.0.0:8091` | `204`; deletes the account's record | `401`, `405`, `500` |

Both take Basic. The password is the hex HMAC-SHA256 of the username under the shared secret.

The WebSocket carries binary frames: one kind byte, then the body.

| Kind | Body |
|---|---|
| 1 | attestation |
| 2, 3 | Noise handshake messages |
| 4 | encrypted `Request4` or `Response4` |

The requests are `Create`, `Restore1`, `Restore2`, `Remove`, `Query`, `RotateStart`, `RotateCommit` and `RotateRollback`.

### Limits

- Only `software` attestation works. It does not prove that the server runs in secure hardware. `tpm` fails at startup.
- Records are kept in memory, or in the in-process `qrdb` store. Both are lost on restart. The `postgres` and `file` settings also use memory.
