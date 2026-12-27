# Rate-limit challenge API

> **Status: NORMATIVE** · Scope: the `/v1/challenge` routes · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Credentials, error bodies, body limits and rate limits follow the [shared rules](../authentication/api.md). "Basic" means the account's Basic credentials.

A sender that the spam check challenges can answer it here. A correct answer returns `200` but does not lift the challenge: the sender can send again when the one-minute window ends. The limits are in [engineering.md](engineering.md).

## Transports

| Transport | State |
|---|---|
| REST | Provided |
| gRPC, QUIC, MCP, Unix socket | Not provided |
| Embedded Go | `HandleChallengeResponse` and `SendPushChallenge` of the manager in `pkg/captcha` |

## REST routes

| Route | Credential | Body | Success | Errors |
|---|---|---|---|---|
| `PUT /v1/challenge` | Basic | `{"type", "token", "captcha"}` | `200` | `400`, `401`, `403` verification failed, `429`, `503` no captcha provider configured |
| `POST /v1/challenge/push` | Basic | none | `200` | `401`, `429`, `500` |

`type` is `captcha` or `rateLimitPushChallenge`. Push challenges are a placeholder and not implemented; use `captcha`. The `captcha` field has the form `provider.sitekey.action.token`: the provider that the server is configured with (`hcaptcha` or `recaptcha`), its site key, the action `challenge`, and the provider's solution. With a configured provider, any other form returns `403`. Both routes use the `registration` limiter.

Handlers are in `pkg/api/rest/handlers_challenge.go`.
