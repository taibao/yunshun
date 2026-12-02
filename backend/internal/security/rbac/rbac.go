// Package rbac 提供后台权限码校验中间件。
//
// 权限集合由后台登录/鉴权服务在认证通过后写入 gin.Context：
//   - ctxkeys.Permissions: []string
//   - ctxkeys.IsSuper:     bool
package rbac

import (
	"github.com/gin-gonic/gin"

	"yunshu/backend/internal/common/ctxkeys"
	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/common/response"
)

// IsSuper 判断当前用户是否超级管理员。
func IsSuper(c *gin.Context) bool {
	v, ok := c.Get(ctxkeys.IsSuper)
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}

// Permissions 返回当前用户的权限码集合。
func Permissions(c *gin.Context) []string {
	v, ok := c.Get(ctxkeys.Permissions)
	if !ok {
		return nil
	}
	perms, _ := v.([]string)
	return perms
}

// Has 判断是否拥有某个权限码（超管始终为 true）。
func Has(c *gin.Context, code string) bool {
	if IsSuper(c) {
		return true
	}
	for _, p := range Permissions(c) {
		if p == code {
			return true
		}
	}
	return false
}

// Require 要求具备任一权限码（超管放行）。
func Require(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if IsSuper(c) {
			c.Next()
			return
		}
		owned := Permissions(c)
		for _, want := range codes {
			for _, got := range owned {
				if got == want {
					c.Next()
					return
				}
			}
		}
		response.Fail(c, errs.ErrForbidden)
	}
}

// RequireAll 要求同时具备全部权限码（超管放行）。
func RequireAll(codes ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if IsSuper(c) {
			c.Next()
			return
		}
		owned := Permissions(c)
		for _, want := range codes {
			found := false
			for _, got := range owned {
				if got == want {
					found = true
					break
				}
			}
			if !found {
				response.Fail(c, errs.ErrForbidden)
				return
			}
		}
		c.Next()
	}
}

// RequireSuper 仅允许超级管理员访问（角色管理、日志清空、用户删除等）。
func RequireSuper() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !IsSuper(c) {
			response.Fail(c, errs.ErrForbidden)
			return
		}
		c.Next()
	}
}

// Set 供认证服务在登录/鉴权后写入权限上下文。
func Set(c *gin.Context, permissions []string, isSuper bool) {
	c.Set(ctxkeys.Permissions, permissions)
	c.Set(ctxkeys.IsSuper, isSuper)
}
