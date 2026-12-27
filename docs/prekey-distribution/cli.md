# Pre-key distribution: command line

> **Status: NORMATIVE** · Scope: identity key verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

Managing the identity keys of contacts from the command line is not implemented. The verbs read a local table that the client does not fill. They do not contact the server.

### listIdentities

Not implemented: the list is always empty. Text output is nothing. No flags of its own.

```bash
signal listIdentities
```

### trust NUMBER

Not implemented: the verb exits with 1 because it finds no identity. No flags of its own.

```bash
signal trust +15555550101
```
