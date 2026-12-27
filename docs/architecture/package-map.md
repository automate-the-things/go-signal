# Package Map

> **Status: REFERENCE** · Last verified: 2026-12-23
> Every top-level directory under `cmd/`, `pkg/`, `internal/`, `sdk/`, `frontend/`, `deploy/` and `test/`, with its role.

[overview.md](overview.md) explains how the layers fit together.

## Commands (`cmd/`)

| Package | Description |
|---------|-------------|
| `cmd/signald/` | Server daemon (cobra commands: `start`, `version`) |
| `cmd/signal/` | Client CLI; takes the desktop GUI path when built with the `desktop` tag and run without subcommands on a host with a display |
| `cmd/cdsi/` | Contact discovery service (standalone) |
| `cmd/svr2/` | Secure value recovery service (standalone) |
| `cmd/key-transparency/` | Key-transparency query service (standalone) |
| `cmd/registration-service/` | Verification session service (standalone) |
| `cmd/storage-service/` | Encrypted manifest storage service (standalone) |

See [topology.md](topology.md) for how the binaries relate.

## Protocol layer

| Package | Description |
|---------|-------------|
| `pkg/api/rest/` | REST handlers, middleware and the SPA catch-all; web-UI handlers that `signald` does not mount |
| `pkg/api/grpc/` | gRPC server, interceptors, protos and generated code, service implementations |
| `pkg/api/websocket/` | HTTP upgrade handlers for the messaging and provisioning WebSockets |
| `pkg/websocket/` | WebSocket `SessionManager` and the `wsproto` envelopes |

## Service layer

| Package | Description |
|---------|-------------|
| `pkg/service/` | Service interfaces that every protocol handler calls |

## Domain packages

| Package | Description |
|---------|-------------|
| `pkg/accounts/` | Account types, manager and stores |
| `pkg/attachments/` | Attachment (CDN content) storage |
| `pkg/auth/` | Authentication primitives, including the registration lock |
| `pkg/backups/` | Message-archive backup subsystem |
| `pkg/calling/` | Call signaling, TURN provider, quality surveys |
| `pkg/captcha/` | Challenge and CAPTCHA verification for rate-limit relief |
| `pkg/certificates/` | Delivery certificates and group credentials |
| `pkg/devicecheck/` | Apple App Attest verification (`apple/`); not wired into any binary |
| `pkg/devices/` | Device provisioning and linking |
| `pkg/directory/` | Contact-discovery account directory |
| `pkg/fido2/` | WebAuthn/FIDO2 (build tag `fido2`) |
| `pkg/groups/` | Groups v2 types, manager and storage interface; not wired into any binary |
| `pkg/keys/` | Pre-key types, validation and stores |
| `pkg/keytransparency/` | Key-transparency manager (plus `server/`) |
| `pkg/messages/` | Message types, manager, stores and multi-recipient cache; also a cache queue, a persister and a report store that no binary constructs |
| `pkg/profiles/` | Profiles |
| `pkg/push/` | Push notification delivery |
| `pkg/registration/` | Registration: `core/`, `sessionshim/`, `recoverypassword/` |
| `pkg/remoteconfig/` | Dynamic feature flags |
| `pkg/securestorage/` | Encrypted manifest storage |
| `pkg/securevaluerecovery/` | SVR credential endpoint logic; issuing usable credentials is not implemented |
| `pkg/spam/` | Spam and registration-fraud checks |
| `pkg/stickers/` | Sticker packs |
| `pkg/usernames/` | Username reservation, confirmation and links |
| `pkg/verification/` | Verification sessions and transports (`factory/`, `twilio/`, `ses/`, `smtp/`) |

## External-service back ends

| Package | Description |
|---------|-------------|
| `pkg/cdsi/` | Contact-discovery server state machine |
| `pkg/svr2/` | SVR server state machine; its stores are in memory only |
| `pkg/attestation/` | Attestation: a software attester, and a TPM attester that needs an injected TPM (the binaries supply none) |
| `pkg/extservice/` | Chat-server clients for the external services (`common/`, `registration/`, `keytransparency/`, `storage/`, `svr/`); the last two are not wired into any binary |

## Infrastructure

| Package | Description |
|---------|-------------|
| `pkg/audit/` | Structured audit events, written to the process log |
| `pkg/cache/` | Cache client interface (`redis/`, `memory/`) |
| `pkg/config/` | YAML configuration loading and validation (`secrets/` holds the secret types and resolvers) |
| `pkg/errors/` | Shared typed errors |
| `pkg/health/` | `/healthz` and `/readyz` probes |
| `pkg/jobs/` | Scheduled-jobs subsystem |
| `pkg/limits/` | Token-bucket rate limiting, counted per process; the Redis limiter is not wired |
| `pkg/metrics/` | Prometheus registry and `/metrics` handler; the request middleware is not wired |
| `pkg/securemem/` | Locked-memory budget for protected secrets |
| `pkg/storage/` | Domain store implementations: `memory/`, `postgres/`, `qrdb/`, and `blob/` for backup objects and S3 upload policies |
| `pkg/store/` | `KVClient` interface and memory, file and failing implementations |
| `pkg/tracing/` | W3C `traceparent` middleware and span recorder; not wired into any binary |
| `pkg/version/` | Semantic version parsing and comparison |
| `pkg/workers/` | Background worker framework |

## Client side

| Package | Description |
|---------|-------------|
| `pkg/daostore/` | GenericDAO factory and entities for the local client database |
| `pkg/desktop/` | Desktop client (build tag `desktop`): `bindings/`, `calling/`, `events/`, `jobs/`, `media/`, `ws/` |
| `sdk/go/` | Go client SDK |
| `frontend/` | React web UI source |
| `internal/frontend/` | Embedded web UI assets |

## Deployment and tests

| Path | Description |
|---------|-------------|
| `deploy/` | Dockerfiles, `docker-compose.yml`, `k8s/` manifests |
| `test/integration/` | Integration tests (`api/`, `cli/`, `storage/`, `mocks/`) |
| `test/performance/` | Benchmarks |
| `test/tls/` | Test TLS generator (`generate-certs.sh`); `make test-tls` writes the CA and server certificate here, uncommitted |
| `test/signal-cli/` | signal-cli test harness |
| `test/build/` | Security and coverage gate tests |
