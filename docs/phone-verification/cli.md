# Phone verification: command line

> **Status: NORMATIVE** · Scope: the `registration-service` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`registration-service` hosts the gRPC `RegistrationService`, which signald can use to verify phone numbers. The client verbs `register` and `verify` are in [account registration](../account-registration/cli.md).

## Commands

### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- `verification.transport` selects how codes are sent. `twilio` starts and sends codes, but a code sent by Twilio does not complete a verification yet. The value `stub`, also used when the key is empty, is for development only. The service has no other transports.
- `storage.backend` selects the session store: `postgres` is durable. `qrdb` uses an in-process store. Any other value uses memory. The last two lose their sessions on restart. With `postgres` or `qrdb` the verification code is not saved, so a verification cannot be completed. Use memory until this is fixed.
- The config must also set `storage.backend` and at least one of `server.httpListen` and `server.grpcListen`, or it does not load. The service does not open those two listeners.

```bash
registration-service start --config /etc/go-signal/registration-service.yml
```

### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
registration-service version
```

### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
registration-service help start
```

### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
registration-service completion bash --config /etc/go-signal/registration-service.yml > registration-service-completion.bash
```

## Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

## Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/registration-service.yml` | none | none. The repository has no such file, so always pass the flag. |
| `--verification-grpc-listen` | string | `0.0.0.0:8090` | `SIGNAL_VERIFICATION_GRPCLISTEN` | `verification.grpcListen`: gRPC listener |
| `--health-listen` | string | `0.0.0.0:8099` | `SIGNAL_HEALTH_LISTEN` | `health.listen`: health and metrics endpoints |
