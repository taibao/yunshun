// Command server 是云枢智学后端入口。
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"yunshu/backend/internal/bootstrap"
	"yunshu/backend/internal/common/logger"
	"yunshu/backend/internal/common/validator"
	"yunshu/backend/internal/config"
	"yunshu/backend/internal/router"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "server exited: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log := logger.Init(cfg.Log, cfg.IsProd())
	slog.SetDefault(log)

	if err := validator.Register(); err != nil {
		return fmt.Errorf("register validator: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app, err := bootstrap.New(ctx, cfg, log)
	if err != nil {
		return fmt.Errorf("bootstrap: %w", err)
	}
	defer app.Close()

	if cfg.IsProd() {
		if cfg.JWT.AccessSecret == "dev-access-secret-change-me" ||
			cfg.JWT.RefreshSecret == "dev-refresh-secret-change-me" {
			return errors.New("生产环境禁止使用默认 JWT 密钥，请设置 JWT_ACCESS_SECRET / JWT_REFRESH_SECRET")
		}
		if cfg.Security.EncryptionKey == "dev-encryption-key-change-me" {
			return errors.New("生产环境禁止使用默认加密密钥，请设置 SECURITY_ENCRYPTION_KEY")
		}
	}

	engine := router.New(router.Deps{
		Config:  cfg,
		Logger:  log,
		DB:      app.DB,
		Redis:   app.Redis,
		JWT:     app.JWT,
		Session: app.Session,
		Storage: app.Storage,
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       60 * time.Second,
		// WriteTimeout 设为 0：SSE 报告流需要长连接。
		WriteTimeout: 0,
		IdleTimeout:  120 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server starting", "addr", srv.Addr, "env", cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("http server: %w", err)
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	log.Info("server stopped")
	return nil
}
