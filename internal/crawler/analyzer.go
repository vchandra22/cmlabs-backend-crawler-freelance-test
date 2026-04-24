package crawler

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// MetadataAnalyzer menganalisis karakteristik halaman web
type MetadataAnalyzer struct {
	minContentLength int
}

// NewMetadataAnalyzer membuat instance MetadataAnalyzer
func NewMetadataAnalyzer() *MetadataAnalyzer {
	return &MetadataAnalyzer{
		minContentLength: 500,
	}
}

// PageMetadata menyimpan hasil analisis metadata halaman
type PageMetadata struct {
	RenderingType   string // SSR, SPA, STATIC, UNKNOWN
	RequiresJS      bool   // apakah perlu JavaScript untuk konten utama
	IsPWA           bool   // apakah website memiliki karakteristik PWA
	CrawlerStrategy string // STATIC_HTTP, HEADLESS_BROWSER, HYBRID
}

// Analyze melakukan analisis metadata dari HTML
func (a *MetadataAnalyzer) Analyze(html string, usedBrowserRender bool) *PageMetadata {
	metadata := &PageMetadata{
		RenderingType:   "UNKNOWN",
		RequiresJS:      false,
		IsPWA:           false,
		CrawlerStrategy: "STATIC_HTTP",
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return metadata
	}

	// Tentukan crawler strategy berdasarkan metode yang digunakan
	if usedBrowserRender {
		metadata.CrawlerStrategy = "HEADLESS_BROWSER"
	} else {
		metadata.CrawlerStrategy = "STATIC_HTTP"
	}

	// Analisis rendering type
	metadata.RenderingType = a.detectRenderingType(doc, usedBrowserRender)

	// Analisis apakah requires JavaScript
	metadata.RequiresJS = a.detectRequiresJS(doc, usedBrowserRender)

	// Analisis PWA
	metadata.IsPWA = a.detectPWA(doc, html)

	return metadata
}

// detectRenderingType mendeteksi tipe rendering halaman
func (a *MetadataAnalyzer) detectRenderingType(doc *goquery.Document, usedBrowserRender bool) string {
	// Cek indikator SPA framework
	spaIndicators := 0
	hasReactRoot := false
	hasNextJS := false
	hasNuxt := false

	// Cek root container SPA
	if doc.Find("#root, #app, [data-reactroot]").Length() > 0 {
		hasReactRoot = true
		spaIndicators++
	}

	// Cek Next.js (SSR framework)
	if doc.Find("#__next, #__NEXT_DATA__").Length() > 0 {
		hasNextJS = true
	}

	// Cek Nuxt.js (SSR framework)
	if doc.Find("#__nuxt, #__NUXT__").Length() > 0 {
		hasNuxt = true
	}

	// Cek script framework SPA murni (React, Vue, Angular tanpa SSR)
	hasClientSideFramework := false
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			lowerSrc := strings.ToLower(src)
			// Cek framework client-side
			if strings.Contains(lowerSrc, "react.") ||
				strings.Contains(lowerSrc, "vue.") ||
				strings.Contains(lowerSrc, "angular.") {
				hasClientSideFramework = true
			}
			// Cek bundler chunks (indikasi SPA)
			if strings.Contains(lowerSrc, "chunk.") ||
				strings.Contains(lowerSrc, "bundle.") ||
				strings.Contains(lowerSrc, "app.") && strings.Contains(lowerSrc, ".js") {
				spaIndicators++
			}
		}
	})

	// Cek konten body
	bodyText := strings.TrimSpace(doc.Find("body").Text())
	hasSubstantialContent := len(bodyText) > a.minContentLength

	// Logika penentuan rendering type dengan prioritas

	// 1. Jika ada Next.js atau Nuxt = SSR framework
	if hasNextJS || hasNuxt {
		return "SSR" // Next.js/Nuxt adalah SSR dengan hydration
	}

	// 2. Jika butuh browser render DAN ada indikator SPA = SPA murni
	if usedBrowserRender && spaIndicators > 1 && hasReactRoot {
		return "SPA"
	}

	// 3. Jika konten lengkap dari static fetch DAN tidak ada framework = STATIC
	if !usedBrowserRender && hasSubstantialContent && !hasClientSideFramework && spaIndicators == 0 {
		return "STATIC"
	}

	// 4. Jika konten lengkap dari static fetch DAN ada framework = SSR
	if !usedBrowserRender && hasSubstantialContent {
		return "SSR"
	}

	// 5. Jika script minimal dan konten lengkap = STATIC
	if hasSubstantialContent && doc.Find("script").Length() < 3 {
		return "STATIC"
	}

	// 6. Default untuk kasus yang tidak jelas
	return "UNKNOWN"
}

// detectRequiresJS mendeteksi apakah halaman membutuhkan JavaScript
func (a *MetadataAnalyzer) detectRequiresJS(doc *goquery.Document, usedBrowserRender bool) bool {
	// Jika dibutuhkan browser render, berarti requires JS
	if usedBrowserRender {
		return true
	}

	// Cek konten body
	bodyText := strings.TrimSpace(doc.Find("body").Text())

	// Jika konten minim tapi ada banyak script, kemungkinan requires JS
	if len(bodyText) < a.minContentLength && doc.Find("script").Length() > 3 {
		return true
	}

	// Cek noscript warning
	noscript := doc.Find("noscript").Text()
	if strings.Contains(strings.ToLower(noscript), "enable javascript") ||
		strings.Contains(strings.ToLower(noscript), "javascript is required") {
		return true
	}

	return false
}

// detectPWA mendeteksi indikator Progressive Web App
func (a *MetadataAnalyzer) detectPWA(doc *goquery.Document, html string) bool {
	hasPWAIndicator := false

	// Cek manifest link
	doc.Find("link").Each(func(i int, s *goquery.Selection) {
		rel, _ := s.Attr("rel")
		if rel == "manifest" {
			hasPWAIndicator = true
		}
	})

	// Cek service worker registration di script
	if strings.Contains(html, "serviceWorker.register") ||
		strings.Contains(html, "navigator.serviceWorker") {
		hasPWAIndicator = true
	}

	// Cek theme-color meta tag (umum di PWA)
	if doc.Find("meta[name='theme-color']").Length() > 0 {
		// Theme color saja tidak cukup, harus ada manifest atau service worker
		if strings.Contains(html, "manifest") || strings.Contains(html, "serviceWorker") {
			hasPWAIndicator = true
		}
	}

	// Cek apple-mobile-web-app-capable (iOS PWA)
	if doc.Find("meta[name='apple-mobile-web-app-capable']").Length() > 0 {
		hasPWAIndicator = true
	}

	return hasPWAIndicator
}
