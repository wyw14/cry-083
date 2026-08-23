package security

import (
	"context"
	"testing"
	"time"

	domain "github.com/wyw14/cry-083/internal/domain/security"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestShortAccessAndRevocableRefreshTokens(t *testing.T) {
	store := memory.New()
	fixed := clock.NewManualTimeline(time.Unix(1000, 0).UTC())
	service := NewService(store, fixed, store, "test-signing-key-with-enough-bytes", 15*time.Minute, time.Hour)
	user, err := service.Register(context.Background(), "tenant", "engineer@example.local", "VeryStrongPass!", []domain.Role{domain.Engineer})
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := service.Login(context.Background(), "tenant", user.Email, "VeryStrongPass!")
	if err != nil {
		t.Fatal(err)
	}
	claims, err := service.ParseAccess(tokens.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Subject != user.ID || claims.TenantID != "tenant" {
		t.Fatalf("wrong claims: %+v", claims)
	}
	refreshed, err := service.Refresh(context.Background(), tokens.RefreshToken)
	if err != nil {
		t.Fatal(err)
	}
	if refreshed.RefreshToken == tokens.RefreshToken {
		t.Fatal("refresh token was reused")
	}
	if _, err := service.Refresh(context.Background(), tokens.RefreshToken); err == nil {
		t.Fatal("revoked refresh token was accepted")
	}
	fixed.Elapse(16 * time.Minute)
	if _, err := service.ParseAccess(tokens.AccessToken); err == nil {
		t.Fatal("expired access token was accepted")
	}
}
