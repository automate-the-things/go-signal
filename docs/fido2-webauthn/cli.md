# FIDO2 and WebAuthn: command line

> **Status: NORMATIVE** · Scope: the `fido2` command group of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

The verbs manage the security keys of the account. All of them contact the server, which must be built with the `fido2` tag and have FIDO2 configured. No verb registers a key. None has flags of its own.

### fido2 capabilities

Prints the FIDO2 settings of the server: `enabled`, `rpId`, `rpName`, `allowFido2Only`, `requireMfa`, `attestation`, `userVerification`. The output is always JSON.

```bash
signal fido2 capabilities
```

### fido2 list

Prints one key per line with its ID, name and transports, or `No security keys registered.` JSON output has `credentialId`, `name`, `transport`, `createdAt` and `lastUsedAt` for each key.

```bash
signal fido2 list --output json
```

### fido2 delete CREDENTIAL_ID

Deletes a key. It asks for no confirmation and prints nothing on success.

```bash
signal fido2 delete CREDENTIAL_ID
```

### fido2 rename CREDENTIAL_ID NAME

Changes the name of a key. It prints nothing on success.

```bash
signal fido2 rename CREDENTIAL_ID "Office key"
```
