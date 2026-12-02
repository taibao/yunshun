package model

import (
	"fmt"
	"strconv"
	"time"
)

// 时间与前端约定：Asia/Shanghai 的 YYYY-MM-DD HH:mm:ss，无时区后缀。
const timeLayout = "2006-01-02 15:04:05"

// StudentLoginRequest 学员登录参数。
type StudentLoginRequest struct {
	LoginType string `json:"loginType" binding:"omitempty,oneof=password sms"`
	Phone     string `json:"phone" binding:"required,phone"`
	Password  string `json:"password" binding:"omitempty,min=6,max=20"`
	SmsCode   string `json:"smsCode" binding:"omitempty,len=6"`
}

// AdminLoginRequest 后台登录参数。
type AdminLoginRequest struct {
	Username string `json:"username" binding:"required,min=1,max=50"`
	Password string `json:"password" binding:"required,min=6,max=72"`
}

// RefreshRequest 刷新令牌参数。
type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

// TokenPair 令牌对。
type TokenPair struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"`
}

// StudentProfile 学员资料，手机号按前台规范掩码。
type StudentProfile struct {
	ID           string  `json:"id"`
	Phone        string  `json:"phone"`
	Nickname     string  `json:"nickname"`
	Gender       *string `json:"gender"`
	AvatarURL    *string `json:"avatarUrl"`
	Email        *string `json:"email"`
	Status       string  `json:"status"`
	LastLoginAt  *string `json:"lastLoginAt"`
	RegisterTime string  `json:"registerTime"`
}

// StudentLoginResponse 学员登录响应。
type StudentLoginResponse struct {
	AccessToken  string         `json:"accessToken"`
	RefreshToken string         `json:"refreshToken"`
	ExpiresIn    int            `json:"expiresIn"`
	Student      StudentProfile `json:"student"`
}

// AdminUserProfile 后台用户资料。
type AdminUserProfile struct {
	ID          string  `json:"id"`
	Username    string  `json:"username"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Department  *string `json:"department"`
	RoleID      string  `json:"roleId"`
	RoleName    string  `json:"roleName"`
	IsSuper     bool    `json:"isSuper"`
	Status      string  `json:"status"`
	LastLoginAt *string `json:"lastLoginAt"`
	CreatedAt   string  `json:"createdAt"`
}

// RoleProfile 角色信息。
type RoleProfile struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	IsSuper   bool   `json:"isSuper"`
	IsBuiltin bool   `json:"isBuiltin"`
}

// AdminLoginResponse 后台登录响应。
type AdminLoginResponse struct {
	AccessToken  string           `json:"accessToken"`
	RefreshToken string           `json:"refreshToken"`
	ExpiresIn    int              `json:"expiresIn"`
	Admin        AdminUserProfile `json:"admin"`
	Permissions  []string         `json:"permissions"`
}

// AdminMeResponse 后台当前用户响应。
type AdminMeResponse struct {
	Admin       AdminUserProfile `json:"admin"`
	Role        RoleProfile      `json:"role"`
	Permissions []string         `json:"permissions"`
}

// LogoutResponse 注销响应。
type LogoutResponse struct {
	LoggedOut bool `json:"loggedOut"`
}

// NewStudentProfile 把实体转为前台资料。
func NewStudentProfile(s *Student) StudentProfile {
	return StudentProfile{
		ID:           formatID(s.ID),
		Phone:        maskPhone(s.Phone),
		Nickname:     s.Nickname,
		Gender:       s.Gender,
		AvatarURL:    s.AvatarURL,
		Email:        s.Email,
		Status:       s.Status,
		LastLoginAt:  formatTimePtr(s.LastLoginAt),
		RegisterTime: formatTime(s.CreatedAt),
	}
}

// NewAdminUserProfile 把实体与角色转为后台资料。
func NewAdminUserProfile(u *AdminUser, role *AdminRole) AdminUserProfile {
	return AdminUserProfile{
		ID:          formatID(u.ID),
		Username:    u.Username,
		Phone:       u.Phone,
		Email:       u.Email,
		Department:  u.Department,
		RoleID:      formatID(role.ID),
		RoleName:    role.Name,
		IsSuper:     role.IsSuper,
		Status:      u.Status,
		LastLoginAt: formatTimePtr(u.LastLoginAt),
		CreatedAt:   formatTime(u.CreatedAt),
	}
}

// NewRoleProfile 把角色实体转为响应对象。
func NewRoleProfile(r *AdminRole) RoleProfile {
	return RoleProfile{
		ID:        formatID(r.ID),
		Name:      r.Name,
		Code:      r.Code,
		IsSuper:   r.IsSuper,
		IsBuiltin: r.IsBuiltin,
	}
}

func formatID(id uint64) string {
	return strconv.FormatUint(id, 10)
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.In(shanghai()).Format(timeLayout)
}

func formatTimePtr(t *time.Time) *string {
	if t == nil || t.IsZero() {
		return nil
	}
	s := formatTime(*t)
	return &s
}

func maskPhone(phone string) string {
	if len(phone) < 7 {
		return phone
	}
	return fmt.Sprintf("%s****%s", phone[:3], phone[len(phone)-4:])
}

func shanghai() *time.Location {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return time.FixedZone("CST", 8*3600)
	}
	return loc
}
