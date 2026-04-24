package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"crawler-website/internal/browser"
	"crawler-website/internal/crawler"
	"crawler-website/internal/model"
	"crawler-website/internal/repository"
	"crawler-website/internal/utils"

	"github.com/PuerkitoBio/goquery"
)

// CrawlService interface untuk service crawling
type CrawlService interface {
	CrawlURL(ctx context.Context, url string) (*model.CrawlResponse, error)
	CrawlBatch(ctx context.Context, urls []string) ([]model.CrawlResponse, error)
}

// CrawlServiceImpl implementasi CrawlService
type CrawlServiceImpl struct {
	staticCrawler    crawler.StaticCrawler
	browserRenderer  browser.BrowserRenderer
	renderDetector   *crawler.RenderDetector
	metadataAnalyzer *crawler.MetadataAnalyzer
	htmlRepo         repository.HTMLRepository
	metadataRepo     repository.MetadataRepository
}

// NewCrawlService membuat instance CrawlService
func NewCrawlService(
	staticCrawler crawler.StaticCrawler,
	browserRenderer browser.BrowserRenderer,
	htmlRepo repository.HTMLRepository,
	metadataRepo repository.MetadataRepository,
) *CrawlServiceImpl {
	return &CrawlServiceImpl{
		staticCrawler:    staticCrawler,
		browserRenderer:  browserRenderer,
		renderDetector:   crawler.NewRenderDetector(),
		metadataAnalyzer: crawler.NewMetadataAnalyzer(),
		htmlRepo:         htmlRepo,
		metadataRepo:     metadataRepo,
	}
}

// CrawlURL melakukan crawling untuk single URL
func (s *CrawlServiceImpl) CrawlURL(ctx context.Context, url string) (*model.CrawlResponse, error) {
	// Normalisasi URL
	normalizedURL, err := utils.NormalizeURL(url)
	if err != nil {
		return nil, fmt.Errorf("URL tidak valid: %w", err)
	}

	// Extract domain untuk nama folder
	domain, err := utils.ExtractDomain(normalizedURL)
	if err != nil {
		return nil, fmt.Errorf("gagal extract domain: %w", err)
	}

	log.Printf("Mulai crawling: %s (domain: %s)", normalizedURL, domain)

	// Static fetch
	html, err := s.staticCrawler.Fetch(ctx, normalizedURL)
	mode := "static"
	usedBrowserRender := false

	if err != nil {
		log.Printf("Static fetch gagal: %v, mencoba browser render", err)
		mode = "browser-rendered"
		usedBrowserRender = true
		html, err = s.browserRenderer.Render(ctx, normalizedURL)
		if err != nil {
			return nil, fmt.Errorf("browser render gagal: %w", err)
		}
	} else {
		// Cek apakah perlu browser render
		if s.renderDetector.NeedsBrowserRender(html) {
			log.Printf("HTML static tidak lengkap, fallback ke browser render")
			mode = "browser-rendered"
			usedBrowserRender = true
			html, err = s.browserRenderer.Render(ctx, normalizedURL)
			if err != nil {
				return nil, fmt.Errorf("browser render gagal: %w", err)
			}
		}
	}

	// Extract title dari HTML
	title := s.extractTitle(html)

	// Analisis metadata halaman
	pageMetadata := s.metadataAnalyzer.Analyze(html, usedBrowserRender)

	// Simpan HTML
	savedPath, err := s.htmlRepo.Save(domain, html)
	if err != nil {
		return nil, fmt.Errorf("gagal menyimpan HTML: %w", err)
	}

	// Simpan metadata
	metadata := &model.Metadata{
		URL:             normalizedURL,
		Domain:          domain,
		Mode:            mode,
		Title:           title,
		SavedPath:       savedPath,
		CrawledAt:       time.Now(),
		RenderingType:   pageMetadata.RenderingType,
		RequiresJS:      pageMetadata.RequiresJS,
		IsPWA:           pageMetadata.IsPWA,
		CrawlerStrategy: pageMetadata.CrawlerStrategy,
	}

	if err := s.metadataRepo.Save(metadata); err != nil {
		return nil, fmt.Errorf("gagal menyimpan metadata: %w", err)
	}

	log.Printf("Crawling berhasil: %s (mode: %s, rendering: %s, strategy: %s)",
		normalizedURL, mode, pageMetadata.RenderingType, pageMetadata.CrawlerStrategy)

	return &model.CrawlResponse{
		URL:             normalizedURL,
		Mode:            mode,
		SavedPath:       savedPath,
		Title:           title,
		RenderingType:   pageMetadata.RenderingType,
		RequiresJS:      pageMetadata.RequiresJS,
		IsPWA:           pageMetadata.IsPWA,
		CrawlerStrategy: pageMetadata.CrawlerStrategy,
	}, nil
}

// CrawlBatch melakukan crawling untuk multiple URLs secara berurutan
func (s *CrawlServiceImpl) CrawlBatch(ctx context.Context, urls []string) ([]model.CrawlResponse, error) {
	results := make([]model.CrawlResponse, 0, len(urls))

	// Proses setiap URL satu per satu
	for _, url := range urls {
		result, err := s.CrawlURL(ctx, url)
		if err != nil {
			log.Printf("Error crawling %s: %v", url, err)
			// Tetap lanjutkan crawl URL lainnya meski ada yang error
			results = append(results, model.CrawlResponse{
				URL:  url,
				Mode: "error",
			})
			continue
		}
		results = append(results, *result)
	}

	return results, nil
}

// extractTitle mengambil title dari HTML
func (s *CrawlServiceImpl) extractTitle(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}

	title := doc.Find("title").First().Text()
	return strings.TrimSpace(title)
}
