# Secure memory lifecycle

> **Status: NORMATIVE** · Scope: `pkg/securemem` and its use in every `cmd/` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Secrets live in locked memory. `pkg/securemem` sets that memory up before a secret exists and wipes it before the process exits. The six server binaries and the `signal` CLI use it.

## Lifecycle

1. `main` calls `securemem.New(logger)`.
2. `Start` runs before the config is loaded. It hardens the process against inspection, then installs the locked-memory budget. An error stops the binary. A second call does nothing.
3. `Run(fn)` runs the command and then wipes all protected memory, also when the command panics. If `Start` did not run, as for `version` and `help`, it wipes nothing.

## Memory budget

The budget is the smaller of 64 MiB and `RLIMIT_MEMLOCK` minus 2 MiB of headroom, rounded down to whole pages. With an unlimited `RLIMIT_MEMLOCK` it is 64 MiB.

- The budget must be at least 1 MiB, so `RLIMIT_MEMLOCK` must be at least 3 MiB. Below that the process does not start.
- If the limit cannot be read, the process does not start.
- To get the full budget, set the limit to 66 MiB or more, for example with `ulimit -l`, `docker run --ulimit memlock=...` or `LimitMEMLOCK=` in a systemd unit.

The startup log line `secure memory budget installed` shows the budget and the limit it came from.

## Process hardening

The log line `process hardening applied` shows the outcome. Any hardening error stops the process. The field `inspection_opt_out_env` names an environment variable for debugging.

## Errors

| Error | When |
|---|---|
| `BudgetError` | the budget could not be resolved or installed; wraps the cause |
| `LimitTooSmallError` | `RLIMIT_MEMLOCK` leaves less than the 1 MiB minimum |
| `BudgetMismatchError` | an allocator with a different limit is already installed |
| `WipeError` | the wipe did not finish within 30 seconds, protected allocations remained, or memory corruption was found; returned only if the command itself succeeded |

## Rules

- Call `Start` before you load a config or create a `SecureString`.
- Return from the command instead of calling `os.Exit`, which skips the wipe.
- Hold config secrets as described in [secrets management](../secrets-management/engineering.md).

Tests are in `pkg/securemem/securemem_test.go`.
