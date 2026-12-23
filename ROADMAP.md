# go-signal roadmap

> **Status: REFERENCE** · Scope: go-signal · Last verified: 2026-12-23
> Features and their requirements are in [docs/SPEC.md](docs/SPEC.md).

## Mission

Signal messaging server in Go, standalone, consumed by go-quicbaas.
Byte-wire compatible with the pinned Java Signal-Server commit in `SIGNAL_SERVER_REV`.
Takes every crypto and wire-format primitive from go-libsignal.

## Milestones

- [Dev complete](../../milestone/1) — target RC — projected date not set

## Complete

- **account-registration** — verified sessions or recovery passwords create accounts — [#22](../../issues/22) — done
- **phone-verification** — codes sent through Twilio, captcha-gated — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **authentication** — per-device Basic auth with redacted access logs — [#40](../../issues/40) — done
- **fido2-webauthn** — hardware-key ceremonies under the `fido2` tag — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **multi-device** — devices linked through provisioning sockets — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **prekey-distribution** — one-time pre-keys consumed atomically — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **messaging** — envelopes stored and delivered as protobuf — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **websocket-delivery** — messages pushed in the client's wire format — [#20](../../issues/20) — done
- **profiles** — versioned profiles with credentials and avatars — [#21](../../issues/21) — done
- **usernames** — usernames and username links — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **calling** — TURN credentials, call-link credentials, quality surveys — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **backups** — message-archive backups when enabled — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **stickers** — signed upload forms for sticker packs — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **secure-storage** — encrypted contact and settings sync — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **contact-discovery** — contact lookup in the `cdsi` binary — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **pluggable-storage** — memory, file, Postgres and qrdb backends — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **cache** — Redis or in-process cache — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **rate-limiting** — per-action limits on each instance — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **background-workers** — leased cleanup and idle-device workers — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **secrets-management** — configuration secrets held in protected memory — [#3](../../issues/3) — done
- **secure-memory-lifecycle** — hardened process and memory budget in every binary — [#116](../../issues/116) — done
- **layered-bind-addresses** — addresses from flag, environment, file, defaults — [#60](../../issues/60) — done
- **health-metrics-sidecar** — sidecar listener address configurable — [#60](../../issues/60) — done
- **secret-sealing-migration** — sealing off the removed Enclave API — [#61](../../issues/61) — done
- **qrdb-sdk-index-scan** — `sdk/go` pin with `*string` IndexScan bounds — [#116](../../issues/116) — done
- **attachments** — attachment upload forms and blob serving — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **push-notifications** — APNs and FCM wake offline devices — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **account-data-report** — an account downloads its data — [v0.1.1-alpha](../../tree/v0.1.1-alpha) — done
- **remote-config** — per-account flags with seeded defaults — [#19](../../issues/19) — done

## Now

- CI Gate green on `main` — [#135](../../pull/135) — open
- **credential-strings** — credentials out of Go strings on every remaining path — [#78](../../issues/78) — open
- Integration Gate and Integration Tests green on `main` and posting status — [#64](../../issues/64) — open
- Release readiness for public release confirmed — [#85](../../issues/85) — open

## Next

Nothing queued.

## Later

- **cdsi-user-status** — getUserStatus reaches the CDSI service — [#23](../../issues/23) — blocked: architecture decision needed
- **sbom** — signed SBOM per artifact and a licence check on every PR — [#148](../../issues/148) — open
- **secure-value-recovery** — accepted credentials and persistent recovery values — no issue yet — open
- **desktop-client** — bounded event delivery to the GUI — [#67](../../issues/67) — blocked: scope decision needed
- **call-signaling** — call signals relayed between devices — no issue yet — open
- **web-ui** — the `/api/v1/` routes behind the embedded UI — no issue yet — open
- **docs-match-main** — documentation describes what main does — [#152](../../issues/152) — open
- **groups** — group state served to clients — no issue yet — open
- **key-transparency** — proofs served from a persistent log — no issue yet — open

## Future

Nothing accepted.

## Dependencies

- Up: go-qrdb and its `sdk/go`, pinned v0.47.0-alpha, needed v0.47.0-alpha.
- Up: go-libsignal, pinned v0.1.2-alpha, needed v0.1.2-alpha.
- Down: go-quicbaas (Signal integration under the `signal` build tag).
- Standards watch: no draft standard is pinned.
