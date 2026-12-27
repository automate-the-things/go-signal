# Kubernetes manifests

> **Status: REFERENCE** · Last verified: 2026-12-23
> Kustomize skeleton for the six go-signal server binaries, PostgreSQL and Redis. It is incomplete: the operator must add the parts listed below before any go-signal pod starts.

```sh
kubectl apply -k deploy/k8s/
```

Everything goes into the `signal` namespace.

## Workloads

| Workload | Replicas | Container ports |
|---|---|---|
| `signald` | 2 | 8080 (REST), 8443 (gRPC) |
| `registration-service` | 1 | 8090 (gRPC) |
| `svr2` | 1 | 8091 (admin HTTP), 8092 (WebSocket) |
| `cdsi` | 1 | 8094 (WebSocket) |
| `storage-service` | 1 | 8096 (HTTP) |
| `key-transparency` | 1 | 8098 (gRPC) |
| `postgres` StatefulSet | 1 | 5432, 10Gi volume |
| `redis` | 1 | 6379 |

`signald`, `registration-service` and `key-transparency` also serve health and metrics on port 8099 by default. The manifests do not declare that port, and only `postgres` and `redis` have readiness probes.

Every Service is cluster-internal. There is no Ingress, so nothing is reachable from outside the cluster.

- **PostgreSQL** is a single instance without replication or backup. Use a managed or replicated database in production.
- **Redis** carries WebSocket wake-ups between `signald` replicas, the shared multi-recipient payloads and the worker leases. It does not hold rate limits: those are per process.

## What the operator must add

- **A config file for every binary.** No manifest mounts one, and a binary exits without it. Mount it, and pass its path with `args: ["start", "--config", "<path>"]`. Each file needs `server.httpListen` or `server.grpcListen`, and `storage.backend`, including for the auxiliary binaries. The ports must match the table above: for `signald`, set `server.httpListen` to port 8080 and `server.grpcListen` to port 8443. `configs/signal-server-prod.yml` uses 8443 and 8444, so change them if you start from it.
- **All settings other than addresses, in that file.** The binaries read only [the address keys](../../docs/layered-bind-addresses/engineering.md#keys) from the environment. The other `SIGNAL_*` variables in the manifests have no effect, including the storage and cache backend, the PostgreSQL URL, the verification transport, the attestation mode, `SIGNAL_CDSI_SIGNALDDIRECTORYADDR`, every `*_SHAREDSECRET` and every `*_REMOTEINSECURE`.
- **Images.** The manifests name `go-signal-<binary>:dev`. `docker compose -f deploy/docker-compose.yml build` builds images with those tags. The cluster must be able to pull them.
- **Secrets.** `secrets.yaml` contains `CHANGE-ME` placeholders. Replace all of them. The `postgres` StatefulSet uses the whole value of `postgres-url` as the database password, not only the password inside the URL. Give the StatefulSet a key that holds the password alone, and set the same password in `storage.postgres` in the config files.
- **TLS** for the server and between the services.
- **Ingress**, autoscaling and pod disruption budgets.

## Shared secrets

A shared secret must have the same value in the config of both sides:

| Key | Validated by | Also read by |
|---|---|---|
| `storageService.sharedSecret` | `storage-service` | `signald` |
| `cdsi.sharedSecret` | `cdsi` | `signald` |
| `svr2.sharedSecret` | `svr2` | none |

`storage-service`, `cdsi` and `svr2` do not start without theirs.

What each binary keeps in memory is in [production readiness](../../docs/deployment/production-readiness.md).
