package handler

import (
	"net/http"

	"crawler-website/internal/model"
	"crawler-website/internal/service"

	"github.com/gin-gonic/gin"
)

type CrawlHandler struct {
	crawlService service.CrawlService
}

func NewCrawlHandler(crawlService service.CrawlService) *CrawlHandler {
	return &CrawlHandler{
		crawlService: crawlService,
	}
}

func (h *CrawlHandler) CrawlSingle(c *gin.Context) {
	// Binding request JSON ke struct
	var req model.CrawlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Success: false,
			Message: "Request tidak valid: " + err.Error(),
		})
		return
	}

	// Panggil service untuk melakukan crawling
	result, err := h.crawlService.CrawlURL(c.Request.Context(), req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Success: false,
			Message: "Error: " + err.Error(),
		})
		return
	}

	// Return response sukses
	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Message: "Berhasil mengambil data hasil crawl",
		Data:    result,
	})
}

func (h *CrawlHandler) CrawlBatch(c *gin.Context) {
	// Binding request JSON ke struct
	var req model.BatchCrawlRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, model.APIResponse{
			Success: false,
			Message: "Error: " + err.Error(),
		})
		return
	}

	// Panggil service untuk melakukan batch crawling
	results, err := h.crawlService.CrawlBatch(c.Request.Context(), req.URLs)
	if err != nil {
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Success: false,
			Message: "Error: " + err.Error(),
		})
		return
	}

	// Return response sukses
	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Message: "Berhasil mengambil data hasil batch crawl",
		Data: model.BatchCrawlResponse{
			Results: results,
		},
	})
}
