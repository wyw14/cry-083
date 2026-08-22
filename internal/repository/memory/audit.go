package memory

import (
	"context"

	"github.com/wyw14/cry-083/internal/domain/audit"
)

func (s *Store) AppendAudit(ctx context.Context, item audit.Entry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, entry := range s.audits {
		if entry.ID == item.ID {
			return ErrConflict
		}
	}
	s.audits = append(s.audits, item)
	return nil
}
func (s *Store) ListAudits(ctx context.Context, tenantID string) ([]audit.Entry, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]audit.Entry, 0)
	for _, item := range s.audits {
		if item.TenantID == tenantID {
			result = append(result, item)
		}
	}
	return result, nil
}
