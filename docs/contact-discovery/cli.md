# Contact discovery: command line

> **Status: NORMATIVE** · Scope: contact verbs of `cmd/signal`, and the `cdsi` binary · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

## Contact verbs of signal

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

These verbs work on the contact list in the local data directory. They do not contact the server or the discovery service. Changing a stored contact is not implemented. Only `listContacts` has JSON output; the others print nothing on success.

### listContacts

Prints one contact per line: number, name, and `[BLOCKED]` for a blocked contact.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--all-recipients` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal listContacts --output json
```

### updateContact NUMBER

Stores a new contact.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--given-name` | string | empty | First name |
| `--family-name` | string | empty | Last name |

```bash
signal updateContact +15555550101 --given-name Alex
```

### removeContact NUMBER

Removes a contact. An unknown number is not an error.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--forget` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal removeContact +15555550101
```

### block NUMBER

Stores a new contact that is marked as blocked. The server is not told. No flags of its own.

```bash
signal block +15555550101
```

### unblock NUMBER

Not implemented: the client cannot clear the mark of a stored contact. To remove it, use `removeContact`. A number that is not stored is not an error: the verb prints nothing and exits with 0. No flags of its own.

```bash
signal unblock +15555550101
```

## The cdsi binary

`cdsi` answers contact lookups over an encrypted WebSocket at `/v1/lookup`. It keeps the directory in memory: it loads it from signald over gRPC at start and then follows changes.

### Commands

#### start

Starts the service in the foreground. It stops on `SIGINT` or `SIGTERM`. No arguments and no flags of its own.

- `cdsi.sharedSecret` and `cdsi.signaldDirectoryAddr` are required. signald must be reachable at start, because a failed directory load is an error.
- `cdsi.attestation` must be `software` or empty. The binary refuses `tpm`.
- Health and metrics endpoints share the WebSocket listener.
- The config must also set `storage.backend` and at least one of `server.httpListen` and `server.grpcListen`, or it does not load. The service does not open those two listeners.

```bash
cdsi start --config /etc/go-signal/cdsi.yml
```

#### version

Prints the version, the commit and the build date. It loads no config. No flags of its own.

```bash
cdsi version
```

#### help [COMMAND]

Prints the help of a command. It loads no config. The flag `--help` (`-h`, bool, default `false`) does the same.

```bash
cdsi help start
```

#### completion SHELL

Prints a completion script for `bash`, `zsh`, `fish` or `powershell`. It loads the config first, so pass a valid `--config`. The flag `--no-descriptions` (bool, default `false`) leaves the descriptions out.

```bash
cdsi completion bash --config /etc/go-signal/cdsi.yml > cdsi-completion.bash
```

### Exit codes

0 after a clean stop, 1 on any error. Errors go to stderr.

### Flags

All commands accept these flags. A flag wins over its environment variable, which wins over the config file. An empty environment variable counts as unset. See [layered bind addresses](../layered-bind-addresses/engineering.md).

| Flag | Type | Default | Environment variable | Config key |
|---|---|---|---|---|
| `--config` | string | `configs/cdsi.yml` | none | none. The repository has no such file, so always pass the flag. |
| `--cdsi-ws-listen` | string | `0.0.0.0:8094` | `SIGNAL_CDSI_WSLISTEN` | `cdsi.wsListen`: WebSocket listener |
