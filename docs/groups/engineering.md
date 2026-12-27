# Groups engineering

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

`pkg/groups` defines `GroupsManager` and `GroupStore`. No binary or API constructs them, so the package has no effect on a running server. Stores exist in `pkg/storage/memory/`, `pkg/storage/postgres/` and `pkg/storage/qrdb/` (`groups.go` in each).

## Invariants

- `Create` needs at least one administrator. The first revision is 1.
- `Update` raises the revision by one. A store accepts an update only when the new revision is exactly one more than the stored one; otherwise it returns `GroupVersionConflictError`.

## Errors

`pkg/groups/errors.go` defines `GroupNotFoundError`, `GroupAlreadyExistsError`, `GroupVersionConflictError`, `InvalidGroupArgumentError`, `MemberNotFoundError` and `GroupAccessDeniedError`.

`GroupsManager` itself returns only `InvalidGroupArgumentError`: for an empty group ID, an empty member list, or a list without an administrator. It passes store errors through unchanged.

## Logging

`GroupsManager` logs `group created`, `group updated` (with the revision) and `group deleted` at info level, each with the group ID. Failed calls are returned, not logged.

## Tests

- `pkg/groups/*_test.go` covers the manager on an in-package map store, and the types and errors.
- `pkg/storage/{memory,postgres,qrdb}/groups_test.go` cover each store.
- `test/integration/storage/groups_contract_test.go` runs one contract suite against all three stores, including the revision rule.

No build tag is needed. The Postgres tests are skipped unless `TEST_POSTGRES_URL` is set. Nothing tests the package through a server, because no binary constructs it.
