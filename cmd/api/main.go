package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"go-skill-up/internal/config"
	"go-skill-up/internal/database"
	"go-skill-up/internal/handler"
	"go-skill-up/internal/migration"
	"go-skill-up/internal/repository"
	"go-skill-up/internal/router"
	"go-skill-up/internal/service"
)

// @title                       SkillUp API
// @version                     1.0
// @description                 REST API untuk platform kelas berbayar dan quiz SkillUp (Core MVP v3.0).
// @BasePath                    /api/v1
// @securityDefinitions.apikey  BearerAuth
// @in                          header
// @name                        Authorization
// @description                 Masukkan token dengan format: Bearer <jwt>
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		slog.Error("application stopped with an error", "error", err)
		os.Exit(1)
	}
}

func loadLocalEnv() error {
	values, err := godotenv.Read()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		// A parser error can include text from the file.
		return errors.New("could not load .env")
	}

	for name, value := range values {
		// Respect the operating system's environment lookup rules.
		if _, exists := os.LookupEnv(name); exists {
			continue
		}
		if err := os.Setenv(name, value); err != nil {
			return errors.New("could not apply a setting from .env")
		}
	}
	return nil
}

func run(ctx context.Context) error {
	if err := loadLocalEnv(); err != nil {
		return err
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	db, pool, err := database.OpenPostgres(ctx, cfg.DatabaseURL, cfg.DBPingTimeout)
	if err != nil {
		return err
	}
	defer func() {
		if err := pool.Close(); err != nil {
			slog.Error("could not close the PostgreSQL connection pool")
		}
	}()

	if cfg.DBAutoMigrate {
		if err := migration.Migrate(db.WithContext(ctx)); err != nil {
			return fmt.Errorf("database migration failed: %w", err)
		}
		slog.Info("database migration finished")
	}

	engine, err := router.New()
	if err != nil {
		return err
	}

	classRepo := repository.NewClassRepository(db)
	classService := service.NewClassService(classRepo)
	classHandler := handler.NewClassHandler(classService)

	// Sementara sebelum branch FR-01 (Authentication & Authorization) di-merge:
	// endpoint /api/v1/admin/* ditolak secara fail-closed.
	authMiddleware := func(ctx *gin.Context) {
		ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
			"success": false,
			"error":   gin.H{"code": "UNAUTHORIZED", "message": "Token tidak valid atau tidak ditemukan"},
		})
	}
	adminRoleMiddleware := func(ctx *gin.Context) {
		role, exists := ctx.Get(handler.ContextKeyRole)
		if !exists {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"error":   gin.H{"code": "UNAUTHORIZED", "message": "Token tidak valid atau tidak ditemukan"},
			})
			return
		}
		if role != "admin" {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{
				"success": false,
				"error":   gin.H{"code": "FORBIDDEN", "message": "Akses hanya untuk admin"},
			})
			return
		}
		ctx.Next()
	}

	if err := router.RegisterClassRoutes(engine, classHandler, authMiddleware, adminRoleMiddleware); err != nil {
		return fmt.Errorf("could not register class routes: %w", err)
	}

	server := &http.Server{
		Handler:           engine,
		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout,
		ReadTimeout:       cfg.HTTPReadTimeout,
		WriteTimeout:      cfg.HTTPWriteTimeout,
		IdleTimeout:       cfg.HTTPIdleTimeout,
	}

	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.AppPort))
	if err != nil {
		return fmt.Errorf("could not start the HTTP listener: %w", err)
	}

	slog.Info("HTTP server listening", "port", cfg.AppPort)
	return serve(ctx, server, listener, cfg.HTTPShutdownTimeout)
}

func serve(ctx context.Context, server *http.Server, listener net.Listener, shutdownTimeout time.Duration) error {
	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = server.Close()
			return fmt.Errorf("HTTP server failed: %w", err)
		}
		return nil
	case <-ctx.Done():
		// The signal context is already canceled, so shutdown needs a fresh one.
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			<-serverErrors
			return fmt.Errorf("graceful HTTP shutdown failed: %w", err)
		}
		if err := <-serverErrors; err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server failed: %w", err)
		}

		slog.Info("HTTP server stopped")
		return nil
	}
}
