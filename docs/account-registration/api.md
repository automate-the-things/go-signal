# Account registration: API

> **Status: NORMATIVE** · Scope: creating, reading, changing and deleting an account · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, except `POST /v1/registration`, and a rate-limited route also returns `429`; the tables do not repeat them.

An account is created by standard registration: verify the number ([phone verification](../phone-verification/api.md)), then call `POST /v1/registration`. FIDO2-only registration is not implemented ([FIDO2](../fido2-webauthn/api.md)).

## Transports

| Capability | gRPC (`org.signal.chat.account`) | Embedded Go (`pkg/accounts`, `AccountsManager`) |
|---|---|---|
| Register | not provided | `Create`, `RecreatePreserving` |
| Who am I | `Accounts/GetAccountIdentity`, not implemented | `Get` |
| Set device attributes | not provided | `SetDeviceAttributes` |
| Check that an account exists | `AccountsAnonymous/CheckAccountExistence`, not implemented | `Get`, `GetByNumber` |
| Delete account | `Accounts/DeleteAccount`, not implemented | `Delete` |
| Push tokens | `org.signal.chat.device.Devices/SetPushToken`, `ClearPushToken`, not implemented | `ClearGcmRegistration`, `ClearApnRegistration` |
| Change number | not provided | `ChangeNumber` |
| Registration lock | `Accounts/SetRegistrationLock`, `ClearRegistrationLock`, not implemented | `SetRegistrationLock`, `ClearRegistrationLock` |
| Phone-number discoverability | `Accounts/SetDiscoverableByPhoneNumber`, not implemented | `SetPhoneNumberDiscoverability` |
| Recovery password | `Accounts/SetRegistrationRecoveryPassword`, not implemented | `recoverypassword.Manager` (`pkg/registration/recoverypassword`) |
| Unidentified access | `Accounts/ConfigureUnidentifiedAccess`, not implemented | `Update` |
| Data report | not provided | `GetDataReport` |

QUIC, MCP and Unix socket: not provided.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `POST /v1/registration` | Basic with `E.164:password`; [body](#post-v1registration) | 200 `{uuid, pni, storageCapable}` | 400, 403, 422, 423, 500, 503 |
| `GET /v1/accounts/whoami` | Basic | 200 `{uuid, number, pni}` | |
| `PUT /v1/accounts/attributes/` | Basic; [attributes](#account-attributes) | 200, no body | 400 bad JSON or base64; 500 |
| `HEAD /v1/accounts/account/{identifier}` | An account UUID or an E.164 number | 200, no body | 400 bad identifier; 404 no account |
| `DELETE /v1/accounts/me` | Basic | 204 | 500 |
| `PUT /v1/accounts/gcm/` | Basic; `{gcmRegistrationId}` | 204 | 400, 500 |
| `DELETE /v1/accounts/gcm/` | Basic | 204 | 404, 500 |
| `PUT /v1/accounts/apn/` | Basic; `{apnRegistrationId, voipRegistrationId}` | 204 | 400, 500 |
| `DELETE /v1/accounts/apn/` | Basic | 204 | 404, 500 |
| `PUT /v2/accounts/number` (also with a trailing slash) | Basic, primary device; [body](#put-v2accountsnumber) | 200 `{uuid, number, pni, storageCapable}` | 400, 403, 422, 500 |
| `PUT /v1/accounts/registration_lock` | Basic; `{registrationLock}` | 204 | 400 bad JSON or empty value; 500 |
| `DELETE /v1/accounts/registration_lock` | Basic | 204 | 500 |
| `PUT /v2/accounts/phone_number_discoverability` | Basic; `{discoverableByPhoneNumber}` | 204 | 400, 500 |
| `GET /v2/accounts/data_report` | Basic | 200 `{uuid, e164, deviceIds}` | 500 |

`pni` is always the text `PNI:` followed by a UUID. The push-token routes act on the device that signs in. The discoverability route stores the setting on the account.

### POST /v1/registration

```json
{
  "sessionId": "<verified session ID>",
  "captcha": "<optional token>",
  "accountAttributes": {
    "fetchesMessages": true,
    "registrationId": 12345,
    "pniRegistrationId": 23456,
    "name": "<encrypted device name>",
    "unidentifiedAccessKey": "<base64>",
    "registrationLock": "<PIN, when the number has a lock>",
    "recoveryPassword": "<base64, optional>",
    "capabilities": {"storage": true}
  },
  "aciIdentityKey": "<base64>",
  "pniIdentityKey": "<base64>",
  "aciSignedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "pniSignedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "aciPqLastResortPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "pniPqLastResortPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}
}
```

Send exactly one of `sessionId` and a top-level `recoveryPassword`. The recovery password must be one stored by an earlier registration of the same number, and the number must still have an account.

| Status | Cause |
|---|---|
| 400 | No Basic header, malformed number, bad JSON or base64, both or neither of `sessionId` and `recoveryPassword`, or recovery passwords are not configured |
| 403 | The session is unknown, expired, for another number or not verified; the recovery password does not match or the number has no account; or the fraud check refused the request |
| 422 | The captcha was rejected, or an ACI or PNI pre-key signature is not valid |
| 423 | The number has a registration lock and the PIN is missing or wrong. Body: `{"timeRemaining": 604800000}`, a constant in milliseconds |
| 503 | A captcha was sent and no verifier is configured |
| 500 | Storage failed |

Every registration mints a new account UUID and a new PNI. An existing account for the number is deleted first; it is restored when creating the new one fails. There is no conflict status for a number that is already registered.

A `recoveryPassword` inside `accountAttributes` is stored as a salted hash for 30 days and can replace a verification session in that time. A failure to store it is logged and does not fail the registration.

### Account attributes

`PUT /v1/accounts/attributes/` takes the same object as `accountAttributes`. It applies `name`, `fetchesMessages`, `capabilities`, a non-zero `registrationId` and `unidentifiedAccessKey`. It ignores `pniRegistrationId`, `registrationLock` and `recoveryPassword`; set the lock with its own route.

Always send `fetchesMessages` and `capabilities`: a request without them sets `fetchesMessages` to `false` and clears every capability of the device.

The known capabilities are `storage`, `transfer`, `paymentActivation`, `deleteSync` and `versionedExpirationTimer`.

### PUT /v2/accounts/number

```json
{
  "number": "+15551234567",
  "sessionId": "<verified session for the new number>",
  "pniIdentityKey": "<base64>",
  "devicePniSignedPrekeys": {"1": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}},
  "devicePniPqLastResortPrekeys": {"1": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}},
  "pniRegistrationIds": {"1": 23456}
}
```

`recoveryPassword` can replace `sessionId` when the new number already has an account that stored one. The three maps are keyed by device ID; unknown device IDs are skipped. `deviceMessages` is accepted and ignored. The account keeps its UUID and gets a new PNI. Another account that holds the number is deleted, and restored when the change fails.

| Status | Cause |
|---|---|
| 400 | Bad JSON or base64, a malformed number, both `sessionId` and `recoveryPassword`, pre-keys without `pniIdentityKey`, or recovery passwords are not configured |
| 403 | The caller is not the primary device, or the proof is missing or not valid |
| 422 | The number is empty, or a pre-key signature is not valid |
| 500 | Storage failed |

The registration lock PIN is stored as an Argon2id hash (`pkg/auth/registration_lock.go`).
