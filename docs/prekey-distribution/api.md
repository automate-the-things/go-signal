# Pre-key distribution API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413` with an empty body. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | implemented |
| gRPC | not implemented: every `Keys` and `KeysAnonymous` call returns `Unimplemented` |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | `ReplenishPreKeys` (`sdk/go/accounts.go`) counts and uploads keys; `Send` fetches bundles |

## Capabilities

| Capability | REST | gRPC (not implemented) |
|---|---|---|
| Count one-time keys | `GET /v2/keys` | `Keys.GetPreKeyCount` |
| Upload keys | `PUT /v2/keys` | `Keys.SetOneTimeEcPreKeys`, `SetOneTimeKemSignedPreKeys`, `SetEcSignedPreKey`, `SetKemLastResortPreKey` |
| Get key bundles | `GET /v2/keys/{identifier}/{device_id}` | `Keys.GetPreKeys`, `KeysAnonymous.GetPreKeys` |
| Check identity keys | `POST /v2/keys/check` | `KeysAnonymous.CheckIdentityKeys` |

## REST routes

| Route | Success | Errors |
|---|---|---|
| `GET /v2/keys` | `200` | `400`, `401`, `500` |
| `PUT /v2/keys` | `204` | `400`, `401`, `413`, `422` invalid signature, `500` |
| `GET /v2/keys/{identifier}/{device_id}` | `200` | `400`, `401`, `404`, `429` |
| `POST /v2/keys/check` | `200` | `400`, `401`, `413`, `429` |

Handlers are in `pkg/api/rest/handlers_keys.go` and `handlers_keys_check.go`.

The count, upload and check routes take Basic. The count and upload routes take `?identity=aci` or `?identity=pni`. The default is `aci`. Any other value, or an identity the account does not have, returns `400`.

### GET /v2/keys

```json
{"count": 80, "pqCount": 80, "hasLastResort": true}
```

### PUT /v2/keys

```json
{
  "preKeys": [{"keyId": 1, "publicKey": "<base64>"}],
  "signedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "pqPreKeys": [{"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}],
  "pqLastResortPreKey": {"keyId": 2, "publicKey": "<base64>", "signature": "<base64>"}
}
```

`preKeys` and `pqPreKeys` hold at most 100 keys each.

### GET /v2/keys/{identifier}/{device_id}

Takes Basic, or an `Unidentified-Access-Key` header with the base64 access key of the target account. With neither, it returns `401`. `identifier` is `ACI:<uuid>`, `PNI:<uuid>`, a bare UUID or an E.164 number. The last two select the ACI. `device_id` is a number, or `*` for all devices. With `*`, devices whose keys cannot be read are left out, and `404` is returned when none remain.

```json
{
  "identityKey": "<base64>",
  "devices": [
    {
      "deviceId": 1,
      "registrationId": 1234,
      "signedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
      "preKey": {"keyId": 1, "publicKey": "<base64>"},
      "pqPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}
    }
  ]
}
```

Each call consumes one-time keys. `preKey` is absent when none is left. `pqPreKey` is then the last-resort key, and is absent only if none is stored. See [engineering.md](engineering.md#key-bundles).

### POST /v2/keys/check

The body is `{"identityKeys": [{"uuid", "identityKey"}]}`, at most 1000 entries. `uuid` is an ACI. The reply is `{"identityKeyFingerprints": [{"uuid", "identityKey"}]}`. It lists only the accounts whose stored ACI identity key differs from the one sent, with the stored key. Unknown accounts are skipped.
