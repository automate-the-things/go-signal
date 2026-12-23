# Layered bind addresses: command line

> **Status: NORMATIVE** · Scope: the `signald` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`signald` is the go-signal server. Each of the other server binaries has a page in its own feature folder; [the command line reference](../desktop-client/cli.md) lists them.

## Commands

### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- At least one of `server.httpListen` and `server.grpcListen` is required, and so is `storage.backend`.
- Logs are JSON on stdout.

```bash
signald start --config /etc/go-signal/signal-server.yml --server-http-listen 0.0.0.0:8080
```

### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
signald version
```

### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
signald help start
```

### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
signald completion bash --config /etc/go-signal/signal-server.yml > signald-completion.bash
```

## Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

## Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/signal-server.yml` | none | none |
| `--server-http-listen` | string | empty | `SIGNAL_SERVER_HTTPLISTEN` | `server.httpListen`: HTTP listener |
| `--server-grpc-listen` | string | empty | `SIGNAL_SERVER_GRPCLISTEN` | `server.grpcListen`: gRPC listener |
| `--health-listen` | string | `0.0.0.0:8099` | `SIGNAL_HEALTH_LISTEN` | `health.listen`: health and metrics endpoints |
| `--verification-remote-addr` | string | empty | `SIGNAL_VERIFICATION_REMOTEADDR` | `verification.remoteAddr`: address of `registration-service` |
| `--key-transparency-remote-addr` | string | empty | `SIGNAL_KEYTRANSPARENCY_REMOTEADDR` | `keyTransparency.remoteAddr`: address of `key-transparency` |
| `--storage-service-remote-url` | string | empty | `SIGNAL_STORAGESERVICE_REMOTEURL` | `storageService.remoteUrl`: URL of an external `storage-service`. If set, signald does not store this data itself. It does not connect to the URL. |
| `--svr2-remote-url` | string | empty | `SIGNAL_SVR2_REMOTEURL` | `svr2.remoteUrl`: not implemented, accepted without effect |
| `--attachments-tus-uri` | string | empty | `SIGNAL_ATTACHMENTS_TUSURI` | `attachments.tusUri`: URL of an external upload server. Works only together with `attachments.tusSharedSecret`. |
