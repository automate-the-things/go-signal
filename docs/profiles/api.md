# Profiles: API

> **Status: NORMATIVE** · Scope: versioned encrypted profiles, profile key credentials and identity checks · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

The client encrypts every profile field. The server stores the bytes and checks only their length.

## Transports

| Capability | gRPC (`org.signal.chat.profile`) | Embedded Go (`pkg/profiles`, `ProfilesManager`) |
|---|---|---|
| Set a profile | `Profile/SetProfile`, not implemented | `Set` |
| Read the latest profile | `GetUnversionedProfile` on `Profile` and `ProfileAnonymous`, not implemented | `GetLatest` |
| Read one version | `GetVersionedProfile` on `Profile` and `ProfileAnonymous`, not implemented | `Get` |
| Profile key credential | `GetExpiringProfileKeyCredential` on `Profile` and `ProfileAnonymous`, not implemented | not provided |
| Batch identity check | not provided | not provided |
| Delete an account's profiles | not provided | `Delete` |

QUIC, MCP and Unix socket: not provided.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `PUT /v1/profile` (also with a trailing slash) | Basic; [body](#put-v1profile) | 200, no body, or an [upload form](#avatar-upload) | 400, 500; 503 when an upload form is needed and `cdn.bucket`, `cdn.region`, `cdn.accessKey` or `cdn.secretKey` is not set |
| `GET /v1/profile/{identifier}` | Basic or unidentified access key | 200 [profile](#the-profile-object) | 404 no such account |
| `GET /v1/profile/{identifier}/{version}` | Basic or unidentified access key | 200 [profile](#the-profile-object) | 400 bad version; 404 no such account |
| `GET /v1/profile/{identifier}/{version}/{credentialRequest}` | Basic or unidentified access key; the request is hex | 200 profile plus `credential` | 400 bad or invalid request; 404 no account, version or commitment; 500 |
| `POST /v1/profile/identity_check/batch` | Basic; `{elements: [{uuid, fingerprint}]}`, at most 1000 | 200 `{elements: [{uuid, identityKey}]}` | 400 |

`{identifier}` is an account UUID or an E.164 number.

### PUT /v1/profile

| Field | Rule |
|---|---|
| `version` | 1 to 64 characters from `A-Z a-z 0-9 . _ -`; `_latest` is reserved |
| `name` | 81 or 285 bytes |
| `about` | 156, 282 or 540 bytes |
| `aboutEmoji` | 60 bytes |
| `paymentAddress` | 582 bytes |
| `commitment` | 97 bytes |
| `avatar` | The profile has an avatar |
| `sameAvatar` | Keep the avatar already stored for this `version` |

The byte fields are base64 in JSON; the lengths are after decoding.

### Avatar upload

| `avatar` | `sameAvatar` | Result |
|---|---|---|
| false | any | The avatar is removed |
| true | true | The avatar stored for the same `version` is kept. If that version has none, the profile has no avatar |
| true | false | The response is an upload form |

The form is `{key, credential, acl, algorithm, date, policy, signature}`, an S3 Signature V4 POST policy. It is valid for 30 minutes and allows 1 byte to 10 MB. `key` starts with `profiles/`.

### The profile object

`{identityKey, unidentifiedAccess, unrestrictedUnidentifiedAccess, capabilities, badges, uuid}` come from the account. `{name, about, aboutEmoji, avatar, paymentAddress}` come from the stored profile and are left out when it has none. An account without a stored profile, or without the requested version, still answers `200`; only a credential request returns `404` for an unknown version. `badges` is always empty.

With a credential request the response adds `credential: {credential, redemptionTime}`. The credential expires 7 days after the start of the current UTC day. It is a zkgroup credential only when `zkConfig.serverSecret` is set. Without it, it is a placeholder that no zkgroup verifier accepts.

### Batch identity check

`fingerprint` is the base64 of the first 4 bytes of the SHA-256 of the identity key the client holds. The response lists only the accounts whose key differs. Unknown accounts and fingerprints that are not valid base64 are skipped.

## Storage

The `file` storage backend keeps one record per version at `signal/profiles/{uuid}/{version}` and the name of the latest version at `signal/profiles/{uuid}/_latest`. `postgres` keeps profiles in the database. `memory` and `qrdb` keep them in the process, so they are lost at a restart.
