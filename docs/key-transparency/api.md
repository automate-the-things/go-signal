# Key transparency API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413`. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | placeholder |
| gRPC | not implemented in signald: `KeyTransparencyQueryService` returns `Unimplemented`. The `key-transparency` binary serves it as a placeholder |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | missing |

**Key transparency is a placeholder and not implemented.** The routes and calls below define the contract only.

## signald routes

| Route | Request | Success | Errors |
|---|---|---|---|
| `POST /v1/key-transparency/search` | `{"token": "<base64>"}` | `200 {"token": "<base64>"}` | `400`, `401`, `413`, `500` |
| `POST /v1/key-transparency/monitor` | `{"token": "<base64>"}` | `200 {"token": "<base64>"}` | `400`, `401`, `413`, `500` |
| `GET /v1/key-transparency/distinguished` | no body | `200 {"key": "<base64>"}` | `500` |

- Without `keyTransparency.remoteAddr` the returned `token` and `key` are empty.
- With it, signald calls the remote gRPC service.

The code is `pkg/keytransparency/manager.go`.

## key-transparency binary

It serves `KeyTransparencyQueryService` over gRPC on `keyTransparency.grpcListen`, default `0.0.0.0:8098`. It is a placeholder.
