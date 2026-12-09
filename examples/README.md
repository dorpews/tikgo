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
