# go-signal

> **Status: REFERENCE** · Last verified: 2026-12-23
> What go-signal is, how to build it, and a first run on one machine. The detail lives in [docs/](docs/README.md).

A Signal messaging server written in Go. It implements the server side of the Signal protocol as REST, gRPC and WebSocket interfaces: phone-number verification, account registration, pre-key distribution, message delivery, profiles and linked devices. A client CLI and a Go SDK are in the same repository.

It is a Go port of the official [Signal-Server](https://github.com/signalapp/Signal-Server) (Java) and uses [go-libsignal](https://github.com/jeremyhahn/go-libsignal) for the cryptographic protocol operations.

Releases are alpha. Read [Production readiness](docs/deployment/production-readiness.md) before you run it for anyone but yourself.

## Features

Each feature links to its documentation. [Limits](#limits) lists what is missing or incomplete.

- [account-registration](docs/account-registration/api.md): Registration, number change, attributes, deletion
- [attachments](docs/attachments/api.md): Attachment upload forms, the CDN routes and static files
- [authentication](docs/authentication/api.md): Credentials, and the REST and gRPC rules every feature shares
- [background-workers](docs/background-workers/architecture.md): Scheduled workers and leader election
- [backups](docs/backups/api.md): Message-archive backups
- [cache](docs/cache/engineering.md): Redis and in-process cache, key layouts
- [calling](docs/calling/api.md): TURN relays, call links, call signals and surveys
- [contact-discovery](docs/contact-discovery/api.md): Contact lookup and the `cdsi` binary
- [desktop-client](docs/desktop-client/architecture.md): The client CLI and its desktop mode (opens no window yet)
- [device-check](docs/device-check/api.md): Apple App Attest routes (not implemented)
- [fido2-webauthn](docs/fido2-webauthn/api.md): FIDO2/WebAuthn credentials, `fido2` build tag
- [groups](docs/groups/api.md): Group credentials (group storage is not implemented)
- [health-metrics-sidecar](docs/health-metrics-sidecar/engineering.md): Health and metrics endpoints
- [key-transparency](docs/key-transparency/api.md): Key transparency (placeholder) and the `key-transparency` binary
- [layered-bind-addresses](docs/layered-bind-addresses/user.md): Configuration from file, environment and flags, and the listen addresses
- [messaging](docs/messaging/architecture.md): Sending, storing and delivering messages
- [multi-device](docs/multi-device/api.md): Linked devices and provisioning
- [payments](docs/payments/api.md): Payments, subscriptions and donations (not implemented)
- [phone-verification](docs/phone-verification/api.md): Verification sessions, transports and the `registration-service` binary
- [pluggable-storage](docs/pluggable-storage/architecture.md): Storage backends, Postgres tables and key layouts
- [prekey-distribution](docs/prekey-distribution/api.md): Pre-keys and the ACI and PNI identities
- [profiles](docs/profiles/api.md): Profiles and avatars
- [rate-limiting](docs/rate-limiting/api.md): Request limits, fraud limits and challenges
- [remote-config](docs/remote-config/api.md): Feature flags for clients
- [secrets-management](docs/secrets-management/engineering.md): How config secrets are held
- [secure-memory-lifecycle](docs/secure-memory-lifecycle/engineering.md): Locked memory for secrets
- [secure-storage](docs/secure-storage/api.md): Encrypted manifest storage and the `storage-service` binary
- [secure-value-recovery](docs/secure-value-recovery/api.md): Secure value recovery (placeholder) and the `svr2` binary
- [stickers](docs/stickers/api.md): Sticker packs
- [usernames](docs/usernames/api.md): Usernames and username links
- [web-ui](docs/web-ui/api.md): The embedded web UI (`signald` does not serve its API)
- [websocket-delivery](docs/websocket-delivery/api.md): The WebSocket protocol

## Limits

- The `memory` storage backend keeps nothing across a restart. `postgres` and `file` persist data.
- `signald` keeps FIDO2 credentials, device provisioning, embedded verification sessions, captcha sessions, sticker pack metadata and rate limits in memory on every backend.
- `svr2`, `cdsi` and `key-transparency` have no persistent store.
- The `qrdb` storage backend is an in-process placeholder and does not connect to a database.
- The verification transports are `stub`, which sends nothing, and `twilio`, whose codes do not complete a verification yet.
- Without a remote key-transparency service, `signald` answers key-transparency requests with empty placeholder responses.
- Payments, group storage, end-to-end secure value recovery and Apple App Attest are not implemented.
- The desktop client opens no window, and the web client loads but cannot be used, because `signald` does not serve its API.

## Install

Build from source. You need Git, Make and Go, at the version in the `go` line of [`go.mod`](go.mod) or later.

```bash
git clone https://github.com/jeremyhahn/go-signal.git
cd go-signal
make build
```

This writes the server to `build/bin/signald` and the client to `build/bin/signal`. [Build targets](#build-targets) lists the other binaries, and [Docker](#docker) the images.

The Go client SDK is the package `github.com/jeremyhahn/go-signal/sdk/go`:

```bash
go get github.com/jeremyhahn/go-signal/sdk/go
```

## Quick start

These steps start a development server on your machine and register a test account. The server keeps everything in memory, so a restart deletes all accounts and messages.

Build the binaries first, as described in [Install](#install). The HTTP examples need curl.

### 1. Start the server

```bash
./build/bin/signald start --config configs/signal-server.yml \
  --server-http-listen 127.0.0.1:8081 \
  --server-grpc-listen 127.0.0.1:8443 \
  --health-listen 127.0.0.1:8099
```

| Listener | Address | Protocol |
|---|---|---|
| REST and WebSocket | `127.0.0.1:8081` | plain HTTP |
| gRPC | `127.0.0.1:8443` | gRPC |
| Health | `127.0.0.1:8099` | plain HTTP |

Without the three address flags the same ports open on every network interface. Keep the flags: `configs/signal-server.yml` is for local development only.

Leave the server running and use a second terminal for the next steps. The background workers write most of the log. To hide their lines, add `| grep -v 'workers: run complete'` to the command.

### 2. Register an account

```bash
./build/bin/signal --server http://localhost:8081 --config "$HOME/.signal-alice" \
  register +12025550101
```

The command creates a verification session, requests a code and prints the session ID. No SMS is sent: the config selects the `stub` transport, which writes the code to the server log, and fixes the code to `123456`.

Complete the registration with that session ID:

```bash
./build/bin/signal --server http://localhost:8081 --config "$HOME/.signal-alice" \
  verify +12025550101 123456 --session SESSION_ID
```

The client generates the keys and a password, registers the account and prints its UUID and PNI. It stores the account's credentials in the `--config` directory. The account is gone when the server stops, so delete the directory afterwards.

### The same flow over HTTP

```bash
# Create a session. The response carries its "id".
curl -X POST http://localhost:8081/v1/verification/session \
  -H "Content-Type: application/json" \
  -d '{"number": "+12025550103"}'

# Request a code. The request has no body.
curl -X POST http://localhost:8081/v1/verification/session/SESSION_ID/code

# Submit the code. The response has "verified": true.
curl -X PUT http://localhost:8081/v1/verification/session/SESSION_ID/code \
  -H "Content-Type: application/json" \
  -d '{"code": "123456"}'

# Register. The response carries the account's "uuid" and "pni".
curl -X POST http://localhost:8081/v1/registration \
  -u "+12025550103:PASSWORD" \
  -H "Content-Type: application/json" \
  -d @registration.json
```

`PASSWORD` is chosen by the client and becomes the password of the new device. `registration.json` has to come from a client library, because the keys in it are signed:

| Field | Value |
|---|---|
| `sessionId` | the verified session ID |
| `accountAttributes` | `fetchesMessages`, `registrationId` and `pniRegistrationId` |
| `aciIdentityKey`, `pniIdentityKey` | public identity keys, base64 |
| `aciSignedPreKey`, `pniSignedPreKey` | `keyId`, `publicKey` and `signature`, signed by the matching identity key |
| `aciPqLastResortPreKey`, `pniPqLastResortPreKey` | the same three fields for a Kyber pre-key |

### Messages over HTTP

Message requests use Basic auth with the account UUID and the device password. The destination is the recipient's account UUID, not a phone number. `content` is base64 ciphertext that the sending client produced, and `registrationId` is the one the recipient registered; the server answers `410` when it does not match.

```bash
# Send. The response is {"needsSync":false}.
curl -X PUT http://localhost:8081/v1/messages/RECIPIENT_UUID \
  -u "SENDER_UUID:SENDER_PASSWORD" \
  -H "Content-Type: application/json" \
  -d '{"timestamp": 1798000000000, "messages": [{"type": 1, "destinationDeviceId": 1, "registrationId": 12345, "content": "BASE64_CIPHERTEXT"}]}'

# Read the recipient's pending messages.
curl -u "RECIPIENT_UUID:RECIPIENT_PASSWORD" http://localhost:8081/v1/messages
```

The [documentation index](docs/README.md#features) links the API page of each feature.

## Docker

The development image contains `configs/signal-server.yml` and a generated test certificate, so it serves HTTPS on port 8081. Building it needs OpenSSL as well as Docker.

```bash
make docker-build-dev     # build go-signal-dev:latest-dev
make docker-run           # run it, publishing ports 8081 and 8443
```

Clients verify the server against `test/tls/ca-cert.pem`, which the build generates:

```bash
curl --cacert test/tls/ca-cert.pem -X POST https://localhost:8081/v1/verification/session \
  -H "Content-Type: application/json" \
  -d '{"number": "+12025550101"}'
```

`make docker-build` builds the production image, `go-signal-dev:latest`. That image contains no active config and does not start until you mount one at `/etc/signal-server/config.yml`. See [Docker](docs/deployment/docker.md).

## Configuration

`signald` reads one YAML file, named by `--config` (default `configs/signal-server.yml`). Listen and remote addresses can also be set by flag or by a `SIGNAL_*` environment variable, for example `--server-http-listen` or `SIGNAL_SERVER_HTTPLISTEN`. A flag wins over the environment, which wins over the file. `signald start --help` lists them.

Every other value comes from the file. Write each secret into the file itself and protect the file; references such as `${VAR}`, `kms://` and `auto` are not resolved.

For a deployment, start from [`configs/signal-server-prod.yml`](configs/signal-server-prod.yml) and replace every `${...}` value in it with the real one. Do not start from the development config. See the [configuration reference](docs/layered-bind-addresses/user.md) and [secrets management](docs/secrets-management/engineering.md).

## Documentation

[docs/README.md](docs/README.md) is the index. The main entry points:

| Topic | Documents |
|---|---|
| Architecture | [Overview](docs/architecture/overview.md), [topology](docs/architecture/topology.md), [package map](docs/architecture/package-map.md) |
| API | [Features, with an API page each](docs/README.md#features), [WebSocket](docs/websocket-delivery/api.md) |
| Authentication | [Authentication](docs/authentication/api.md), [FIDO2/WebAuthn](docs/fido2-webauthn/api.md) |
| Verification | [API](docs/phone-verification/api.md), [sessions and transports](docs/phone-verification/engineering.md) |
| Messaging | [Architecture](docs/messaging/architecture.md), [API](docs/messaging/api.md) |
| Storage | [Architecture](docs/pluggable-storage/architecture.md), [schemas](docs/pluggable-storage/engineering.md) |
| Configuration | [Reference](docs/layered-bind-addresses/user.md), [secrets](docs/secrets-management/engineering.md) |
| Deployment | [Building](docs/deployment/building.md), [Docker](docs/deployment/docker.md), [testing](docs/deployment/testing.md), [production readiness](docs/deployment/production-readiness.md) |
| Contributing | [Development setup](docs/contributing/development-setup.md) |

[ROADMAP.md](ROADMAP.md) lists planned work and [CHANGELOG.md](CHANGELOG.md) the released changes.

## Development

[Development setup](docs/contributing/development-setup.md) describes the toolchain and the rules for changes.

### Build targets

| Target | Builds |
|---|---|
| `make build` | `signald` and the `signal` client |
| `make build-server` | `signald` only |
| `make build-cli` | `signal` only |
| `make build-all` | the web frontend (needs Node.js and npm), then `signald` and `signal` |
| `make build-services` | `cdsi`, `svr2`, `key-transparency`, `registration-service` and `storage-service` |

Optional features are Make variables, set to `1` or `0`:

| Variable | Default | Feature |
|---|---|---|
| `WITH_FIDO2` | `1` | WebAuthn/FIDO2 authentication |
| `WITH_DESKTOP` | `1` | desktop mode in the `signal` client, which opens no window yet |
| `WITH_FTS` | `1` | the `qrdb_fts` build tag |
| `WITH_SMTP` | `0` | the SMTP verification package; the server has no setting that selects it |

For example, `make build WITH_DESKTOP=0`. `make help` lists the documented targets. See [Building](docs/deployment/building.md).

### Testing

```bash
make test                 # unit tests
make test-accounts        # unit tests of one package
make integration-test     # integration tests, in Docker Compose
make coverage             # coverage report; fails below 90%
```

With `SIGNAL_SERVER_URL` set, `make integration-test` runs the tests directly against that server instead of starting Docker Compose. See [Testing](docs/deployment/testing.md).

### Project structure

```
cmd/
  signald/                Server daemon
  signal/                 Client CLI
  registration-service/   Verification session service
  storage-service/        Encrypted manifest storage service
  key-transparency/       Key-transparency query service
  cdsi/                   Contact discovery service
  svr2/                   Secure value recovery service

pkg/
  api/rest/               REST handlers
  api/grpc/               gRPC services
  api/websocket/          WebSocket upgrade handlers
  service/                Interfaces the protocol handlers call
  accounts/               Accounts
  devices/                Device provisioning and linking
  keys/                   Pre-keys
  messages/               Message queue and storage
  profiles/               Profiles
  verification/           Verification sessions and transports
  store/                  KVClient storage contract
  storage/                Storage backends
  config/                 Configuration loading

sdk/go/                   Go client SDK
frontend/                 Web UI
configs/                  Development and production configs
```

The [package map](docs/architecture/package-map.md) lists every package.

## License

[AGPL-3.0](LICENSE)
