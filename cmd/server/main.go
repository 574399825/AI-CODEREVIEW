package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/ai-codereview/pro/internal/api"
	"github.com/ai-codereview/pro/internal/infrastructure/git"
	"github.com/ai-codereview/pro/internal/repository"
	"github.com/ai-codereview/pro/internal/service"
	"github.com/ai-codereview/pro/pkg/config"
	"github.com/ai-codereview/pro/pkg/database"
	"github.com/ai-codereview/pro/pkg/logger"
)

func main() {
	cfgFile := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*cfgFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "load config failed: %v\n", err)
		os.Exit(1)
	}

	// Init logger
	if err := logger.Init(&cfg.Log); err != nil {
		fmt.Fprintf(os.Stderr, "init logger failed: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	// Init database
	if err := database.Init(&cfg.Database); err != nil {
		logger.Fatal("init database failed", zap.Error(err))
	}
	logger.Info("database connected")

	// Set Gin mode
	gin.SetMode(cfg.Server.Mode)

	// Init repositories
	userRepo         := repository.NewUserRepo()
	roleRepo         := repository.NewRoleRepo()
	projectRepo      := repository.NewProjectRepo()
	templateRepo     := repository.NewTemplateRepo()
	ruleRepo         := repository.NewReviewRuleRepo()
	aiConfigRepo     := repository.NewAIConfigRepo()
	imConfigRepo     := repository.NewIMConfigRepo()
	reviewRepo       := repository.NewReviewRepo()
	logRepo          := repository.NewLogRepo()
	reportConfigRepo := repository.NewReportConfigRepo()
	sentinelRepo     := repository.NewSentinelRepo()
	changeEventRepo  := repository.NewChangeEventRepo()

	// Init services
	authSvc    := service.NewAuthService(userRepo, &cfg.JWT)
	userSvc    := service.NewUserService(userRepo)
	projectSvc := service.NewProjectService(projectRepo)
	logSvc     := service.NewLogService(logRepo) // registers DB log hook
	imSvc      := service.NewIMService(imConfigRepo)

	gitRegistry := git.NewRegistry()

	reviewSvc := service.NewReviewService(
		reviewRepo,
		projectRepo,
		gitRegistry,
		imSvc,
		&cfg.Review,
	)

	schedulerSvc, err := service.NewSchedulerService(
		reportConfigRepo,
		sentinelRepo,
		reviewRepo,
		imConfigRepo,
		imSvc,
	)
	if err != nil {
		logger.Fatal("init scheduler failed", zap.Error(err))
	}
	if err := schedulerSvc.Start(); err != nil {
		logger.Fatal("start scheduler failed", zap.Error(err))
	}
	defer schedulerSvc.Stop()

	// Init router
	router := api.NewRouter(
		authSvc,
		reviewSvc,
		projectSvc,
		userSvc,
		logSvc,
		gitRegistry,
		roleRepo,
		templateRepo,
		ruleRepo,
		aiConfigRepo,
		imConfigRepo,
		reviewRepo,
		projectRepo,
		reportConfigRepo,
		sentinelRepo,
		changeEventRepo,
	)

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      router.Engine(),
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		logger.Info("server starting", zap.String("addr", addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server error", zap.Error(err))
		}
	}()

	<-quit
	logger.Info("shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server forced shutdown", zap.Error(err))
	}
	logger.Info("server stopped")
}
