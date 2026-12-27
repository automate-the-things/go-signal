# Secure value recovery: command line

> **Status: NORMATIVE** · Scope: the `svr2` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`svr2` serves value recovery to clients over an encrypted WebSocket at `/v1/ws`. A second listener serves `DELETE /v1/delete` and the health and metrics endpoints.

## Commands

### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- `svr2.sharedSecret` is required.
- `svr2.attestation` must be `software` or empty. The binary refuses `tpm`.
- No storage backend is durable. `storage.backend: qrdb` uses an in-process store. Any other value, `postgres` included, uses memory. All data is lost on restart.
- The config must also set `storage.backend` and at least one of `server.httpListen` and `server.grpcListen`, or it does not load. The service does not open those two listeners.

```bash
svr2 start --config /etc/go-signal/svr2.yml
```

### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
svr2 version
```

### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
svr2 help start
```

### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
svr2 completion bash --config /etc/go-signal/svr2.yml > svr2-completion.bash
```

## Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

## Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/svr2.yml` | none | none. The repository has no such file, so always pass the flag. |
| `--svr2-ws-listen` | string | `0.0.0.0:8092` | `SIGNAL_SVR2_WSLISTEN` | `svr2.wsListen`: WebSocket listener |
| `--svr2-http-listen` | string | `0.0.0.0:8091` | `SIGNAL_SVR2_HTTPLISTEN` | `svr2.httpListen`: HTTP listener |
