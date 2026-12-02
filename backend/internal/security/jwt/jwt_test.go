package jwt

import (
	"errors"
	"testing"

	"yunshu/backend/internal/common/errs"
	"yunshu/backend/internal/config"
)

func newTestManager() *Manager {
	return NewManager(config.JWTConfig{
		Issuer:         "yunshu-test",
		AccessSecret:   "test-access-secret",
		RefreshSecret:  "test-refresh-secret",
		AccessTTLHours: 2,
		RefreshTTLDays: 7,
	})
}

func TestIssueAndParseAccessToken(t *testing.T) {
	m := newTestManager()

	pair, err := m.IssuePair("1001", RealmStudent)
	if err != nil {
		t.Fatalf("IssuePair: %v", err)
	}
	if pair.AccessToken == "" || pair.RefreshToken == "" {
		t.Fatal("expected non-empty token pair")
	}

	claims, err := m.ParseAccess(pair.AccessToken)
	if err != nil {
		t.Fatalf("ParseAccess: %v", err)
	}
	if claims.UserID != "1001" || claims.Realm != RealmStudent {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}

func TestRefreshTokenCannotBeUsedAsAccessToken(t *testing.T) {
	m := newTestManager()

	pair, err := m.IssuePair("2002", RealmAdmin)
	if err != nil {
		t.Fatalf("IssuePair: %v", err)
	}

	if _, err := m.ParseAccess(pair.RefreshToken); err == nil {
		t.Fatal("expected refresh token to be rejected as access token")
	}
}

func TestIssuePairRejectsUnknownRealm(t *testing.T) {
	m := newTestManager()

	if _, err := m.IssuePair("1001", "guest"); err == nil {
		t.Fatal("expected invalid realm error")
	}
}

func TestParseTamperedTokenReturnsUnauthorized(t *testing.T) {
	m := newTestManager()

	_, err := m.ParseAccess("not-a-jwt-token")
	if err == nil {
		t.Fatal("expected error for malformed token")
	}
	var appErr *errs.Error
	if !errors.As(err, &appErr) || appErr.Code != errs.CodeUnauthorized {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}
