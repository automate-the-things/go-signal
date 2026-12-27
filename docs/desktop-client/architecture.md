# Desktop client: architecture

> **Status: NORMATIVE** · Scope: `sdk/go`, `pkg/daostore`, `pkg/desktop`, `cmd/signal` and `frontend/` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

## Problem

A user needs a Signal client for a self-hosted server. One Go SDK must serve a command line, a desktop window and a browser, so that account and message handling exist once.

## Shape

| Part | Path | State |
|---|---|---|
| Go SDK | `sdk/go` | Used by the command line and by `pkg/desktop`; [api.md](api.md) lists the calls and what is not implemented |
| Local database | `pkg/daostore` | Embedded in the client process |
| Command line | `cmd/signal` | Usable; [cli.md](cli.md) lists the verbs and what is not implemented |
| Desktop shell | `pkg/desktop` | Opens no window; see [Desktop mode](#desktop-mode) |
| Frontend | `frontend/` | React application; no working backend; see [Web mode](#web-mode) |

## Component boundaries

```
cmd/signal ---- CLI mode -----> sdk/go.Client ----> server (HTTPS)
     |                              ^     |
     +-- GUI mode --> pkg/desktop --+     +--> local data directory

frontend/ --> ISignalClient --> WailsAdapter --> Wails bindings (not in this repository)
                            \-> WebAdapter   --> /api/v1/*      (not served by any binary)
```

- In the Go client, `sdk/go.Client` is the only part that talks to the server.
- `sdk/go.Store` is the interface to local application data. `DAOStore` is the default. `FileStore` is a file-based alternative that the caller can supply.
- React components use `ISignalClient` only. `createSignalClient` in `frontend/src/sdk/factory.ts` picks the adapter: `WailsAdapter` when `window.runtime` exists, otherwise `WebAdapter`.
- `cmd/signal` imports `pkg/desktop` only when it is built with the `desktop` tag.

## Local data

All client data is under one data directory, `~/.config/signal` by default.

- **Application data**, such as credentials, messages, contacts and groups, goes to the `Store`. `DAOStore` keeps it in an embedded go-qrdb store on PebbleDB, in `<data-dir>/pebble/`.
- **Protocol state** goes to separate built-in stores. Sessions and the identity keys of contacts are written to files in the data directory. Pre-keys, signed pre-keys and sender keys stay in memory and are lost when the process ends. A caller of the SDK can replace the stores with `ClientConfig.CryptoStores`. The command line and `pkg/desktop` do not.

A data directory holds one account.

## Desktop mode

The desktop window is not implemented. In GUI mode the `signal` binary creates the SDK client and its store, prints two lines to stderr and waits until it is stopped. It never calls `wails.Run`. `go.mod` has no Wails module and the repository has no `wails.json`.

The packages under `pkg/desktop/` (`bindings`, `calling`, `events`, `jobs`, `media`, `ws`) are building blocks for the window. No binary constructs them. [engineering.md](engineering.md) describes them.

## Web mode

signald serves the frontend files when `frontend.enabled` is true. The client API behind them is not wired: `WebAdapter` calls `/api/v1/*` and `/api/v1/events`, and no binary registers those routes. The web client therefore loads but cannot be used. The handlers are described in [the web UI API](../web-ui/api.md).

## Calling

Calling is not implemented end to end.

- The media path is designed for the WebRTC stack of the browser or webview. go-signal has no Go WebRTC dependency.
- The frontend manages the `RTCPeerConnection` in `frontend/src/lib/WebRTCManager.ts` and `frontend/src/hooks/useCallManager.ts`. The user interface is in `frontend/src/components/Calling/`.
- `pkg/desktop/calling.Manager` tracks call state in memory. It has no path to a peer: `RelayAnswer` and `RelayICECandidate` are placeholders.

## Trust boundaries

- **Client to server**: HTTPS with TLS 1.2 or later. `--ca-cert` replaces the system's certificate authorities with the ones in the file. Account credentials go in HTTP Basic authentication, so use an `https://` server URL.
- **Local user**: the data directory is private state of the account. GUI mode creates it with mode `0700`.
- **Process memory**: the `signal` binary keeps secrets in locked memory; see [secure memory lifecycle](../secure-memory-lifecycle/engineering.md).

## What this feature does not do

- It opens no desktop window.
- It provides no working web client.
- It places no calls.
- It supports no more than one account per data directory.
