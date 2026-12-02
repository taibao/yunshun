// Command seedstudent 创建或重置一个开发用学员账号。
//
// 用法：
//
//	STUDENT_PHONE=13800138000 STUDENT_PASSWORD='...' go run ./cmd/seedstudent
//
// 未提供参数时使用 phone=13800138000、password=Student@123456，仅限本地开发。
package main

import (
	"database/sql"
	"fmt"
	"os"
	"regexp"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"yunshu/backend/internal/config"
)

const (
	defaultPhone    = "13800138000"
	defaultPassword = "Student@123456"
)

var phoneRegexp = regexp.MustCompile(`^1[3-9]\d{9}$`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "seedstudent failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	phone := strings.TrimSpace(os.Getenv("STUDENT_PHONE"))
	if phone == "" {
		phone = defaultPhone
	}
	if !phoneRegexp.MatchString(phone) {
		return fmt.Errorf("STUDENT_PHONE 格式不正确")
	}

	password := os.Getenv("STUDENT_PASSWORD")
	usedDefault := false
	if password == "" {
		password = defaultPassword
		usedDefault = true
	}
	if len(password) < 6 || len(password) > 72 {
		return fmt.Errorf("STUDENT_PASSWORD 长度需在 6–72 位之间")
	}

	nickname := strings.TrimSpace(os.Getenv("STUDENT_NICKNAME"))
	if nickname == "" {
		nickname = "学员" + phone[len(phone)-4:]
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

	_, err = db.Exec(`
		INSERT INTO student (phone, password_hash, nickname, status)
		VALUES (?, ?, ?, 'active')
		ON DUPLICATE KEY UPDATE
			password_hash = VALUES(password_hash),
			nickname = VALUES(nickname),
			status = 'active',
			deleted_at = NULL`,
		phone, string(hash), nickname,
	)
	if err != nil {
		return fmt.Errorf("upsert student: %w", err)
	}

	fmt.Printf("student account ready: phone=%s nickname=%s\n", phone, nickname)
	if usedDefault {
		fmt.Printf("WARNING: 使用了开发默认密码 %s，请勿用于生产。\n", defaultPassword)
	}
	return nil
}
