# Desktop client: engineering

> **Status: NORMATIVE** · Scope: `pkg/desktop`, `pkg/daostore`, the client store in `sdk/go`, and the mode choice in `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

## Build tag

The `desktop` tag gates every file in `pkg/desktop/` and `cmd/signal/gui_desktop.go`. `pkg/desktop/bindings/fido2.go` also needs the `fido2` tag. Without `desktop`, `cmd/signal/gui_nodesktop.go` is built, and GUI mode fails with `GUI mode not available. Build with -tags desktop.`

| Target | Result |
|---|---|
| `make build-cli` | `build/bin/signal`. `WITH_DESKTOP` defaults to `1`, so the `desktop` tag is included. |
| `make build-desktop` | `build/bin/signal-desktop`, with tags `fido2,desktop,codec_json`, plus `qrdb_fts` when `WITH_FTS=1` (the default) |
| `make build-all` | frontend, then `signald` and `signal` |
| `make dev-web` | Vite dev server and signald together |
| `make dev-desktop` | `wails dev`. Needs a Wails project, which this repository does not contain. |
| `make test-desktop` | tests in `./pkg/desktop/...` |
| `make coverage-desktop` | coverage of the same packages |

## Mode choice

`cmd/signal/main.go` chooses in this order:

1. CLI mode, if `--no-gui`, `--help` or `-h` is present, or a subcommand is present without `--gui`.
2. GUI mode, if `--gui` is present, or if there is no subcommand and a display exists. On Linux a display exists when `DISPLAY` or `WAYLAND_DISPLAY` is set. On macOS and Windows it always exists.
3. Otherwise CLI mode, which prints the help.

A value after `--ca-cert` counts as a subcommand, because step 1 does not know that flag.

GUI mode calls `desktop.Run(serverURL, dataDir)` with the values of `--server` and `--config`. It reads no other global flag, and it reads a value only after a space: `--server URL`, not `--server=URL`.

## Exported surface of `pkg/desktop`

| Symbol | Contract |
|---|---|
| `Run(serverURL, dataDir)` | `RunContext` with a context that never ends |
| `RunContext(ctx, serverURL, dataDir)` | Creates the data directory (mode `0700`) and the app, waits for `ctx`, then closes the client and its store. An empty `serverURL` becomes `https://localhost:8081`; an empty `dataDir` becomes `~/.config/signal`. |
| `NewApp(cfg)` | Creates the SDK client and keeps the DAO factory when the store is a `DAOStore` |
| `App.Startup`, `App.Shutdown` | Wails lifecycle hooks. `Shutdown` drops the close error; use `Close` to get it. |
| `App.Close` | Closes the client and its store |
| `App.IsRegistered`, `WhoAmI`, `Register`, `CreateVerificationSession`, `RequestVerificationCode`, `SubmitVerificationCode`, `SendMessage`, `GetConversations` | Methods meant for the frontend |

## Subpackages

No binary constructs these packages. `calling` and `ws` use `events`; otherwise only tests use them.

| Package | Purpose |
|---|---|
| `bindings` | Methods meant for the frontend, grouped by feature: contacts, conversations, devices, FIDO2, groups, messaging, profiles, reactions, safety numbers, settings |
| `calling` | In-memory state of one active call. `StartCall`, `AcceptCall` and `EndCall` change local state only. `RelayOffer` emits an event on the in-process bus. `RelayAnswer` and `RelayICECandidate` do nothing. |
| `events` | In-process event bus. `Bus.Emit` calls the emitter, then each subscriber. `WailsEmitter` and `NoopEmitter` discard events. |
| `jobs` | Job queue on `JobEntity`. Polls every 2 seconds. A job gets at most 3 attempts. |
| `media` | Database records for attachments and stickers, and local file paths. It transfers and encrypts nothing. |
| `ws` | Keeps a WebSocket to the server open. After a failure it waits 1 second, doubling to at most 30 seconds. A session that lasts 30 seconds resets the delay. |

## Local database

`sdk/go.NewClient` opens `NewDefaultDAOStore(cfg.DataDir)` unless the caller sets `ClientConfig.Store`.

```
sdk/go.Client -> sdk/go.DAOStore -> pkg/daostore.Factory -> go-qrdb KVStore on PebbleDB -> <data-dir>/pebble/
```

`daostore.Factory` holds 15 DAOs, one per entity in `pkg/daostore/entities/`:

| DAO | Entity |
|---|---|
| `Messages` | `MessageEntity` |
| `Conversations` | `ConversationEntity` |
| `Contacts` | `ContactEntity` |
| `Groups` | `GroupEntity` |
| `Reactions` | `ReactionEntity` |
| `Attachments` | `AttachmentEntity` |
| `Stickers`, `StickerPacks` | `StickerEntity`, `StickerPackEntity` |
| `Jobs` | `JobEntity` |
| `Sessions`, `PreKeys`, `SignedPreKeys`, `IdentityKeys`, `SenderKeys` | `CryptoSessionEntity`, `PreKeyEntity`, `SignedPreKeyEntity`, `IdentityKeyEntity`, `SenderKeyEntity` |
| `Settings` | `SettingEntity` |

The client keeps protocol state in these five DAOs only when the caller sets `ClientConfig.CryptoStores`. The `signal` binary does not set it. `Client.ListIdentities` and `Client.TrustIdentity` always read `IdentityKeys`, so they see no identity that is kept in the default file stores.

Fields tagged `index:"true"`, `index:"unique"` or `index:"unique,sparse"` get secondary indexes. Four entities also have compound indexes:

| Entity | Compound index |
|---|---|
| `MessageEntity` | `ConversationID` + `Timestamp`; `ConversationID` + `IsRead` |
| `ReactionEntity` | unique `MessageID` + `AuthorUUID` |
| `StickerEntity` | `PackID` + `StickerID` |
| `JobEntity` | `QueueType` + `Status` + `NextRunAt` |

## Invariants

- `NewDAOStore` panics if `StickerPackEntity.PackID` has no `index:"true"` tag, because the update and delete of a sticker pack depend on that index.
- `RunContext` always closes the store. It returns the close error only if no earlier error exists.
- `ws.Manager` has at most one live connection loop. A second `Start` cancels the first loop.

## Errors

`RunContext` wraps each failure as an internal error with one of these prefixes: `desktop: get home dir`, `desktop: create data dir`, `desktop: create app`, `desktop: close app`. The binary prints `GUI error: ...` to stderr and exits with code 1. A binary without the `desktop` tag prints two lines without that prefix and also exits with code 1.

The errors of the SDK are in [api.md](api.md#errors).

## Observability

The binary logs in text form to stderr at level info. The client exports no metrics.

## Tests

- `pkg/desktop/app_test.go` and one test file per source file in the subpackages.
- `sdk/go/store_dao_test.go` and `sdk/go/store_dao_index_test.go` for the local database.
- `frontend/src/sdk/factory.test.ts` and `frontend/src/sdk/WebAdapter.test.ts` for the adapters.
