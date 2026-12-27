# go-signal documentation

> **Status: REFERENCE** · Last verified: 2026-12-23
> Index of the documentation tree and how it is maintained.

This directory holds the documentation for go-signal. Every document opens with a status banner and a `Last verified:` date, except the plans in `plans/` and the third-party specification `reference/noise_hfs.md`. The date is the day the page was last checked against the code.

## Reading order

1. [architecture/overview.md](architecture/overview.md): the layered architecture, storage, observability and build tags.
2. [architecture/topology.md](architecture/topology.md): the server binaries, their ports, their stores and how they talk to each other.
3. [architecture/package-map.md](architecture/package-map.md): where each capability lives in the source tree.
4. Architecture decision records:
   - [0001: pluggable storage](architecture/decisions/0001-pluggable-storage.md)
   - [0002: external services as separate binaries](architecture/decisions/0002-external-services-as-separate-binaries.md)
   - [0003: skip payments](architecture/decisions/0003-skip-payments.md)
   - [0004: verification transport abstraction](architecture/decisions/0004-verification-transport-abstraction.md)
   - [0005: Postgres storage schema](architecture/decisions/0005-postgres-storage-schema.md)
   - [template](architecture/decisions/0000-adr-template.md)
5. [Features](#features): one folder for each capability. Read [authentication/api.md](authentication/api.md) first; it holds the rules every API shares.
6. Deployment: [building](deployment/building.md), [Docker](deployment/docker.md), [Kubernetes](../deploy/k8s/README.md), [testing](deployment/testing.md), [production readiness](deployment/production-readiness.md).
7. [Development setup](contributing/development-setup.md).
8. [reference/README.md](reference/README.md): the published standards go-signal implements, and the package for each.

## Features

| Feature | Covers | Pages |
|---|---|---|
| account-registration | Accounts: registration, number change, attributes, deletion | [api](account-registration/api.md), [cli](account-registration/cli.md) |
| attachments | Attachment upload forms, the CDN routes and static files | [api](attachments/api.md) |
| authentication | Credentials, and the REST and gRPC rules every feature shares | [api](authentication/api.md), [engineering](authentication/engineering.md) |
| background-workers | Scheduled workers and leader election | [architecture](background-workers/architecture.md), [engineering](background-workers/engineering.md) |
| backups | Message-archive backups | [api](backups/api.md) |
| cache | Redis and in-process cache, key layouts | [engineering](cache/engineering.md) |
| calling | TURN relays, call links, call signals and surveys | [api](calling/api.md) |
| contact-discovery | Contact lookup and the `cdsi` binary | [api](contact-discovery/api.md), [cli](contact-discovery/cli.md) |
| desktop-client | The client CLI, its desktop mode (opens no window yet) and the Go SDK | [architecture](desktop-client/architecture.md), [api](desktop-client/api.md), [cli](desktop-client/cli.md), [engineering](desktop-client/engineering.md) |
| device-check | Apple App Attest routes (not implemented) | [api](device-check/api.md) |
| fido2-webauthn | FIDO2/WebAuthn credentials, `fido2` build tag | [api](fido2-webauthn/api.md), [cli](fido2-webauthn/cli.md), [engineering](fido2-webauthn/engineering.md) |
| groups | Group credentials (group storage is not implemented) | [api](groups/api.md), [cli](groups/cli.md), [engineering](groups/engineering.md) |
| health-metrics-sidecar | Health and metrics endpoints | [engineering](health-metrics-sidecar/engineering.md) |
| key-transparency | Key transparency (placeholder) and the `key-transparency` binary | [api](key-transparency/api.md), [cli](key-transparency/cli.md) |
| layered-bind-addresses | Configuration reference: file, environment, flags and listen addresses | [user](layered-bind-addresses/user.md), [cli](layered-bind-addresses/cli.md), [engineering](layered-bind-addresses/engineering.md) |
| messaging | Sending, storing and delivering messages | [architecture](messaging/architecture.md), [api](messaging/api.md), [cli](messaging/cli.md), [engineering](messaging/engineering.md) |
| multi-device | Linked devices and provisioning | [api](multi-device/api.md), [cli](multi-device/cli.md) |
| payments | Payments, subscriptions and donations (not implemented) | [api](payments/api.md) |
| phone-verification | Verification sessions, transports and the `registration-service` binary | [api](phone-verification/api.md), [cli](phone-verification/cli.md), [engineering](phone-verification/engineering.md) |
| pluggable-storage | Storage backends, Postgres tables and key layouts | [architecture](pluggable-storage/architecture.md), [engineering](pluggable-storage/engineering.md) |
| prekey-distribution | Pre-keys and the ACI and PNI identities | [api](prekey-distribution/api.md), [cli](prekey-distribution/cli.md), [engineering](prekey-distribution/engineering.md) |
| profiles | Profiles and avatars | [api](profiles/api.md), [cli](profiles/cli.md) |
| rate-limiting | Request limits, fraud limits and challenges | [api](rate-limiting/api.md), [cli](rate-limiting/cli.md), [engineering](rate-limiting/engineering.md) |
| remote-config | Feature flags for clients | [api](remote-config/api.md) |
| secrets-management | How config secrets are held | [engineering](secrets-management/engineering.md) |
| secure-memory-lifecycle | Locked memory for secrets | [engineering](secure-memory-lifecycle/engineering.md) |
| secure-storage | Encrypted manifest storage and the `storage-service` binary | [api](secure-storage/api.md), [cli](secure-storage/cli.md) |
| secure-value-recovery | Secure value recovery (placeholder) and the `svr2` binary | [api](secure-value-recovery/api.md), [cli](secure-value-recovery/cli.md) |
| stickers | Sticker packs | [api](stickers/api.md), [cli](stickers/cli.md) |
| usernames | Usernames and username links | [api](usernames/api.md) |
| web-ui | The embedded web UI (`signald` does not serve its API) | [api](web-ui/api.md) |
| websocket-delivery | The WebSocket protocol | [api](websocket-delivery/api.md) |

There is no guide for migrating from the Java Signal-Server.

## How the tree is organized

Each feature has one folder, `docs/<feature>/`. It holds only the pages that have content:

- `user.md`: how to use and configure it
- `architecture.md`: how it is built and why
- `api.md`: routes, calls and their errors
- `cli.md`: commands and flags
- `engineering.md`: internals for people who change the code

What spans features is in `architecture/`, `deployment/`, `contributing/` and `reference/`. A decision that spans features also gets an ADR in `architecture/decisions/`.

## Generated documentation

No documentation is generated from source. The `make docs` targets (`docs-rest`, `docs-grpc`, `docs-config`, `docs-storage`, `docs-workers`) are placeholders that print a message, so every file here is hand-maintained.

## Editing conventions

- Every architectural change adds or updates one ADR.
- Every new package, endpoint, worker, config key, or Redis/DB key gets a doc entry in the same change.
- Update `../CHANGELOG.md` with every user-visible change.
