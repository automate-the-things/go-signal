# go-signal specification

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

## Purpose

go-signal is a Signal messaging server written in Go, byte-wire compatible with the Java Signal-Server commit pinned in `SIGNAL_SERVER_REV`.
It sits at the application-service layer: it stores through its own memory, file and Postgres backends or go-qrdb, and takes every crypto and wire-format primitive from go-libsignal.
Signal clients consume its REST and WebSocket APIs and a small part of its gRPC API; go-quicbaas consumes it under its `signal` build tag; Go callers use `sdk/go` and the `signal` CLI.

## Boundaries

- Owns: the Signal server API surface (REST, gRPC, WebSocket) and its account, device, key, message, profile, username, calling, backup and verification domains, and the group domain once it is served.
- Owns: the companion service binaries `registration-service`, `svr2`, `cdsi`, `storage-service` and `key-transparency`.
- Never implements crypto or wire-format primitives; they come from go-libsignal.
- Never reaches into storage engine internals; it uses go-qrdb only through its public API.
- Never implements payments; the payments routes answer placeholders ([ADR 0003](architecture/decisions/0003-skip-payments.md)).

## Features

| Feature | Status | Requirements | Detail |
|---|---|---|---|
| account-registration | shipped | A verified session or a recovery password authorizes account creation. Registration returns the account identifiers. An account can set a registration lock, and registering a locked number without it answers 423. The primary device can move the account to a new number. | docs/verification/ |
| phone-verification | planned | Codes are delivered through a pluggable transport. The transports a configuration can select are Twilio and a development stub. Codes sent by Twilio Verify do not complete a verification yet; the development stub does. A captcha challenge gates every code request after the first when a provider is configured. Requesting a code for a verified session returns 409. | docs/verification/ |
| authentication | shipped | Every device authenticates with Basic auth on the REST API. The WebSocket accepts the primary device's credentials only. Path segments such as verification session IDs and username links are redacted from the access log. | docs/auth/ |
| fido2-webauthn | planned | WebAuthn ceremonies register and verify hardware keys. The login ceremony does not complete yet. Built only under the `fido2` build tag and served when `fido2.enabled` is set. Registered credentials are held in memory. | docs/auth/ |
| multi-device | planned | Devices are linked through provisioning sockets. Each device authenticates on its own. A linked device is not given its credentials yet, so only the primary device can sign in. | docs/api/ |
| prekey-distribution | shipped | EC, signed and KEM pre-keys are stored per device. One-time pre-keys are consumed atomically. | docs/api/ |
| messaging | shipped | Messages are stored as JSON envelopes. The WebSocket delivers them as serialized `textsecure.Envelope` protobufs, and the REST route returns JSON. Binary multi-recipient payloads are cached once and need the Redis cache. | docs/messaging/ |
| websocket-delivery | shipped | Messages are pushed in real time over the WebSocket to the primary device. The socket carries keepalive and provisioning. Linked devices cannot connect yet. | docs/api/ |
| profiles | shipped | Profiles are versioned. zkgroup profile-key credentials are issued when `zkConfig.serverSecret` is set. Avatars upload through signed forms when a CDN is configured. | docs/api/ |
| usernames | shipped | Accounts reserve and confirm usernames. Username links resolve to an account. | docs/api/ |
| groups | planned | The server stores group state for clients. Stores exist for the memory, Postgres and qrdb backends; the file backend has none. No server route reads or writes them yet. | none |
| calling | shipped | TURN credentials are issued through Cloudflare when its endpoint and API token are configured. Call-link credentials are issued when `callingZkConfig.serverSecret` is set. Call-quality surveys are accepted. | docs/api/ |
| call-signaling | planned | Call offers, answers, ICE candidates and hangups are relayed between connected devices. The server does not relay them yet. | docs/api/ |
| backups | shipped | Message-archive backups are served when the backup subsystem is enabled and both zkgroup secrets are set. Without them the routes answer 501. | docs/api/ |
| stickers | shipped | Clients receive signed CDN upload forms for a sticker pack when the CDN region, bucket, access key and secret key are all set. An external CDN stores and serves the packs. | docs/api/ |
| secure-storage | shipped | signald serves encrypted contact and settings sync when `storageService.remoteUrl` is empty. The `storage-service` binary serves manifests and items over its own JSON routes. A write whose manifest version is not newer than the stored one is rejected. | docs/services/ |
| secure-value-recovery | planned | SVR2 is served by the `svr2` binary. signald issues the credentials that `svr2` accepts. Recovery values persist across a restart. | docs/services/ |
| contact-discovery | shipped | Contact lookup is served by the `cdsi` binary, fed by signald's directory over gRPC. A lookup returns the phone-number identity, not the account identifier. signald issues credentials that `cdsi` accepts when both use the same `cdsi.sharedSecret`. Enclave attestation is simulated in software. | docs/services/ |
| key-transparency | planned | The `key-transparency` binary serves search and monitor proofs over gRPC. Account changes are appended to a persistent log. signald reaches it as a client. | docs/services/ |
| pluggable-storage | shipped | `storage.backend` selects memory, file, Postgres or qrdb for signald. signald's production mode accepts only Postgres and file. Postgres runs embedded migrations at startup. The server's qrdb backend runs on an in-process store and does not persist. | docs/storage/ |
| cache | shipped | `cache.backend` selects Redis or in-process memory. The cache carries multi-recipient payloads (Redis only), WebSocket wake-up notices and worker leases. | docs/storage/ |
| rate-limiting | shipped | Per-action limits on REST routes come from a rate-limit registry. Registrations are limited per IP and per number prefix. When a message limit is configured, single-recipient sends over it are challenged or blocked. Each instance keeps its own counters. | docs/api/ |
| background-workers | shipped | Scheduled workers run under leases. With the Redis cache two instances do not run the same job at the same time. The workers cover expired accounts and linked devices, expired username reservations, pre-keys of removed accounts, and idle-device notices. Stored messages do not expire yet. | docs/workers/ |
| secrets-management | shipped | Secrets held in protected memory are sealed as the configuration file is decoded and wiped at shutdown. Values are taken literally. The resolvers for `scheme://` URIs, environment references and the `auto` sentinel are a library the binaries do not call. | docs/configuration/ |
| secure-memory-lifecycle | shipped | Every binary hardens the process and installs a locked-memory budget before loading configuration. Protected memory is wiped on an orderly exit. | none |
| layered-bind-addresses | shipped | Bind addresses resolve from flag, environment, config file, then defaults. An explicitly emptied required address fails validation. | docs/configuration/ |
| web-ui | planned | The REST listener serves an embedded web UI when `frontend.enabled` is set. The `/api/v1/` routes back the UI. The current build serves the pages without those routes. | docs/architecture/ |
| desktop-client | planned | The `signal` client opens a desktop GUI under the `desktop` build tag. The GUI reconnects a dropped WebSocket with backoff. The current build starts without a window. | docs/architecture/ |
| health-metrics-sidecar | shipped | signald, registration-service and key-transparency expose health and metrics on a sidecar listener. `health.listen` configures its address. svr2, cdsi and storage-service expose them on their own listeners. | docs/configuration/ |
| credential-strings | in progress | Credentials stay out of Go strings on the REST write, external-auth and gRPC Basic-auth paths. Every remaining path follows. | none |
| secret-sealing-migration | shipped | Secret sealing runs without the removed go-libsignal Enclave API. Secrets are sealed through the go-qrdb SDK's protected memory. | docs/configuration/ |
| cdsi-user-status | planned | getUserStatus reaches the CDSI service through a `/cdsi` route. The routing design awaits an architecture decision. | none |
| qrdb-sdk-index-scan | shipped | The pinned go-qrdb `sdk/go` carries the `*string` IndexScan bounds. No caller uses the older bounds. | none |
| sbom | planned | Every release publishes a signed CycloneDX JSON SBOM for each artifact it ships. Every PR checks the licences of all resolved dependencies against `docs/licence-allowlist`. A licence off the list fails the PR. | none |
| attachments | shipped | Clients receive upload forms for attachments. The server stores and serves blobs sent with a plain PUT, or signs for an external TUS server when its URI and shared secret are set. TUS uploads to the server's own routes do not complete yet. Without `attachments.storageDir` the server's own upload routes keep nothing. | docs/api/ |
| push-notifications | shipped | Devices register APNs and FCM tokens. An offline device is woken by a push when provider credentials are configured. A token the provider reports as unregistered is cleared. | docs/api/ |
| remote-config | shipped | Clients read per-account configuration flags. Flags are seeded from the config file and refreshed on an interval. | docs/api/ |
| account-data-report | shipped | An account downloads a report with its account identifier, phone number and device IDs. | docs/api/ |
| docs-match-main | planned | The SPEC statuses, every `docs/<feature>/` folder, the README, the API and SDK reference and the operator guides describe what main does today. | none |

## Interfaces

- SDK: `sdk/go`, a Go client for accounts, devices, messaging, contacts, groups (local only), profiles, stickers, identity, FIDO2 and WebSocket sessions.
- CLI: `signald` (server daemon: `start`, `version`); `signal` (client: register, verify, send, receive, accounts, devices, contacts, groups (local only), profile, identity, stickers, number change, challenge, fido2); `registration-service`, `svr2`, `cdsi`, `storage-service`, `key-transparency` (service daemons).
- API: REST `/v1/`, `/v2/` and `/v4/` routes ([api/rest.md](api/rest.md)); gRPC `org.signal.chat.*` backup and multi-recipient message methods, with every other method of those services answering `Unimplemented` ([api/grpc.md](api/grpc.md)); WebSocket message and provisioning sockets ([api/websocket.md](api/websocket.md)).

## Release criteria

- Credentials are kept out of Go strings on every remaining path ([#78](../../../issues/78)).
- CI Gate is green on `main` ([#135](../../../pull/135)).
- Integration Gate and Integration Tests are green on `main` and post status ([#64](../../../issues/64)).
- getUserStatus reaches the CDSI service ([#23](../../../issues/23)).
- Every release artifact has a signed SBOM, and dependency licences are checked ([#148](../../../issues/148)).
- Release readiness for public release is confirmed ([#85](../../../issues/85)).
