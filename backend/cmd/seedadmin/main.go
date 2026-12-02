// Command seedadmin 创建或重置一个超级管理员账号。
//
// 设计文档 scripts/init 约定初始化管理员账号；本项目用命令实现，避免在 seed.sql 中写死密码哈希。
//
// 用法：
//
//	ADMIN_USERNAME=admin ADMIN_PASSWORD='...' go run ./cmd/seedadmin
//
// 未提供 ADMIN_PASSWORD 时使用开发默认密码 Admin@123456，仅限本地环境。
package main

import (
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"yunshu/backend/internal/config"
)

const defaultDevPassword = "Admin@123456"

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seedadmin failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	username := strings.TrimSpace(os.Getenv("ADMIN_USERNAME"))
	if username == "" {
		username = "admin"
	}
	password := os.Getenv("ADMIN_PASSWORD")
	usedDefault := false
	if password == "" {
		password = defaultDevPassword
		usedDefault = true
	}
	if len(password) < 8 || len(password) > 72 {
		return fmt.Errorf("ADMIN_PASSWORD 长度需在 8–72 位之间")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	db, err := sql.Open("mysql", cfg.DB.DSN())
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer func() { _ = db.Close() }()

	var roleID uint64
	var roleName string
	if err := db.QueryRow(
		"SELECT id, name FROM admin_role WHERE is_super = 1 AND deleted_at IS NULL LIMIT 1",
	).Scan(&roleID, &roleName); err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("未找到超级管理员角色，请先执行 seed.sql")
		}
		return fmt.Errorf("query super role: %w", err)
	}

	_, err = db.Exec(`
		INSERT INTO admin_user (username, password_hash, email, department, admin_role_id, status)
		VALUES (?, ?, ?, '平台管理', ?, 'active')
		ON DUPLICATE KEY UPDATE
			password_hash = VALUES(password_hash),
			admin_role_id = VALUES(admin_role_id),
			status = 'active',
			deleted_at = NULL`,
		username, string(hash), "", roleID,
	)
	if err != nil {
		return fmt.Errorf("upsert admin user: %w", err)
	}

	fmt.Printf("admin account ready: username=%s role=%s\n", username, roleName)
	if usedDefault {
		fmt.Printf("WARNING: 使用了开发默认密码 %s，部署前请通过 ADMIN_PASSWORD 重新执行覆盖。\n", defaultDevPassword)
	}
	return nil
}
