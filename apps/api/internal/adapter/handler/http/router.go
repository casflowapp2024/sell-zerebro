package httphandler

import (
	"log/slog"
	"time"

	"zerebro/internal/adapter/config"
	"zerebro/internal/enums"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func NewRouter(cfg *config.Configuration) *gin.Engine {
	if cfg.App.Env == enums.EnvProduction {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestIDMiddleware())
	r.Use(requestLoggerMiddleware())
	r.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.HTTP.CORSAllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", enums.HeaderRequestID},
		ExposeHeaders:    []string{enums.HeaderRequestID},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	return r
}

func requestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := c.GetHeader(enums.HeaderRequestID)
		if reqID == "" {
			reqID = uuid.NewString()
		}
		c.Set(enums.ContextKeyRequestID, reqID)
		c.Header(enums.HeaderRequestID, reqID)
		c.Next()
	}
}

func requestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		slog.Info("http request",
			"method", c.Request.Method,
			"path", c.Request.URL.Path,
			"status", c.Writer.Status(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", c.GetString(enums.ContextKeyRequestID),
		)
	}
}
