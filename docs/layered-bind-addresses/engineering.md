# Layered bind addresses

> **Status: NORMATIVE** · Scope: config loading and the address keys in `pkg/config` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Every server binary loads one YAML file. Fourteen address keys can also be set from the environment and from flags. Every other key comes from the file alone. All YAML keys are listed in [user.md](user.md).

## Load order

`LoadWithFlags(path, flags)` (`pkg/config/config.go:476`) applies these layers. A later layer wins:

1. Defaults, which exist for addresses only (`pkg/config/defaults.go`).
2. The YAML file.
3. Environment variables.
4. Flags the operator set.

It then checks the addresses, runs `Config.Validate` and returns the config. `Load(path)` is the same without flags.

## Keys

| Key | Default | Environment variable | Flag, and the binary that has it |
|---|---|---|---|
| `health.listen` | `0.0.0.0:8099` | `SIGNAL_HEALTH_LISTEN` | `--health-listen`: `signald`, `key-transparency`, `registration-service` |
| `verification.grpcListen` | `0.0.0.0:8090` | `SIGNAL_VERIFICATION_GRPCLISTEN` | `--verification-grpc-listen`: `registration-service` |
| `svr2.httpListen` | `0.0.0.0:8091` | `SIGNAL_SVR2_HTTPLISTEN` | `--svr2-http-listen`: `svr2` |
| `svr2.wsListen` | `0.0.0.0:8092` | `SIGNAL_SVR2_WSLISTEN` | `--svr2-ws-listen`: `svr2` |
| `cdsi.wsListen` | `0.0.0.0:8094` | `SIGNAL_CDSI_WSLISTEN` | `--cdsi-ws-listen`: `cdsi` |
| `storageService.httpListen` | `0.0.0.0:8096` | `SIGNAL_STORAGESERVICE_HTTPLISTEN` | `--storage-service-http-listen`: `storage-service` |
| `keyTransparency.grpcListen` | `0.0.0.0:8098` | `SIGNAL_KEYTRANSPARENCY_GRPCLISTEN` | `--key-transparency-grpc-listen`: `key-transparency` |
| `server.httpListen` | empty | `SIGNAL_SERVER_HTTPLISTEN` | `--server-http-listen`: `signald` |
| `server.grpcListen` | empty | `SIGNAL_SERVER_GRPCLISTEN` | `--server-grpc-listen`: `signald` |
| `keyTransparency.remoteAddr` | empty | `SIGNAL_KEYTRANSPARENCY_REMOTEADDR` | `--key-transparency-remote-addr`: `signald` |
| `verification.remoteAddr` | empty | `SIGNAL_VERIFICATION_REMOTEADDR` | `--verification-remote-addr`: `signald` |
| `storageService.remoteUrl` | empty | `SIGNAL_STORAGESERVICE_REMOTEURL` | `--storage-service-remote-url`: `signald` |
| `svr2.remoteUrl` | empty | `SIGNAL_SVR2_REMOTEURL` | `--svr2-remote-url`: `signald` (accepted, but no code uses the value) |
| `attachments.tusUri` | empty | `SIGNAL_ATTACHMENTS_TUSURI` | `--attachments-tus-uri`: `signald` |

The names follow two rules (`pkg/config/layers.go`):

- `EnvName`: `SIGNAL_`, then the key in upper case with `.` replaced by `_`. Words inside a segment are not separated.
- `FlagName`: the key in kebab-case.

No other environment variable changes the config. A variable such as `SIGNAL_STORAGE_BACKEND` is ignored.

## Invariants

- An empty environment variable counts as unset.
- A flag counts only when the operator set it. Its default never overrides a lower layer.
- A key with a non-empty default must not end up empty; `ConfigValidationError` names it. An optional key may be empty.
- `server.httpListen` or `server.grpcListen` is required, in **every** binary, and each must be a valid `host:port`. The legacy keys `server.host`, `server.httpPort` and `server.grpcPort` fill the listeners that are unset. In `signald`, an unset `server.httpListen` does not disable REST, so always set it.
- `storage.backend` is required in every binary.
- Default listen addresses are defined only in `pkg/config/defaults.go`.
- A failed load wipes every secret it had sealed. The raw file bytes are zeroed after parsing.
- Unknown YAML keys are ignored without a warning.

## The `--config` flag

Every binary has it. The default is `configs/signal-server.yml` for `signald` and `configs/<binary>.yml` for the others. Only the `signald` file exists in the repository, so always pass `--config` to the other five. The `version` and `help` commands load no config.

## Errors

| Error | When |
|---|---|
| `ConfigLoadError` | the file cannot be read |
| `ConfigParseError` | the YAML is malformed or a value has the wrong type |
| `ConfigValidationError` | an address or a required key is missing or invalid (`Field`, `Message`) |
| `ProductionValidationError` | `mode: production` and one or more violations; lists all of them |

`AddAddressFlags` panics on a key that is not an address key.

## Adding an address

Add the `AddressKey` and its entry in `addressDefaults` in `pkg/config/defaults.go`, and list the key in `addressKeys` in the `root.go` of the binary that uses it. The environment variable and the flag follow from the key.

## Logging

The loader writes no log lines and does not say which layer set a value. Each binary logs its own listen addresses at info level when it starts: `signald` in `starting Signal server` (field `http_addr`) and `starting gRPC server` (field `addr`), the other five in one `<binary> ready` line.

## Tests

`pkg/config/layers_test.go` covers the naming rules, precedence, empty variables and unset flags. `pkg/config/defaults_test.go` covers the defaults.
