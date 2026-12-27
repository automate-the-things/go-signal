# Calling API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413` with an empty body. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | implemented, except call signalling |
| gRPC | not implemented: `Calling.GetTurnCredentials` and `CallQuality.SubmitCallQualitySurvey` return `Unimplemented` |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | missing |

## Capabilities

| Capability | REST | gRPC (not implemented) |
|---|---|---|
| Get TURN relays | `GET /v2/calling/relays` | `Calling.GetTurnCredentials` |
| Get a call-link credential | `POST /v1/call-link/create-auth` | missing |
| Submit a call survey | `PUT /v1/call_quality_survey` | `CallQuality.SubmitCallQualitySurvey` |
| Relay call signals (not implemented in `signald`) | `POST /v1/call/offer`, `/answer`, `/ice`, `/hangup` | missing |

## REST routes

| Route | Success | Errors |
|---|---|---|
| `GET /v2/calling/relays` | `200` | `401`, `500` |
| `POST /v1/call-link/create-auth` | `200` | `400`, `401`, `413`, `429` |
| `PUT /v1/call_quality_survey` | `204` | `400`, `413`, `500` |
| `POST /v1/call/offer` | `204` | `400`, `401`, `404` peer not connected, `413`, `500` |
| `POST /v1/call/answer` | `204` | `400`, `401`, `404` peer not connected, `413`, `500` |
| `POST /v1/call/ice` | `204` | `400`, `401`, `404` peer not connected, `413`, `500` |
| `POST /v1/call/hangup` | `204` | `400`, `401`, `404` peer not connected, `413`, `500` |

Handlers are in `pkg/api/rest/handlers_calling.go` and `handlers_call_signaling.go`.

### GET /v2/calling/relays

Takes Basic.

```json
{
  "relays": [
    {
      "username": "<string>",
      "password": "<string>",
      "ttl": 43200,
      "urls": ["turn:turn.example.com"],
      "urlsWithIps": [],
      "hostname": "turn.example.com"
    }
  ]
}
```

`hostname` is optional. Credentials come from Cloudflare when `turn.cloudflare.endpoint` and `turn.cloudflare.apiToken` are both set. Set both keys: no other credential provider is implemented.

| Setting under `turn.cloudflare` | Default | Meaning |
|---|---|---|
| `clientCredentialTtl` | 43200 s | `ttl` in the reply |
| `requestedCredentialTtl` | 86400 s | Lifetime that the server asks Cloudflare for |
| `urls` | empty | Returned as `urls` in the reply; not taken from Cloudflare's answer |
| `urlsWithIps` | empty | URL patterns such as `turn:%s:3478`, filled with the addresses that `hostname` resolves to |
| `hostname` | empty | Returned as `hostname` in the reply, and resolved for `urlsWithIps` |
| `numHttpClients` | – | Read, but has no effect |

The two TTL settings are Go durations with a unit, for example `43200s`. A value that does not parse, or zero, gives the default.

A failed DNS lookup or Cloudflare request returns `500`. After 5 failed Cloudflare requests in a row, the route returns `500` for 30 seconds without calling Cloudflare.

### POST /v1/call-link/create-auth

Takes Basic. The body is `{"createCallLinkCredentialRequest": "<base64>"}` and the reply is `{"credential": "<base64>", "redemptionTime": 1760000000}`. It returns `400` for a bad request, and also when `callingZkConfig.serverSecret` is not set.

### PUT /v1/call_quality_survey

| Field | Required |
|---|---|
| `startTimestamp`, `endTimestamp`, `callType`, `callEndReason` | yes |
| `userSatisfied`, `success`, `callQualityIssues`, `additionalIssuesDescription`, `debugLogUrl` | no |

`callQualitySurvey.backend` selects where surveys go: `log` (default) or `postgres`. The `log` backend does not record `callQualityIssues`, `additionalIssuesDescription` or `debugLogUrl`. `postgres` needs `storage.backend: postgres`; otherwise startup fails. `pubsub` is not implemented, and startup fails if it is set.

### POST /v1/call/{offer,answer,ice,hangup}

**Not implemented in `signald`**, which does not construct the relay (`pkg/service/calling.go`). The contract below holds for a program that embeds the server and sets `CallSignaling`.

Each route takes Basic.

```json
{
  "type": "offer",
  "callId": "<id>",
  "callerUuid": "<uuid>",
  "calleeUuid": "<uuid>",
  "callType": "<string>",
  "payload": {}
}
```

`payload` is relayed as is. The server sets `callerUuid` on an offer and `calleeUuid` on an answer to the authenticated account. An offer goes to the callee, an answer to the caller, and ICE and hangup to the other party. The peer receives `PUT /api/v1/call/signal` on its WebSocket.

Signals are not stored. The peer's primary device must have a live WebSocket on the same instance; otherwise the route returns `404`. Relay across instances is not implemented.
