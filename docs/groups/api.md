# Groups API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413`. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | group credentials only; group storage is not implemented |
| gRPC | missing: there is no group service |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | `CreateGroup`, `ListGroups`, `UpdateGroup`, `QuitGroup`, `JoinGroup` (`sdk/go/groups.go`); local store only |

## Group storage

**Not implemented.** No route creates, reads, updates or deletes a group on the server. `pkg/groups` and its stores exist, but no binary uses them. See [engineering.md](engineering.md).

The SDK group methods write only to the client's local store. `JoinGroup` saves a local entry and does not contact a server. The CLI commands are `signal listGroups`, `updateGroup`, `quitGroup` and `joinGroup`.

## REST routes

| Route | Success | Errors |
|---|---|---|
| `GET /v1/certificate/auth/group` | `200` | `400`, `401`, `500` |

### GET /v1/certificate/auth/group

Takes Basic. Both query parameters are required: `redemptionStartSeconds` and `redemptionEndSeconds`, in Unix seconds. The start must not be after the end, and the range covers at most 7 UTC days, the first and the last included; otherwise the route returns `400`. For 7 credentials, set the end 6 days after the start.

```json
{
  "credentials": [{"credential": "<base64>", "redemptionTime": 1760000000}],
  "callLinkAuthCredentials": [{"credential": "<base64>", "redemptionTime": 1760000000}],
  "pni": "<uuid>"
}
```

The credentials are zkgroup credentials only when `zkConfig.serverSecret` is set. Without it they are placeholders that no zkgroup verifier accepts. `callLinkAuthCredentials` is `null` unless `callingZkConfig.serverSecret` is set.
