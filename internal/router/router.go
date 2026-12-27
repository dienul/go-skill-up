// Package router registers HTTP routes and middleware for the application.
package router

import (
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	// Sesuaikan "go-skill-up" dengan baris pertama (module ...) di go.mod
	"go-skill-up/internal/handler"

	"github.com/gin-gonic/gin"
)

// New builds the HTTP routes and middleware for the application.
func New() (*gin.Engine, error) {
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

	engine.GET("/health", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, gin.H{
			"success": true,
			"data":    gin.H{"status": "ok"},
		})
	})

	return engine, nil
}

// RegisterClassRoutes registers public catalog and admin class management routes (FR-02).
func RegisterClassRoutes(
	engine *gin.Engine,
	classHandler *handler.ClassHandler,
	authMiddleware gin.HandlerFunc,
	adminRoleMiddleware gin.HandlerFunc,
) error {
	if engine == nil {
		return errors.New("router engine is required")
	}
	if classHandler == nil {
		return errors.New("class handler is required")
	}
	if authMiddleware == nil || adminRoleMiddleware == nil {
		return errors.New("auth and admin role middlewares are required")
	}

	v1 := engine.Group("/api/v1")

	// Public catalog (API-03, API-04) — tanpa JWT
	v1.GET("/classes", classHandler.ListPublicClasses)
	v1.GET("/classes/:class_id", classHandler.GetPublicClassDetail)

	// Admin class management (API-05–API-09) — wajib JWT + role admin
	admin := v1.Group("/admin", authMiddleware, adminRoleMiddleware)
	admin.POST("/classes", classHandler.CreateClass)
	admin.GET("/classes", classHandler.ListAdminClasses)
	admin.GET("/classes/:class_id", classHandler.GetAdminClassDetail)
	admin.PATCH("/classes/:class_id", classHandler.UpdateClass)
	admin.GET("/classes/:class_id/participants", classHandler.ListClassParticipants)

	return nil
}
