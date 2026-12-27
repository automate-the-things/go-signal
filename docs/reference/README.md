# Standards index

> **Status: REFERENCE** · Last verified: 2026-12-24
> The published standards and Signal protocol documents that go-signal implements, and the package that implements each.

A standard is listed only when code in this repository implements it or calls a library for it. The "Used by" column says whether a binary reaches that code. Standards that come entirely from the Go standard library (HTTP, TLS, SMTP, multipart forms) are not listed. "Client code" is the Go SDK in `sdk/go` and the `signal` binary.

The RFCs, the XEdDSA, X3DH, PQXDH and Double Ratchet documents and the Noise hybrid forward secrecy draft are copied into this directory unmodified, at the revision shown. The RFC texts come from [rfc-editor.org](https://www.rfc-editor.org/) and stay under the terms printed in each one; the Signal documents come from [signal.org](https://signal.org/docs/) and the Noise draft from [its repository](https://github.com/noiseprotocol/noise_hfs_spec), and all of these are in the public domain. Every other row names or links its source and has no copy here.

## Signal protocol

The primitives come from `github.com/jeremyhahn/go-libsignal`, at the version in `go.mod`. Server behavior follows the Java Signal-Server at the commit in `SIGNAL_SERVER_REV`.

| Document | Where | Used by |
|---|---|---|
| [XEdDSA](xeddsa.html), revision 1, 2016-10-20 | `pkg/keys/validation.go` verifies signed EC and KEM pre-keys | `signald` |
| [X3DH](x3dh.html), revision 1, 2016-11-04, and [PQXDH](pqxdh.html), revision 3, updated 2024-01-23 | `pkg/keys` stores and serves the EC and KEM pre-keys; the key agreement itself runs in clients | `signald` |
| X3DH and [Double Ratchet](doubleratchet.html) (the copy is revision 4, 2025-11-04), client side, as implemented by go-libsignal `pkg/session` | `sdk/go/crypto.go` | client code |
| Sealed sender, multi-recipient message format | `pkg/messages/mrm.go`, `pkg/messages/mrm_send.go` | `signald` |
| Sealed sender, sender certificate format | `pkg/certificates/signal_compat.go` | no binary |
| zkgroup credentials (profile key, backup, call link) | `pkg/certificates`, `pkg/backups`, `pkg/calling` | `signald` |
| Username hashes and proofs | `pkg/usernames/manager.go` | `signald` |
| SVR4 messages | `pkg/svr2/dispatch.go` | `svr2` |
| CDSI request and response format | `pkg/cdsi/dispatch.go` | `cdsi` |

## RFCs

| RFC | Title | Where | Used by |
|---|---|---|---|
| [2104](rfc2104.txt) | HMAC: Keyed-Hashing for Message Authentication | `pkg/extservice/common/auth.go`, `pkg/auth/external/generator.go`, `pkg/directory/manager.go`, `pkg/securestorage/manager.go`, `pkg/certificates/manager.go`, `pkg/storage/blob/filesystem.go`, `pkg/stickers/cipher.go` | `signald`, `svr2`, `cdsi`, `storage-service`, client code |
| [5652](rfc5652.txt) | Cryptographic Message Syntax, section 6.3 padding only | `pkg/stickers/cipher.go` | client code |
| [5869](rfc5869.txt) | HMAC-based Extract-and-Expand Key Derivation Function (HKDF) | `pkg/auth/token.go`, `pkg/registration/recoverypassword`, `pkg/stickers/cipher.go` | `signald`, client code |
| [6455](rfc6455.txt) | The WebSocket Protocol, through `github.com/coder/websocket` | `pkg/api/websocket`, `pkg/api/rest`, `cmd/svr2`, `cmd/cdsi`, `sdk/go/websocket.go` | `signald`, `svr2`, `cdsi`, client code |
| [6962](rfc6962.txt) | Certificate Transparency, section 2.1 Merkle tree hashing only | `pkg/keytransparency/server/merkle.go` | `key-transparency`, over an empty log |
| [7519](rfc7519.txt) | JSON Web Token (JWT). Signed with RS256 through `github.com/golang-jwt/jwt/v5` for FCM, and with ES256 through `github.com/sideshow/apns2` for APNs | `pkg/push/fcm.go`, `pkg/push/apns.go` | `signald` |
| [7523](rfc7523.txt) | JWT Profile for OAuth 2.0, the JWT-bearer grant | `pkg/push/fcm.go` | `signald` |
| [7617](rfc7617.txt) | The 'Basic' HTTP Authentication Scheme | `pkg/api/rest/middleware.go`, `pkg/api/websocket/handler.go`, `pkg/api/grpc/interceptors/auth.go`, `pkg/extservice/common/auth.go`, `pkg/verification/twilio/transport.go`, `sdk/go/http.go` | `signald`, `registration-service`, `svr2`, `cdsi`, `storage-service`, client code |
| [8032](rfc8032.txt) | Edwards-Curve Digital Signature Algorithm (EdDSA), Ed25519 only | `pkg/keytransparency/server`, `pkg/attestation/software.go`, `pkg/certificates/manager.go` | `key-transparency`, `svr2`, `cdsi`, `signald` |
| [9106](rfc9106.txt) | Argon2 Memory-Hard Function, Argon2id only | `pkg/auth/registration_lock.go` | `signald` |

## Other published standards

| Standard | Where | Used by |
|---|---|---|
| Noise Protocol Framework, NK pattern with [hybrid forward secrecy](noise_hfs.md) (NKhfs), revision 1, 2018-11-17, a draft marked "unofficial/unstable" | `pkg/svr2/session.go`, `pkg/cdsi/session.go`, through go-libsignal `pkg/attest` | `svr2`, `cdsi` |
| [W3C Web Authentication](https://www.w3.org/TR/2026/REC-webauthn-3-20260825/), Level 3 (the link is the Recommendation of 2026-08-25), through `github.com/go-webauthn/webauthn` at the version in `go.mod`, which names Level 3 but no dated revision | `pkg/fido2` | `signald` with build tag `fido2` |
| [W3C Trace Context](https://www.w3.org/TR/2021/REC-trace-context-1-20211123/), Level 1, Recommendation of 2021-11-23, `traceparent` only | `pkg/tracing` | no binary |
| [AWS Signature Version 4, POST policy](https://docs.aws.amazon.com/AmazonS3/latest/developerguide/sigv4-HTTPPOSTConstructPolicy.html), no published revision | `pkg/storage/blob/s3/policy.go`, `pkg/auth/s3_post_policy.go` | `signald`, for sticker and avatar upload forms |
| [AWS Signature Version 4, request signing](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv-create-signed-request.html), no published revision | `pkg/verification/ses/sigv4.go` | no binary: the transport factory cannot select `ses` |
| [Apple App Attest](https://developer.apple.com/documentation/devicecheck/validating-apps-that-connect-to-your-server), no published revision | `pkg/devicecheck/apple` | no binary |
