# Command line: the signal binary

> **Status: NORMATIVE** · Scope: invocation, global flags and general verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`signal` is the client for a self-hosted server. It is built on the [Go SDK](api.md). This page covers what all verbs share. Each feature documents its own verbs:

| Page | Verbs |
|---|---|
| [Account registration](../account-registration/cli.md) | `register`, `verify`, `listAccounts`, `whoami`, `unregister`, `deleteLocalAccountData`, `updateAccount`, `updateConfiguration`, `setPin`, `removePin`, `startChangeNumber`, `finishChangeNumber` |
| [Multi-device](../multi-device/cli.md) | `listDevices`, `removeDevice`, `addDevice` |
| [Profiles](../profiles/cli.md) | `updateProfile`, `getUserStatus` |
| [Contact discovery](../contact-discovery/cli.md) | `listContacts`, `updateContact`, `removeContact`, `block`, `unblock` |
| [Pre-key distribution](../prekey-distribution/cli.md) | `listIdentities`, `trust` |
| [Messaging](../messaging/cli.md) | `send`, `receive`, `sendReaction`, `sendReceipt`, `sendTyping`, `remoteDelete`, `sendContacts` |
| [Groups](../groups/cli.md) | `listGroups`, `updateGroup`, `quitGroup`, `joinGroup` |
| [Stickers](../stickers/cli.md) | `listStickerPacks`, `uploadStickerPack`, `addStickerPack`, `getSticker` |
| [FIDO2 and WebAuthn](../fido2-webauthn/cli.md) | `fido2 capabilities`, `fido2 list`, `fido2 delete`, `fido2 rename` |
| [Rate limiting](../rate-limiting/cli.md) | `submitRateLimitChallenge` |

The server binaries have their own pages:

| Binary | Page |
|---|---|
| `signald` | [Layered bind addresses](../layered-bind-addresses/cli.md) |
| `registration-service` | [Phone verification](../phone-verification/cli.md) |
| `cdsi` | [Contact discovery](../contact-discovery/cli.md) |
| `svr2` | [Secure value recovery](../secure-value-recovery/cli.md) |
| `storage-service` | [Secure storage](../secure-storage/cli.md) |
| `key-transparency` | [Key transparency](../key-transparency/cli.md) |

## Global flags

Every verb accepts these flags. No environment variable sets them.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--server` | string | empty | Server URL, for example `https://signal.example.com:8081`. Required by every verb except `version`, `help` and `completion`, also by verbs that only read local data. |
| `--config` | string | `~/.config/signal` | Data directory. It holds one account. |
| `--account`, `-a` | string | empty | Phone number of the account, for example `+15555550100`. If empty, the stored credentials supply it. |
| `--ca-cert` | string | empty | PEM file with the certificate authorities to trust for the server. It replaces the system's list. |
| `--output` | string | `text` | `json` selects JSON. Any other value means text. |
| `--verbose` | bool | `false` | Not implemented: accepted, no effect |
| `--help`, `-h` | bool | `false` | Print the help of the command |

The verb pages say which verbs support JSON. The other verbs print the same text with `--output json`. The client uses HTTP(S) only; there is no flag to select a transport. A request fails after 30 seconds.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Any error. `Error: <message>` goes to stderr; in GUI mode the prefix is `GUI error:`. A binary built without the `desktop` tag prints `GUI mode not available. Build with -tags desktop.` instead. |

There are no other exit codes. Results go to stdout. Logs and errors go to stderr.

`version` and `help` run on any host. Every other command needs a locked-memory limit of at least 3 MiB; see [secure memory lifecycle](../secure-memory-lifecycle/engineering.md).

## Mode flags

`cmd/signal/main.go` reads these two flags before the command parser, so `signal --help` does not list them.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--gui` | bool | `false` | Force GUI mode |
| `--no-gui` | bool | `false` | Force CLI mode. It wins over `--gui`. |

Without them, `signal` without a verb starts GUI mode when a display exists, and prints the help otherwise. The desktop window is not implemented: GUI mode waits until you stop it. In a script, always name a verb or pass `--no-gui`. In GUI mode write `--server URL` and `--config DIR` with a space; the `=` form is not read. GUI mode ignores the other global flags. `--ca-cert FILE` without a verb counts as a verb, so it prints the help instead of starting GUI mode.

## Verbs

All of these work without a server.

### version

Prints the version, the commit and the build date as text. No arguments and no flags of its own.

```bash
signal version
```

### help [COMMAND]

Prints the help of a command. No flags of its own.

```bash
signal help send
```

### completion SHELL

Prints a completion script. `SHELL` is `bash`, `zsh`, `fish` or `powershell`.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--no-descriptions` | bool | `false` | Leave the descriptions out of the completions |

```bash
signal completion bash > signal-completion.bash
```
