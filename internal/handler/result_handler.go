package handler

import (
	"net/http"

	"crawler-website/internal/model"
	"crawler-website/internal/service"

	"github.com/gin-gonic/gin"
)

// ResultHandler menangani request hasil crawl
type ResultHandler struct {
	resultService service.ResultService
}

// NewResultHandler
func NewResultHandler(resultService service.ResultService) *ResultHandler {
	return &ResultHandler{
		resultService: resultService,
	}
}

// ListResults
func (h *ResultHandler) ListResults(c *gin.Context) {
	// Ambil semua hasil crawl dari service
	results, err := h.resultService.ListResults()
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
		Data: model.ResultListResponse{
			Results: results,
		},
	})
}

// GetResult godoc
func (h *ResultHandler) GetResult(c *gin.Context) {
	// Ambil parameter domain dari URL
	domain := c.Param("domain")

	// Ambil hasil crawl berdasarkan domain
	result, err := h.resultService.GetResult(domain)
	if err != nil {
		c.JSON(http.StatusNotFound, model.APIResponse{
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
