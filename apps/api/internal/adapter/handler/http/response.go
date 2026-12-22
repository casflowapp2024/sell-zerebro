package httphandler

import (
	"log/slog"
	"net/http"

	"zerebro/internal/mappers"

	"github.com/gin-gonic/gin"
)

type apiResponse struct {
	Success bool   `json:"success"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func handleSuccess(c *gin.Context, status int, data any) {
	c.JSON(status, apiResponse{
		Success: true,
		Data:    data,
	})
}

func handleError(c *gin.Context, err error) {
	status := mappers.HTTPStatusForError(err)
	if status >= http.StatusInternalServerError {
		slog.Error("unhandled server error", "path", c.FullPath(), "error", err)
		c.JSON(status, apiResponse{
			Success: false,
			Error:   "internal server error",
		})
		return
	}

	c.JSON(status, apiResponse{
		Success: false,
		Error:   mappers.UserMessageForError(err),
	})
}
