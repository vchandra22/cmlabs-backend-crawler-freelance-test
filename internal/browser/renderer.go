package browser

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

// BrowserRenderer interface untuk browser rendering
type BrowserRenderer interface {
	Render(ctx context.Context, url string) (string, error)
}

// ChromeDPRenderer implementasi BrowserRenderer menggunakan chromedp
type ChromeDPRenderer struct {
	timeout time.Duration
}

// NewChromeDPRenderer membuat instance ChromeDPRenderer baru
func NewChromeDPRenderer(timeout time.Duration) *ChromeDPRenderer {
	return &ChromeDPRenderer{
		timeout: timeout,
	}
}

// Render melakukan rendering halaman dengan headless browser
func (r *ChromeDPRenderer) Render(ctx context.Context, url string) (string, error) {
	// Buat context dengan timeout
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	// Buat allocator context untuk Chrome
	allocCtx, allocCancel := chromedp.NewExecAllocator(ctx,
		append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("headless", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-dev-shm-usage", true),
		)...,
	)
	defer allocCancel()

	// Buat browser context
	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	// Variable untuk menyimpan HTML hasil render
	var html string

	// Jalankan browser action
	err := chromedp.Run(browserCtx,
		chromedp.Navigate(url),
		// Tunggu beberapa detik agar JavaScript selesai execute
		chromedp.Sleep(3*time.Second),
		// Tunggu sampai body element ready
		chromedp.WaitReady("body"),
		// Ambil outerHTML dari seluruh document
		chromedp.Evaluate(`document.documentElement.outerHTML`, &html),
	)

	if err != nil {
		return "", fmt.Errorf("gagal render dengan browser: %w", err)
	}

	return html, nil
}
