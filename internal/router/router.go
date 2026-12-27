package router

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"go-skill-up/internal/handler"
)

// New builds the HTTP routes and middleware for the application.
func New(authHandler ...*handler.AuthHandler) (*gin.Engine, error) {
	engine := gin.New()
	if err := engine.SetTrustedProxies(nil); err != nil {
		return nil, err
	}

	engine.Use(func(ctx *gin.Context) {
		started := time.Now()
		ctx.Next()
		slog.Info("HTTP request",
			"method", ctx.Request.Method,
			"route", ctx.FullPath(),
			"status", ctx.Writer.Status(),
			"duration", time.Since(started),
		)
	})

	// Suppress Gin's recovery dump and log only the fact that a panic occurred.
	engine.Use(gin.CustomRecoveryWithWriter(io.Discard, func(ctx *gin.Context, _ any) {
		slog.Error("HTTP handler panicked", "route", ctx.FullPath())
		ctx.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"success": false,
			"error":   gin.H{"code": "INTERNAL_ERROR", "message": "Internal server error"},
		})
	}))

	engine.NoRoute(func(ctx *gin.Context) {
		ctx.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"error":   gin.H{"code": "NOT_FOUND", "message": "Route not found"},
		})
	})

	engine.GET("/health", health)

	if len(authHandler) > 0 && authHandler[0] != nil {
		engine.POST("/api/v1/auth/register", authHandler[0].Register)
		engine.POST("/api/v1/auth/login", authHandler[0].Login)
	}

	return engine, nil
}

// EnableSwagger serves the documentation UI when local configuration allows it.
func EnableSwagger(engine *gin.Engine) {
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// health returns application liveness.
// @Summary Check application liveness
// @Tags Health
// @Produce json
// @Success 200 {object} dto.HealthResponse
// @Router /health [get]
func health(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    gin.H{"status": "ok"},
	})
}
