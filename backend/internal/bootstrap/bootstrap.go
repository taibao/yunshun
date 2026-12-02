// Package bootstrap 负责依赖装配与生命周期管理。
package bootstrap

import (
	"context"
	"fmt"
	"log/slog"

	goredis "github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"yunshu/backend/internal/config"
	"yunshu/backend/internal/infra/mysql"
	redisinfra "yunshu/backend/internal/infra/redis"
	"yunshu/backend/internal/integration/ai"
	"yunshu/backend/internal/integration/sms"
	"yunshu/backend/internal/integration/storage"
	"yunshu/backend/internal/security/jwt"
	"yunshu/backend/internal/security/session"
	"yunshu/backend/internal/stat"
)

// App 持有所有长生命周期依赖，供路由与后续业务模块使用。
type App struct {
	Config    *config.Config
	Logger    *slog.Logger
	DB        *gorm.DB
	Redis     *goredis.Client
	Storage   *storage.Storage
	AI        ai.Client
	SMS       sms.Sender
	JWT       *jwt.Manager
	Session   *session.Store
	Scheduler *stat.Scheduler
}

// New 按配置装配依赖。
//
// MySQL 为强依赖，连接失败即返回错误；
// Redis / MinIO 在开发环境连接失败时降级为告警，便于先启动服务。
func New(ctx context.Context, cfg *config.Config, log *slog.Logger) (*App, error) {
	app := &App{
		Config: cfg,
		Logger: log,
		JWT:    jwt.NewManager(cfg.JWT),
	}

	db, err := mysql.Open(ctx, cfg.DB, cfg.IsProd())
	if err != nil {
		return nil, err
	}
	app.DB = db

	rdb, err := redisinfra.Open(ctx, cfg.Redis)
	if err != nil {
		if cfg.IsProd() {
			return nil, err
		}
		log.Warn("redis unavailable, auth/cache features will fail until it recovers", "err", err)
	} else {
		app.Redis = rdb
		app.Session = session.New(rdb)
	}

	if cfg.MinIO.AccessKey != "" && cfg.MinIO.SecretKey != "" {
		store, err := storage.New(cfg.MinIO)
		if err != nil {
			log.Warn("minio client init failed", "err", err)
		} else {
			app.Storage = store
			if err := store.EnsureBucket(ctx); err != nil {
				log.Warn("minio bucket not ready", "bucket", cfg.MinIO.Bucket, "err", err)
			}
		}
	} else {
		log.Warn("minio credentials not configured, file upload features disabled")
	}

	app.AI = ai.New(ai.Config{
		Provider:       cfg.AI.Provider,
		BaseURL:        cfg.AI.BaseURL,
		APIKey:         cfg.AI.APIKey,
		Model:          cfg.AI.Model,
		TimeoutSeconds: cfg.AI.TimeoutSeconds,
	})
	app.SMS = sms.New(sms.Config{
		Provider:        cfg.SMS.Provider,
		AccessKeyID:     cfg.SMS.AccessKeyID,
		AccessKeySecret: cfg.SMS.AccessKeySecret,
		SignName:        cfg.SMS.SignName,
		TemplateCode:    cfg.SMS.TemplateCode,
	}, log)

	app.Scheduler = stat.New(log)
	if err := app.Scheduler.Start(); err != nil {
		return nil, fmt.Errorf("start stat scheduler: %w", err)
	}

	return app, nil
}

// Close 释放资源。
func (a *App) Close() {
	if a == nil {
		return
	}
	if a.Scheduler != nil {
		a.Scheduler.Stop()
	}
	if a.Redis != nil {
		_ = redisinfra.Close(a.Redis)
	}
	if a.DB != nil {
		_ = mysql.Close(a.DB)
	}
}
