# Groups: command line

> **Status: NORMATIVE** · Scope: group verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

Group membership through the command line is not implemented. The verbs work on a local group list and do not contact the server. All except `quitGroup` have JSON output.

### listGroups

Prints one stored group per line as `ID: NAME`, or `No groups.` No flags of its own.

```bash
signal listGroups --output json
```

### updateGroup

Stores a group in the local list and prints `Group created: NAME (ID)` or `Group updated: NAME (ID)`. A new group gets no ID, so the parentheses are empty, and it does not exist on the server. An unknown `--group-id` is an error.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--name` | string | empty | Group name. Required without `--group-id`. |
| `--description` | string | empty | Group description |
| `--group-id` | string | empty | Change the stored group with this ID. A group created with this verb has no ID, so it cannot be changed this way. |
| `--member` | list of strings | empty | Not implemented: members are not stored |

```bash
signal updateGroup --name "Team" --description "Local entry"
```

### quitGroup

Not implemented: the group stays in the list and on the server. The verb still prints `Left group.` and exits with 0, for any ID.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--group-id` | string | empty | Group ID. Required. |

```bash
signal quitGroup --group-id GROUP_ID
```

### joinGroup

Not implemented: the verb joins nothing. It adds a placeholder named `Joined Group`, with the URI as its ID, to the local list. It still prints `Joined group: Joined Group` and exits with 0.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--uri` | string | empty | Invitation URI. Required. |

```bash
signal joinGroup --uri "https://signal.group/#EXAMPLE"
```
