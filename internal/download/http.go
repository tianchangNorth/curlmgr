package download

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

const DefaultMaxDownloadBytes int64 = 512 * 1024 * 1024

var DefaultHTTPClient = &http.Client{Timeout: 10 * time.Minute}

func File(url, destPath string) error {
	return FileWithClient(DefaultHTTPClient, url, destPath, DefaultMaxDownloadBytes)
}

func FileWithClient(client *http.Client, url, destPath string, maxBytes int64) error {
	if client == nil {
		client = DefaultHTTPClient
	}
	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return fmt.Errorf("create cache dir: %w", err)
	}
	resp, err := client.Get(url) // #nosec G107
	if err != nil {
		return fmt.Errorf("download file: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}
	tmp := destPath + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	var reader io.Reader = resp.Body
	if maxBytes > 0 {
		reader = io.LimitReader(resp.Body, maxBytes+1)
	}
	written, err := io.Copy(f, reader)
	if err != nil {
		f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("write download file: %w", err)
	}
	if maxBytes > 0 && written > maxBytes {
		f.Close()
		_ = os.Remove(tmp)
		return fmt.Errorf("download exceeds max size: %d bytes", maxBytes)
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("close temp file: %w", err)
	}
	if err := os.Rename(tmp, destPath); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("move temp file: %w", err)
	}
	return nil
}
