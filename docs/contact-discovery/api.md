# Contact discovery: API

> **Status: NORMATIVE** · Scope: finding accounts by phone number · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

Clients look up numbers through the `cdsi` binary. signald issues the credentials for it and feeds it the directory over gRPC.

## Transports

| Capability | REST or WebSocket | gRPC (`org.signal.directory.DirectoryService`) | Embedded Go |
|---|---|---|---|
| Directory credentials | `GET /v2/directory/auth` on signald | not provided | `directory.DirectoryManager.GetAuthToken` |
| Look up numbers, simple | `PUT /v1/directory/lookup` on signald | not provided | `accounts.AccountsManager.GetByNumber` |
| Look up numbers, private | WebSocket `/v1/lookup` on cdsi | not provided | not provided |
| Read the whole directory | not provided | `ListEntries` | `accounts.AccountsManager.ListAll` |
| Follow changes | not provided | `Subscribe` | `accounts.DirectoryEventBus` |

QUIC, MCP and Unix socket: not provided.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `GET /v2/directory/auth` | Basic | 200 `{username, password}` | 500 |
| `PUT /v1/directory/lookup` | `{numbers}`, at most 1024 | 200 `{contacts: [{e164, uuid}]}` | 400 |

`username` is the account UUID. `password` is the hex HMAC-SHA256 of the UUID under the shared secret. With no shared secret configured it is a random placeholder that cdsi does not accept.

`PUT /v1/directory/lookup` is a lookup for test and development clients. Numbers with no account are left out of the answer.

## cdsi WebSocket

`GET /v1/lookup` on the address in `cdsi.wsListen`. The client sends Basic with the username and password from `GET /v2/directory/auth`. A bad credential is `401` with `WWW-Authenticate: Basic realm="cdsi"`.

Frames are binary, in this order:

1. The server sends an attestation frame.
2. Client and server run a handshake.
3. The client sends encrypted lookup requests; the server answers each one.

| `cdsi.attestation` | State |
|---|---|
| `software` | The default. Gives no hardware guarantee |
| `tpm` | Not available in the `cdsi` binary; it needs a host program that embeds the service |

The index is held in memory. cdsi loads it from `ListEntries` at start and keeps it current with `Subscribe`.

## gRPC

| Call | Request | Response |
|---|---|---|
| `ListEntries` | `page_size`; the server ignores it | Stream of `DirectoryEntry` |
| `Subscribe` | `resume_token` | Stream of `DirectoryChangeEvent` |

`DirectoryEntry` holds `e164` as an integer, a 16-byte `aci`, a 16-byte `pni` and a 16-byte `access_key`. `access_key` is not implemented and is zero.

`DirectoryChangeEvent` holds a kind (`KIND_UPSERT` or `KIND_DELETE`), an entry and a `resume_token`. With an empty or outdated token the stream starts with a snapshot, then goes live. The first live event after a snapshot carries a token, and so does every 32nd live event. A keep-alive that holds only the token is sent every 30 seconds.

| Status | Cause |
|---|---|
| `RESOURCE_EXHAUSTED` | The subscriber fell more than 1024 events behind |
| `UNIMPLEMENTED` | `Subscribe` on a server with no event source |
