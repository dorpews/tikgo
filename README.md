# tikgo

`tikgo` is a Go downloader for public TikTok videos and image posts. It provides a CLI and a reusable library.

This project is independent. The idea of downloading TikTok media in Go was compared with the npm package `@tobyg74/tiktok-api-dl`, but this repository does not import or copy TypeScript/JavaScript code from that project.

## How it works

1. Validates that the URL belongs to a TikTok domain.
2. Downloads the public page with browser headers.
3. Searches the HTML/JSON response for a direct video or image URL.
4. If the page does not expose a media URL (for example when TikTok serves a WAF challenge page), falls back to the third-party [tikwm](https://www.tikwm.com/) API.
5. Downloads the media with `User-Agent` and `Referer`, using a temporary `.part` file, retries, and atomic replacement of the final file.

The tikwm fallback prefers the HD URL, then the regular no-watermark URL, and only uses the watermarked URL as a last resort. You can disable it with `-no-fallback` (CLI) or `Options.DisableFallback` (library).

This is not an official TikTok API. There is no login, cookie, search, profile, comments, or internal endpoint support. If TikTok changes the HTML or blocks the request, extraction may stop working.

## Installation

```bash
go install github.com/dorpews/tikgo@latest
```

The binary is placed in `$(go env GOPATH)/bin`. If the `tikgo` command is not found, add that directory to `PATH`.

You can also build from source:

```bash
git clone https://github.com/dorpews/tikgo.git
cd tikgo
go test ./...
go build -o tikgo .
```

## CLI usage

Download a video:

```bash
tikgo "https://www.tiktok.com/@user/video/1234567890123456789"
```

Print metadata without downloading:

```bash
tikgo -info "https://www.tiktok.com/@user/video/1234567890123456789"
```

Choose output directory and filename:

```bash
tikgo -o ~/Downloads -O my-video.mp4 "https://www.tiktok.com/@user/video/1234567890123456789"
```

Download multiple URLs:

```bash
tikgo "URL_1" "URL_2"
```

Options:

- `-o`: output directory. Default: current directory.
- `-O`: output filename. Without an extension, `tikgo` chooses one from the HTTP response.
- `-info`: print JSON with `type`, `id`, `title`, `author`, `source_url`, and `media_url`.
- `-timeout`: timeout per request. Default: `30s`.
- `-retries`: download attempts. Default: `3`.
- `-no-fallback`: disable the tikwm API fallback.
- `-version`: print the version.

## Library usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/dorpews/tikgo/downloader"
)

func main() {
	result, err := downloader.Download(
		context.Background(),
		"https://www.tiktok.com/@user/video/1234567890123456789",
		downloader.Options{
			OutputPath: "downloads",
		},
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("file: %s\n", result.Path)
	fmt.Printf("size: %d bytes\n", result.Size)
}
```

To fetch only the media URL:

```go
metadata, err := downloader.Fetch(context.Background(), tiktokURL, downloader.Options{})
if err != nil {
	log.Fatal(err)
}

fmt.Println(metadata.MediaURL)
```

`downloader.Options` also accepts `OutputName`, `Timeout`, `Retries`, `UserAgent`, `Referer`, a custom `*http.Client`, a `Progress` callback, and `DisableFallback` to turn off the tikwm API fallback.

## Runnable examples

The `examples/` folder contains small programs that use the library:

```bash
go run ./examples/download "https://www.tiktok.com/@user/video/1234567890123456789"
go run ./examples/info "https://www.tiktok.com/@user/video/1234567890123456789"
```

See `examples/README.md` for details.

## Limitations

- Only public pages that TikTok serves without login are supported.
- Image posts use the first direct image URL found on the page.
- Short URLs `vm.tiktok.com` and `vt.tiktok.com` are resolved.
- The tikwm fallback depends on a third-party service that may change, rate limit, or go offline.
- TikTok can change the HTML and break extraction. When that happens and the fallback also fails, `Fetch` returns `ErrMediaNotFound`.
- Download only content that you have permission to save and use.

## Project layout

- `main.go`: CLI entry point.
- `downloader/downloader.go`: package docs, options, and public API (`Fetch`, `Download`).
- `downloader/parse.go`: URL validation and page parsing.
- `downloader/download.go`: page fetch and media download with retries.
- `downloader/filename.go`: filename sanitizing and extension detection.
- `downloader/retry.go`: retry helpers and progress writer.
- `downloader/tikwm.go`: third-party tikwm fallback.
- `examples/`: runnable library examples.
- `test/`: tests that use only the public API.

## Development

```bash
go test ./...
go vet ./...
gofmt -w .
```

## Publish a version

The `module` in `go.mod` must match the GitHub repository.

```bash
git init -b main
git add .
git commit -m "Add tikgo"
git remote add origin git@github.com:dorpews/tikgo.git
git push -u origin main
git tag v0.1.0
git push origin v0.1.0
```

After that, anyone can install it with:

```bash
go install github.com/dorpews/tikgo@latest
```

## License

MIT. Before publishing, confirm that this is the name and license you want to use.
