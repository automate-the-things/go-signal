# Account registration: command line

> **Status: NORMATIVE** · Scope: account verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

| Verb | Contacts the server | JSON output |
|---|---|---|
| `register`, `verify`, `whoami` | yes | yes |
| `listAccounts` | no | yes |
| `deleteLocalAccountData` | no | no |
| `unregister`, `updateAccount`, `updateConfiguration`, `setPin`, `removePin`, `startChangeNumber`, `finishChangeNumber` | yes | no |

## Registration

### register NUMBER

Creates a verification session for the number and requests a code. It prints the session ID and the next command. JSON output is the session: `id`, `allowedToRequestCode`, `verified`. No flags of its own.

It fails if the server has no verification service, if the server demands a captcha, or if a rate limit applies.

```bash
signal register +15555550100
```

### verify NUMBER CODE

Submits the code, registers the account as device 1 and saves its credentials in the data directory. It prints the account UUID and the PNI. JSON output has `uuid`, `pni` and `storageCapable`.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--session` | string | empty | Session ID that `register` printed. Always pass it: without it, the verb opens a new session and requests a new code before it submits yours. |

A number that has a registration lock is rejected, because the verb has no way to send the PIN.

```bash
signal verify +15555550100 123456 --session SESSION_ID
```

## Account state

### listAccounts

Prints the account stored in the data directory as `NUMBER (UUID: ..., device: N)`, or `No registered accounts.` No flags of its own.

```bash
signal listAccounts --output json
```

### whoami

Asks the server who the stored credentials belong to. Prints number, UUID and PNI. JSON output has `number`, `uuid`, `pni` and `deviceId`; `deviceId` is always 0, because the server does not send it. No flags of its own.

```bash
signal whoami
```

### unregister

Deletes the account on the server. Local data stays. It asks for no confirmation and prints nothing. No flags of its own.

```bash
signal unregister
```

### deleteLocalAccountData

Deletes the whole data directory, that is everything under `--config`. It asks for no confirmation and does not contact the server. It prints `Local account data deleted.` No flags of its own.

```bash
signal deleteLocalAccountData --config "$XDG_CONFIG_HOME/signal"
```

## Settings

### updateAccount

Changes account settings on the server and prints `Account updated.`, also when no flag is given.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--device-name` | string | empty | Name of this device. The request also turns off `fetchesMessages` and clears the capabilities of the device |
| `--discoverable-by-number` | string | empty | `true` lets others find the account by number. Any other non-empty value turns that off. |
| `--username` | string | empty | Not implemented: accepted, no effect |
| `--delete-username` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal updateAccount --discoverable-by-number false
```

### updateConfiguration

Not implemented: the server has no fields for these settings and does not store them. Do not use this verb: the request it sends turns off `fetchesMessages` and clears the capabilities of the device ([account attributes](api.md#account-attributes)). At least one flag is required. It prints `Configuration updated.`

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--read-receipts` | string | empty | Read receipts setting. Not stored |
| `--typing-indicators` | string | empty | Typing indicators setting. Not stored |
| `--link-previews` | string | empty | Link previews setting. Not stored |

```bash
signal updateConfiguration --read-receipts true
```

### setPin

Sets the registration lock. It prompts for the PIN and reads it from the terminal without echo, so it fails when stdin is not a terminal. It prints nothing on success. No flags of its own.

```bash
signal setPin
```

### removePin

Removes the registration lock. It prints nothing. No flags of its own.

```bash
signal removePin
```

## Number change

Changing the number of an account is not implemented. The two verbs only run the verification of the new number.

### startChangeNumber NEW_NUMBER

Creates a verification session for the new number, requests a code and prints the session ID.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--voice` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal startChangeNumber +15555550199
```

### finishChangeNumber NEW_NUMBER

Not implemented: the account keeps its number, although the verb prints `Number changed to NEW_NUMBER` when the code is accepted. It opens a new session and requests a new code before it submits yours, so the code from `startChangeNumber` is rejected unless the server uses a fixed code.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--verification-code` | string | empty | Required |

```bash
signal finishChangeNumber +15555550199 --verification-code 123456
```
