# Production Readiness

> **Status: REFERENCE** · Last verified: 2026-12-23
> What a production deployment of go-signal needs, what the production config gate rejects, which state survives a restart, and what is not implemented.

## Deployment model

Run the monolithic `signald` binary on the PostgreSQL storage backend with a Redis cache. The five auxiliary binaries (`cdsi`, `svr2`, `key-transparency`, `registration-service`, `storage-service`) build and run, but the split topology is not production-ready: see [Auxiliary binaries](#auxiliary-binaries).

### How to deploy

1. Copy [`configs/signal-server-prod.yml`](../../configs/signal-server-prod.yml). It sets `mode: production`, which activates the [production gate](#production-gate).
2. Replace every `${VAR}` placeholder in the copy with the real value. `${VAR}` and `kms://` references are not resolved. If a deployment tool renders the file, it must do so before the server starts. Restrict read access to the file, because it holds the secrets.
3. Build the image from the top-level `Dockerfile` with `make docker-build`. The image contains no config, secrets or TLS certificates, only the template at `/etc/signal-server/config.yml.example`.
4. Mount the finished config at `/etc/signal-server/config.yml` and the TLS files at the paths the config names.
5. Set the locked-memory limit (`RLIMIT_MEMLOCK`) of the process, for example with `docker run --ulimit memlock=...`. Below 3 MiB the server does not start; 66 MiB or more gives the full budget. See [secure memory lifecycle](../secure-memory-lifecycle/engineering.md#memory-budget).

Environment variables and flags set listen and remote addresses only. No secret can be set that way. See [layered bind addresses](../layered-bind-addresses/engineering.md) and [secrets management](../secrets-management/engineering.md).

`Dockerfile.dev` (`make docker-build-dev`, `make docker-run`) contains the in-memory test config. Use it for local demos only, never for a deployment.

## Production gate

With `mode: production`, `Config.Validate` calls `validateProduction` (`pkg/config/config.go:602`). It reports every violation at once in a `ProductionValidationError`, and the server does not start.

| Rejected | Reason |
|---|---|
| `storage.backend` other than `postgres` or `file` | `memory` and `qrdb` are in-process only; `dynamodb` is not implemented |
| `cache.backend` other than `redis` | the memory cache cannot deliver between instances |
| `verification.transport` empty or `stub` | the stub only logs codes |
| `verification.fixedCode` set | for integration tests only |
| `captcha.provider` other than `hcaptcha` or `recaptcha` | the `test` provider is for integration tests only |
| `zkConfig.enabled` false or `zkConfig.serverSecret` empty | profile-key credentials need the secret |
| `callingZkConfig.serverSecret` empty or the development value | the development value is public |
| `cdn.bucket`, `cdn.region`, `cdn.accessKey` or `cdn.secretKey` empty, or the development keys | uploads are signed with them |
| `server.tlsCertFile` or `server.tlsKeyFile` empty | the REST listener must serve HTTPS |
| `server.allowedOrigins` contains `*` | wildcard origins |
| `limits.messages.bucketSize` is 0 | 0 disables the message spam check |
| `verification.remoteInsecure`, `keyTransparency.remoteInsecure` or `storageService.remoteInsecure` true | plaintext to a remote service |

The gate checks the config, not the running system. Check the two lists below as well.

At run time, production mode also stops startup on a malformed `zkConfig.serverSecret`.

The REST server blocks all messages or registrations in production mode if it is built without a spam or fraud checker (`pkg/api/rest/server.go:268-289`). `signald` always supplies both, so this affects only programs that embed the server.

## What survives a restart

`storage.backend` selects the stores for accounts, keys, messages, profiles, usernames, recovery passwords, remote config, scheduled jobs, storage-service manifests and, when enabled, backup metadata (`cmd/signald/start.go:368-460`).

| Backend | State |
|---|---|
| `postgres` | persistent; the schema is migrated at startup |
| `file` | persistent in `storage.file.dataDir`, for one instance |
| `qrdb` | in-memory: the stores run over an in-process `FakeKVStore`; no cluster transport is implemented |
| `memory`, `dynamodb` or any other value | in-memory; there is no DynamoDB implementation |

The following state is in-memory in `signald` on **every** backend, `postgres` included. It is lost on restart and not shared between instances:

- FIDO2 credentials and sessions (`cmd/signald/start_fido2.go:60`)
- device provisioning (`cmd/signald/start.go:698`)
- verification sessions, when registration runs embedded (`cmd/signald/start.go:736`)
- captcha sessions (`cmd/signald/start.go:748`)
- sticker pack metadata (`pkg/stickers/manager.go:71-73`); the uploaded files are in S3
- rate-limit buckets, and the spam, fraud and delivery-loop counters

Attachments are written to `attachments.storageDir` on the local filesystem, unless an external TUS server is configured. With an empty `storageDir` uploads are discarded.

Backup objects, when backups are enabled, are files under `backups.blob.root` (default `data/backups`) on every storage backend.

## Readiness probe

`GET /readyz` on the [health sidecar](../health-metrics-sidecar/engineering.md) of `signald` checks the cache and, when they are configured as remote, the key-transparency and registration-service connections. It does not check the storage backend.

## Auxiliary binaries

| Binary | State |
|---|---|
| `registration-service` | `postgres`, else in-memory (`cmd/registration-service/start.go:103-126`). On `postgres` and `qrdb` the verification code is not saved, so a verification cannot be completed: see [phone verification](../phone-verification/engineering.md#where-sessions-live) |
| `storage-service` | `postgres`, else in-memory (`cmd/storage-service/start.go:92-115`) |
| `svr2` | in-memory on every backend; `qrdb` selects the in-process `FakeKVStore` (`cmd/svr2/start.go:143-147`) |
| `cdsi` | in-memory directory and resume tokens (`cmd/cdsi/start.go:66-88`) |
| `key-transparency` | placeholder; its log is in-memory on every backend (`cmd/key-transparency/start.go:48`) |

`signald` does not call `svr2`: it does not read `svr2.remoteUrl`.

## Not implemented

| Area | Behaviour |
|---|---|
| DeviceCheck, `/v1/devicecheck/*` | `PUT /v1/devicecheck/attest` and `POST /v1/devicecheck/assert` return `501`; the `GET` routes return a random challenge that nothing checks |
| Subscriptions, `/v1/subscription/*`, and donations, `/v1/donation/*` | `501` |
| Payments, `/v1/payments/*` | `200` with placeholder data: `GET /v1/payments/auth` returns placeholder credentials and `GET /v1/payments/conversions` an empty list of rates (see [payments](../payments/api.md)) |
| Group storage | no route; only group credentials are served (see [groups](../groups/api.md)) |
| SVR credentials | placeholder; not implemented |
| Key transparency | placeholder; not implemented |
| `smtp` verification transport | the gate accepts the value, but startup then fails, because the transport is not wired; `twilio` is the only other transport production mode can start with (see [the SMTP gateway transport](../phone-verification/engineering.md#smtp-gateway-transport)) |
| `pubsub` call-quality survey backend | startup fails |

**Phone verification with Twilio does not complete yet.** `signald` starts with `transport: twilio` and Twilio sends a code, but submitting that code does not verify the session. New accounts therefore cannot register in production mode. `twilio` needs a Twilio account and a Verify service.
