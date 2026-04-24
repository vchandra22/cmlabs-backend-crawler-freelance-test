package crawler

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// RenderDetector mendeteksi apakah perlu browser rendering
type RenderDetector struct {
	minBodyLength int
	minTextLength int
}

// NewRenderDetector membuat instance RenderDetector baru
func NewRenderDetector() *RenderDetector {
	return &RenderDetector{
		minBodyLength: 1000, // minimal 1KB untuk body HTML
		minTextLength: 200,  // minimal 200 karakter untuk konten text
	}
}

// NeedsBrowserRender menentukan apakah HTML perlu di-render dengan browser
func (d *RenderDetector) NeedsBrowserRender(html string) bool {
	// Cek panjang HTML, jika terlalu kecil kemungkinan perlu render
	if len(html) < d.minBodyLength {
		return true
	}

	// Parse HTML untuk analisis lebih lanjut
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return true // jika gagal parse, coba browser render untuk safety
	}

	// Cek text content di body
	bodyText := doc.Find("body").Text()
	bodyText = strings.TrimSpace(bodyText)
	if len(bodyText) < d.minTextLength {
		return true // konten text terlalu sedikit
	}

	// Cek apakah ada shell root SPA yang kosong
	rootSelectors := []string{"#root", "#app", "#__next", "[data-reactroot]"}
	for _, selector := range rootSelectors {
		root := doc.Find(selector)
		if root.Length() > 0 {
			rootText := strings.TrimSpace(root.Text())
			if len(rootText) < d.minTextLength {
				return true // shell SPA ditemukan tapi kosong, perlu browser render
			}
		}
	}

	return false // HTML sudah cukup lengkap, tidak perlu browser render
}
