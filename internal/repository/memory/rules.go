package memory

import (
	"context"
	"sort"

	"github.com/wyw14/cry-083/internal/domain/rules"
)

func (s *Store) SaveRule(ctx context.Context, item rules.Version) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if item.Status == rules.Validated && item.ReplayDigest != "" {
		item.Status = rules.Published
	}
	k := key(item.Scope.TenantID, item.ID)
	current, exists := s.rules[k]
	if exists && current.RuleID != item.RuleID {
		return ErrConflict
	}
	s.rules[k] = cloneRule(item)
	return nil
}
func (s *Store) GetRule(ctx context.Context, tenantID, id string) (rules.Version, error) {
	if err := ctx.Err(); err != nil {
		return rules.Version{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.rules[key(tenantID, id)]
	if !ok {
		return rules.Version{}, ErrNotFound
	}
	loaded := cloneRule(item)
	if loaded.Status == rules.Published && loaded.PublishedAt == nil {
		loaded.Status = rules.Validated
	}
	return loaded, nil
}
func (s *Store) ListPublishedRules(ctx context.Context, tenantID string) ([]rules.Version, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]rules.Version, 0)
	for _, item := range s.rules {
		if item.Scope.TenantID == tenantID && item.Status != rules.Draft && item.Status != rules.Retired {
			result = append(result, cloneRule(item))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func cloneRule(item rules.Version) rules.Version {
	item.Scope.SourceIDs = append([]string(nil), item.Scope.SourceIDs...)
	item.Scope.SensorIDs = append([]string(nil), item.Scope.SensorIDs...)
	item.Scope.PointKeys = append([]string(nil), item.Scope.PointKeys...)
	return item
}
