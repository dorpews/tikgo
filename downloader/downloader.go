// Package downloader fetches public TikTok pages and saves the direct media
// URL exposed by the page.
package downloader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"time"
)

const (
	// DefaultUserAgent is used when Options.UserAgent is empty.
	DefaultUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	// DefaultReferer is sent when downloading the media file.
	DefaultReferer = "https://www.tiktok.com/"

	defaultTimeout = 30 * time.Second
	defaultRetries = 3
	maxPageBytes   = 20 << 20
)

var (
	// ErrInvalidURL is returned when the input is not a public TikTok URL.
	ErrInvalidURL = errors.New("invalid TikTok URL")
	// ErrMediaNotFound is returned when the TikTok page does not expose a
	// direct media URL in a format this package understands.
	ErrMediaNotFound = errors.New("direct media URL not found in TikTok page")
)

// Options controls fetching and downloading.
type Options struct {
	OutputPath string
	OutputName string
	Timeout    time.Duration
	Retries    int
	Client     *http.Client
	UserAgent  string
	Referer    string
	Progress   func(written, total int64)

	// DisableFallback skips the third-party tikwm API fallback when the
	// TikTok page does not expose a direct media URL.
	DisableFallback bool
}

// Metadata is the public information extracted from a TikTok page.
type Metadata struct {
	Type      string `json:"type"`
	ID        string `json:"id,omitempty"`
	Title     string `json:"title,omitempty"`
	Author    string `json:"author,omitempty"`
	SourceURL string `json:"source_url"`
	MediaURL  string `json:"media_url"`
}

// Result is a downloaded file.
type Result struct {
	Metadata
	Path string `json:"path"`
	Size int64  `json:"size"`
}

const (
	TypeVideo = "video"
	TypeImage = "image"
)

var (
	titlePatterns = []*regexp.Regexp{
		regexp.MustCompile(`<meta[^>]+property="og:title"[^>]+content="([^"]*)"`),
		regexp.MustCompile(`<meta[^>]+content="([^"]*)"[^>]+property="og:title"`),
		regexp.MustCompile(`<title[^>]*>([^<]+)</title>`),
		regexp.MustCompile(`"desc"\s*:\s*"([^"]*)"`),
	}

	authorPatterns = []*regexp.Regexp{
		regexp.MustCompile(`"unique_id"\s*:\s*"([^"]*)"`),
		regexp.MustCompile(`"author_unique_id"\s*:\s*"([^"]*)"`),
		regexp.MustCompile(`<meta[^>]+name="author"[^>]+content="([^"]*)"`),
		regexp.MustCompile(`"nickname"\s*:\s*"([^"]*)"`),
	}

	idPatterns = []*regexp.Regexp{
		regexp.MustCompile(`/video/(\d+)`),
		regexp.MustCompile(`/photo/(\d+)`),
		regexp.MustCompile(`item_id=(\d+)`),
		regexp.MustCompile(`"aweme_id"\s*:\s*"(\d+)"`),
	}

	videoPatterns = []*regexp.Regexp{
		regexp.MustCompile(`"(?:downloadAddr|playAddr)"\s*:\s*"([^"]+)"`),
		regexp.MustCompile(`"(?:downloadAddr|playAddr)"\s*:\s*\[\s*"([^"]+)"`),
		regexp.MustCompile(`"(?:download_addr|play_addr)"\s*:\s*\{[^{}]*"url_list"\s*:\s*\[\s*"([^"]+)"`),
		regexp.MustCompile(`"(?:videoUrl|videoSrc)"\s*:\s*"([^"]+)"`),
		regexp.MustCompile(`"contentUrl"\s*:\s*"([^"]+)"`),
		regexp.MustCompile(`<meta[^>]+property="og:video(?:secure_url|url)"[^>]+content="([^"]+)"`),
		regexp.MustCompile(`<meta[^>]+content="([^"]+)"[^>]+property="og:video(?:secure_url|url)"`),
	}

	imagePatterns = []*regexp.Regexp{
		regexp.MustCompile(`"display_image"\s*:\s*\{[^{}]*"url_list"\s*:\s*\[\s*"([^"]+)"`),
		regexp.MustCompile(`"origin_cover"\s*:\s*\{[^{}]*"url_list"\s*:\s*\[\s*"([^"]+)"`),
		regexp.MustCompile(`"cover"\s*:\s*\{[^{}]*"url_list"\s*:\s*\[\s*"([^"]+)"`),
		regexp.MustCompile(`<meta[^>]+property="og:image"[^>]+content="([^"]+)"`),
		regexp.MustCompile(`<meta[^>]+content="([^"]+)"[^>]+property="og:image"`),
	}

	imagePostPattern = regexp.MustCompile(`"image_post_info"\s*:\s*\{`)
)

// Fetch resolves a TikTok URL and extracts its direct media URL.
//
// It first tries to read the public TikTok page. When the page does not
// expose a media URL (for example when a WAF challenge is served), it falls
// back to the third-party tikwm API unless Options.DisableFallback is set.
func Fetch(ctx context.Context, rawURL string, opts Options) (*Metadata, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := validateURL(rawURL); err != nil {
		return nil, err
	}

	client, userAgent, referer := opts.runtime()
	ctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()

	pageURL, body, pageErr := fetchPage(ctx, client, rawURL, userAgent, referer)
	if pageErr == nil {
		meta := parsePage(pageURL, body)
		if meta.MediaURL != "" {
			return meta, nil
		}
	}

	if opts.DisableFallback {
		if pageErr != nil {
			return nil, pageErr
		}
		return nil, ErrMediaNotFound
	}

	meta, fallbackErr := fetchTikWM(ctx, client, rawURL, userAgent)
	if fallbackErr != nil {
		if pageErr != nil {
			return nil, fmt.Errorf("%w (tikwm fallback failed: %v)", pageErr, fallbackErr)
		}
		return nil, ErrMediaNotFound
	}
	return meta, nil
}

// Download fetches a TikTok URL and saves the media file.
func Download(ctx context.Context, rawURL string, opts Options) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	meta, err := Fetch(ctx, rawURL, opts)
	if err != nil {
		return nil, err
	}

	client, userAgent, referer := opts.runtime()
	ctx, cancel := context.WithTimeout(ctx, opts.timeout())
	defer cancel()

	return downloadMedia(ctx, meta, opts, client, userAgent, referer)
}

func (opts Options) runtime() (*http.Client, string, string) {
	userAgent := opts.UserAgent
	if userAgent == "" {
		userAgent = DefaultUserAgent
	}

	referer := opts.Referer
	if referer == "" {
		referer = DefaultReferer
	}

	client := opts.Client
	if client == nil {
		client = &http.Client{Timeout: defaultTimeout}
	}

	return client, userAgent, referer
}

func (opts Options) timeout() time.Duration {
	if opts.Timeout > 0 {
		return opts.Timeout
	}
	return defaultTimeout
}

func (opts Options) retries() int {
	if opts.Retries > 0 {
		return opts.Retries
	}
	return defaultRetries
}

func (opts Options) outputPath() string {
	if opts.OutputPath != "" {
		return opts.OutputPath
	}
	return "."
}
