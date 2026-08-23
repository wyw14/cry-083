package postgres

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/wyw14/cry-083/internal/domain/security"
)

func (s *Store) SaveUser(ctx context.Context, item security.User) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO users(tenant_id,id,email,password_hash,enabled,version,payload,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(tenant_id,id) DO UPDATE SET email=EXCLUDED.email,password_hash=EXCLUDED.password_hash,enabled=EXCLUDED.enabled,version=EXCLUDED.version,payload=EXCLUDED.payload`, item.TenantID, item.ID, strings.ToLower(item.Email), item.PasswordHash, item.Enabled, item.Version, payload, item.CreatedAt)
	return err
}
func (s *Store) GetUser(ctx context.Context, tenantID, id string) (security.User, error) {
	var payload, hash []byte
	err := s.pool.QueryRow(ctx, `SELECT payload,password_hash FROM users WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload, &hash)
	if err != nil {
		return security.User{}, err
	}
	var item security.User
	if err := json.Unmarshal(payload, &item); err != nil {
		return security.User{}, err
	}
	item.PasswordHash = hash
	return item, nil
}
func (s *Store) GetUserByEmail(ctx context.Context, tenantID, email string) (security.User, error) {
	var payload, hash []byte
	err := s.pool.QueryRow(ctx, `SELECT payload,password_hash FROM users WHERE tenant_id=$1 AND email=$2`, tenantID, strings.ToLower(email)).Scan(&payload, &hash)
	if err != nil {
		return security.User{}, err
	}
	var item security.User
	if err := json.Unmarshal(payload, &item); err != nil {
		return security.User{}, err
	}
	item.PasswordHash = hash
	return item, nil
}
func (s *Store) SaveRefreshToken(ctx context.Context, item security.RefreshToken) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO refresh_tokens(id,tenant_id,user_id,digest,expires_at,revoked_at,version,payload) VALUES($1,$2,$3,$4,$5,$6,$7,$8) ON CONFLICT(digest) DO UPDATE SET revoked_at=EXCLUDED.revoked_at,version=EXCLUDED.version,payload=EXCLUDED.payload`, item.ID, item.TenantID, item.UserID, item.Digest, item.ExpiresAt, item.RevokedAt, item.Version, payload)
	return err
}
func (s *Store) GetRefreshToken(ctx context.Context, digest string) (security.RefreshToken, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM refresh_tokens WHERE digest=$1`, digest).Scan(&payload)
	if err != nil {
		return security.RefreshToken{}, err
	}
	var item security.RefreshToken
	if err := json.Unmarshal(payload, &item); err != nil {
		return security.RefreshToken{}, err
	}
	return item, nil
}
