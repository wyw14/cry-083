package security

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	domain "github.com/wyw14/cry-083/internal/domain/security"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"golang.org/x/crypto/bcrypt"
)

var ErrUnauthorized = errors.New("invalid credentials or token")

type Repository interface {
	SaveUser(context.Context, domain.User) error
	GetUserByEmail(context.Context, string, string) (domain.User, error)
	GetUser(context.Context, string, string) (domain.User, error)
	SaveRefreshToken(context.Context, domain.RefreshToken) error
	GetRefreshToken(context.Context, string) (domain.RefreshToken, error)
}
type IDGenerator interface{ New(string) string }

type Claims struct {
	Subject   string        `json:"sub"`
	TenantID  string        `json:"tenant_id"`
	Roles     []domain.Role `json:"roles"`
	ExpiresAt int64         `json:"exp"`
	IssuedAt  int64         `json:"iat"`
}
type Tokens struct {
	AccessToken      string    `json:"access_token"`
	RefreshToken     string    `json:"refresh_token"`
	AccessExpiresAt  time.Time `json:"access_expires_at"`
	RefreshExpiresAt time.Time `json:"refresh_expires_at"`
}

type Service struct {
	repository            Repository
	clock                 clock.TimeSource
	ids                   IDGenerator
	signingKey            []byte
	accessTTL, refreshTTL time.Duration
}

func NewService(repository Repository, clk clock.TimeSource, ids IDGenerator, key string, accessTTL, refreshTTL time.Duration) *Service {
	return &Service{repository: repository, clock: clk, ids: ids, signingKey: []byte(key), accessTTL: accessTTL, refreshTTL: refreshTTL}
}

func (s *Service) Register(ctx context.Context, tenantID, email, password string, roles []domain.Role) (domain.User, error) {
	if tenantID == "" || !strings.Contains(email, "@") || len(password) < 12 {
		return domain.User{}, errors.New("tenant, valid email and a 12 character password are required")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}
	user, err := domain.NewUser(s.ids.New("user"), tenantID, strings.ToLower(strings.TrimSpace(email)), hash, roles, s.clock.UTCNow())
	if err != nil {
		return domain.User{}, err
	}
	if err := s.repository.SaveUser(ctx, user); err != nil {
		return domain.User{}, err
	}
	return user, nil
}

func (s *Service) Login(ctx context.Context, tenantID, email, password string) (Tokens, error) {
	user, err := s.repository.GetUserByEmail(ctx, tenantID, strings.ToLower(strings.TrimSpace(email)))
	if err != nil || !user.Enabled {
		return Tokens{}, ErrUnauthorized
	}
	if err := bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)); err != nil {
		return Tokens{}, ErrUnauthorized
	}
	return s.issue(ctx, user)
}

func (s *Service) Refresh(ctx context.Context, rawToken string) (Tokens, error) {
	digest := tokenDigest(rawToken)
	stored, err := s.repository.GetRefreshToken(ctx, digest)
	if err != nil || stored.RevokedAt != nil || !stored.ExpiresAt.After(s.clock.UTCNow()) {
		return Tokens{}, ErrUnauthorized
	}
	user, err := s.repository.GetUser(ctx, stored.TenantID, stored.UserID)
	if err != nil || !user.Enabled {
		return Tokens{}, ErrUnauthorized
	}
	if err := stored.Revoke(s.clock.UTCNow(), stored.Version); err != nil {
		return Tokens{}, ErrUnauthorized
	}
	if err := s.repository.SaveRefreshToken(ctx, stored); err != nil {
		return Tokens{}, err
	}
	return s.issue(ctx, user)
}

func (s *Service) Revoke(ctx context.Context, rawToken string) error {
	stored, err := s.repository.GetRefreshToken(ctx, tokenDigest(rawToken))
	if err != nil {
		return ErrUnauthorized
	}
	if err := stored.Revoke(s.clock.UTCNow(), stored.Version); err != nil {
		return err
	}
	return s.repository.SaveRefreshToken(ctx, stored)
}

func (s *Service) ParseAccess(raw string) (Claims, error) {
	parts := strings.Split(raw, ".")
	if len(parts) != 3 {
		return Claims{}, ErrUnauthorized
	}
	unsigned := parts[0] + "." + parts[1]
	provided, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Claims{}, ErrUnauthorized
	}
	mac := hmac.New(sha256.New, s.signingKey)
	mac.Write([]byte(unsigned))
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return Claims{}, ErrUnauthorized
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, ErrUnauthorized
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrUnauthorized
	}
	if claims.Subject == "" || claims.TenantID == "" || claims.ExpiresAt <= s.clock.UTCNow().Unix() {
		return Claims{}, ErrUnauthorized
	}
	return claims, nil
}

func (s *Service) issue(ctx context.Context, user domain.User) (Tokens, error) {
	now := s.clock.UTCNow()
	accessExpiry := now.Add(s.accessTTL)
	refreshExpiry := now.Add(s.refreshTTL)
	claims := Claims{Subject: user.ID, TenantID: user.TenantID, Roles: append([]domain.Role(nil), user.Roles...), IssuedAt: now.Unix(), ExpiresAt: accessExpiry.Unix()}
	header := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	payload, err := json.Marshal(claims)
	if err != nil {
		return Tokens{}, err
	}
	unsigned := header + "." + base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, s.signingKey)
	mac.Write([]byte(unsigned))
	access := unsigned + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return Tokens{}, err
	}
	rawRefresh := base64.RawURLEncoding.EncodeToString(random)
	stored := domain.RefreshToken{ID: s.ids.New("refresh"), UserID: user.ID, TenantID: user.TenantID, Digest: tokenDigest(rawRefresh), ExpiresAt: refreshExpiry, Version: 1}
	if err := s.repository.SaveRefreshToken(ctx, stored); err != nil {
		return Tokens{}, err
	}
	return Tokens{AccessToken: access, RefreshToken: rawRefresh, AccessExpiresAt: accessExpiry, RefreshExpiresAt: refreshExpiry}, nil
}

func tokenDigest(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
