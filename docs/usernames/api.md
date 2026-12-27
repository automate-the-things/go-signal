# Usernames: API

> **Status: NORMATIVE** · Scope: username hashes and username links · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

The server never sees a username. It stores a 32-byte hash, and for a link an encrypted copy.

## Transports

| Capability | gRPC (`org.signal.chat.account`) | Embedded Go (`pkg/usernames`, `UsernamesManager`) |
|---|---|---|
| Reserve a hash | `Accounts/ReserveUsernameHash`, not implemented | `ReserveHash` |
| Confirm a hash | `Accounts/ConfirmUsernameHash`, not implemented | `ConfirmHash` |
| Delete the hash | `Accounts/DeleteUsernameHash`, not implemented | `DeleteHash` |
| Look up a hash | `AccountsAnonymous/LookupUsernameHash`, not implemented | `LookupByHash` |
| Set the link | `Accounts/SetUsernameLink`, not implemented | `SetLink`, `ExistingLinkHandle` |
| Delete the link | `Accounts/DeleteUsernameLink`, not implemented | `DeleteLink` |
| Look up a link | `AccountsAnonymous/LookupUsernameLink`, not implemented | `GetLink` |

QUIC, MCP and Unix socket: not provided.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `PUT /v1/accounts/username_hash/reserve` | Basic; `{usernameHashes}`, 1 to 20 hashes of 32 bytes | 200 `{usernameHash, reservationToken}` | 400; 409 every hash is taken; 500 |
| `PUT /v1/accounts/username_hash/confirm` | Basic; `{usernameHash, reservationToken, zkProof}` | 200 `{usernameHash}` | 400; 409 reservation unknown or expired; 422 bad proof; 500 |
| `DELETE /v1/accounts/username_hash` | Basic | 204 | 404, 500 |
| `GET /v1/accounts/username_hash/{usernameHash}` | URL-safe padded base64 in the path | 200 `{uuid}` | 400, 404, 500 |
| `PUT /v1/accounts/username_link` | Basic; `{usernameLinkEncryptedValue, keepLinkHandle}`, value at most 128 bytes | 200 `{usernameLinkHandle}` | 400; 409 no confirmed username; 500 |
| `DELETE /v1/accounts/username_link` | Basic | 204 | 404, 500 |
| `GET /v1/accounts/username_link/{uuid}` | The link handle | 200 `{usernameLinkEncryptedValue}` | 404, 500 |

## Rules

- The server reserves the first free hash in the list, in the order sent.
- A reservation lasts 5 minutes.
- `zkProof` proves that the client knows the username behind the hash.
- `keepLinkHandle: true` keeps the handle of an existing link, so a shared link goes on working with the new value.
