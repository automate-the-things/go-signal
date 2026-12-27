# Multi-device: command line

> **Status: NORMATIVE** · Scope: device verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

All verbs contact the server.

### listDevices

Not implemented: the client cannot read the device list of the server. The verb exits with 1. No flags of its own.

```bash
signal listDevices
```

### removeDevice DEVICE_ID

Removes a linked device. `DEVICE_ID` is an integer. It prints nothing on success and has no JSON output. The server refuses to remove the primary device. An unknown device is an error. No flags of its own.

```bash
signal removeDevice 2
```

### addDevice

Not implemented: the client cannot link a device. The server rejects the request and the verb exits with 1.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--uri` | string | empty | Provisioning URI of the new device. Required. |

```bash
signal addDevice --uri "sgnl://linkdevice?uuid=EXAMPLE&pub_key=EXAMPLE"
```
