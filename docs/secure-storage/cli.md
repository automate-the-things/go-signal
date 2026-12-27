# Secure storage: command line

> **Status: NORMATIVE** · Scope: the `storage-service` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`storage-service` stores the encrypted manifest and items of each account behind HTTP Basic authentication, under `/v1/storage`.

## Commands

### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- `storageService.sharedSecret` is required.
- `storage.backend` selects the store: `postgres` is durable. `qrdb` uses an in-process store. Any other value uses memory. Both lose their data on restart.
- Health and metrics endpoints share the HTTP listener.
- The config must also set `storage.backend` and at least one of `server.httpListen` and `server.grpcListen`, or it does not load. The service does not open those two listeners.

```bash
storage-service start --config /etc/go-signal/storage-service.yml
```

### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
storage-service version
```

### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
storage-service help start
```

### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
storage-service completion bash --config /etc/go-signal/storage-service.yml > storage-service-completion.bash
```

## Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

## Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/storage-service.yml` | none | none. The repository has no such file, so always pass the flag. |
| `--storage-service-http-listen` | string | `0.0.0.0:8096` | `SIGNAL_STORAGESERVICE_HTTPLISTEN` | `storageService.httpListen`: HTTP listener |
