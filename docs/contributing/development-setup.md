# Development setup

> **Status: REFERENCE** · Last verified: 2026-12-23
> Local toolchain, module resolution, Make targets and build tags for working on go-signal.

## Prerequisites

- Go 1.27.3, the version in `go.mod`.
- Make.
- Docker with the Compose plugin, for `make integration-test` outside a devcontainer.
- `protoc` and its Go plugins at the versions the Makefile pins, for proto regeneration. `make proto-tools` verifies them.
- Node.js and npm, for the frontend targets (`build-frontend`, `dev-web`, `test-e2e`).
- OpenSSL, for the test certificates (`make test-tls`, which `integration-test`, `integration-test-fido2`, `integration-test-cli` and `docker-build-dev` run first).
- `golangci-lint`, `actionlint`, `govulncheck` and `trivy`, for `make ci`, `make lint` and `make security`. The Makefile pins the versions of the first three. `make` builds `gosec` itself.

## Modules

- Every dependency resolves to the version `go.mod` requires. The Makefile exports `GOWORK=off`, so a workspace file on your machine does not change a `make` build. A plain `go` command does honour one; set `GOWORK=off` to get the same result.
- Do not commit a local-path `replace` directive.
- Crypto and wire-format primitives belong in `github.com/jeremyhahn/go-libsignal`, not in this repository.

## Build and test

```bash
make build              # build signald and the signal CLI
make build-all          # build the frontend, then signald and the CLI
make build-services     # build cdsi, svr2, key-transparency, registration-service and storage-service
make test               # unit tests with -race and coverage
make integration-test   # integration tests (devcontainer docker-compose, or directly when SIGNAL_SERVER_URL is set)
make coverage           # coverage report; fails below 90% in total
make ci                 # fmt + vet + lint + security + build + test
```

`make security` runs gosec, govulncheck, module verification and trivy.

Per-package targets follow `make test-<package>` (for example `make test-accounts`, `make test-storage-postgres`) and `make coverage-<package>` (for example `make coverage-accounts`). [testing.md](../deployment/testing.md) describes them.

`make docs` is a placeholder and generates nothing. `make docs-check` runs it, then fails if `docs/` has uncommitted changes.

## Build tags

| Tag | Feature | Makefile switch |
|---|---|---|
| `fido2` | WebAuthn/FIDO2 authentication | `WITH_FIDO2` (default 1) |
| `smtp` | SMTP transport package; no binary can select it | `WITH_SMTP` (default 0) |
| `desktop` | desktop mode of the `signal` binary (with `codec_json`); it [opens no window yet](../desktop-client/architecture.md#desktop-mode) | `WITH_DESKTOP` (default 1) |
| `qrdb_fts` | full-text search in go-qrdb | `WITH_FTS` (default 1) |

Set a switch on the command line, for example `WITH_SMTP=1 make build`, or pass tags directly: `go build -tags fido2,smtp ./...`.

## Running the server locally

```bash
make dev                # go run ./cmd/signald/ start
make dev-web            # Vite dev server and signald together, with frontend hot reload (run npm install in frontend/ first)
```

See [../deployment/building.md](../deployment/building.md) for release builds and [../deployment/docker.md](../deployment/docker.md) for containerized workflows.
