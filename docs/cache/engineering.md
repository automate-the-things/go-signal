# Cache engineering

> **Status: NORMATIVE** · Scope: cache · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The cache holds short-lived state that replicas share. The interface is `cache.Client` in `pkg/cache/cache.go`: values with a TTL, counters, token locks, sorted sets, hashes, pub/sub and Lua scripts.

## Backends

| `cache.backend` | Package | Scope |
|---|---|---|
| `redis` | `pkg/cache/redis` | Shared by every replica |
| `memory`, or any other value | `pkg/cache/memory` | One process, lost on restart |

`mode: production` requires `redis`. The memory client does not run Lua scripts: `Eval` returns an error. Keys that need a script are marked below.

`redis.New` does not contact the server, so a wrong address shows up on first use. `/readyz` in signald pings the cache. A `password` or `db` set in the configuration overrides the one in `redis.url`.

## Keys a running server uses

| Key or channel | Type | Lifetime | Source |
|---|---|---|---|
| `mrm::{<uuid>}` | hash | 7 days (`MRMTTLSeconds`) | `pkg/messages/mrm.go` |
| `signal:ws:notify:{uuid}:{device}` | pub/sub channel | none | `pkg/websocket/manager.go` |
| `workers:lease:{name}` | string | `LeaseTTL`, default 30 s | `pkg/workers/cache_leaser.go` |

Rate limits are not here: signald counts them in process with `limits.NewRegistry`, so each replica applies its own.

### Multi-recipient payloads

A message sent to many recipients is stored once, and each queued envelope refers to it. Field `data` holds the shared ciphertext. Each recipient view has an 18-byte field name: the 17-byte service ID, then one byte for the device.

The inner braces in `mrm::{<uuid>}` are literal. They are a Redis Cluster hash tag that keeps one message on one shard.

Inserting a payload and removing a recipient view are Lua scripts and need `redis`. The hash is deleted when only `data` is left.

### WebSocket wake-ups

A session subscribes to the channel of its own account and device. When a message arrives and the device has no session on this replica, signald publishes an empty message. The replica that has the session then reads the queued messages from the message store. The channel carries no message content.

### Worker leases

The value is a random 16-byte token in hex. Releasing a lease runs a script that deletes the key only if the token still matches. See [background workers](../background-workers/architecture.md).

## Keys that are not wired

These types exist in the code, but no binary constructs them:

| Key | Type | Source |
|---|---|---|
| `q:{uuid}:{device}` | sorted set; member is the server GUID, score is `ServerTimestamp` | `CacheQueue`, `pkg/messages/queue.go` |
| `qm:{uuid}:{device}` | hash from server GUID to the JSON envelope | `CacheQueue`, `pkg/messages/queue.go` |
| `ratelimit:{key}` | hash with `tokens` and `lastRefill`, expires after 1 hour idle; needs Lua | `RedisTokenBucketLimiter`, `pkg/limits/redis_limiter.go` |

`MessagePersister` (`pkg/messages/persister.go`), which would move `CacheQueue` entries to the message store, is not constructed either. Messages go straight to the store.

## Errors

| Error | Meaning |
|---|---|
| `cache.ErrKeyNotFound` | The key or hash field is absent or has expired |
| `cache.ErrLockNotAcquired` | Another holder has the lock |

## Observability

The two cache packages write no log lines and have no metrics of their own. Errors go to the caller, and `/readyz` shows whether signald can reach the cache.

## Tests

- `pkg/cache/memory/*_test.go` covers the memory client, including wrong key types, a closed client and the refused `Eval`. Expiry tests wait on the real clock.
- `pkg/cache/redis/redis_test.go` covers URL, password and database options. `redis_miniredis_test.go` runs the client, including Lua scripts, on an in-process miniredis whose clock can be moved forward.
- `test/integration/api/phase5_multiinstance_test.go` (tag `integration`) connects two clients to one miniredis and covers leases and pub/sub between them. It builds the clients with `redis.NewFromClient`.

The backends have separate tests; no shared suite compares them. The tests above use miniredis, so a real Redis server or Redis Cluster is not covered.

## Rules

- UUIDs in keys use the `8-4-4-4-12` form.
- A change that adds or changes a key pattern updates this page, and says whether a binary uses it.
- A new use of the cache must work, or fail clearly, on the memory client.
