package main

import (
	"log"
	"os"

	"crawler-website/internal/browser"
	"crawler-website/internal/config"
	"crawler-website/internal/crawler"
	"crawler-website/internal/handler"
	"crawler-website/internal/repository"
	"crawler-website/internal/service"

	_ "crawler-website/docs"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan default values")
	}

	// Load config
	cfg := config.Load()

	// Buat output directory jika belum ada
	if err := os.MkdirAll(cfg.OutputDir, 0755); err != nil {
		log.Fatalf("Gagal membuat output directory: %v", err)
	}

	// Initialize repositories
	htmlRepo := repository.NewFileHTMLRepository(cfg.OutputDir)
	metadataRepo := repository.NewFileMetadataRepository(cfg.OutputDir)

	// Initialize crawler components
	staticCrawler := crawler.NewHTTPCrawler(cfg.RequestTimeout)
	browserRenderer := browser.NewChromeDPRenderer(cfg.BrowserTimeout)

	// Initialize services
	crawlService := service.NewCrawlService(staticCrawler, browserRenderer, htmlRepo, metadataRepo)
	resultService := service.NewResultService(metadataRepo)

	// Initialize handlers
	healthHandler := handler.NewHealthHandler()
	crawlHandler := handler.NewCrawlHandler(crawlService)
	resultHandler := handler.NewResultHandler(resultService)

	// Setup router
	router := gin.Default()

	// Health check
	router.GET("/health", healthHandler.Health)

	// API routes
	v1 := router.Group("/api/v1")
	{
		v1.POST("/crawl", crawlHandler.CrawlSingle)
		v1.POST("/crawl/batch", crawlHandler.CrawlBatch)
		v1.GET("/results", resultHandler.ListResults)
		v1.GET("/results/:domain", resultHandler.GetResult)
	}

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start server
	addr := ":" + cfg.Port
	log.Printf("Server berjalan di http://localhost%s", addr)
	log.Printf("Swagger documentation: http://localhost%s/swagger/index.html", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Gagal menjalankan server: %v", err)
	}
}
