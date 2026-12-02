package rbac

import (
	"errors"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
)

// Loader 在认证通过后加载后台用户的角色与权限，写入请求上下文。
//
// 当前每次请求查询数据库：后台访问量低，保证权限变更即时生效；
// 后续可按设计文档引入 Redis 缓存并在授权变更时主动失效。
type Loader struct {
	db *gorm.DB
}

// NewLoader 构造权限加载器。
func NewLoader(db *gorm.DB) *Loader {
	return &Loader{db: db}
}

// Middleware 返回 gin 中间件，需挂在后台 Realm 认证之后。
func (l *Loader) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := strconv.ParseUint(c.GetString(ctxkeys.UserID), 10, 64)
		if err != nil {
			response.Fail(c, errs.ErrUnauthorized)
			return
		}

		var user struct {
			ID          uint64
			Username    string
			Status      string
			AdminRoleID uint64
		}
		err = l.db.WithContext(c.Request.Context()).
			Table("admin_user").
			Select("id, username, status, admin_role_id").
			Where("id = ? AND deleted_at IS NULL", userID).
			Take(&user).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				response.Fail(c, errs.ErrUnauthorized)
				return
			}
			response.Fail(c, errs.ErrInternal.Wrap(err))
			return
		}
		if user.Status != "active" {
			response.Fail(c, errs.ErrAccountDisabled)
			return
		}

		var role struct {
			ID      uint64
			IsSuper bool
		}
		if err := l.db.WithContext(c.Request.Context()).
			Table("admin_role").
			Select("id, is_super").
			Where("id = ? AND deleted_at IS NULL", user.AdminRoleID).
			Take(&role).Error; err != nil {
			response.Fail(c, errs.ErrInternal.WithMessage("账号角色配置异常"))
			return
		}

		permissions, err := l.permissions(c, role.ID, role.IsSuper)
		if err != nil {
			response.Fail(c, errs.ErrInternal.Wrap(err))
			return
		}

		Set(c, permissions, role.IsSuper)
		c.Set(ctxkeys.OperatorName, user.Username)
		c.Next()
	}
}

func (l *Loader) permissions(c *gin.Context, roleID uint64, isSuper bool) ([]string, error) {
	codes := make([]string, 0, 33)
	query := l.db.WithContext(c.Request.Context()).Table("permission")
	if isSuper {
		return codes, query.Order("id").Pluck("code", &codes).Error
	}
	err := l.db.WithContext(c.Request.Context()).
		Table("permission").
		Joins("JOIN admin_role_permission AS arp ON arp.permission_id = permission.id").
		Where("arp.admin_role_id = ?", roleID).
		Order("permission.id").
		Pluck("permission.code", &codes).Error
	return codes, err
}
