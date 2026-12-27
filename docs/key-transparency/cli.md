# Key transparency: command line

> **Status: NORMATIVE** · Scope: the `key-transparency` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`key-transparency` hosts the gRPC `KeyTransparencyQueryService`. It is a placeholder, not a production service.

## Commands

### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- The config must also set `storage.backend` and at least one of `server.httpListen` and `server.grpcListen`, or it does not load. The service does not open those two listeners.

```bash
key-transparency start --config /etc/go-signal/key-transparency.yml
```

### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
key-transparency version
```

### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
key-transparency help start
```

### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
key-transparency completion bash --config /etc/go-signal/key-transparency.yml > key-transparency-completion.bash
```

## Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

## Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/key-transparency.yml` | none | none. The repository has no such file, so always pass the flag. |
| `--key-transparency-grpc-listen` | string | `0.0.0.0:8098` | `SIGNAL_KEYTRANSPARENCY_GRPCLISTEN` | `keyTransparency.grpcListen`: gRPC listener |
| `--health-listen` | string | `0.0.0.0:8099` | `SIGNAL_HEALTH_LISTEN` | `health.listen`: health and metrics endpoints |
