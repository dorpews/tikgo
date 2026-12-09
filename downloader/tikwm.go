package downloader

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// tikwmEndpoint is a third-party API used as a fallback when the TikTok page
// does not expose a direct media URL (for example when a WAF challenge page
// is served instead of the real HTML).
const tikwmEndpoint = "https://www.tikwm.com/api/"

// tikwmReferer is sent with every tikwm request.
const tikwmReferer = "https://www.tikwm.com/"

type tikwmResponse struct {
	Code int        `json:"code"`
	Msg  string     `json:"msg"`
	Data *tikwmData `json:"data"`
}

type tikwmData struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Play   string   `json:"play"`
	HD     string   `json:"hd"`
	WM     string   `json:"wm"`
	Images []string `json:"images"`
	Author *struct {
		UniqueID string `json:"unique_id"`
		Nickname string `json:"nickname"`
	} `json:"author"`
}

// fetchTikWM resolves a TikTok URL through the tikwm API. It is only used as
// a fallback after the normal page extraction fails.
func fetchTikWM(ctx context.Context, client *http.Client, rawURL, userAgent string) (*Metadata, error) {
	endpoint, err := url.Parse(tikwmEndpoint)
	if err != nil {
		return nil, err
	}
	query := endpoint.Query()
	query.Set("url", rawURL)
	query.Set("hd", "1")
	endpoint.RawQuery = query.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", tikwmReferer)
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("tikwm returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		return nil, err
	}

	var payload tikwmResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("tikwm returned invalid JSON: %w", err)
	}
	if payload.Code != 0 || payload.Data == nil {
		message := strings.TrimSpace(payload.Msg)
		if message == "" {
			message = "empty response"
		}
		return nil, fmt.Errorf("tikwm: %s", message)
	}

	return parseTikWM(rawURL, payload.Data), nil
}

func parseTikWM(rawURL string, data *tikwmData) *Metadata {
	meta := &Metadata{
		Type:      TypeVideo,
		ID:        strings.TrimSpace(data.ID),
		Title:     strings.TrimSpace(data.Title),
		SourceURL: rawURL,
	}
	if data.Author != nil {
		meta.Author = strings.TrimSpace(data.Author.UniqueID)
		if meta.Author == "" {
			meta.Author = strings.TrimSpace(data.Author.Nickname)
		}
	}

	if len(data.Images) > 0 {
		meta.Type = TypeImage
		meta.MediaURL = absoluteTikWMURL(data.Images[0])
	} else {
		// Prefer HD, then the regular no-watermark URL, and only fall back to
		// the watermarked one when nothing else is available.
		for _, candidate := range []string{data.HD, data.Play, data.WM} {
			if mediaURL := absoluteTikWMURL(candidate); isDirectURL(mediaURL) {
				meta.MediaURL = mediaURL
				break
			}
		}
	}
	return meta
}

func absoluteTikWMURL(raw string) string {
	raw = strings.TrimSpace(raw)
	switch {
	case raw == "":
		return ""
	case strings.HasPrefix(raw, "//"):
		return "https:" + raw
	case strings.HasPrefix(raw, "/"):
		return "https://www.tikwm.com" + raw
	default:
		return raw
	}
}
