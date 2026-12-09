# Examples

These examples use the `github.com/dorpews/tikgo/downloader` library.

## Download a video

```bash
go run ./examples/download "https://www.tiktok.com/@user/video/1234567890123456789"
```

The file is saved in the current directory. To change the folder, edit `OutputPath` in `examples/download/main.go`.

## Fetch metadata

```bash
go run ./examples/info "https://www.tiktok.com/@user/video/1234567890123456789"
```

The output is JSON with:

- `type`: `video` or `image`
- `id`: post ID when found
- `title`: page title/description
- `author`: user found on the page
- `source_url`: final URL after redirects
- `media_url`: direct URL found

## Sample run

Real output from a short link (`vt.tiktok.com` is resolved automatically):

```bash
$ tikgo -o ~/storage/downloads "https://vt.tiktok.com/ZSG1tsmEo/"
downloaded: /data/data/com.termux/files/home/storage/downloads/tiktok_7692420884451347718.mp4 (526296 bytes)
```

The saved file is an H.264 MP4, 768x576, 15.6 seconds, 514 KB. Frame extracted from it:

![Frame from the downloaded video](assets/cover.jpg)

The file itself is committed next to this README: [tiktok_7692420884451347718.mp4](assets/tiktok_7692420884451347718.mp4).

`-info` on the same URL returns:

```json
{
  "type": "video",
  "id": "7692420884451347718",
  "title": "Initial D #initiald #ae86 #anime #takumifujiwara #edits",
  "author": "enzoedits812",
  "source_url": "https://vt.tiktok.com/ZSG1tsmEo/",
  "media_url": "https://v16m.tiktokcdn-us.com/976d4f63534f37c91df18c373da9af75/...signed URL that expires..."
}
```

`media_url` in the real output is a long signed CDN URL that stops working after a while. The downloaded file does not depend on it.
