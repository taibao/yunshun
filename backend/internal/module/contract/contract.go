// Package contract 定义业务模块注册时共享的依赖与路由分组，
// 避免 module 包与具体业务包之间产生循环依赖。
package contract

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"yunshu/backend/internal/config"
	"yunshu/backend/internal/integration/storage"
	"yunshu/backend/internal/security/jwt"
	"yunshu/backend/internal/security/session"
)

// Deps 是模块可使用的公共依赖。
type Deps struct {
	DB      *gorm.DB
	JWT     *jwt.Manager
	Session *session.Store
	Logger  *slog.Logger
	Config  *config.Config
	Storage *storage.Storage
}

// Groups 是顶层路由分组。
//
//   - PortalPublic / AdminPublic：无需登录；
//   - PortalAuth / AdminAuth：已通过对应 Realm 的 JWT 校验。
type Groups struct {
	PortalPublic *gin.RouterGroup
	PortalAuth   *gin.RouterGroup
	AdminPublic  *gin.RouterGroup
	AdminAuth    *gin.RouterGroup
}
