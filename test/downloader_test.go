package test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dorpews/tikgo/downloader"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (fn roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return fn(req)
}

func htmlResponse(req *http.Request, body string) *http.Response {
	header := make(http.Header)
	header.Set("Content-Type", "text/html")
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
		Request:    req,
	}
}

func mediaResponse(req *http.Request, contentType, body string) *http.Response {
	header := make(http.Header)
	header.Set("Content-Type", contentType)
	return &http.Response{
		StatusCode:    http.StatusOK,
		Header:        header,
		Body:          io.NopCloser(strings.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}

const videoPage = `<html>
<head><meta property="og:title" content="Test &amp; title"/></head>
<body>
<script>{"author":{"unique_id":"tester"},"video":{"downloadAddr":"%s"}}</script>
</body>
</html>`

func clientWith(page string, extra func(req *http.Request) *http.Response) *http.Client {
	return &http.Client{
		Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			if extra != nil {
				if resp := extra(req); resp != nil {
					return resp, nil
				}
			}
			return htmlResponse(req, page), nil
		}),
	}
}

func TestFetchExtractsMetadata(t *testing.T) {
	const mediaURL = "https://www.tiktok.com/media.mp4"
	client := clientWith(fmt.Sprintf(videoPage, mediaURL), nil)

	metadata, err := downloader.Fetch(
		context.Background(),
		"https://www.tiktok.com/@tester/video/99",
		downloader.Options{Client: client},
	)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if metadata.Type != downloader.TypeVideo {
		t.Errorf("Type = %q; want %q", metadata.Type, downloader.TypeVideo)
	}
	if metadata.ID != "99" {
		t.Errorf("ID = %q; want %q", metadata.ID, "99")
	}
	if metadata.Title != "Test & title" {
		t.Errorf("Title = %q; want %q", metadata.Title, "Test & title")
	}
	if metadata.Author != "tester" {
		t.Errorf("Author = %q; want %q", metadata.Author, "tester")
	}
	if metadata.MediaURL != mediaURL {
		t.Errorf("MediaURL = %q; want %q", metadata.MediaURL, mediaURL)
	}
}

func TestFetchRejectsInvalidURL(t *testing.T) {
	invalid := []string{
		"",
		"not a url",
		"https://example.com/video/123",
		"https://tiktok.com.evil.example/video/123",
		"javascript:alert(1)",
	}

	for _, rawURL := range invalid {
		_, err := downloader.Fetch(context.Background(), rawURL, downloader.Options{})
		if !errors.Is(err, downloader.ErrInvalidURL) {
			t.Errorf("Fetch(%q) error = %v; want ErrInvalidURL", rawURL, err)
		}
	}
}

func TestFetchAcceptsShortURLs(t *testing.T) {
	valid := []string{
		"https://www.tiktok.com/@user/video/123",
		"https://vm.tiktok.com/abc",
		"https://vt.tiktok.com/xyz",
		"http://m.tiktok.com/abc",
	}

	for _, rawURL := range valid {
		client := clientWith(fmt.Sprintf(videoPage, "https://www.tiktok.com/media.mp4"), nil)
		_, err := downloader.Fetch(context.Background(), rawURL, downloader.Options{Client: client})
		if errors.Is(err, downloader.ErrInvalidURL) {
			t.Errorf("Fetch(%q) error = %v; want no ErrInvalidURL", rawURL, err)
		}
	}
}

func TestFetchReturnsErrMediaNotFound(t *testing.T) {
	client := clientWith("<html><body>Please wait...</body></html>", nil)

	_, err := downloader.Fetch(
		context.Background(),
		"https://www.tiktok.com/@tester/video/99",
		downloader.Options{Client: client, DisableFallback: true},
	)
	if !errors.Is(err, downloader.ErrMediaNotFound) {
		t.Fatalf("Fetch() error = %v; want ErrMediaNotFound", err)
	}
}

func TestFetchFallsBackToTikWM(t *testing.T) {
	page := "<html><body>Please wait...</body></html>"
	const tikwmBody = `{"code":0,"msg":"success","data":{` +
		`"id":"555","title":"Fallback video",` +
		`"hd":"https://cdn.example.com/hd.mp4","play":"https://cdn.example.com/play.mp4",` +
		`"author":{"unique_id":"tester"}}}`

	client := clientWith(page, func(req *http.Request) *http.Response {
		if req.URL.Host == "www.tikwm.com" {
			header := make(http.Header)
			header.Set("Content-Type", "application/json")
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader(tikwmBody)),
				Request:    req,
			}
		}
		return nil
	})

	metadata, err := downloader.Fetch(
		context.Background(),
		"https://www.tiktok.com/@tester/video/555",
		downloader.Options{Client: client},
	)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if metadata.ID != "555" {
		t.Errorf("ID = %q; want %q", metadata.ID, "555")
	}
	if metadata.Title != "Fallback video" {
		t.Errorf("Title = %q; want %q", metadata.Title, "Fallback video")
	}
	if metadata.Author != "tester" {
		t.Errorf("Author = %q; want %q", metadata.Author, "tester")
	}
	// HD is preferred over the regular play URL.
	if metadata.MediaURL != "https://cdn.example.com/hd.mp4" {
		t.Errorf("MediaURL = %q; want %q", metadata.MediaURL, "https://cdn.example.com/hd.mp4")
	}
}

func TestFetchTikWMFallbackFailureKeepsErrMediaNotFound(t *testing.T) {
	page := "<html><body>Please wait...</body></html>"

	client := clientWith(page, func(req *http.Request) *http.Response {
		if req.URL.Host == "www.tikwm.com" {
			return htmlResponse(req, "not json")
		}
		return nil
	})

	_, err := downloader.Fetch(
		context.Background(),
		"https://www.tiktok.com/@tester/video/99",
		downloader.Options{Client: client},
	)
	if !errors.Is(err, downloader.ErrMediaNotFound) {
		t.Fatalf("Fetch() error = %v; want ErrMediaNotFound", err)
	}
}

func TestFetchDetectsImagePost(t *testing.T) {
	const imageURL = "https://www.tiktok.com/image.jpg"
	page := fmt.Sprintf(`<html>
<head><meta property="og:title" content="Image post"/></head>
<body>
<script>{"image_post_info":{"images":[{"display_image":{"url_list":["%s"]}}]}}</script>
</body>
</html>`, imageURL)

	client := clientWith(page, nil)

	metadata, err := downloader.Fetch(
		context.Background(),
		"https://www.tiktok.com/@tester/photo/99",
		downloader.Options{Client: client},
	)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if metadata.Type != downloader.TypeImage {
		t.Errorf("Type = %q; want %q", metadata.Type, downloader.TypeImage)
	}
	if metadata.MediaURL != imageURL {
		t.Errorf("MediaURL = %q; want %q", metadata.MediaURL, imageURL)
	}
}

func TestDownloadWritesFile(t *testing.T) {
	const mediaURL = "https://www.tiktok.com/media.mp4"
	client := clientWith(fmt.Sprintf(videoPage, mediaURL), func(req *http.Request) *http.Response {
		if req.URL.Path == "/media.mp4" {
			return mediaResponse(req, "video/mp4", "video-bytes")
		}
		return nil
	})

	outputDir := t.TempDir()
	result, err := downloader.Download(
		context.Background(),
		"https://www.tiktok.com/@tester/video/123",
		downloader.Options{
			Client:     client,
			OutputPath: outputDir,
			Retries:    1,
		},
	)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	expectedPath := filepath.Join(outputDir, "tiktok_123.mp4")
	if result.Path != expectedPath {
		t.Errorf("Path = %q; want %q", result.Path, expectedPath)
	}
	if result.Size != int64(len("video-bytes")) {
		t.Errorf("Size = %d; want %d", result.Size, len("video-bytes"))
	}

	content, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(content) != "video-bytes" {
		t.Errorf("file content = %q; want %q", content, "video-bytes")
	}
}

func TestDownloadUsesCustomOutputName(t *testing.T) {
	const mediaURL = "https://www.tiktok.com/media.mp4"
	client := clientWith(fmt.Sprintf(videoPage, mediaURL), func(req *http.Request) *http.Response {
		if req.URL.Path == "/media.mp4" {
			return mediaResponse(req, "video/mp4", "video-bytes")
		}
		return nil
	})

	outputDir := t.TempDir()
	result, err := downloader.Download(
		context.Background(),
		"https://www.tiktok.com/@tester/video/123",
		downloader.Options{
			Client:     client,
			OutputPath: outputDir,
			OutputName: "meu video.mp4",
			Retries:    1,
		},
	)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	expectedPath := filepath.Join(outputDir, "meu_video.mp4")
	if result.Path != expectedPath {
		t.Errorf("Path = %q; want %q", result.Path, expectedPath)
	}
}

func TestDownloadUsesContentTypeExtension(t *testing.T) {
	const mediaURL = "https://www.tiktok.com/media"
	client := clientWith(fmt.Sprintf(videoPage, mediaURL), func(req *http.Request) *http.Response {
		if req.URL.Path == "/media" {
			return mediaResponse(req, "video/webm", "video-bytes")
		}
		return nil
	})

	outputDir := t.TempDir()
	result, err := downloader.Download(
		context.Background(),
		"https://www.tiktok.com/@tester/video/123",
		downloader.Options{
			Client:     client,
			OutputPath: outputDir,
			Retries:    1,
		},
	)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}

	expectedPath := filepath.Join(outputDir, "tiktok_123.webm")
	if result.Path != expectedPath {
		t.Errorf("Path = %q; want %q", result.Path, expectedPath)
	}
}

func TestDownloadRetriesServerErrors(t *testing.T) {
	const mediaURL = "https://www.tiktok.com/media.mp4"

	attempts := 0
	client := clientWith(fmt.Sprintf(videoPage, mediaURL), func(req *http.Request) *http.Response {
		if req.URL.Path != "/media.mp4" {
			return nil
		}

		attempts++
		if attempts == 1 {
			header := make(http.Header)
			return &http.Response{
				StatusCode: http.StatusInternalServerError,
				Header:     header,
				Body:       io.NopCloser(strings.NewReader("temporary")),
				Request:    req,
			}
		}
		return mediaResponse(req, "video/mp4", "video-bytes")
	})

	outputDir := t.TempDir()
	result, err := downloader.Download(
		context.Background(),
		"https://www.tiktok.com/@tester/video/123",
		downloader.Options{
			Client:     client,
			OutputPath: outputDir,
			Retries:    2,
		},
	)
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if attempts != 2 {
		t.Errorf("attempts = %d; want 2", attempts)
	}
	if result.Size != int64(len("video-bytes")) {
		t.Errorf("Size = %d; want %d", result.Size, len("video-bytes"))
	}
}
