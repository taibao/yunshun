// Package jwt 提供双 Realm 的 JWT 签发与解析。
package jwt

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/config"
)

// Realm 认证域。
const (
	RealmStudent = "student"
	RealmAdmin   = "admin"
)

// Claims 是本项目的令牌声明。
//
// SessionID 让同一登录会话的 Access/Refresh 令牌可被一起撤销；
// RegisteredClaims.ID（jti）用于 Access Token 注销黑名单。
type Claims struct {
	UserID    string `json:"uid"`
	Realm     string `json:"realm"`
	SessionID string `json:"sid"`
	jwtlib.RegisteredClaims
}

// Pair 是登录成功后返回的令牌对。
type Pair struct {
	AccessToken      string
	RefreshToken     string
	ExpiresInSeconds int
	SessionID        string
	AccessJTI        string
	AccessExpiresAt  time.Time
}

// Manager 签发与解析令牌。
type Manager struct {
	issuer        string
	accessSecret  []byte
	refreshSecret []byte
	accessTTL     time.Duration
	refreshTTL    time.Duration
}

// NewManager 构造令牌管理器。
func NewManager(cfg config.JWTConfig) *Manager {
	return &Manager{
		issuer:        cfg.Issuer,
		accessSecret:  []byte(cfg.AccessSecret),
		refreshSecret: []byte(cfg.RefreshSecret),
		accessTTL:     time.Duration(cfg.AccessTTLHours) * time.Hour,
		refreshTTL:    time.Duration(cfg.RefreshTTLDays) * 24 * time.Hour,
	}
}

// IssuePair 为指定用户签发 Access/Refresh 令牌。
func (m *Manager) IssuePair(userID, realm string) (*Pair, error) {
	if userID == "" || (realm != RealmStudent && realm != RealmAdmin) {
		return nil, fmt.Errorf("invalid userID or realm")
	}

	now := time.Now()
	sessionID, err := randomID()
	if err != nil {
		return nil, err
	}
	accessJTI, err := randomID()
	if err != nil {
		return nil, err
	}
	refreshJTI, err := randomID()
	if err != nil {
		return nil, err
	}
	accessExpiresAt := now.Add(m.accessTTL)

	accessClaims := Claims{
		UserID:    userID,
		Realm:     realm,
		SessionID: sessionID,
		RegisteredClaims: jwtlib.RegisteredClaims{
			ID:        accessJTI,
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwtlib.NewNumericDate(now),
			NotBefore: jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(accessExpiresAt),
		},
	}
	refreshClaims := Claims{
		UserID:    userID,
		Realm:     realm,
		SessionID: sessionID,
		RegisteredClaims: jwtlib.RegisteredClaims{
			ID:        refreshJTI,
			Issuer:    m.issuer,
			Subject:   userID,
			IssuedAt:  jwtlib.NewNumericDate(now),
			NotBefore: jwtlib.NewNumericDate(now),
			ExpiresAt: jwtlib.NewNumericDate(now.Add(m.refreshTTL)),
		},
	}

	access, err := m.sign(accessClaims, m.accessSecret)
	if err != nil {
		return nil, err
	}
	refresh, err := m.sign(refreshClaims, m.refreshSecret)
	if err != nil {
		return nil, err
	}
	return &Pair{
		AccessToken:      access,
		RefreshToken:     refresh,
		ExpiresInSeconds: int(m.accessTTL.Seconds()),
		SessionID:        sessionID,
		AccessJTI:        accessJTI,
		AccessExpiresAt:  accessExpiresAt,
	}, nil
}

func randomID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate token id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// ParseAccess 校验并解析 Access Token。
func (m *Manager) ParseAccess(token string) (*Claims, error) {
	return m.parse(token, m.accessSecret)
}

// ParseRefresh 校验并解析 Refresh Token。
func (m *Manager) ParseRefresh(token string) (*Claims, error) {
	return m.parse(token, m.refreshSecret)
}

// AccessTTL 返回 Access Token 有效期，供服务端记录。
func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

// RefreshTTL 返回 Refresh Token 有效期。
func (m *Manager) RefreshTTL() time.Duration { return m.refreshTTL }

func (m *Manager) sign(claims Claims, secret []byte) (string, error) {
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	signed, err := token.SignedString(secret)
	if err != nil {
		return "", fmt.Errorf("sign jwt: %w", err)
	}
	return signed, nil
}

func (m *Manager) parse(token string, secret []byte) (*Claims, error) {
	claims := &Claims{}
	parsed, err := jwtlib.ParseWithClaims(token, claims, func(t *jwtlib.Token) (any, error) {
		if _, ok := t.Method.(*jwtlib.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return secret, nil
	}, jwtlib.WithIssuer(m.issuer), jwtlib.WithValidMethods([]string{"HS256"}))

	if err != nil {
		if errors.Is(err, jwtlib.ErrTokenExpired) {
			return nil, errs.ErrTokenExpired
		}
		return nil, errs.ErrUnauthorized
	}
	if !parsed.Valid || claims.Realm == "" || claims.UserID == "" {
		return nil, errs.ErrUnauthorized
	}
	return claims, nil
}
