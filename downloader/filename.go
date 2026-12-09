package downloader

import (
	"mime"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

func outputFilename(outputName string, meta *Metadata, extension string) string {
	if outputName == "" {
		outputName = defaultFilename(meta)
	}

	name := sanitizeFilename(outputName)
	if filepath.Ext(name) == "" {
		name += extension
	}
	return name
}

func defaultFilename(meta *Metadata) string {
	if meta.ID != "" {
		return "tiktok_" + meta.ID
	}
	if meta.Title != "" {
		return meta.Title
	}
	return "tiktok"
}

func sanitizeFilename(name string) string {
	name = strings.TrimSpace(name)
	name = strings.NewReplacer(
		"<", "_",
		">", "_",
		":", "_",
		`"`, "_",
		"/", "_",
		`\`, "_",
		"|", "_",
		"?", "_",
		"*", "_",
	).Replace(name)
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.Join(strings.Fields(name), "_")
	name = strings.Trim(name, ". ")
	if name == "" {
		return "tiktok"
	}

	runes := []rune(name)
	if len(runes) > 120 {
		name = string(runes[:120])
	}
	return name
}

func extensionFor(contentType, mediaURL string) string {
	if parsed, err := url.Parse(mediaURL); err == nil {
		if extension := path.Ext(parsed.Path); extension != "" && len(extension) <= 5 {
			return strings.ToLower(extension)
		}
	}

	mediaType, _, err := mime.ParseMediaType(contentType)
	if err == nil {
		switch mediaType {
		case "video/mp4":
			return ".mp4"
		case "video/webm":
			return ".webm"
		case "image/jpeg":
			return ".jpg"
		case "image/png":
			return ".png"
		case "image/webp":
			return ".webp"
		}
	}
	return ".mp4"
}
