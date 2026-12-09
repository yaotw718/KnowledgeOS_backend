package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/yaotw718/knowledgeos_backend/internal/auth"
	"github.com/yaotw718/knowledgeos_backend/internal/config"
	"github.com/yaotw718/knowledgeos_backend/internal/database"
	"github.com/yaotw718/knowledgeos_backend/internal/handler"
	"github.com/yaotw718/knowledgeos_backend/internal/middleware"
	"github.com/yaotw718/knowledgeos_backend/internal/repository"
	"github.com/yaotw718/knowledgeos_backend/internal/router"
	"github.com/yaotw718/knowledgeos_backend/internal/service"
)

func main() {
	cfg := config.Load()

	logger, err := zap.NewProduction()
	if err != nil {
		panic(err)
	}
	defer func() {
		_ = logger.Sync()
	}()

	if err := cfg.Validate(); err != nil {
		logger.Fatal("invalid config", zap.Error(err))
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	db, err := database.Connect(cfg.MySQLDSN)
	if err != nil {
		logger.Fatal("failed to connect database", zap.Error(err))
	}

	if err := database.AutoMigrate(db); err != nil {
		logger.Fatal("failed to migrate database", zap.Error(err))
	}

	// 依赖在这里自上而下装配：repository → service → handler → router。
	// 装配只发生一次，之后每一层都不知道下一层是怎么被构造出来的。
	tokenManager := auth.NewTokenManager(cfg.JWTSecret, cfg.JWTTTL)

	healthRepo := repository.NewHealthRepository(db)
	healthService := service.NewHealthService(healthRepo, "knowledgeos-backend", cfg.AppVersion)
	healthHandler := handler.NewHealthHandler(healthService)

	userRepo := repository.NewUserRepository(db)
	authService := service.NewAuthService(userRepo, tokenManager)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(authService)

	server := &http.Server{
		Addr: ":" + cfg.HTTPPort,
		Handler: router.New(router.Deps{
			Logger:      logger,
			Health:      healthHandler,
			Auth:        authHandler,
			User:        userHandler,
			RequireAuth: middleware.RequireAuth(tokenManager),
		}),
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.ListenAndServe()
	}()

	shutdownSignals, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("server failed", zap.Error(err))
		}
	case <-shutdownSignals.Done():
		logger.Info("shutdown signal received")
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("failed to shutdown server gracefully", zap.Error(err))
		return
	}

	logger.Info("server stopped")
}
