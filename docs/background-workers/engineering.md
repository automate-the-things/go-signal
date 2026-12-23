# Background workers engineering

> **Status: NORMATIVE** · Scope: background-workers · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`workers.RegisterDefaults` (`pkg/workers/jobs.go`) registers every worker below. The code is in `pkg/workers/jobs.go`, and in `pkg/workers/backups.go` for the two backup workers. How runs are leased is in [architecture.md](architecture.md).

## Cron workers

Times are in the local time zone of the process.

| Worker | Schedule | Behavior |
|---|---|---|
| `remove-expired-accounts` | `0 3 * * *` | Deletes accounts whose primary device was last seen more than 120 days ago |
| `remove-expired-linked-devices` | `@every 1h` | Unlinks devices last seen more than 45 days ago. Never touches the primary device. |
| `remove-expired-username-holds` | `@every 24h` | Deletes expired username reservations |
| `remove-orphaned-pre-key-pages` | `@every 168h` | Deletes pre-keys whose account no longer exists. Deletes nothing if more than 10% of account lookups fail for another reason, and looks each account up again before deleting. |
| `remove-expired-messages` | `@every 5m` | Calls `MessageStore.RemoveExpired`. Stored messages carry no expiry, so it removes nothing. |
| `notify-idle-devices` | `@every 1h` | Sends a wake-up push to each device that has a push token, has been idle for more than 24 hours and has queued messages. Does nothing without a push manager. |
| `unlink-idle-primary` | `@every 24h` | Deletes accounts whose primary device was last seen more than 180 days ago |
| `remove-expired-backups` | `30 4 * * *` | Removes backups past a 30-day grace. Registered only when backups are configured. |
| `backup-usage-recalculation` | `0 5 * * 0` | Recalculates backup usage. Registered only when backups are configured. |

## Continuous workers

| Worker | Behavior |
|---|---|
| `message-persister` | Not active. signald registers it without a persister, so each run returns at once. |
| `process-scheduled-jobs` | Runs one batch of due jobs through `jobs.Manager` |
| `scheduled-apn-sender` | Runs one batch of due `apn.push.send` jobs through its own `jobs.Manager` |

Nothing in the server enqueues jobs, so both job workers find an empty table.

## On-demand workers

| Worker | Behavior |
|---|---|
| `generate-certificate` | Generates an Ed25519 delivery-certificate key and installs it in this process |
| `generate-zk-params` | Generates zkgroup auth and calling parameters and installs them in this process |
| `check-dynamic-config` | Reloads the remote-config rows from the store into the in-process cache |

They run only through `Scheduler.RunOnce`, which no signald command or endpoint calls.

## Scheduler

- `Register` must come before `Start`. A duplicate name is an error.
- `Start` fails on an invalid cron spec, and signald then does not start.
- `RunOnce(ctx, name)` runs any registered worker now. It still takes the lease, and returns `ErrLeaderElectionFailed` when another holder has it. An unknown name is an error.
- `Stop` cancels the continuous loops, stops the cron engine, and waits for both. It is safe to call twice.
- A run that ends in an error is logged. A cron run skipped because the lease is held is not logged as a failure.

A continuous worker waits 1 ms after a successful run, one lease TTL when another replica holds the lease, and 100 ms doubling to 30 s after errors. A success resets the backoff.

## Leaser

```go
type Leaser interface {
	Acquire(ctx context.Context, key string, ttl time.Duration) error
	Release(ctx context.Context, key string) error
}
```

- `Acquire` returns `ErrLeaderElectionFailed` when another holder has the lease. Any other error counts as a failed run.
- `Release` of a lease that is not held does nothing. The scheduler calls it on a separate context with a 5-second timeout, so cancelling a worker still releases its lease.
- `Config.LeaseTTL` defaults to 30 seconds, and signald has no setting for it.
- With no `Leaser` in `Config`, every scheduler runs every worker. signald always sets a `CacheLeaser`, whose keys are `workers:lease:{name}`.

## Scheduled jobs

`jobs.Manager` (`pkg/jobs/manager.go`) claims due jobs, up to 100 per batch, and passes each one to the handler registered for its type. Delivery is at least once:

- A finished job is deleted.
- A failed job is retried after its attempt count times the backoff, until the retry budget is spent. It is then marked failed.
- A job claimed more than 5 minutes ago and not finished goes back to pending.

## Adding a worker

1. Implement `workers.Worker` and register it in `RegisterDefaults`.
2. Make the run safe to repeat, because two replicas can overlap.
3. Add it to the tables above.
