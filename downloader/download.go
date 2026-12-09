package downloader

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func fetchPage(ctx context.Context, client *http.Client, rawURL, userAgent, referer string) (string, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Referer", referer)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := client.Do(req)
	if err != nil {
		return "", nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", nil, fmt.Errorf("TikTok returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxPageBytes))
	if err != nil {
		return "", nil, err
	}

	pageURL := rawURL
	if resp.Request != nil && resp.Request.URL != nil {
		pageURL = resp.Request.URL.String()
	}
	return pageURL, body, nil
}

func downloadMedia(ctx context.Context, meta *Metadata, opts Options, client *http.Client, userAgent, referer string) (*Result, error) {
	outputPath := opts.outputPath()
	if err := os.MkdirAll(outputPath, 0o755); err != nil {
		return nil, err
	}

	retries := opts.retries()
	var lastErr error

	for attempt := 1; attempt <= retries; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, meta.MediaURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", userAgent)
		req.Header.Set("Referer", referer)
		req.Header.Set("Accept", "*/*")

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			if attempt == retries || ctx.Err() != nil {
				return nil, lastErr
			}
			if err := waitBeforeRetry(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}

		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			message := readErrorMessage(resp)
			resp.Body.Close()
			lastErr = fmt.Errorf("TikTok returned HTTP %d: %s", resp.StatusCode, message)
			if !retryableStatus(resp.StatusCode) || attempt == retries {
				return nil, lastErr
			}
			if err := waitBeforeRetry(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}

		extension := extensionFor(resp.Header.Get("Content-Type"), meta.MediaURL)
		finalPath := filepath.Join(outputPath, outputFilename(opts.OutputName, meta, extension))
		tempPath := finalPath + ".part"

		file, err := os.OpenFile(tempPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
		if err != nil {
			resp.Body.Close()
			return nil, err
		}

		writer := io.Writer(file)
		if opts.Progress != nil {
			writer = &progressWriter{
				destination: file,
				total:       resp.ContentLength,
				callback:    opts.Progress,
			}
		}

		written, copyErr := io.Copy(writer, resp.Body)
		closeErr := file.Close()
		resp.Body.Close()

		if copyErr != nil || closeErr != nil {
			os.Remove(tempPath)
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			if copyErr != nil {
				lastErr = copyErr
			} else {
				lastErr = closeErr
			}
			if attempt == retries {
				return nil, lastErr
			}
			if err := waitBeforeRetry(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}

		if err := replaceFile(tempPath, finalPath); err != nil {
			return nil, err
		}

		return &Result{
			Metadata: *meta,
			Path:     finalPath,
			Size:     written,
		}, nil
	}

	if lastErr == nil {
		lastErr = errors.New("download failed")
	}
	return nil, lastErr
}

func replaceFile(tempPath, finalPath string) error {
	if _, err := os.Stat(finalPath); err == nil {
		if err := os.Remove(finalPath); err != nil {
			return err
		}
	}
	return os.Rename(tempPath, finalPath)
}
