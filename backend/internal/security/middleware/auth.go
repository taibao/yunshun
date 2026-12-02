// Package middleware 提供认证中间件。
package middleware

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
	"yunshu/backend/internal/security/jwt"
)

// AccessChecker 检查 Access Token 是否已被注销。
// 由 Redis 会话存储实现；传 nil 表示跳过黑名单检查（仅测试或降级场景）。
type AccessChecker interface {
	IsAccessBlacklisted(ctx context.Context, realm, tokenID string) (bool, error)
}

// RequireRealm 校验 Bearer Token 并限定认证域。
func RequireRealm(manager *jwt.Manager, realm string, checker AccessChecker) gin.HandlerFunc {
	return requireRealm(manager, checker, realm)
}

// RequireRealmEither 允许两个域之一访问（一般仅用于共享端点）。
func RequireRealmEither(manager *jwt.Manager, checker AccessChecker, realms ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(realms))
	for _, r := range realms {
		allowed[r] = struct{}{}
	}
	return func(c *gin.Context) {
		claims, ok := authenticate(c, manager, checker)
		if !ok {
			return
		}
		if _, allowedRealm := allowed[claims.Realm]; !allowedRealm {
			response.Fail(c, errs.ErrForbidden)
			return
		}
		setClaims(c, claims)
		c.Next()
	}
}

func requireRealm(manager *jwt.Manager, checker AccessChecker, realm string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := authenticate(c, manager, checker)
		if !ok {
			return
		}
		if claims.Realm != realm {
			response.Fail(c, errs.ErrForbidden)
			return
		}
		setClaims(c, claims)
		c.Next()
	}
}

func authenticate(c *gin.Context, manager *jwt.Manager, checker AccessChecker) (*jwt.Claims, bool) {
	raw := strings.TrimSpace(c.GetHeader("Authorization"))
	if raw == "" || !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
		response.Fail(c, errs.ErrUnauthorized)
		return nil, false
	}
	token := strings.TrimSpace(raw[len("bearer "):])
	if token == "" {
		response.Fail(c, errs.ErrUnauthorized)
		return nil, false
	}

	claims, err := manager.ParseAccess(token)
	if err != nil {
		response.Fail(c, err)
		return nil, false
	}

	if checker != nil {
		revoked, err := checker.IsAccessBlacklisted(c.Request.Context(), claims.Realm, claims.ID)
		if err != nil {
			response.Fail(c, errs.ErrInternal.WithMessage("会话服务暂不可用"))
			return nil, false
		}
		if revoked {
			response.Fail(c, errs.ErrUnauthorized)
			return nil, false
		}
	}
	return claims, true
}

func setClaims(c *gin.Context, claims *jwt.Claims) {
	c.Set(ctxkeys.UserID, claims.UserID)
	c.Set(ctxkeys.Realm, claims.Realm)
	c.Set(ctxkeys.Claims, claims)
}
