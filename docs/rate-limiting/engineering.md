# Rate limiting

> **Status: NORMATIVE** · Scope: `pkg/limits` and its use in `signald` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`signald` limits requests with in-memory token buckets. Buckets belong to one process: they are lost on restart and not shared between instances, whatever the cache or storage backend is.

## Configuration

Each `limits.<name>` key takes `bucketSize`, the largest burst, and `leakRatePerMin`, the tokens added per minute. If either is 0 or missing, **both** take the default.

| Key | Default bucket | Default refill |
|---|---|---|
| `registration` | 6 | 6 per 30 s |
| `verification` | 6 | 6 per 30 s |
| `messages` | 60 | 60 per s |
| `preKeys` | 6 | 6 per 10 min |
| `profiles` | 4320 | 4320 per 20 s |
| `attachments` | 50 | 50 per 1.2 s |
| `usernames` | 100 | 100 per min |
| `accountCheck` | 1000 | 250 per s |
| `deviceAllocate` | 6 | 6 per 2 min |
| `deviceVerify` | 6 | 6 per min |
| `pin` | 10 | 10 per day |
| `authentication` | 10 | 10 per min |
| `captchaAttempt` | 10 | 10 per day |
| `captchaSuccess` | 2 | 2 per day |
| `inboundMessageBytes` | 268435456 (256 MiB) | 256 MiB per min |

Four limiters have fixed values and no key: set backup id (2 per day), set paid media backup id (4 per day), backup attachment forms (10000 per second) and create call link (100 per day).

```yaml
limits:
  messages:
    bucketSize: 256
    leakRatePerMin: 60
```

`limits.messages.bucketSize` also sets the spam threshold: the messages one sender may send in a fixed one-minute window. A single-recipient send is challenged above 80% of it, and a sender is blocked above all of it. Here 0 does not mean the default: it disables the spam check, and [production mode](../deployment/production-readiness.md#production-gate) rejects it.

## Where the REST limits apply

Source: `pkg/api/rest/server.go:455-665`.

| Limiter | Routes |
|---|---|
| `registration` | `POST /v1/registration`, `/v1/challenge*`, `PUT /v2/accounts/number`, `PUT /v1/directory/lookup` |
| `verification` | `/v1/verification/session*`, `/v1/websocket/*` |
| `messages` | `PUT /v1/messages/{destination}`, `PUT /v1/messages/multi_recipient` |
| `preKeys` | `GET /v2/keys/{identifier}/{device_id}`, `POST /v2/keys/check` |
| `profiles` | `/v1/profile*` |
| `attachments` | `GET /v4/attachments/form/upload`, `/cdn/*`, `/cdn2/*`, `/cdn3/*` |
| `usernames` | `/v1/accounts/username_hash*`, `/v1/accounts/username_link*` |
| `accountCheck` | `HEAD /v1/accounts/account/{identifier}` |
| `deviceAllocate` | `GET /v1/devices/provisioning/code` |
| `deviceVerify` | `PUT /v1/devices/link` |
| create call link | `POST /v1/call-link/create-auth` |

The limiter key is the peer address of the connection (`RemoteAddr`). The call-link limiter uses the account UUID instead. The backup limiters run in the backups subsystem, not in the REST middleware.

A request over the limit gets `429` with a `Retry-After` header in seconds.

The rate-limit middleware writes no log line and no metric of its own. A rejected request appears in the REST request log with status `429`.

## Fraud limits

Registration also counts attempts per phone prefix, the first four characters (`+` and three digits), in memory.

| Key | Default |
|---|---|
| `fraud.maxRegistrationsPerIP` | 10 |
| `fraud.maxRegistrationsPerPrefix` | 50 |
| `fraud.windowMinutes` | 60 |

## Package `limits`

- `RateLimiter` has `Allow(ctx, key)` and `AllowN(ctx, key, n)`. Over the limit, both return `*signalerrors.RateLimitedError` with a retry time of at least one second.
- `NewRegistry(cfg)` builds one `TokenBucketLimiter` per category. If `BucketSize` or `RefillRate` of a category is not above 0, both come from `DefaultConfig`. `For<Name>()` returns a limiter. `Stop()` ends the cleanup goroutines and may be called more than once.
- A new bucket starts full. Cleanup runs every 5 minutes and removes buckets idle for 10 minutes.
- `RedisTokenBucketLimiter` keeps its buckets in Redis (keys under `ratelimit:`). No binary uses it.

Tests are in `pkg/limits/*_test.go`.
