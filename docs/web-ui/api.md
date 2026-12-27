# Web UI API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The web UI has two parts: a JSON API under `/api/v1/` and the static application from `frontend/`.

## Transports

| Transport | Status |
|---|---|
| REST | library only; signald does not register these routes |
| gRPC | missing |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | `WebUIHandler`, `WebUIEventHub` (`pkg/api/rest`); the program must construct them |

## API routes

**signald does not serve these routes.** They exist only when a program sets `WebUIHandler` and `WebUIEventHub` in the REST server configuration, and no binary does. The handler works through one SDK client.

| Route | Request | Success | Errors |
|---|---|---|---|
| `GET /api/v1/account/registered` | no body | `200` | |
| `GET /api/v1/account/whoami` | no body | `200` | `500` |
| `POST /api/v1/account/verify/session` | `{"number"}` | `200` | `400`, `500` |
| `POST /api/v1/account/verify/code` | `{"sessionId"}` | `200` | `400`, `500` |
| `POST /api/v1/account/verify/submit` | `{"sessionId", "code"}` | `200` | `400`, `500` |
| `POST /api/v1/account/register` | `{"number", "sessionId"}` | `200` | `400`, `500` |
| `POST /api/v1/messages/send` | `{"recipient", "text"}` | `200` | `400`, `500` |
| `GET /api/v1/messages` | query `conversationId` (required), `limit` (default 50) | `200` | `400`, `500` |
| `GET /api/v1/conversations` | no body | `200` | `500` |
| `GET /api/v1/contacts` | no body | `200` | `500` |
| `POST /api/v1/call/offer` | call signal, see [../calling/api.md](../calling/api.md) | `204` | `400`, `401`, `500`, `503` |
| `POST /api/v1/call/answer` | call signal | `204` | `400`, `401`, `500`, `503` |
| `POST /api/v1/call/ice` | call signal | `204` | `400`, `401`, `500`, `503` |
| `POST /api/v1/call/hangup` | call signal | `204` | `400`, `401`, `500`, `503` |
| `GET /api/v1/events` | WebSocket upgrade | `101`; the server sends `{"type", "payload"}` | upgrade errors |

Handlers are in `pkg/api/rest/handlers_webui.go` and `handlers_webui_events.go`.

## Static application

signald serves the application at `/` when `frontend.enabled` is `true`. The default is `false`. The application loads but cannot be used, because it calls the `/api/v1/` routes, which signald does not serve.

- Only `GET` and `HEAD` are allowed; other methods return `405`.
- A path with no matching file returns `index.html`.
- Files under `/assets/` are cached for one year, `index.html` is not cached, and other files are cached for one hour.
