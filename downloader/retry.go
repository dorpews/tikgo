package downloader

import (
	"context"
	"io"
	"net/http"
	"strings"
	"time"
)

func retryableStatus(status int) bool {
	return status == http.StatusTooManyRequests || status >= 500
}

func readErrorMessage(resp *http.Response) string {
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	message := strings.TrimSpace(string(body))
	if message == "" {
		message = resp.Status
	}
	return message
}

func waitBeforeRetry(ctx context.Context, attempt int) error {
	delay := time.Duration(attempt) * 250 * time.Millisecond
	if delay > 2*time.Second {
		delay = 2 * time.Second
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type progressWriter struct {
	destination io.Writer
	total       int64
	written     int64
	callback    func(written, total int64)
}

func (writer *progressWriter) Write(data []byte) (int, error) {
	written, err := writer.destination.Write(data)
	writer.written += int64(written)
	writer.callback(writer.written, writer.total)
	return written, err
}
