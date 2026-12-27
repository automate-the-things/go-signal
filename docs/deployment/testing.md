# Testing

> **Status: REFERENCE** · Last verified: 2026-12-23
> The Make targets for unit, integration and coverage runs, the coverage gate and its exclusions, `make ci`, and the GitHub workflows.

Unit tests are fast and in-memory. Integration tests run end to end with a real signal-cli. The coverage gate requires at least 90% total statement coverage (`COVER_MIN`) over the packages that are not [excluded](#exclusions); the Unit Tests job enforces it on every pull request.

## Unit Tests

```bash
make test
```

Runs `go test -race -count=1 -v` with atomic coverage over `./pkg/... ./cmd/... ./sdk/... ./test/build/...`, under the repo build tags. Output goes to `build/coverage/coverage.out` and the log to `build/test.log`. The target fails if any test fails. It does not check coverage.

Per-package targets follow `test-<package>`:

```bash
make test-accounts
make test-keys
make test-messages
make test-rest
make test-websocket
make test-config
```

`make test-backup`, `make test-badges` and `make test-subscriptions` fail, because the packages they name do not exist; test the backup code with `go test ./pkg/backups/...`. Build-tagged packages have their own targets: `make test-fido2`, `make test-smtp`. The Postgres store has `make test-storage-postgres`, which needs a reachable database in `TEST_POSTGRES_URL`; without that variable the database tests are skipped.

Rules for writing unit tests (no tool checks them):

- Never modify the host system.
- Never perform operations that could block indefinitely.
- Run in memory and execute quickly.
- Every function has at least 2 tests.

## Integration Tests

```bash
make integration-test
```

Integration tests live in `test/integration/` behind the `integration` build tag, with a 120-minute timeout. The runner has two modes:

- **`SIGNAL_SERVER_URL` set**: runs `go test -tags integration ./test/integration/...` directly against that server. This is the path inside the devcontainer.
- **Otherwise**: builds the images of the `.devcontainer/docker-compose.yml` stack, runs its `integration` service and writes `build/integration-test.log`.

`make integration-test-fido2` runs the FIDO2 suite against an in-process server. `make integration-test-cli` builds the binaries and runs `./test/integration/cli/...`.

## Browser Tests

`make test-e2e` runs the Playwright suite in `frontend/` and writes `build/e2e-test.log`. It installs nothing: run `npm install` and `npx playwright install` in `frontend/` first.

## Coverage

```bash
make coverage
```

Runs each package's tests separately, merges the profiles into `build/coverage/coverage.out`, prints a per-function summary, writes `build/coverage/coverage.html` and then runs `make coverage-gate`, which fails when total coverage is below `COVER_MIN` (90) or cannot be measured.

`make coverage-<package>` tests one package and fails below 90%. It exists for each entry of `TESTABLE_PACKAGES` in the Makefile, which are paths below `pkg/`, for example `make coverage-accounts` and `make coverage-api/rest`.

`make coverage-fido2`, `make coverage-smtp`, `make coverage-desktop` and `make coverage-storage-postgres` print the total for their area and enforce no minimum. `make coverage-report` opens the HTML report in a browser.

### Exclusions

`make coverage` leaves out packages matching:

- `/test/`
- `/cmd/`
- `/genproto/`
- `/internal/frontend`
- `/securestorage/storagepb`
- `/websocket/proto`
- `/storage/postgres` (measured by `make coverage-storage-postgres`)
- `/wsproto`

## Local Pipeline

```bash
make ci
```

Runs, in order, and stops at the first failure:

1. `fmt`: fails if any file needs `gofmt`.
2. `vet`: `go vet ./...` under the repo tags, then again with the `integration` tag.
3. `lint`: `golangci-lint` with a 5-minute timeout, under the repo tags and again with the `integration` tag, then `actionlint` on the workflows.
4. `security`: `gosec` (two passes, excluding G103, G104, G115, G304 and G118), `govulncheck`, module verification against `go.sum` and `trivy`.
5. `build`: compiles `signald` and the `signal` CLI.
6. `test`: the full unit suite.

`make ci` does not run the coverage gate or the integration tests. Run `make coverage` as well before a pull request. Each step also runs standalone (`make lint`, `make gosec`, `make vuln`).

## GitHub Workflows

`.github/workflows/ci.yml` runs on pull requests to `main`, on the merge queue, on pushes to `main` and on manual dispatch. Its jobs run in parallel:

| Job | Runs |
|---|---|
| Lint | `make fmt`, `make vet`, `make lint`, tool-pin checks, code-review template tests, the releasability gate |
| Security Scanning | `make modverify`, `make gosec`, `make vuln` |
| Trivy | a filesystem scan |
| Build | `make build` |
| FIPS | `go build` and `go test` over `./...` with `GOFIPS140=latest` and `GODEBUG=fips140=on` |
| Unit Tests | `make test`, then `make coverage` with the 90% gate |
| CI Gate | fails unless all six jobs above succeed |

`.github/workflows/integration.yml` runs `make integration-test` every night, on manual dispatch, and on pushes that touch the server, SDK, build or integration-test files. It does not run on pull requests.

`.github/workflows/codeql.yml` runs CodeQL on the Go, JavaScript/TypeScript and workflow code on pushes to `main`, on the merge queue, every week and on manual dispatch. It does not run on pull requests, CI Gate does not wait for it, and its analysis is skipped unless the repository variable `CODEQL_ADVANCED` is `true`.

The other workflows handle pull requests and failures and run none of the Make targets:

| Workflow | Does |
|---|---|
| `code-review.yml` | runs the Codex review of a pull request and reports the required review check on the merge queue |
| `code-review-claude.yml` | runs the Claude review, on dispatch, when Claude is the chosen reviewer or Codex is unavailable |
| `code-review-on-ci.yml` | re-runs a Codex review that was waiting for CI Gate, once CI succeeds |
| `automerge.yml` | restarts a CI run that was held by the `needs-owner` label; `ci.yml` has no such hold, and the workflow merges nothing |
| `pr-closed.yml` | cancels the CI and code-review runs of a pull request into `main` when it closes |
| `failure-issue.yml` | called by the weekly CodeQL run; opens or updates one issue when it fails and closes it when it next succeeds |

No workflow runs `make test-smtp`, `make test-e2e`, `make integration-test-cli`, `make integration-test-fido2` or `make trivy-image`. No workflow sets `TEST_POSTGRES_URL`, so the Postgres database tests are skipped there.
