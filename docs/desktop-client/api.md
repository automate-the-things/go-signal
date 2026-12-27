# Desktop client: Go SDK reference

> **Status: NORMATIVE** · Scope: exported API of `sdk/go` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

The SDK is package `signal`, import path `github.com/jeremyhahn/go-signal/sdk/go`. It is a client for one account on one server.

| Transport | Status |
|---|---|
| Embedded Go | This page. The client calls the REST API of the server. |
| REST, gRPC | Not part of the SDK. The API page of each feature documents the server routes. |
| QUIC, MCP, Unix socket | missing |

## Example

The program registers an account, sends one message and prints the pending messages.

```go
package main

import (
	"context"
	"fmt"
	"log"

	signal "github.com/jeremyhahn/go-signal/sdk/go"
)

func run(ctx context.Context) error {
	client, err := signal.NewClient(signal.ClientConfig{
		ServerURL: "https://signal.example.com:8081",
		DataDir:   "./signal-data",
	})
	if err != nil {
		return err
	}
	defer func() { _ = client.Close() }()

	const number = "+15555550100"
	session, err := client.CreateVerificationSession(ctx, number)
	if err != nil {
		return err
	}
	if _, err := client.RequestVerificationCode(ctx, session.ID); err != nil {
		return err
	}

	var code string
	fmt.Print("Code: ")
	if _, err := fmt.Scanln(&code); err != nil {
		return err
	}
	verified, err := client.SubmitVerificationCode(ctx, session.ID, code)
	if err != nil {
		return err
	}
	if !verified.Verified {
		return fmt.Errorf("the server did not accept the code")
	}
	account, err := client.Register(ctx, number, session.ID)
	if err != nil {
		return err
	}
	fmt.Println("registered", account.UUID)

	sent, err := client.Send(ctx, "00000000-0000-4000-8000-000000000001", "Hello", nil)
	if err != nil {
		return err
	}
	fmt.Println("sent", sent.Timestamp)

	messages, err := client.Receive(ctx, nil)
	if err != nil {
		return err
	}
	for _, m := range messages {
		fmt.Println(m.Source, m.Body)
	}
	return nil
}

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

## Client

| Function | Contract |
|---|---|
| `NewClient(cfg ClientConfig) (*Client, error)` | Opens the local store and loads saved credentials. It does not contact the server. |
| `(*Client) Close() error` | Wipes `Password` and `CACert` and closes the store, also a store that the caller supplied |
| `(*Client) Config() ClientConfig` | The configuration in use |
| `NewSecurePassword(password string) (*secrets.SecureString, error)` | Makes the value for `Password`. An empty password is an error. |

A request fails after 30 seconds, or earlier when its context ends. TLS 1.2 is the minimum version.

### ClientConfig

| Field | Type | Default | Meaning |
|---|---|---|---|
| `ServerURL` | `string` | none, required | Base URL of the server |
| `DataDir` | `string` | none, required | Directory for local data |
| `CACert` | `*secrets.SecureString` | system roots | PEM certificates that replace the system roots |
| `Account` | `string` | saved credentials | Phone number of the account |
| `Password` | `*secrets.SecureString` | saved credentials | Password of the account |
| `DeviceID` | `uint32` | saved credentials | Device number; 1 is the primary device |
| `UserAgent` | `string` | `signal-go-sdk/0.1` | `User-Agent` header |
| `Store` | `Store` | `NewDefaultDAOStore(DataDir)` | Store for application data |
| `CryptoStores` | `*CryptoStoreConfig` | [built-in stores](architecture.md#local-data) | Stores for protocol state: `SessionStore`, `PreKeyStore`, `SignedPreKeyStore`, `IdentityStore`, `SenderKeyStore` |
| `OnMessage`, `OnTyping`, `OnReceipt`, `OnError` | functions | nil | Not implemented: never called |
| `Verbose` | `bool` | `false` | Not implemented: no effect |

`ClientConfig.Destroy` wipes `Password` and `CACert`. `Close` calls it.

## Methods

Every method is on `*Client`. "ctx" is a `context.Context`. A method that is marked "not implemented" exists, but does not do its work.

### Accounts

| Method | Result |
|---|---|
| `CreateVerificationSession(ctx, number)` | `*VerificationSession`: `ID`, `AllowedToRequestCode`, `Verified` |
| `RequestVerificationCode(ctx, sessionID)` | `*VerificationSession`. The server sends the code. |
| `SubmitVerificationCode(ctx, sessionID, code)` | `*VerificationSession`. Check `Verified`. |
| `Register(ctx, number, sessionID)` | `*RegistrationResult`: `UUID`, `PNI`, `StorageCapable`. Saves the credentials for device 1. |
| `Verify(ctx, number, code)` | `*RegistrationResult`. Creates a new session, requests a new code, submits `code` and registers. It fits only a server whose code is known in advance. |
| `WhoAmI(ctx)` | `*Account`: `Number`, `UUID`, `PNI`. `DeviceID` is always 0, because the server does not send it. |
| `ListAccounts()` | `[]Account` with the stored account, or nil without credentials |
| `Unregister(ctx)` | Deletes the account on the server. Local data stays. |
| `DeleteLocalData()` | Closes the store and deletes `DataDir`. The client cannot be used after it. |
| `SetPin(ctx, pin)`, `RemovePin(ctx)` | Sets or removes the registration lock |
| `SetPhoneNumberDiscoverability(ctx, discoverable)` | Sets whether others can find the account by number |
| `ReplenishPreKeys(ctx)` | Uploads 100 one-time pre-keys when the server has fewer than 10 |
| `SubmitChallenge(ctx, token, captcha)` | Answers a rate limit challenge |
| `UpdateAccountSettings(ctx, settings)` | Sends `settings`, a `map[string]any`, as the account attributes. The server also resets `fetchesMessages` and `capabilities` when the map leaves them out. |
| `UpdateConfiguration(ctx, AccountConfiguration)` | Not implemented: the server does not store `ReadReceipts`, `TypingIndicators` or `LinkPreviews`, and the call resets the same two attributes |

### Messages

`recipient` is an account UUID. The client addresses device 1 only. Timestamps are Unix milliseconds.

| Method | Result |
|---|---|
| `Send(ctx, recipient, message, *SendOptions)` | `*SendResult`: `Timestamp`, `NeedsSync`. Saves the message in the local store. |
| `Receive(ctx, *ReceiveOptions)` | `[]ReceivedMessage`. Fetches the pending messages once, saves them in the local store and deletes them on the server. It does not wait. |
| `SendReaction(ctx, recipient, Reaction)` | Sends `Emoji` for the message of `Author` at `Timestamp`; `Remove` takes it back |
| `SendReceipt(ctx, recipient, receiptType, timestamps)` | Sends a receipt for the messages in `timestamps`, an `[]int64` |
| `SendTyping(ctx, recipient, stop)` | Sends a typing indicator |
| `RemoteDelete(ctx, recipient, targetTimestamp)` | Asks the recipient to delete a message |
| `SendContacts(ctx)` | Sends the stored contacts to device 1 of the own account |
| `ConnectWebSocketSession(ctx, handler)` | Opens a WebSocket and returns a channel that closes when the session ends. Message delivery is not implemented: the handler gets no message content. Use `Receive`. |
| `ConnectWebSocket(ctx, handler)` | The same without the channel |
| `ReceiveWebSocket(ctx, timeout)` | Not implemented over WebSocket: calls `Receive` once and ignores `timeout` |

`ReceivedMessage` has `Type`, `Timestamp`, `Source`, `SourceDevice`, `Content` (base64, as delivered), `Body` (the text, empty when the client cannot read the content), `ServerTimestamp`, `GUID` and `Urgent`.

`SendOptions` is not implemented. `GroupID` only labels the locally saved copy; the message still goes to `recipient`. The other fields have no effect: `Attachments`, `NoteToSelf`, `EndSession`, `QuoteTimestamp`, `QuoteAuthor`, `QuoteMessage`, `PreviewURL`, `PreviewTitle` and `EditTimestamp`. `ReceiveOptions` is not implemented either: `Timeout`, `IgnoreAttachments`, `IgnoreStories` and `SendReadReceipts` have no effect. Pass nil for both.

### Profiles, devices and identities

| Method | Result |
|---|---|
| `GetProfile(ctx, uuid)` | `*Profile`. `About` and `AboutEmoji` hold the base64 text that the server stores. The name fields stay empty. |
| `UpdateProfile(ctx, Profile)` | Not implemented: the server rejects the request |
| `ListDevices(ctx)` | Not implemented: the client cannot read the server's answer and returns an error |
| `RemoveDevice(ctx, deviceID)` | Unlinks a device |
| `AddDevice(ctx, uri)` | Not implemented: the server rejects the request |
| `ListIdentities(ctx)` | `[]Identity` from the local `DAOStore`: `UUID` (the protocol address), `Fingerprint`, `TrustLevel`. Nil with another store. |
| `TrustIdentity(ctx, number)` | Marks the identity with the address `number` + `.1` as verified in the local `DAOStore`. An error with another store. |

### Contacts and groups

These methods use the local store only.

| Method | Result |
|---|---|
| `ListContacts(ctx)` | `[]Contact` |
| `UpdateContact(ctx, Contact)`, `RemoveContact(ctx, number)` | Saves or deletes a contact |
| `Block(ctx, identifier)`, `Unblock(ctx, identifier)` | Changes the `Blocked` mark of the contact with this number or UUID. The limits are in [the contact verbs](../contact-discovery/cli.md). |
| `ListGroups(ctx)` | `[]Group` |
| `CreateGroup(ctx, CreateGroupOptions)` | `*Group` without an ID. It creates nothing on the server. `Expiration` has no effect and `DAOStore` does not keep `Members`. |
| `UpdateGroup(ctx, groupID, CreateGroupOptions)` | `*Group`. Changes `Name` and `Description` when they are not empty. |
| `QuitGroup(ctx, groupID)` | Not implemented: returns nil and changes nothing |
| `JoinGroup(ctx, uri)` | Not implemented: saves a placeholder and joins nothing |

### Stickers

| Method | Result |
|---|---|
| `UploadStickerPack(ctx, path)` | `*StickerPackUpload`: `PackID`, `PackKey`, `URL`. Encrypts a directory, `manifest.json` or `.zip` with a new key and uploads it. The caller must keep the key. |
| `GetSticker(ctx, packID, id, packKey)` | `[]byte`, the decrypted sticker. A negative `id` means the manifest. `packKey` is 32 bytes. |
| `ListStickerPacks()`, `SaveStickerPack(*InstalledStickerPack)`, `DeleteStickerPack(packID)` | Read and change the local registry |

`StickerPath(packID, id)` is a function. It returns the server path of a sticker.

### FIDO2

The server must be built with the `fido2` tag.

| Method | Result |
|---|---|
| `FIDO2Capabilities(ctx)` | `map[string]any`, the settings of the server |
| `FIDO2ListCredentials(ctx)` | `[]FIDO2Credential` |
| `FIDO2DeleteCredential(ctx, credentialID)`, `FIDO2RenameCredential(ctx, credentialID, name)` | Deletes or renames a key |
| `FIDO2RegisterKey(ctx, username)` | `map[string]any`. Starts a session on the server only. |
| `FIDO2FinishRegistration`, `FIDO2BeginLogin`, `FIDO2FinishLogin` | Not implemented: the server has no such routes |

## Stores

`Store` is the interface for application data. A caller can supply its own implementation.

| Group | Methods |
|---|---|
| Credentials | `GetCredentials`, `SaveCredentials` |
| Contacts | `GetContacts`, `SaveContact`, `DeleteContact` |
| Messages | `GetMessages`, `SaveMessage` |
| Groups | `GetGroups`, `SaveGroup` |
| Sticker packs | `GetStickerPacks`, `SaveStickerPack`, `DeleteStickerPack` |
| Lifetime | `Close` |

| Constructor | Store |
|---|---|
| `NewDefaultDAOStore(dataDir)` | Embedded database in `dataDir`. One process at a time can open it. |
| `NewDAOStore(factory)` | The same store on a `*daostore.Factory` of the caller. `Close` leaves the factory open. |
| `NewFileStore(rootDir)` | JSON files, mode `0600`, in a directory with mode `0700` |

`NewDAOSessionStore`, `NewDAOPreKeyStore`, `NewDAOSignedPreKeyStore`, `NewDAOIdentityKeyStore` and `NewDAOSenderKeyStore` make database-backed values for `CryptoStoreConfig`. [engineering.md](engineering.md) describes the database.

## Errors

Most methods wrap the cause, so use `errors.As`. The target is `*APIError`, or `*SignalError` from `github.com/jeremyhahn/go-signal/pkg/errors`, whose `Code` has one of the `Err...` values below. An outer error can have the code `ErrInternal` around a more exact one; follow `Unwrap` to reach it.

| Error | When |
|---|---|
| `*APIError` | The server answered with status 400 or higher. `StatusCode` is the status and `Message` is the response body. |
| `ErrInvalidArgument` | A required setting or argument is missing or malformed, or `TrustIdentity` runs without a `DAOStore` |
| `ErrUnavailable` | The server cannot be reached |
| `ErrUnauthenticated` | The session is not verified, or no credentials are stored |
| `ErrNotFound` | The local group or identity does not exist |
| `ErrInternal` | Any other failure |
| `*NotRegisteredError` | `SendContacts` without stored credentials |
| `*SessionError` | Never returned |
