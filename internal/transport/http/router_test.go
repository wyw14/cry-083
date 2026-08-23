package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	securityapp "github.com/wyw14/cry-083/internal/application/security"
	domain "github.com/wyw14/cry-083/internal/domain/security"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
	"go.uber.org/zap"
)

func TestProtectedEndpointReturnsStableErrorEnvelope(t *testing.T) {
	store := memory.New()
	service := securityapp.NewService(store, clock.NewManualTimeline(time.Unix(100, 0).UTC()), store, "test-signing-key-with-enough-bytes", time.Hour, time.Hour)
	router := NewRouter(Services{Security: service}, zap.NewNop(), "http://localhost:5173", 100)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/gate/consumer/scores/score", nil)
	request.Header.Set("X-Request-ID", "request-123")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", response.Code)
	}
	var body struct {
		Error errorBody `json:"error"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error.Code != "UNAUTHORIZED" || body.Error.RequestID != "request-123" || body.Error.Fields == nil {
		t.Fatalf("unstable error body: %+v", body.Error)
	}
}

func TestResourceRoleIsCheckedServerSide(t *testing.T) {
	store := memory.New()
	service := securityapp.NewService(store, clock.NewManualTimeline(time.Unix(100, 0).UTC()), store, "test-signing-key-with-enough-bytes", time.Hour, time.Hour)
	_, err := service.Register(context.Background(), "tenant", "engineer@example.local", "VeryStrongPass!", []domain.Role{domain.Engineer})
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := service.Login(context.Background(), "tenant", "engineer@example.local", "VeryStrongPass!")
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Services{Security: service}, zap.NewNop(), "http://localhost:5173", 100)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/gate/consumer/scores/score", nil)
	request.Header.Set("Authorization", "Bearer "+tokens.AccessToken)
	response := httptest.NewRecorder()
	router.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatalf("engineer reached consumer gate: %d", response.Code)
	}
}
