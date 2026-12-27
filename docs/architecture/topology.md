# Deployment topology

> **Status: REFERENCE** · Last verified: 2026-12-23
> The binaries go-signal builds, how they talk to each other, and how `deploy/` runs them.

Like the Java Signal-Server, the chat server is one binary and each Signal infrastructure service is its own binary. The decision is recorded in [ADR-0002](decisions/0002-external-services-as-separate-binaries.md).

```
 clients --REST / gRPC / WebSocket--> signald --gRPC--> registration-service
    |                                   |  \--gRPC--> key-transparency
    |                                   ^
    |                                   |  gRPC (DirectoryService)
    +--WebSocket + Noise--> cdsi -------+
    +--WebSocket + Noise--> svr2
    +--HTTP + HMAC Basic--> storage-service
```

signald runs without any of the other binaries:

- `verification.remoteAddr` empty: the registration engine runs inside signald.
- `storageService.remoteUrl` empty: signald serves the `/storage/...` manifest and item routes from its own store.
- `keyTransparency.remoteAddr` empty: the key-transparency endpoints return empty stub responses.

signald makes no calls to `svr2` or `storage-service`. It does not read `svr2.remoteUrl`, and the clients in `pkg/extservice/svr` and `pkg/extservice/storage` are not wired into any binary.

## Binaries

| Binary | Purpose | Called by | Documentation |
|---|---|---|---|
| `signald` | Chat server: REST, gRPC and WebSocket | clients; cdsi over gRPC | [API pages](../README.md#features), [authentication](../authentication/api.md), [WebSocket](../websocket-delivery/api.md) |
| `registration-service` | Verification sessions: lifecycle, code generation, attempt limits, transport delivery | signald | [phone verification](../phone-verification/engineering.md) |
| `key-transparency` | Hosts the `KeyTransparencyQueryService` gRPC contract; a placeholder | signald | [key transparency](../key-transparency/api.md) |
| `svr2` | SVR4 state machine over a Noise NKhfs-encrypted WebSocket | clients | [secure value recovery](../secure-value-recovery/api.md) |
| `cdsi` | Contact discovery v2 over a Noise NKhfs-encrypted WebSocket | clients | [contact discovery](../contact-discovery/api.md) |
| `storage-service` | Per-account encrypted manifest and item storage, JSON over HTTP | clients | [secure storage](../secure-storage/api.md) |
| `signal` | Client CLI and desktop entry point | n/a | [desktop client](../desktop-client/architecture.md) |

Each lives in `cmd/<name>/`.

Build the service binaries with `make build-services`, or one at a time with `make build-cdsi`, `build-svr2`, `build-key-transparency`, `build-registration-service`, `build-storage-service`.

## Listeners

The defaults are in `pkg/config/defaults.go`. The configuration keys are described in [the configuration reference](../layered-bind-addresses/engineering.md).

| Binary | Default port | Key | Serves |
|---|---|---|---|
| `signald` | none | `server.httpListen` | REST, WebSocket, embedded web UI. TLS 1.3 when a certificate and key are configured, plain HTTP otherwise. |
| `signald` | none | `server.grpcListen` | gRPC; started only when the address is set |
| `registration-service` | 8090 | `verification.grpcListen` | gRPC |
| `svr2` | 8092 | `svr2.wsListen` | `/v1/ws` |
| `svr2` | 8091 | `svr2.httpListen` | `/v1/delete`, health and metrics |
| `cdsi` | 8094 | `cdsi.wsListen` | `/v1/lookup`, health and metrics |
| `storage-service` | 8096 | `storageService.httpListen` | `/v1/storage` routes, health and metrics |
| `key-transparency` | 8098 | `keyTransparency.grpcListen` | gRPC |
| `signald`, `registration-service`, `key-transparency` | 8099 | `health.listen` | health and metrics |

Terminate TLS for the service binaries in a proxy in front of them.

## What signald does for each service

| Service | signald's role |
|---|---|
| `registration-service` | With `verification.remoteAddr` set, a gRPC client (`pkg/extservice/registration/grpcclient`). Otherwise the same engine (`pkg/registration/core`) runs in process. The captcha gate stays in signald (`pkg/registration/sessionshim`); the service does not know about captcha state. |
| `key-transparency` | With `keyTransparency.remoteAddr` set, a gRPC client (`pkg/extservice/keytransparency`). Key transparency is a placeholder and not implemented. |
| `svr2` | Serves `/v2/svr/auth`, but issuing credentials that `svr2` accepts is not implemented (`pkg/securevaluerecovery/manager.go`). signald does not proxy SVR traffic. |
| `cdsi` | Issues HMAC credentials at `/v2/directory/auth`, which clients present as HTTP Basic on the WebSocket upgrade. At startup cdsi streams a directory snapshot from signald's `DirectoryService` into its in-memory index, then subscribes to live changes and reconnects with backoff. cdsi does not start without signald. |
| `storage-service` | Issues credentials at `/v1/storage/auth`. When `storageService.remoteUrl` is set, signald's own storage endpoints return `204`. |

## Inter-service communication

- **Client credentials**: the password is the hex HMAC-SHA256 of the account UUID under a shared secret. signald issues it (`pkg/directory/manager.go`, `pkg/securestorage/manager.go`) and the service checks it in constant time with `common.ValidateBasicAuth` (`pkg/extservice/common/auth.go`). The secret must be the same on both sides, so rotate both together. This mirrors the Java `ExternalServiceCredentialsGenerator`.
- **gRPC channels**: signald's channels to `registration-service` and `key-transparency`, and cdsi's channel to signald, use TLS 1.2 or later. `verification.remoteInsecure`, `keyTransparency.remoteInsecure` and `cdsi.signaldDirectoryInsecure` select plaintext for development only.
- **mTLS**: not configurable. `common.TLSConfig` supports client certificates, but no binary uses it.
- **Retries**: `common.RetryConfig` (3 attempts, 200 ms initial backoff, 5 s cap, jitter) belongs to the shared client code. There is no circuit breaker in `pkg/extservice`.

## Shared infrastructure

### Persistent storage

`storage.backend` is read by each binary separately, and a binary that has no store for the configured value uses memory without an error. No binary connects to a qrdb server: `qrdb` selects an in-process fake key-value store (`pkg/storage/qrdb/testutil.go`), which loses its data on restart.

| Binary | `postgres` | `file` | `qrdb` | Any other value |
|---|---|---|---|---|
| `signald` (`cmd/signald/start.go:368`) | durable | durable | in-process fake | memory |
| `registration-service` (`cmd/registration-service/start.go:100`) | durable, but without the verification code | memory | in-process fake, without the verification code | memory |
| `storage-service` (`cmd/storage-service/start.go:89`) | durable | memory | in-process fake | memory |
| `svr2` (`cmd/svr2/start.go:140`) | memory | memory | in-process fake | memory |
| `cdsi` (`cmd/cdsi/start.go:66`) | memory | memory | memory | memory |
| `key-transparency` (`cmd/key-transparency/start.go:48`) | memory | memory | memory | memory |

- **`svr2` has no durable store.** Every SVR record is lost when the process stops, whatever `storage.backend` says.
- `cdsi` does not need one: it reloads the directory from signald at startup.
- `key-transparency` is a placeholder for the query contract and needs no store.
- Production mode accepts `postgres` and `file` only. That check does not make a binary durable: see the rows above.

signald keeps some state in memory with every backend; [overview.md](overview.md#state-that-is-always-in-memory) lists it.

### Cache

`cache.backend` selects `redis` or the in-process memory cache, behind `pkg/cache.Client`. Only signald uses it, for:

- multi-recipient shared payloads, key prefix `mrm::`;
- cross-instance WebSocket wake-ups, channel prefix `signal:ws:notify:`;
- worker leases, prefix `workers:lease:`.

More than one signald instance needs `redis`: the memory cache cannot wake a WebSocket or hold a lease across processes. The Redis message queue (`pkg/messages/queue.go`) and the Redis rate limiter exist as code but no binary constructs them. Messages go straight to the message store, and rate limits are counted per process.

[../cache/engineering.md](../cache/engineering.md) has the full layout.

### Blob storage

- **Attachments**: a local file store (`pkg/attachments`) when `attachments.storageDir` is set; without it signald discards uploads. The upload form points to an external TUS server when both `attachments.tusUri` and `attachments.tusSharedSecret` are set, and to signald's own `/cdn3/` route otherwise.
- **Backups**: the filesystem driver in `pkg/storage/blob`, when backups are enabled.
- **S3**: `pkg/storage/blob/s3` signs sticker upload forms. There is no S3 storage driver.

## Deployment units

`deploy/` holds one Dockerfile per server binary (`Dockerfile.signald`, `.cdsi`, `.svr2`, `.key-transparency`, `.registration-service`, `.storage-service`). `Dockerfile.shared` is not buildable: it holds only comments that describe the pattern the others follow.

- **Development**: `make dev` runs `go run ./cmd/signald/ start`, which reads `configs/signal-server.yml`: `memory` storage and cache.
- **Compose**: `deploy/docker-compose.yml` runs `redis`, `postgres`, `registration-service`, `svr2`, `cdsi`, `storage-service`, `key-transparency` and `signald`.
- **Kubernetes**: `deploy/k8s/` is a kustomization of `namespace.yaml`, `secrets.yaml`, `postgres.yaml` (StatefulSet, headless Service and volume claim), `redis.yaml`, `signald.yaml` (two replicas) and `services.yaml` (a `Service` and a single-replica `Deployment` for each of the five services).

The service images are built with `CGO_ENABLED=0` on `gcr.io/distroless/static-debian12:nonroot`. The compose file and the manifests do not include a configuration file for any binary; supply one. Only [the address keys](../layered-bind-addresses/engineering.md#keys) are read from the environment, so the other `SIGNAL_*` variables in these files, such as the storage and cache backends, have no effect: set those keys in the configuration file. `secrets.yaml` holds placeholders to replace. [../deployment/production-readiness.md](../deployment/production-readiness.md) states which topology is supported in production.

See also [../deployment/docker.md](../deployment/docker.md) and [../deployment/building.md](../deployment/building.md).
