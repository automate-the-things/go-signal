# Health and metrics sidecar

> **Status: NORMATIVE** · Scope: `pkg/health`, `pkg/metrics` and their placement in each binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Every server binary serves three endpoints over plain HTTP:

| Endpoint | Answer |
|---|---|
| `GET /healthz` | `{alive, uptimeSeconds}`; `200`, or `503` after `SetUnhealthy` |
| `GET /readyz` | `{ready, checks}`; `200`, or `503` when a check fails |
| `GET /metrics` | Prometheus text format |

## Placement and readiness checks

| Binary | Listener | `/readyz` checks |
|---|---|---|
| `signald` | sidecar on `health.listen` | `cache`; `key-transparency` and `registration-service` when they are remote |
| `key-transparency` | sidecar on `health.listen` | none |
| `registration-service` | sidecar on `health.listen` | none |
| `svr2` | `svr2.httpListen` | none |
| `storage-service` | `storageService.httpListen` | none |
| `cdsi` | `cdsi.wsListen` | `signald-directory` |

A binary without checks always reports ready. No check covers the storage backend.

`health.listen` defaults to `0.0.0.0:8099`. Binaries that share a host need different values. See [layered bind addresses](../layered-bind-addresses/engineering.md#keys).

## Invariants

- Checks run one after the other, each with a 2-second deadline (`SetCheckTimeout`). Keep the kubelet probe timeout above the sum.
- `Probes.Add` can register a check at any time, also while the sidecar serves. A duplicate name replaces the earlier check.
- `RunSidecar` returns `ErrNoListenAddr` for an empty address. It stops within 3 seconds when its context ends.
- A sidecar failure is logged and does not stop the binary.

`pkg/health/checks` provides `HTTPGet` (ready below `500`), `GRPCConn` (ready when the connection is ready or idle), `Ping`, and `Aggregate`, which stops at the first failure.

## Metrics

Each series has a constant `service` label with the name of the binary. The registry holds the Go and process collectors and these request series:

- `http_server_requests_total`, `http_server_request_duration_seconds`, `http_server_inflight_requests`
- `grpc_server_requests_total`, `grpc_server_request_duration_seconds`

`Registry.HTTPMiddleware` and `Registry.ObserveGRPC` fill the request series. No binary calls them, so only the Go and process metrics carry data. A caller of `HTTPMiddleware` must pass the registered route pattern, not the request path, to bound the number of series.

Tests are in `pkg/health/*_test.go`, `pkg/health/checks/checks_test.go` and `pkg/metrics/metrics_test.go`.
