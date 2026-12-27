# Configuration keys

> **Status: NORMATIVE** · Scope: every key of the go-signal YAML configuration (`pkg/config`), its default and whether a binary reads it · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`signald` and the five auxiliary binaries read one YAML file, given with `--config`. How the file combines with environment variables and flags, and the load errors, are in [engineering.md](engineering.md).

- A key marked **not read** is accepted, but no binary uses its value.
- A key marked **secret** is held in protected memory. Write the secret itself: `${VAR}` and `kms://` are not resolved. See [secrets management](../secrets-management/engineering.md).
- A dash as default means empty.
- Unknown keys are ignored without a warning.

---

## mode

`mode: production`, in any letter case, turns on the production gate. Any other value, including empty, is development. The gate's checks are in [production readiness](../deployment/production-readiness.md#production-gate).

---

## server

| Key | Type | Default | Description |
|---|---|---|---|
| `httpListen` | string | - | `host:port` of the REST listener. Always set it for `signald`, which always starts REST |
| `grpcListen` | string | - | `host:port` of the gRPC listener; empty starts no gRPC server |
| `host`, `httpPort`, `grpcPort` | string, int, int | - | Legacy form. They fill `httpListen` and `grpcListen` when those are unset |
| `tlsCertFile`, `tlsKeyFile` | string | - | PEM paths for the REST listener |
| `allowedOrigins` | []string | - | Allowed CORS and WebSocket origins |
| `maxDevices` | int | `6` | **Not read**; the limit is always 6 devices per account |
| `trustedProxies` | []string | - | Not implemented |

At least one listener is required, in the auxiliary binaries too.

```yaml
server:
  httpListen: "0.0.0.0:8081"
  grpcListen: "0.0.0.0:9090"
  tlsCertFile: /etc/signal/tls/cert.pem
  tlsKeyFile: /etc/signal/tls/key.pem
```

---

## storage

`backend` is required. `storage-service` and `registration-service` read it too, but know only `postgres` and `qrdb`; `svr2` knows only `qrdb`. Any other value is in-memory there. In `signald`:

| Value | Behaviour |
|---|---|
| `memory` | Ephemeral. Also the fallback for any unrecognised value, including `dynamodb` |
| `file` | KV store persisted under `storage.file.dataDir` |
| `postgres` | `storage.postgres`; migrations run at startup |
| `qrdb` | In-memory: the stores run over an in-process fake KV transport |

Some state is in-memory on every backend: see [what survives a restart](../deployment/production-readiness.md#what-survives-a-restart).

### storage.file

| Key | Type | Default | Description |
|---|---|---|---|
| `dataDir` | string | `data` (applied by the daemon) | Root directory for the file KV store |

### storage.dynamodb

**Not read**. `dynamodb` is not implemented: the backend value falls back to `memory`, and the production gate rejects it.

| Key | Type | Description |
|---|---|---|
| `region`, `endpoint` | string | AWS region and custom endpoint |
| `accountsTable`, `messagesTable`, `keysTable`, `profilesTable` | string | Table names |
| `pendingAccountsTable` | string | Pending-accounts table |

### storage.postgres

`url`, when set, wins over the structured fields.

| Key | Type | Default | Description |
|---|---|---|---|
| `url` | string, **secret** | - | libpq-style connection string |
| `host` | string | `localhost` | Host |
| `port` | int | `5432` | Port |
| `database` | string | - | Database name |
| `user` | string | - | User |
| `password` | string, **secret** | - | Password |
| `sslMode` | string | `disable` | `disable`, `require`, `verify-full`, ... Set it explicitly in production |
| `maxConns`, `minConns` | int | pgx default | Pool size bounds |
| `maxConnLifetime`, `maxConnIdleTime`, `connectTimeout` | duration | pgx default | Go durations, for example `30m` |

```yaml
storage:
  backend: "postgres"
  postgres:
    host: "db.internal"
    port: 5432
    database: "signal"
    user: "signal"
    password: "change-me"
    sslMode: "verify-full"
```

---

## cache

| Key | Type | Default | Description |
|---|---|---|---|
| `backend` | string | - | `redis`; anything else is the in-memory client. Production requires `redis` |
| `redis.url` | string | - | Redis URL. Put the password in `redis.password`, not in the URL |
| `redis.password` | string, **secret** | - | Redis password |
| `redis.db` | int | `0` | Database number |

```yaml
cache:
  backend: "redis"
  redis:
    url: "redis://cache.internal:6379"
    password: "change-me"
```

---

## push

Each leg starts only when it is configured: APNs needs all four values, FCM its credentials. With neither, messages are delivered over WebSocket only.

| Key | Type | Description |
|---|---|---|
| `apn.teamId`, `apn.keyId`, `apn.bundleId` | string | Apple team, key and app identifiers |
| `apn.privateKey` | string, **secret** | APNs auth key |
| `apn.sandbox` | bool | Use the APNs sandbox; default `false` |
| `fcm.projectId` | string | Firebase project; empty falls back to the `project_id` in the credentials |
| `fcm.credentials` | string, **secret** | FCM service account JSON |

---

## cdn

| Key | Type | Description |
|---|---|---|
| `bucket`, `region` | string | S3-compatible bucket and region |
| `accessKey`, `secretKey` | string, **secret** | Signing credentials for the avatar and sticker upload forms |

---

## attachments, staticResources, frontend

| Key | Type | Default | Description |
|---|---|---|---|
| `attachments.storageDir` | string | - | Local directory for uploads. Empty discards uploads and logs a warning |
| `attachments.tusUri` | string | - | External TUS server. Used only together with `tusSharedSecret`; otherwise the embedded `/cdn3` endpoint |
| `attachments.tusSharedSecret` | string, **secret** | - | HMAC key the external TUS server validates |
| `staticResources.resourcesDir` | string | - | Serves `/resources/` and `/updates/`. Empty registers neither route |
| `staticResources.updatesDir` | string | - | **Not read** |
| `frontend.enabled` | bool | `false` | Serve the embedded web UI at `/` |

---

## limits, fraud

Each `limits.<name>` takes `bucketSize` and `leakRatePerMin`. The names, defaults and `fraud` keys are in [rate limiting](../rate-limiting/engineering.md).

---

## health

| Key | Type | Default | Description |
|---|---|---|---|
| `listen` | string | `0.0.0.0:8099` | [Health and metrics sidecar](../health-metrics-sidecar/engineering.md) of `signald`, `key-transparency` and `registration-service` |

---

## turn

With both `endpoint` and `apiToken`, `signald` requests credentials from Cloudflare. Set both keys: no other credential provider is implemented.

| Key | Type | Description |
|---|---|---|
| `cloudflare.apiToken` | string, **secret** | Cloudflare TURN API token |
| `cloudflare.endpoint` | string | API endpoint |
| `cloudflare.urls`, `cloudflare.urlsWithIps` | []string | TURN URLs returned to clients |
| `cloudflare.hostname` | string | TURN hostname |
| `cloudflare.requestedCredentialTtl` | string | Lifetime requested from Cloudflare; default `86400s` |
| `cloudflare.clientCredentialTtl` | string | Lifetime told to clients; default `43200s` |
| `cloudflare.numHttpClients` | int | **Not read** |

---

## zkConfig and callingZkConfig

| Key | Type | Description |
|---|---|---|
| `zkConfig.enabled` | bool | Read by the production gate only, which requires `true`; default `false`. The secret alone enables the credentials |
| `zkConfig.serverSecret` | string, **secret** | ZK server secret, for profile-key and group credentials |
| `zkConfig.signingKey` | string, **secret** | Signing key; empty uses `serverSecret`. Set at least one of the two |
| `callingZkConfig.serverSecret` | string, **secret** | Call-link credential secret |

---

## callQualitySurvey

| Key | Type | Description |
|---|---|---|
| `backend` | string | `log` or empty: log only. `postgres`: a table, needs the postgres storage backend. `pubsub`: not implemented, startup fails |
| `pubSub.projectId`, `pubSub.topicId` | string | **Not read** |

---

## payments

**Not read**. Payments are not implemented.

| Key | Type | Description |
|---|---|---|
| `stripe.apiKey` | string, **secret** | Stripe API key |
| `stripe.webhookSecret` | string, **secret** | Webhook signing secret |

---

## directory

| Key | Type | Description |
|---|---|---|
| `enabled` | bool | **Not read** |

---

## storageService

`remoteUrl` selects the mode. Empty enables the in-process storage-service and signald serves `/storage` itself. When set, the `/storage` routes of signald answer with the `204` stub; signald does not call the remote service.

| Key | Type | Default | Description |
|---|---|---|---|
| `httpListen` | string | `0.0.0.0:8096` (standalone binary) | Bind address of `cmd/storage-service` |
| `sharedSecret` | string, **secret** | - | HMAC secret, the same in `signald` and `storage-service`. `storage-service` does not start without it. Without it `signald` issues placeholder credentials that a real storage-service rejects |
| `remoteUrl` | string | `""` | storage-service endpoint; selects the mode above |
| `remoteInsecure` | bool | `false` | Read by the production gate only, which rejects `true` |

---

## svr2, cdsi, keyTransparency

Settings for the standalone `svr2`, `cdsi` and `key-transparency` binaries. `signald` reads only `cdsi.sharedSecret` and the two `keyTransparency.remote*` keys. `svr2` and `cdsi` do not start without their `sharedSecret`.

| Key | Type | Description |
|---|---|---|
| `svr2.httpListen`, `svr2.wsListen` | string | Binary listeners (`0.0.0.0:8091`, `0.0.0.0:8092`) |
| `svr2.attestation` | string | `software` (default); the standalone binary refuses `tpm` |
| `svr2.sharedSecret` | string, **secret** | HMAC secret for SVR2 credentials |
| `svr2.remoteUrl` | string | **Not read** |
| `cdsi.wsListen` | string | WebSocket listener (`0.0.0.0:8094`) |
| `cdsi.attestation` | string | `software` (default); the standalone binary refuses `tpm` |
| `cdsi.sharedSecret` | string, **secret** | HMAC secret shared with signald |
| `cdsi.signaldDirectoryAddr` | string | signald DirectoryService gRPC address. `cdsi` does not start without it, or when signald cannot be reached at start. File only, no environment variable |
| `cdsi.signaldDirectoryInsecure` | bool | Plaintext gRPC to signald, for development |
| `keyTransparency.grpcListen` | string | Binary gRPC listener (`0.0.0.0:8098`) |
| `keyTransparency.remoteAddr` | string | KT gRPC endpoint signald calls; empty uses the in-process manager |
| `keyTransparency.remoteInsecure` | bool | Plaintext gRPC; rejected in production |

---

## remoteConfig and backups

| Key | Type | Description |
|---|---|---|
| `remoteConfig.defaults` | list | Feature flags upserted at boot. `name` is required; a name that starts with `ios.`, `android.` or `desktop.` goes only to that platform. `percentage` is 0 to 100; another value stops startup. Accounts inside the percentage, and those in `uuids`, get `value` (empty: `true`); the others get `defaultValue` (empty: `false`). `hashKey` replaces `name` in the hash that selects the accounts. Removing a flag from the file does not delete it from a persistent store |
| `remoteConfig.refreshInterval` | duration | Store re-read interval; zero means 10 seconds |
| `backups.enabled` | bool | Build the backups subsystem; default `false`. Needs `zkConfig.serverSecret` and `callingZkConfig.serverSecret`; without them it stays off and logs a warning |
| `backups.blob.backend` | string | `filesystem` is the only implementation |
| `backups.blob.root` | string | Directory for the filesystem backend; default `data/backups` |
| `backups.blob.cdnNumber` | int | CDN number; default `3` |
| `backups.expiryGraceHours` | int | **Not read** |
| `backups.maxTotalMediaSize` | int | Per-user media quota in bytes; zero uses 100 GiB |

---

## captcha

| Key | Type | Default | Description |
|---|---|---|---|
| `provider` | string | - | `hcaptcha`, `recaptcha` or `test`. Empty: captcha submissions get `503`. `test` is for integration tests; production rejects it |
| `secretKey` | string, **secret** | - | Upstream verification secret. `hcaptcha` and `recaptcha` need it; without it captcha submissions get `503` |
| `siteKey` | string | - | **Not read** |
| `scoreThreshold` | float | - | **Not read** |
| `siteKeysByAction` | map[string][]string | - | Allowed site keys per action (`challenge`, `registration`); empty sets no list |

---

## verification

| Key | Type | Default | Description |
|---|---|---|---|
| `transport` | string | `stub` | `stub` or `twilio`. Codes sent by Twilio do not complete a verification yet. `smtp` is not accepted by the daemon (see below) |
| `codeLength` | int | `6` | Digits in a code |
| `codeTTLSeconds` | int | `300` | Code lifetime |
| `maxAttempts` | int | `3` | Submissions per session |
| `fixedCode` | string | - | Static code for integration tests with the `stub` transport only. Leave it empty otherwise. Production mode rejects it |
| `remoteAddr` | string | - | gRPC address of an external registration-service; empty embeds verification in signald |
| `remoteInsecure` | bool | `false` | Plaintext gRPC to `remoteAddr`; rejected in production |
| `grpcListen` | string | `0.0.0.0:8090` | Listener of `cmd/registration-service`; signald ignores it |

`codeLength`, `codeTTLSeconds` and `maxAttempts` are passed to the registration core only by `cmd/registration-service`; the monolithic daemon uses the core defaults, which equal the table values. `stub` logs the code and never delivers it.

`transport` selects how codes are sent. Any value other than empty, `stub` or `twilio` stops startup, `smtp` included.

### verification.twilio

| Key | Type | Default | Description |
|---|---|---|---|
| `accountSid` | string | - | Account SID (Basic username) |
| `authToken` | string, **secret** | - | Auth token (Basic password) |
| `verifyServiceSid` | string | - | Verify Service SID |
| `channel` | string | `sms` | `sms`, `call` or `whatsapp` |

### verification.smtp

**Not read**. No binary can select the SMTP transport.

| Key | Type | Description |
|---|---|---|
| `host`, `port`, `username` | string, int, string | SMTP server and login |
| `password` | string, **secret** | SMTP password |
| `fromAddress` | string | Sender address |
| `useTLS` | bool | Enable TLS |
| `defaultCarrier` | string | Fallback carrier |
| `carrierGateways` | map[string]string | Carrier to SMS-gateway domain |

---

## fido2

Read only by a `signald` built with the `fido2` tag. An invalid section is logged, and the FIDO2 routes are then not registered. More in [FIDO2/WebAuthn](../fido2-webauthn/engineering.md).

| Key | Type | Default | Description |
|---|---|---|---|
| `enabled` | bool | `false` | Register the FIDO2 routes |
| `rpId`, `rpName` | string | - | Relying party id and name |
| `rpOrigins` | []string | - | Allowed origins |
| `attestation` | string | `none` | `none`, `indirect` or `direct`. Reported by `GET /v1/fido2/capabilities`; use in the ceremonies is not implemented |
| `userVerification` | string | `preferred` | `required`, `preferred` or `discouraged`. Reported by `GET /v1/fido2/capabilities`; use in the ceremonies is not implemented |
| `timeoutSeconds` | int | `60` | Ceremony timeout |
| `requireMfa`, `allowFido2Only` | bool | `false` | Reported by `GET /v1/fido2/capabilities`; they change no other behaviour |

---

## Examples

Development:

```yaml
server:
  httpListen: "127.0.0.1:8081"

storage:
  backend: "memory"

cache:
  backend: "memory"

verification:
  transport: "stub"
```

Production skeleton. Replace every `change-me`:

```yaml
mode: production

server:
  httpListen: "0.0.0.0:8081"
  grpcListen: "0.0.0.0:9090"
  tlsCertFile: /etc/signal/tls/cert.pem
  tlsKeyFile: /etc/signal/tls/key.pem

storage:
  backend: "postgres"
  postgres:
    host: "db.internal"
    database: "signal"
    user: "signal"
    password: "change-me"
    sslMode: "verify-full"

cache:
  backend: "redis"
  redis:
    url: "redis://cache.internal:6379"
    password: "change-me"

attachments:
  storageDir: "/var/lib/signal/attachments"

verification:
  transport: "twilio"
  twilio:
    accountSid: "AC..."
    authToken: "change-me"
    verifyServiceSid: "VA..."

captcha:
  provider: "hcaptcha"
  secretKey: "change-me"

zkConfig:
  enabled: true
  serverSecret: "change-me"

callingZkConfig:
  serverSecret: "change-me"

cdn:
  bucket: "signal-attachments"
  region: "us-east-1"
  accessKey: "change-me"
  secretKey: "change-me"

limits:
  messages:
    bucketSize: 256
    leakRatePerMin: 60
```
