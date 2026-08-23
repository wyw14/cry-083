package security

import (
	"errors"
	"sort"
	"time"
)

type Role string

const (
	Admin    Role = "admin"
	Engineer Role = "quality_engineer"
	Reviewer Role = "reviewer"
	Consumer Role = "consumer"
	Auditor  Role = "auditor"
)

type User struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"tenant_id"`
	Email        string    `json:"email"`
	PasswordHash []byte    `json:"-"`
	Roles        []Role    `json:"roles"`
	Enabled      bool      `json:"enabled"`
	Version      int64     `json:"version"`
	CreatedAt    time.Time `json:"created_at"`
}

type RefreshToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	TenantID  string     `json:"tenant_id"`
	Digest    string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	Version   int64      `json:"version"`
}

func NewUser(id, tenantID, email string, hash []byte, roles []Role, now time.Time) (User, error) {
	if id == "" || tenantID == "" || email == "" || len(hash) == 0 || len(roles) == 0 {
		return User{}, errors.New("user identity, credentials and roles are required")
	}
	roles = normalizeRoles(roles)
	return User{
		ID: id, TenantID: tenantID, Email: email, PasswordHash: append([]byte(nil), hash...),
		Roles: roles, Enabled: true, Version: 1, CreatedAt: now.UTC(),
	}, nil
}

func (u User) HasRole(role Role) bool {
	for _, candidate := range u.Roles {
		if candidate == role {
			return true
		}
	}
	return false
}

func (t *RefreshToken) Revoke(now time.Time, expectedVersion int64) error {
	if t.Version != expectedVersion {
		return errors.New("refresh token version conflict")
	}
	if t.RevokedAt != nil {
		return errors.New("refresh token is already revoked")
	}
	revoked := now.UTC()
	t.RevokedAt = &revoked
	t.Version++
	return nil
}

func normalizeRoles(roles []Role) []Role {
	seen := make(map[Role]struct{}, len(roles))
	result := make([]Role, 0, len(roles))
	for _, role := range roles {
		switch role {
		case Admin, Engineer, Reviewer, Consumer, Auditor:
		default:
			continue
		}
		if _, ok := seen[role]; ok {
			continue
		}
		seen[role] = struct{}{}
		result = append(result, role)
	}
	sort.Slice(result, func(i, j int) bool { return result[i] < result[j] })
	return result
}
