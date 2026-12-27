# Background workers architecture

> **Status: NORMATIVE** · Scope: background-workers · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

signald has periodic work: deleting expired accounts, sweeping reservations, waking idle devices. Several replicas may run at once, and each piece of work should happen on one of them.

Every signald process runs the same `workers.Scheduler` (`pkg/workers/worker.go`) with the same workers. A lease in the [cache](../cache/engineering.md) decides which replica does each run. The worker list and the Go API are in [engineering.md](engineering.md).

## One run

```mermaid
flowchart TD
    A[Cron tick or continuous loop] --> B[Leaser.Acquire]
    B -->|held elsewhere| C[Skip this run]
    B -->|acquired| D[Worker.Run]
    D --> E[Leaser.Release]
```

Leases are per worker, so different replicas can run different workers at the same time.

`CacheLeaser` takes a lease with `cache.Client.Lock` (Redis `SET NX` with a TTL) and a random token. It releases with `Unlock`, which deletes the key only if the token still matches. A replica that stalled past its TTL therefore cannot delete the lease that another replica took in the meantime.

## What the lease guarantees

- The lease is taken once per run and is not renewed. One replica runs a worker at a time only while the run is shorter than the TTL, 30 seconds by default. A longer run can overlap with a run on another replica, so a worker must be safe to run twice.
- If a replica crashes, its lease expires within one TTL. A cron worker then runs at its next tick. A continuous worker on another replica retries once per TTL, so it can take up to two TTLs to move.
- With the memory cache the lease is local to the process, and every replica runs every worker. Use Redis with more than one replica.

## Schedule kinds

| Kind | When it runs |
|---|---|
| Cron | A 5-field spec or `@every <duration>`, in the local time zone of the process |
| Continuous | In a loop, with a pause after success and backoff after an error |
| On-demand | Only through `Scheduler.RunOnce`. No signald command or endpoint calls it. |

## Rejected alternatives

- **A lease without a token.** A stalled replica would release a lease it no longer holds.

## What this feature does not do

- It does not catch up on ticks missed while no replica was running.
- It does not move messages from the cache to the store. The `message-persister` worker is registered without a persister and returns at once.
- It does not enqueue jobs. The two job workers poll the scheduled-jobs store, and nothing in the server adds jobs to it.
