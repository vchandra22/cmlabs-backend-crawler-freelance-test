package handler

import (
	"net/http"

	"crawler-website/internal/model"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

// NewHealthHandler
func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Health(c *gin.Context) {
	// Return status OK untuk menandakan service berjalan normal
	c.JSON(http.StatusOK, model.APIResponse{
		Success: true,
		Message: "OK!",
	})
}
