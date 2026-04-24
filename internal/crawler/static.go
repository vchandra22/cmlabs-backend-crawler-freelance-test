package crawler

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

// StaticCrawler interface untuk static HTML fetching
type StaticCrawler interface {
	Fetch(ctx context.Context, url string) (string, error)
}

// HTTPCrawler implementasi StaticCrawler menggunakan net/http
type HTTPCrawler struct {
	client  *http.Client
	timeout time.Duration
}

// NewHTTPCrawler membuat instance HTTPCrawler baru
func NewHTTPCrawler(timeout time.Duration) *HTTPCrawler {
	return &HTTPCrawler{
		client: &http.Client{
			Timeout: timeout,
		},
		timeout: timeout,
	}
}

// Fetch mengambil HTML dari URL menggunakan HTTP GET
func (c *HTTPCrawler) Fetch(ctx context.Context, url string) (string, error) {
	// Buat HTTP request dengan context
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return "", fmt.Errorf("gagal membuat request: %w", err)
	}

	// Set header user agent yang layak
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; CrawlerBot/1.0)")
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")

	// Kirim request
	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("gagal fetch URL: %w", err)
	}
	defer resp.Body.Close()

	// Cek status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status code tidak OK: %d", resp.StatusCode)
	}

	// Baca response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("gagal membaca response body: %w", err)
	}

	return string(body), nil
}
