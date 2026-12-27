# Remote config API

> **Status: NORMATIVE** · Scope: `pkg/remoteconfig` and its REST routes · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies, body limits and rate limits follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

Clients read feature flags that the operator sets in `remoteConfig` ([configuration reference](../layered-bind-addresses/user.md)).

## Transports

| Transport | State |
|---|---|
| REST | Provided |
| gRPC, QUIC, MCP, Unix socket | Not provided |
| Embedded Go | `Manager.Evaluate(accountUUID, userAgent)` in `pkg/remoteconfig` |

## REST routes

| Route | Credential | Success | Errors |
|---|---|---|---|
| `GET /v1/config` | none | `200 {"config": {"<name>": "<value>"}}`, evaluated without an account | none |
| `GET /v2/config` | Basic | `200 {"config": {"<name>": "<value>"}}`, evaluated for the account | `401` |

- `User-Agent` selects the platform. A flag for one platform is sent only to clients of that platform.
- Each flag is on for a percentage of accounts and for the accounts it names. A flag that is off is still in the response, with its `defaultValue`, or `false` when that is empty. A flag that is on has its `value`, or `true` when that is empty.
- `GET /v1/config` has no account. There a flag is on when its percentage is above 50.
- `GET /v2/config` sends an `ETag`. A request whose `If-None-Match` equals it gets `304` without a body.
- `GET /v2/config` sends the server time in milliseconds in `X-Signal-Timestamp` with a `200`.

Handlers are in `pkg/api/rest/handlers_config.go` and `handlers_config_v2.go`.
