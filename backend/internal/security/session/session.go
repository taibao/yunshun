// Package session 用 Redis 管理登录会话：刷新令牌登记、会话撤销与 Access Token 黑名单。
package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Store 是基于 Redis 的会话存储。
type Store struct {
	rdb *redis.Client
}

// New 构造会话存储；rdb 为 nil 时 Available 返回 false。
func New(rdb *redis.Client) *Store {
	return &Store{rdb: rdb}
}

// Available 判断 Redis 是否已就绪。
func (s *Store) Available() bool {
	return s != nil && s.rdb != nil
}

// SaveRefresh 登记一个刷新会话，TTL 与 Refresh Token 有效期一致。
func (s *Store) SaveRefresh(ctx context.Context, realm, sessionID, userID string, ttl time.Duration) error {
	if !s.Available() {
		return errors.New("session store unavailable")
	}
	if err := s.rdb.Set(ctx, refreshKey(realm, sessionID), userID, ttl).Err(); err != nil {
		return fmt.Errorf("save refresh session: %w", err)
	}
	return nil
}

// ValidateRefresh 校验刷新会话存在且属于该用户。
func (s *Store) ValidateRefresh(ctx context.Context, realm, sessionID, userID string) (bool, error) {
	if !s.Available() {
		return false, errors.New("session store unavailable")
	}
	value, err := s.rdb.Get(ctx, refreshKey(realm, sessionID)).Result()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("get refresh session: %w", err)
	}
	return value == userID, nil
}

// RevokeSession 撤销刷新会话；重复撤销不报错。
func (s *Store) RevokeSession(ctx context.Context, realm, sessionID string) error {
	if !s.Available() {
		return errors.New("session store unavailable")
	}
	if err := s.rdb.Del(ctx, refreshKey(realm, sessionID)).Err(); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

// BlacklistAccess 在 Access Token 剩余有效期内将其加入黑名单（注销后立即失效）。
func (s *Store) BlacklistAccess(ctx context.Context, realm, tokenID string, ttl time.Duration) error {
	if !s.Available() {
		return errors.New("session store unavailable")
	}
	if tokenID == "" || ttl <= 0 {
		return nil
	}
	if err := s.rdb.Set(ctx, blacklistKey(realm, tokenID), "1", ttl).Err(); err != nil {
		return fmt.Errorf("blacklist access token: %w", err)
	}
	return nil
}

// IsAccessBlacklisted 判断 Access Token 是否已注销。
func (s *Store) IsAccessBlacklisted(ctx context.Context, realm, tokenID string) (bool, error) {
	if !s.Available() {
		return false, errors.New("session store unavailable")
	}
	if tokenID == "" {
		return false, nil
	}
	n, err := s.rdb.Exists(ctx, blacklistKey(realm, tokenID)).Result()
	if err != nil {
		return false, fmt.Errorf("check access blacklist: %w", err)
	}
	return n > 0, nil
}

func refreshKey(realm, sessionID string) string {
	return "auth:refresh:" + realm + ":" + sessionID
}

func blacklistKey(realm, tokenID string) string {
	return "auth:blacklist:" + realm + ":" + tokenID
}
