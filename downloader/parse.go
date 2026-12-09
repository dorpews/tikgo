package downloader

import (
	"encoding/json"
	"html"
	"net/url"
	"strings"
)

func validateURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil || parsed.Host == "" {
		return ErrInvalidURL
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return ErrInvalidURL
	}

	host := strings.ToLower(parsed.Hostname())
	if host != "tiktok.com" && !strings.HasSuffix(host, ".tiktok.com") {
		return ErrInvalidURL
	}
	return nil
}

func parsePage(pageURL string, body []byte) *Metadata {
	meta := &Metadata{
		Type:      detectType(pageURL, body),
		SourceURL: pageURL,
		ID:        extractID(pageURL, body),
		Title:     extractTitle(body),
		Author:    extractAuthor(body),
	}
	meta.MediaURL = extractMediaURL(body, meta.Type)
	return meta
}

func detectType(pageURL string, body []byte) string {
	parsed, err := url.Parse(pageURL)
	if err == nil && strings.Contains(parsed.Path, "/photo/") {
		return TypeImage
	}
	if imagePostPattern.Match(body) {
		return TypeImage
	}
	return TypeVideo
}

func extractID(pageURL string, body []byte) string {
	for _, pattern := range idPatterns {
		if match := pattern.FindSubmatch([]byte(pageURL)); len(match) > 1 {
			return string(match[1])
		}
	}
	for _, pattern := range idPatterns {
		if match := pattern.FindSubmatch(body); len(match) > 1 {
			return string(match[1])
		}
	}
	return ""
}

func extractTitle(body []byte) string {
	for _, pattern := range titlePatterns {
		if match := pattern.FindSubmatch(body); len(match) > 1 {
			title := cleanString(string(match[1]))
			if title != "" {
				return title
			}
		}
	}
	return ""
}

func extractAuthor(body []byte) string {
	for _, pattern := range authorPatterns {
		if match := pattern.FindSubmatch(body); len(match) > 1 {
			author := cleanString(string(match[1]))
			if author != "" {
				return author
			}
		}
	}
	return ""
}

func extractMediaURL(body []byte, mediaType string) string {
	patterns := videoPatterns
	if mediaType == TypeImage {
		patterns = imagePatterns
	}

	for _, pattern := range patterns {
		for _, match := range pattern.FindAllSubmatch(body, -1) {
			if len(match) < 2 {
				continue
			}
			if mediaURL := decodeURL(string(match[1])); isDirectURL(mediaURL) {
				return mediaURL
			}
		}
	}
	return ""
}

func cleanString(raw string) string {
	decoded := decodeJSONString(raw)
	decoded = html.UnescapeString(decoded)
	return strings.TrimSpace(decoded)
}

func decodeURL(raw string) string {
	decoded := cleanString(raw)
	decoded = strings.ReplaceAll(decoded, `\/`, "/")
	decoded = strings.ReplaceAll(decoded, `\u002F`, "/")
	decoded = strings.ReplaceAll(decoded, `\u0026`, "&")
	decoded = strings.ReplaceAll(decoded, `\u003D`, "=")
	decoded = strings.ReplaceAll(decoded, `\u003F`, "?")
	return decoded
}

func decodeJSONString(raw string) string {
	if raw == "" {
		return ""
	}

	var decoded string
	if err := json.Unmarshal([]byte(`"`+raw+`"`), &decoded); err == nil {
		return decoded
	}
	return raw
}

func isDirectURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	return (parsed.Scheme == "http" || parsed.Scheme == "https") && parsed.Host != ""
}
