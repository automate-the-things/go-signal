# Stickers API

> **Status: NORMATIVE** · Scope: go-signal · Last verified: 2026-12-23
> Conflicts with this document are defects. Fix them here first.

Errors are JSON, `{"error": "..."}`. "Basic" means the account's Basic credentials. A body over 256 KB returns `413`. A rate-limited route returns `429` with `Retry-After`.

## Transports

| Transport | Status |
|---|---|
| REST | implemented |
| gRPC | missing |
| QUIC | missing |
| MCP | missing |
| Unix socket | missing |
| Embedded Go | `UploadStickerPack`, `GetSticker`, `ListStickerPacks`, `SaveStickerPack`, `DeleteStickerPack` (`sdk/go/stickers.go`) |

## REST routes

| Route | Success | Errors |
|---|---|---|
| `GET /v1/sticker/pack/form/{count}` | `200` | `400`, `401`, `500` |

### GET /v1/sticker/pack/form/{count}

Takes Basic. `count` is the number of stickers, 1 to 201. The route creates a pack ID and returns one upload form for the manifest and one for each sticker.

```json
{
  "packId": "<id>",
  "manifest": {"id": -1, "key": "stickers/<packId>/manifest.proto"},
  "stickers": [{"id": 0, "key": "stickers/<packId>/full/0"}]
}
```

Every form also carries the fields of one of two upload methods:

| Method | When | Fields |
|---|---|---|
| S3 signed POST | `cdn.region`, `cdn.bucket`, `cdn.accessKey` and `cdn.secretKey` are all set | `acl`, `algorithm`, `date`, `policy`, `signature`, `credential`, `bucketEndpoint` |
| Built-in CDN | otherwise | `location` (`/cdn3/<key>`) |

The S3 policy limits the manifest to 10 KiB and each sticker to 300 KiB.

The server keeps pack metadata in memory only, and no route returns it. Clients fetch pack content from the CDN. The built-in CDN stores files only when `attachments.storageDir` is set. Without it an upload still returns `200`, but the content is discarded and a download returns `404`.

## CLI

`signal listStickerPacks`, `uploadStickerPack`, `addStickerPack` and `getSticker`.
