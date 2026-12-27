# Multi-device: API

> **Status: NORMATIVE** · Scope: linked devices and provisioning · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

[Shared rules](../authentication/api.md) cover credentials, error bodies, rate limits and body size. A route whose request says **Basic** also returns `401`, and a rate-limited route also returns `429`; the tables do not repeat them.

An account has at most 6 devices, the primary included.

## Transports

| Capability | gRPC (`org.signal.chat.device.Devices`) | Embedded Go |
|---|---|---|
| List devices | `GetDevices`, not implemented | `accounts.AccountsManager.Get` |
| Remove a device | `RemoveDevice`, not implemented | `accounts.AccountsManager.RemoveDevice` |
| Issue a provisioning code | not provided | `devices.DevicesManager.CreateProvisioningCode` |
| Link a device | not provided | `devices.DevicesManager.LinkDeviceForAccount` |
| Set capabilities | `SetCapabilities`, not implemented | `devices.DevicesManager.SetCapabilities` |
| Rename a device | `SetDeviceName`, not implemented | `accounts.AccountsManager.SetDeviceAttributes` |
| Relay a provisioning message | not provided | not provided |

QUIC, MCP and Unix socket: not provided. Push tokens are under [account registration](../account-registration/api.md). A device's name is set over REST with `PUT /v1/accounts/attributes/`.

## REST

| Route | Request | Success | Errors |
|---|---|---|---|
| `GET /v1/devices` (also with a trailing slash) | Basic | 200 `{devices: [{id, name, created, lastSeen}]}`, times in milliseconds | |
| `DELETE /v1/devices/{device_id}` | Basic | 204 | 400 bad ID; 403 the primary device; 404; 500 |
| `GET /v1/devices/provisioning/code` | Basic | 200 `{verificationCode}` | 500 |
| `PUT /v1/devices/link` | Basic; [body](#put-v1deviceslink) | 200 `{deviceId}` | 400 bad JSON; 403 for every other failure |
| `PUT /v1/devices/capabilities` | Basic; `{capabilities}` | 204 | 400, 500 |
| `PUT /v1/provisioning/{destination}` | Basic; `{body}` | 204, also when no session is waiting | 400 bad JSON |
| `GET /v1/websocket/provisioning` (also with a trailing slash) | WebSocket upgrade | 101 | 503 not configured |

The device list is complete in one response; there is no paging.

`PUT /v1/devices/capabilities` replaces all the capability flags of the calling device: a flag you leave out becomes false. The flags are `storage`, `transfer`, `paymentActivation`, `deleteSync` and `versionedExpirationTimer`; other names are ignored. It also marks the device as fetching messages itself.

### PUT /v1/devices/link

```json
{
  "verificationCode": "<code from the provisioning route>",
  "accountAttributes": {
    "fetchesMessages": true,
    "registrationId": 12345,
    "pniRegistrationId": 23456,
    "name": "<encrypted device name>"
  },
  "aciSignedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "pniSignedPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "aciPqLastResortPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"},
  "pniPqLastResortPreKey": {"keyId": 1, "publicKey": "<base64>", "signature": "<base64>"}
}
```

A code is valid for 10 minutes and only for the account it was issued to. Codes are kept in memory: a restart discards them, and a code works only on the instance that issued it. Keys use padded standard base64. The new device ID is one above the highest in use. Linking writes an audit event.

**A linked device cannot sign in yet.** The reply holds only the device ID, not the credentials of the new device, so only the primary device can authenticate.

### Provisioning messages

1. The new device opens the provisioning WebSocket. The server sends it an address in a `PUT /v1/address` request.
2. The new device shows the address to the primary device, usually as a QR code.
3. The primary device sends `PUT /v1/provisioning/{destination}` with that address and an encrypted `body`.
4. The server hands `body` to the waiting session as a `PUT /v1/message` request. This works only when the session is connected to the instance that receives the request; otherwise the message is lost and the route still returns `204`.

The frames are described in [../websocket-delivery/api.md](../websocket-delivery/api.md).
