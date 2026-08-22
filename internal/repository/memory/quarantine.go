package memory

import (
	"context"

	"github.com/wyw14/cry-083/internal/domain/quarantine"
)

func (s *Store) SaveQuarantine(ctx context.Context, item quarantine.Item) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	if current, exists := s.quarantine[k]; exists && item.Version < current.Version {
		return ErrConflict
	}
	s.quarantine[k] = cloneQuarantine(item)
	return nil
}
func (s *Store) GetQuarantine(ctx context.Context, tenantID, id string) (quarantine.Item, error) {
	if err := ctx.Err(); err != nil {
		return quarantine.Item{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.quarantine[key(tenantID, id)]
	if !ok {
		return quarantine.Item{}, ErrNotFound
	}
	return cloneQuarantine(item), nil
}
func cloneQuarantine(item quarantine.Item) quarantine.Item {
	item.ReasonCodes = append([]string(nil), item.ReasonCodes...)
	item.Suggestions = append([]quarantine.Suggestion(nil), item.Suggestions...)
	return item
}
