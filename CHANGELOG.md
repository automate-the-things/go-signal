# Changelog

All notable changes to go-signal are recorded in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.2.2-alpha] - 2026-10-10

### Added

- **secure-memory-lifecycle**: Every binary, the desktop GUI included, hardens its process against inspection before it loads configuration or handles an account command, and exits non-zero if that fails. `QRDB_SECURE_ALLOW_PROCESS_INSPECTION=true` leaves a process inspectable for a debugging session, with a warning.
- **secure-memory-lifecycle**: Every binary installs a locked-memory budget of 64 MiB, or less when `RLIMIT_MEMLOCK` is bounded below that plus 2 MiB of headroom. It refuses to start when the limit leaves under 1 MiB; `version`, `help` and `--help` run on any limit.
- **secure-memory-lifecycle**: On an orderly exit every binary wipes all protected memory within 30 seconds and reports an incomplete wipe as an error.
- **secure-memory-lifecycle**: The new `pkg/securemem` package exposes this lifecycle through `New(logger)`, `Lifecycle.Start` and `Lifecycle.Run`. Its records go through the binary's own logger: JSON on stdout for signald, text on stderr for the others.

### Changed

- **dependencies**: `github.com/jeremyhahn/go-qrdb` and `github.com/jeremyhahn/go-qrdb/sdk/go` move from v0.7.0-alpha to v0.47.0-alpha. The modules they require move with them, among them go-quicraft v0.20.0, go-truststrap v0.6.0-alpha, go-objstore v0.4.0-alpha, pebble v2.1.7 and quic-go v0.63.0, and go-enclave v0.8.0-alpha is new.

## [0.2.1-alpha] - 2026-10-09

### Added

- **layered-bind-addresses**: Bind addresses resolve from flag, environment, config file, then defaults, highest first. This covers `health.listen`, `verification.grpcListen`, `svr2.httpListen`, `svr2.wsListen`, `cdsi.wsListen`, `storageService.httpListen` and `keyTransparency.grpcListen`.
- **layered-bind-addresses**: Environment names are `SIGNAL_` plus the upper-cased key with `.` as `_` (`SIGNAL_KEYTRANSPARENCY_GRPCLISTEN`), and flag names are the kebab-cased key (`--key-transparency-grpc-listen`). A flag overrides only when the operator sets it, and a required bind address explicitly emptied by file, environment or flag fails validation.
- **layered-bind-addresses**: signald's listeners `server.httpListen` and `server.grpcListen`, its endpoints `keyTransparency.remoteAddr`, `verification.remoteAddr`, `storageService.remoteUrl` and `svr2.remoteUrl`, and `attachments.tusUri` resolve through the same layers, with matching flags and environment variables. They are optional and empty disables the listener or remote path, but at least one of the two listeners is required and each must be `host:port`.
- **layered-bind-addresses**: The config API gains `config.LoadWithFlags`, `config.AddAddressFlags`, `config.EnvName`, `config.FlagName` and `Config.Address`.
- **health-metrics-sidecar**: The new `health.listen` key (default `0.0.0.0:8099`) configures the health and metrics listener of signald, registration-service and key-transparency.
- **sdk**: `Client.ConnectWebSocketSession` returns a channel that closes when the session's read loop ends, so a caller can notice a dropped socket. `ConnectWebSocket` keeps its signature.

### Changed

- **toolchain**: The minimum Go version is 1.27.2, up from 1.26. `golang.org/x/crypto` moves to v0.57.0, `x/term` to v0.46.0, `x/net` to v0.60.0, `x/sync` to v0.23.0, `x/sys` to v0.48.0 and `x/text` to v0.42.0.
- **toolchain**: The Makefile variable that sets the build version is renamed from `VERSION` to `BUILD_VERSION`.
- **dependencies**: `github.com/spf13/viper` v1.21.0 is a new direct dependency, and `github.com/spf13/pflag` becomes direct.
- **layered-bind-addresses**: The legacy `server.host`, `server.httpPort` and `server.grpcPort` keys still work, but apply only when no layer sets the listen address itself.
- **layered-bind-addresses**: cdsi, key-transparency, registration-service, storage-service and svr2 no longer substitute a hard-coded address for an empty one; the defaults live in `pkg/config`. `health.RunSidecar` returns `health.ErrNoListenAddr` for an empty address instead of binding `0.0.0.0:8099`.

### Removed

- **messaging**: `IncomingMessageEntity.Timestamp` is removed; no client populates it. The bounds check now applies to the message-list timestamp that reaches the client.

### Fixed

- **messaging**: Messages delivered over the WebSocket are serialized `textsecure.Envelope` protobufs instead of JSON, which no real client could read. An unmapped envelope type is a typed error instead of a silent downgrade to UNKNOWN, and reserved type 2 is no longer accepted inbound.
- **messaging**: Delivered envelopes carry the client timestamp from the message list instead of 0, which made libsignal reject every message with `InvalidMessageStructureException`.
- **profiles**: Setting a profile with `{avatar:false, sameAvatar:true}` clears the avatar instead of keeping it. The existing avatar is read at the version being written, and is carried forward only when it starts with `profiles/`.
- **phone-verification**: Re-registering a verified session returns 409 `SESSION_ALREADY_VERIFIED` over REST and gRPC instead of a 429 cooldown.
- **phone-verification**: Submitting a challenge with no captcha provider configured returns 503 instead of dereferencing a nil verifier.
- **remote-config**: The shipped configuration seeds the remote-config defaults.
- **desktop-client**: The desktop `Run` takes a context and has a shutdown path, `DAOStore.Close` releases the store it opened, and a failed constructor or close is reported.
- **desktop-client**: The desktop WebSocket manager reconnects a dropped socket, with a backoff that doubles from 1s up to 30s. The backoff resets only after a session that lasted that long.

### Security

- **static-resources**: `GET /resources/<name>` serves only files inside the resources root, symlinks included. A directory answers 404, the same as a missing file, instead of a listing.
- **authentication**: Verification session ids, username-link handles and FIDO2 ceremony ids are redacted from the access log.
- **secrets-management**: `Destroy` is terminal on the directory and secure-storage credential managers: a setter that races shutdown fails and wipes its own copy.
- **secrets-management**: A configured secret that cannot be opened is no longer treated as unset.
- **secrets-management**: Two comparisons of protected secrets now use `SecureString.Equals` instead of going through `Plaintext()`.
- **secrets-management**: Production validation rejects the development CDN placeholders.

## [0.2.0-alpha] - 2026-08-19

This release contains breaking API changes.

### Added

- **secrets-management**: `pkg/config/secrets` gains `WithBytes`, `NewSecureStringFromBytes` and a fallible `Clone`. `WithBytes` lends the protected bytes to a callback, and `Destroy` waits for readers in flight before it wipes them.
- **secrets-management**: The directory and secure-storage managers, the external credential generator and the credential types gain `Destroy`. The daemon calls it at shutdown and when startup is aborted.
- **secrets-management**: `pkg/directory` and `pkg/securestorage` return a typed `SharedSecretUnavailableError`.

### Changed

- **BREAKING** secrets-management: `secrets.NewSecureString` and `SecureString.Clone` return `(*SecureString, error)`. `Reveal() (string, error)` is added alongside `Plaintext()`.
- **BREAKING** secrets-management: `external.GeneratorConfig.Key`, `DirectoryCredentials.Password`, `StorageCredentials.Password` and `external.Credentials.Password` are `*secrets.SecureString`.
- **BREAKING** secrets-management: `config.StorageService.SharedSecret`, `config.CDSI.SharedSecret` and `config.SVR2.SharedSecret` are `*secrets.SecureString`. The YAML schema does not change, and `kms://` resolution still applies.
- **BREAKING** secrets-management: `DirectoryManager.SetSharedSecret` and `SecureStorageManager.SetSharedSecret` return `error`.
- **dependencies**: go-libsignal moves to v0.1.2-alpha, go-qrdb and its `sdk/go` to v0.7.0-alpha, go-codec to v1.4.0, go-objstore to v0.2.2-alpha and go-quicraft to v0.6.2-alpha.

### Fixed

- **secure-storage**: The storage-auth handler destroys each credential after issuing it, instead of abandoning one protected allocation per request.

### Security

- **secrets-management**: Long-lived HMAC shared secrets and issued bearer credentials live in protected memory instead of the ordinary Go heap, and credentials are assembled and verified in wipeable buffers. This covers the directory, secure-storage, SVR2, CDSI, external-service and TUS secrets.
- **secrets-management**: A secret that cannot be revealed, cloned or protected aborts startup or fails the operation. It never falls back to stub credentials that the peer rejects.
- **secrets-management**: `Clone` distinguishes a secret that is not configured from a failed allocation, so memory pressure cannot downgrade a configured deployment to stub credentials.
- **secrets-management**: Rotating a shared secret can no longer leave HMAC mode without a key or serve stub credentials over a live key. Construction and rotation copy the secret first and validate the copy.
- **secrets-management**: A failed configuration load wipes the secrets it had already sealed, and `Config.Destroy` also wipes `Storage.Postgres.URL`.
- **secrets-management**: The ephemeral signing key used as a development fallback is wiped.
- **dependencies**: go-codec v1.4.0 drops the archived `hamba/avro/v2`, and with it the advisories GO-2026-5046, GO-2026-5047 and GO-2026-5048.

## [0.1.1-alpha] - 2026-08-13

### Added

- **secure-storage**: signald embeds the storage service for contact and settings sync, enabled by default when `storageService.remoteUrl` is empty. The new `storageService` configuration section controls it.
- **secure-storage**: `GET /v1/storage/manifest[/version/{v}]`, `PUT /v1/storage` and `PUT /v1/storage/read` implement the protobuf storage protocol, wire-compatible with libsignal-service-java. Manifest versions are monotonic, and a conflicting write returns 409.
- **profiles**: `GET /v1/profile/{id}/{version}/{credentialRequest}` issues real zkgroup profile-key credentials. A proof or commitment mismatch returns 400.
- **profiles**: Avatar uploads get real AWS SigV4 S3 POST policies signed with the configured CDN credentials. The request returns 503 when no CDN is configured.
- **pluggable-storage**: `store.KVClient.DeleteIfPresent` checks and deletes a key atomically.

### Fixed

- **pluggable-storage**: `KVAccountStore.Create` and `Update` roll back the by-number and by-PNI indexes when a write fails partway.

### Security

- **authentication**: REST and gRPC verify credentials against the addressed device (`uuid.deviceId`) instead of always the primary device. Auth tokens are compared in constant time as salted HKDF-SHA256 digests, with equalised timing on every failure path.
- **account-registration**: Changing a number (`PUT /v2/accounts/number`) requires proof of ownership of the new number, by either a verified session or a matching recovery password, and is restricted to the primary device. It rotates the PNI and stores per-device PNI pre-keys after validating them.
- **prekey-distribution**: One-time pre-keys are consumed atomically, so a pre-key is never handed to two concurrent sessions. Last-resort PQ keys are read without being consumed.
- **profiles**: `PUT /v1/profile` enforces ciphertext lengths: name 81 or 285 bytes, about 156, 282 or 540, aboutEmoji 60, paymentAddress 582 and commitment 97.
- **authentication**: The group-send token HMAC uses length-prefixed framing, which removes field-boundary ambiguity.
