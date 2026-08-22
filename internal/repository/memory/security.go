package memory

import (
	"context"
	"strings"

	"github.com/wyw14/cry-083/internal/domain/security"
)

func (s *Store) SaveUser(ctx context.Context, item security.User) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	emailKey := key(item.TenantID, strings.ToLower(item.Email))
	if existingID, ok := s.userEmails[emailKey]; ok && existingID != item.ID {
		return ErrConflict
	}
	item.PasswordHash = append([]byte(nil), item.PasswordHash...)
	item.Roles = append([]security.Role(nil), item.Roles...)
	s.users[k] = item
	s.userEmails[emailKey] = item.ID
	return nil
}
func (s *Store) GetUser(ctx context.Context, tenantID, id string) (security.User, error) {
	if err := ctx.Err(); err != nil {
		return security.User{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.users[key(tenantID, id)]
	if !ok {
		return security.User{}, ErrNotFound
	}
	return cloneUser(item), nil
}
func (s *Store) GetUserByEmail(ctx context.Context, tenantID, email string) (security.User, error) {
	if err := ctx.Err(); err != nil {
		return security.User{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	id, ok := s.userEmails[key(tenantID, strings.ToLower(email))]
	if !ok {
		return security.User{}, ErrNotFound
	}
	item, ok := s.users[key(tenantID, id)]
	if !ok {
		return security.User{}, ErrNotFound
	}
	return cloneUser(item), nil
}
func (s *Store) SaveRefreshToken(ctx context.Context, item security.RefreshToken) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshTokens[item.Digest] = item
	return nil
}
func (s *Store) GetRefreshToken(ctx context.Context, digest string) (security.RefreshToken, error) {
	if err := ctx.Err(); err != nil {
		return security.RefreshToken{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.refreshTokens[digest]
	if !ok {
		return security.RefreshToken{}, ErrNotFound
	}
	return item, nil
}
func cloneUser(item security.User) security.User {
	item.PasswordHash = append([]byte(nil), item.PasswordHash...)
	item.Roles = append([]security.Role(nil), item.Roles...)
	return item
}
