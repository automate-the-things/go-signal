# Standards index

> **Status: REFERENCE** · Last verified: 2026-12-23
> The published standards and Signal protocol documents that go-signal implements, and the package that implements each.

A standard is listed only when code in this repository implements it or calls a library for it. The "Used by" column says whether a binary reaches that code. Transport standards that come entirely from the Go standard library (HTTP, TLS) are not listed.

## Signal protocol

The primitives come from `github.com/jeremyhahn/go-libsignal`, at the version in `go.mod`. Server behavior follows the Java Signal-Server at the commit in `SIGNAL_SERVER_REV`.

| Document | Where | Used by |
|---|---|---|
| [XEdDSA](https://signal.org/docs/specifications/xeddsa/) | `pkg/keys/validation.go` verifies signed EC and KEM pre-keys | `signald` |
| [X3DH](https://signal.org/docs/specifications/x3dh/) and [PQXDH](https://signal.org/docs/specifications/pqxdh/) | `pkg/keys` stores and serves the EC and KEM pre-keys; the key agreement itself runs in clients | `signald` |
| Sealed sender, multi-recipient message format | `pkg/messages/mrm.go`, `pkg/messages/mrm_send.go` | `signald` |
| Sealed sender, sender certificate format | `pkg/certificates/signal_compat.go` | no binary |
| zkgroup credentials (profile key, backup, call link) | `pkg/certificates`, `pkg/backups`, `pkg/calling` | `signald` |
| Username hashes and proofs | `pkg/usernames/manager.go` | `signald` |
| SVR4 messages | `pkg/svr2/dispatch.go` | `svr2` |
| CDSI request and response format | `pkg/cdsi/dispatch.go` | `cdsi` |

## RFCs

| RFC | Title | Where | Used by |
|---|---|---|---|
| [2104](https://www.rfc-editor.org/rfc/rfc2104) | HMAC | `pkg/extservice/common/auth.go`, `pkg/directory/manager.go`, `pkg/securestorage/manager.go` | `signald`, `svr2`, `cdsi`, `storage-service` |
| [5652](https://www.rfc-editor.org/rfc/rfc5652) | Cryptographic Message Syntax, section 6.3 padding only | `pkg/stickers/cipher.go` | client code |
| [5869](https://www.rfc-editor.org/rfc/rfc5869) | HKDF | `pkg/auth/token.go`, `pkg/registration/recoverypassword`, `pkg/stickers/cipher.go` | `signald`, client code |
| [6455](https://www.rfc-editor.org/rfc/rfc6455) | The WebSocket Protocol, through `github.com/coder/websocket` | `pkg/api/websocket`, `cmd/svr2`, `cmd/cdsi` | `signald`, `svr2`, `cdsi` |
| [6962](https://www.rfc-editor.org/rfc/rfc6962) | Certificate Transparency, section 2.1 Merkle tree hashing only | `pkg/keytransparency/server/merkle.go` | `key-transparency`, over an empty log |
| [7519](https://www.rfc-editor.org/rfc/rfc7519) | JSON Web Token | `pkg/push/fcm.go` | `signald` |
| [7523](https://www.rfc-editor.org/rfc/rfc7523) | JWT Profile for OAuth 2.0, the JWT-bearer grant | `pkg/push/fcm.go` | `signald` |
| [7617](https://www.rfc-editor.org/rfc/rfc7617) | The 'Basic' HTTP Authentication Scheme | `pkg/api/rest/middleware.go`, `pkg/extservice/common/auth.go` | `signald`, `svr2`, `cdsi`, `storage-service` |
| [8032](https://www.rfc-editor.org/rfc/rfc8032) | Ed25519 | `pkg/keytransparency/server`, `pkg/attestation/software.go`, `pkg/certificates/manager.go` | `key-transparency`, `svr2`, `cdsi`, `signald` |
| [9106](https://www.rfc-editor.org/rfc/rfc9106) | Argon2id | `pkg/auth/registration_lock.go` | `signald` |

## Other published standards

| Standard | Where | Used by |
|---|---|---|
| Noise Protocol Framework, NK pattern with hybrid forward secrecy (NKhfs) | `pkg/svr2/session.go`, `pkg/cdsi/session.go`, through go-libsignal `pkg/attest` | `svr2`, `cdsi` |
| [W3C Web Authentication](https://www.w3.org/TR/webauthn/), through `github.com/go-webauthn/webauthn` | `pkg/fido2` | `signald` with build tag `fido2` |
| [W3C Trace Context](https://www.w3.org/TR/trace-context/), `traceparent` | `pkg/tracing` | no binary |
| AWS Signature Version 4, POST policy | `pkg/storage/blob/s3/policy.go` | `signald`, for sticker upload forms |
| AWS Signature Version 4, request signing | `pkg/verification/ses/sigv4.go` | no binary: the transport factory cannot select `ses` |
| Apple App Attest | `pkg/devicecheck/apple` | no binary |
