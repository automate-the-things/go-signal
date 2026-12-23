# Groups engineering

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`pkg/groups` defines `GroupsManager` and `GroupStore`. No binary or API constructs them, so the package has no effect on a running server. Stores exist in `pkg/storage/memory/`, `pkg/storage/postgres/` and `pkg/storage/qrdb/` (`groups.go` in each).

## Invariants

- `Create` needs at least one administrator. The first revision is 1.
- `Update` raises the revision by one. A store accepts an update only when the new revision is exactly one more than the stored one; otherwise it returns `GroupVersionConflictError`.

## Errors

`pkg/groups/errors.go` defines `GroupNotFoundError`, `GroupAlreadyExistsError`, `GroupVersionConflictError`, `InvalidGroupArgumentError`, `MemberNotFoundError` and `GroupAccessDeniedError`.
