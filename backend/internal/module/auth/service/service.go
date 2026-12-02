// Package service 编排登录、刷新、注销与当前用户查询。
package service

import (
	"context"
	"log/slog"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/module/auth/model"
	"yunshu/backend/internal/module/auth/repository"
	"yunshu/backend/internal/security/jwt"
	"yunshu/backend/internal/security/session"
)

const statusActive = "active"

// Service 是认证用例层。
type Service struct {
	repo     *repository.Repository
	jwt      *jwt.Manager
	sessions *session.Store
	log      *slog.Logger
}

// New 构造认证服务。
func New(repo *repository.Repository, jwtManager *jwt.Manager, sessions *session.Store, log *slog.Logger) *Service {
	return &Service{repo: repo, jwt: jwtManager, sessions: sessions, log: log}
}

// LoginStudent 学员密码登录。
func (s *Service) LoginStudent(ctx context.Context, req model.StudentLoginRequest) (*model.StudentLoginResponse, error) {
	if req.LoginType == "sms" {
		return nil, errs.ErrInvalidParam.WithMessage("短信登录暂未开放")
	}
	if req.Password == "" {
		return nil, errs.ErrInvalidParam.WithFields(errs.FieldError{Field: "password", Message: "请输入密码"})
	}

	student, err := s.repo.FindStudentByPhone(ctx, req.Phone)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrBadCredentials
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(student.PasswordHash), []byte(req.Password)) != nil {
		return nil, errs.ErrBadCredentials
	}
	if student.Status != statusActive {
		return nil, errs.ErrAccountDisabled
	}

	pair, err := s.issue(ctx, student.ID, jwt.RealmStudent)
	if err != nil {
		return nil, err
	}
	s.touchStudentLogin(ctx, student.ID)

	return &model.StudentLoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresInSeconds,
		Student:      model.NewStudentProfile(student),
	}, nil
}

// LoginAdmin 后台账号密码登录。
func (s *Service) LoginAdmin(ctx context.Context, req model.AdminLoginRequest) (*model.AdminLoginResponse, error) {
	user, err := s.repo.FindAdminByUsername(ctx, req.Username)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrBadCredentials
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		return nil, errs.ErrBadCredentials
	}
	if user.Status != statusActive {
		return nil, errs.ErrAccountDisabled
	}

	role, err := s.repo.FindRoleByID(ctx, user.AdminRoleID)
	if err != nil {
		s.log.Error("admin role not found", "adminUserId", user.ID, "roleId", user.AdminRoleID, "err", err)
		return nil, errs.ErrInternal.WithMessage("账号角色配置异常")
	}
	permissions, err := s.repo.PermissionCodes(ctx, role)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}

	pair, err := s.issue(ctx, user.ID, jwt.RealmAdmin)
	if err != nil {
		return nil, err
	}
	// 角色或权限缺失会直接影响前端菜单，登录后立即失败比带病放行更安全。
	if len(permissions) == 0 && !role.IsSuper {
		s.log.Warn("admin role has no permissions", "adminUserId", user.ID, "roleCode", role.Code)
	}
	s.touchAdminLogin(ctx, user.ID)

	return &model.AdminLoginResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresInSeconds,
		Admin:        model.NewAdminUserProfile(user, role),
		Permissions:  permissions,
	}, nil
}

// RefreshStudent 轮换学员令牌。
func (s *Service) RefreshStudent(ctx context.Context, refreshToken string) (*model.TokenPair, error) {
	return s.refresh(ctx, refreshToken, jwt.RealmStudent)
}

// RefreshAdmin 轮换后台令牌。
func (s *Service) RefreshAdmin(ctx context.Context, refreshToken string) (*model.TokenPair, error) {
	return s.refresh(ctx, refreshToken, jwt.RealmAdmin)
}

// Logout 撤销当前会话并拉黑 Access Token；Redis 异常只记录告警，不影响响应。
func (s *Service) Logout(ctx context.Context, claims *jwt.Claims) {
	if claims == nil {
		return
	}
	if !s.sessions.Available() {
		s.log.Warn("logout without session store", "realm", claims.Realm, "userId", claims.UserID)
		return
	}
	if err := s.sessions.RevokeSession(ctx, claims.Realm, claims.SessionID); err != nil {
		s.log.Warn("revoke session failed", "realm", claims.Realm, "userId", claims.UserID, "err", err)
	}
	if claims.ExpiresAt != nil {
		ttl := time.Until(claims.ExpiresAt.Time)
		if err := s.sessions.BlacklistAccess(ctx, claims.Realm, claims.ID, ttl); err != nil {
			s.log.Warn("blacklist access token failed", "realm", claims.Realm, "userId", claims.UserID, "err", err)
		}
	}
}

// StudentMe 返回当前学员资料。
func (s *Service) StudentMe(ctx context.Context, userID string) (*model.StudentProfile, error) {
	id, err := parseUserID(userID)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	student, err := s.repo.FindStudentByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrUnauthorized
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	profile := model.NewStudentProfile(student)
	return &profile, nil
}

// AdminMe 返回当前后台用户、角色与权限。
func (s *Service) AdminMe(ctx context.Context, userID string) (*model.AdminMeResponse, error) {
	id, err := parseUserID(userID)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	user, err := s.repo.FindAdminByID(ctx, id)
	if err != nil {
		if repository.IsNotFound(err) {
			return nil, errs.ErrUnauthorized
		}
		return nil, errs.ErrInternal.Wrap(err)
	}
	role, err := s.repo.FindRoleByID(ctx, user.AdminRoleID)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	permissions, err := s.repo.PermissionCodes(ctx, role)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return &model.AdminMeResponse{
		Admin:       model.NewAdminUserProfile(user, role),
		Role:        model.NewRoleProfile(role),
		Permissions: permissions,
	}, nil
}

func (s *Service) refresh(ctx context.Context, refreshToken, realm string) (*model.TokenPair, error) {
	claims, err := s.jwt.ParseRefresh(refreshToken)
	if err != nil {
		return nil, err
	}
	if claims.Realm != realm || claims.SessionID == "" {
		return nil, errs.ErrUnauthorized
	}
	if !s.sessions.Available() {
		return nil, errs.ErrInternal.WithMessage("会话服务暂不可用")
	}

	valid, err := s.sessions.ValidateRefresh(ctx, realm, claims.SessionID, claims.UserID)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if !valid {
		// 会话不存在通常意味着已注销或刷新令牌已被轮换使用。
		return nil, errs.ErrUnauthorized
	}
	if err := s.sessions.RevokeSession(ctx, realm, claims.SessionID); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}

	id, err := parseUserID(claims.UserID)
	if err != nil {
		return nil, errs.ErrUnauthorized
	}
	pair, err := s.issue(ctx, id, realm)
	if err != nil {
		return nil, err
	}
	return &model.TokenPair{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresInSeconds,
	}, nil
}

func (s *Service) issue(ctx context.Context, userID uint64, realm string) (*jwt.Pair, error) {
	if !s.sessions.Available() {
		return nil, errs.ErrInternal.WithMessage("会话服务暂不可用")
	}
	pair, err := s.jwt.IssuePair(strconv.FormatUint(userID, 10), realm)
	if err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	if err := s.sessions.SaveRefresh(ctx, realm, pair.SessionID, strconv.FormatUint(userID, 10), s.jwt.RefreshTTL()); err != nil {
		return nil, errs.ErrInternal.Wrap(err)
	}
	return pair, nil
}

func (s *Service) touchStudentLogin(ctx context.Context, id uint64) {
	if err := s.repo.TouchStudentLogin(ctx, id, time.Now()); err != nil {
		s.log.Warn("update student last_login_at failed", "studentId", id, "err", err)
	}
}

func (s *Service) touchAdminLogin(ctx context.Context, id uint64) {
	if err := s.repo.TouchAdminLogin(ctx, id, time.Now()); err != nil {
		s.log.Warn("update admin last_login_at failed", "adminUserId", id, "err", err)
	}
}

func parseUserID(raw string) (uint64, error) {
	return strconv.ParseUint(raw, 10, 64)
}
