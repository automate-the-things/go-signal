# Profiles: command line

> **Status: NORMATIVE** · Scope: profile verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

All verbs contact the server.

### updateProfile

Not implemented: the client does not send the profile version that the server requires, so the verb exits with 1.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--given-name` | string | empty | First name |
| `--family-name` | string | empty | Last name |
| `--about` | string | empty | About text |
| `--about-emoji` | string | empty | About emoji |

```bash
signal updateProfile --given-name "Alice"
```

### getUserStatus NUMBER...

Looks up one or more numbers and prints `NUMBER: registered` or `NUMBER: not registered`. No flags of its own.

- With `--output json` it prints one JSON object per line: `number` and `registered`, plus `profile` for a registered number. `profile` holds at most `about` and `aboutEmoji`, as the encrypted values the server stores.
- If a lookup fails for another reason, the error goes to stderr, the JSON object has `error` instead of `registered`, and the verb continues.
- Failed lookups do not change the exit code: it is 0 as soon as the client could be set up. Scripts must read the output.

```bash
signal getUserStatus +15555550100 +15555550101 --output json
```
