package httphandler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct{}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) Check(c *gin.Context) {
	handleSuccess(c, http.StatusOK, gin.H{
		"status":  "ok",
		"service": "zerebro-api",
	})
}
