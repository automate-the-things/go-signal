# Stickers: command line

> **Status: NORMATIVE** · Scope: sticker verbs of `cmd/signal` · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Global flags, output rules and exit codes are in [the command line reference](../desktop-client/cli.md). Every verb exits with 0 on success and 1 on any error. Examples leave out `--server https://signal.example.com:8081`, which every verb needs.

| Verb | Contacts the server | JSON output |
|---|---|---|
| `listStickerPacks`, `addStickerPack` | no | yes |
| `uploadStickerPack` | yes | yes |
| `getSticker` | yes | no; it writes the raw file |

A share URL has the form `https://signal.art/addstickers/#pack_id=<hex>&pack_key=<hex>`. The pack key decrypts the pack. The server does not have it, so keep the URL.

### listStickerPacks

Prints one pack of the local registry per line, as pack ID, tab, share URL. An empty registry prints `(no installed sticker packs)`. No flags of its own.

```bash
signal listStickerPacks
```

### uploadStickerPack PATH

Encrypts a pack with a new pack key, uploads it and prints the share URL. `PATH` is a directory with a `manifest.json`, the `manifest.json` itself, or a `.zip` file with the same layout. JSON output has `packId`, `packKey` and `url`. The pack is not added to the local registry. No flags of its own.

```bash
signal uploadStickerPack ./my-pack
```

### addStickerPack

Adds a pack to the local registry and prints `installed sticker pack PACK_ID`. It downloads nothing. JSON output has `packId`, `packKey` and `url`.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--uri` | string | empty | Share URL. Required. |

```bash
signal addStickerPack --uri "https://signal.art/addstickers/#pack_id=PACK_ID&pack_key=PACK_KEY"
```

### getSticker

Downloads one sticker, or the manifest of the pack, and decrypts it. It reads only from the built-in CDN of the server, so it cannot fetch a pack that `uploadStickerPack` sent to S3.

| Flag | Type | Default | Meaning |
|---|---|---|---|
| `--pack-id` | string | empty | Pack ID in hex. Required. |
| `--sticker-id` | int | `-1` | Sticker number in the pack. A negative number means the manifest. |
| `--pack-key` | string | empty | Pack key, 64 hex characters. If empty, the local registry supplies it. |
| `--out` | string | empty | Output file, created with mode `0600`. The verb then prints `wrote N bytes to PATH`. If empty, the data goes to stdout. |

```bash
signal getSticker --pack-id PACK_ID --sticker-id 0 --out sticker.webp
```
