// Package router 负责装配 Gin 引擎、全局中间件与顶层路由分组。
package router

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/middleware"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/config"
	"yunshu/backend/internal/integration/storage"
	"yunshu/backend/internal/module"
	"yunshu/backend/internal/module/contract"
	"yunshu/backend/internal/security/jwt"
	secmw "yunshu/backend/internal/security/middleware"
	"yunshu/backend/internal/security/rbac"
	"yunshu/backend/internal/security/session"
)

// Deps 是路由依赖。
type Deps struct {
	Config  *config.Config
	Logger  *slog.Logger
	DB      *gorm.DB
	Redis   *redis.Client
	JWT     *jwt.Manager
	Session *session.Store
	Storage *storage.Storage
}

// New 构造 Gin 引擎。
func New(d Deps) *gin.Engine {
	if d.Config.IsProd() {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Recovery(d.Logger),
		middleware.AccessLog(d.Logger),
		middleware.CORS(d.Config.CORS.Origins()),
	)

	// 健康检查：/healthz 存活探针；/readyz 依赖就绪探针。
	r.GET("/healthz", func(c *gin.Context) {
		response.OK(c, gin.H{"status": "ok", "service": d.Config.App.Name})
	})
	r.GET("/readyz", readyHandler(d))

	api := r.Group("/api")
	portal := api.Group("/portal")
	admin := api.Group("/admin")

	// 双 Realm 鉴权分组：登录/刷新等公开接口挂 portal/admin，其余挂 authed 分组。
	portalAuth := portal.Group("", secmw.RequireRealm(d.JWT, jwt.RealmStudent, d.Session))
	adminAuth := admin.Group("", secmw.RequireRealm(d.JWT, jwt.RealmAdmin, d.Session))
	if d.DB != nil {
		adminAuth.Use(rbac.NewLoader(d.DB).Middleware())
	}

	// 业务模块路由注册。
	module.RegisterAll(
		contract.Deps{
			DB:      d.DB,
			JWT:     d.JWT,
			Session: d.Session,
			Logger:  d.Logger,
			Config:  d.Config,
			Storage: d.Storage,
		},
		contract.Groups{PortalPublic: portal, PortalAuth: portalAuth, AdminPublic: admin, AdminAuth: adminAuth},
	)

	// 仅用于本地验证鉴权链路的占位端点，接入真实业务后可移除。
	if !d.Config.IsProd() {
		portalAuth.GET("/_scaffold/ping", func(c *gin.Context) {
			response.OK(c, gin.H{"realm": jwt.RealmStudent, "userId": c.GetString(ctxkeys.UserID)})
		})
		adminAuth.GET("/_scaffold/ping", func(c *gin.Context) {
			response.OK(c, gin.H{"realm": jwt.RealmAdmin, "userId": c.GetString(ctxkeys.UserID)})
		})
	}

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, errs.ErrNotFound)
	})

	return r
}

func readyHandler(d Deps) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		checks := gin.H{}
		ok := true

		if d.DB != nil {
			if sqlDB, err := d.DB.DB(); err == nil && sqlDB.PingContext(ctx) == nil {
				checks["mysql"] = "ok"
			} else {
				checks["mysql"] = "down"
				ok = false
			}
		}
		if d.Redis != nil {
			if err := d.Redis.Ping(ctx).Err(); err == nil {
				checks["redis"] = "ok"
			} else {
				checks["redis"] = "down"
				ok = false
			}
		}

		if !ok {
			c.JSON(http.StatusServiceUnavailable, response.Body{
				Code:    errs.CodeInternal,
				Message: "dependencies not ready",
				Data:    checks,
				TraceID: c.GetString(ctxkeys.TraceID),
			})
			return
		}
		response.OK(c, checks)
	}
}
