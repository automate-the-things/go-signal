# Device check API

> **Status: NORMATIVE** · Scope: the `/v1/devicecheck` routes · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies, body limits and rate limits follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

Apple App Attest is not implemented. The server hands out challenges, and the calls that submit an attestation or an assertion return `501`.

## Transports

| Transport | State |
|---|---|
| REST | Challenges only |
| gRPC, QUIC, MCP, Unix socket, embedded Go | Not provided |

## REST routes

| Route | Credential | Answer |
|---|---|---|
| `GET /v1/devicecheck/attest` | none | `200 {"challenge": "<base64 of 32 bytes>"}`, `500` |
| `PUT /v1/devicecheck/attest` | Basic | `501` |
| `GET /v1/devicecheck/assert` | none | `200 {"challenge": "<base64 of 32 bytes>"}`, `500` |
| `POST /v1/devicecheck/assert` | Basic | `501` |

Handlers are in `pkg/api/rest/handlers_devicecheck.go`.
