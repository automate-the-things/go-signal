# Payments API

> **Status: NORMATIVE** · Scope: the payments, subscription and donation routes · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies, body limits and rate limits follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

Payments are not implemented, by decision: see [ADR-0003](../architecture/decisions/0003-skip-payments.md). The routes exist so that clients get a defined answer.

## Transports

| Transport | State |
|---|---|
| REST | Placeholder or `501` |
| gRPC | `org.signal.chat.payments.Payments` is registered and returns `UNIMPLEMENTED` |
| QUIC, MCP, Unix socket, embedded Go | Not provided |

## REST routes

| Route | Credential | Answer |
|---|---|---|
| `GET /v1/payments/auth` | Basic | `200 {"username", "password"}`, placeholder values |
| `GET /v1/payments/conversions` | none | `200 {"currencies": {}}` |
| `GET /v1/subscription/configuration` | none | `501` |
| `PUT`, `GET`, `DELETE /v1/subscription/{subscriberId}` | none | `501` |
| `POST /v1/donation/redeem-receipt` | Basic | `501` |

Handlers are in `pkg/api/rest/handlers_payments.go`, `handlers_subscriptions.go` and `handlers_donations.go`.
