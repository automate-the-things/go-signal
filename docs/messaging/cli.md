# Messaging: command line

> **Status: NORMATIVE** · Scope: message verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

All verbs contact the server and need a registered account. `RECIPIENT` is always an account UUID: the server does not accept a phone number. `send` and `receive` have JSON output. Timestamps are Unix milliseconds.

The client addresses device 1 of the recipient only. The server rejects a message that leaves out one of the recipient's devices, so sending to an account with linked devices fails.

### send [RECIPIENT]

Sends a text message and prints its timestamp. JSON output has `timestamp` and `needsSync`. `RECIPIENT` can be left out with `--note-to-self`.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--message`, `-m` | string | empty | Text of the message. Required. |
| `--note-to-self` | bool | `false` | Send to the value of `--account`, which must then be your account UUID |
| `--group-id` | string | empty | Not implemented: the client cannot send to a group |
| `--end-session` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal send -m "Hello" 00000000-0000-4000-8000-000000000001
```

### receive

Fetches the pending messages once, saves them in the data directory and deletes them on the server. It prints `No messages.` or one line per message:

```
[TIMESTAMP] From: SOURCE (device N): CONTENT
```

`CONTENT` is the base64 content as delivered, not the text. To read the text, use JSON output: an array of objects with `type`, `timestamp`, `source`, `sourceDevice`, `content`, `body`, `serverTimestamp`, `guid` and `urgent`. `body` is the text; it is absent when the client cannot read the content.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--timeout` | int | `5` | Seconds until the whole call is cancelled. It does not wait for new messages. |
| `--ignore-attachments` | bool | `false` | Not implemented: accepted, no effect |
| `--send-read-receipts` | bool | `false` | Not implemented: accepted, no effect |

```bash
signal receive --timeout 10 --output json
```

### sendReaction RECIPIENT

Sends an emoji reaction to a message.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--emoji` | string | empty | The emoji. Required, also with `--remove`. |
| `--target-author` | string | empty | Author of the message |
| `--target-timestamp` | string | empty | Timestamp of the message, an integer. Empty sends 0. |
| `--remove` | bool | `false` | Remove the reaction |

```bash
signal sendReaction 00000000-0000-4000-8000-000000000001 --emoji "+1" \
  --target-author 00000000-0000-4000-8000-000000000001 --target-timestamp 1700000000000
```

### sendReceipt RECIPIENT

Sends a receipt for one or more messages.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--timestamps`, `-t` | list of strings | empty | Message timestamps, separated by commas or by repeating the flag. Required. |
| `--type` | string | `read` | `read` or `viewed`. The client does not check the value. |

```bash
signal sendReceipt 00000000-0000-4000-8000-000000000001 -t 1700000000000
```

### sendTyping RECIPIENT

Sends a typing indicator. It prints nothing.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--stop` | bool | `false` | Report that typing has stopped |

```bash
signal sendTyping 00000000-0000-4000-8000-000000000001 --stop
```

### remoteDelete RECIPIENT

Asks the recipient's client to delete a message that you sent.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--target-timestamp` | string | empty | Timestamp of the message, an integer. Required. |

```bash
signal remoteDelete 00000000-0000-4000-8000-000000000001 --target-timestamp 1700000000000
```

### sendContacts

Sends the local contact list to your own account. It is addressed to device 1 only, so it does not reach linked devices. No flags of its own.

```bash
signal sendContacts
```
