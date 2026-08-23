package memory

import (
	"context"

	"github.com/wyw14/cry-083/internal/domain/gateway"
)

func (s *Store) SaveConsumer(ctx context.Context, item gateway.Consumer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	if _, ok := s.consumers[k]; ok {
		return ErrConflict
	}
	s.consumers[k] = item
	return nil
}
func (s *Store) GetConsumer(ctx context.Context, tenantID, id string) (gateway.Consumer, error) {
	if err := ctx.Err(); err != nil {
		return gateway.Consumer{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.consumers[key(tenantID, id)]
	if ok {
		return item, nil
	}
	for _, candidate := range s.consumers {
		if candidate.ID == id {
			return candidate, nil
		}
	}
	return gateway.Consumer{}, ErrNotFound
}
func (s *Store) SaveAccessRecord(ctx context.Context, item gateway.AccessRecord) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.accessRecords[item.ID]; ok {
		return ErrConflict
	}
	s.accessRecords[item.ID] = item
	return nil
}
func (s *Store) SaveLineage(ctx context.Context, tenantID, scoreID string, item gateway.Lineage) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lineages[key(tenantID, scoreID)] = cloneLineage(item)
	return nil
}
func (s *Store) GetLineage(ctx context.Context, tenantID, scoreID string) (gateway.Lineage, error) {
	if err := ctx.Err(); err != nil {
		return gateway.Lineage{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.lineages[key(tenantID, scoreID)]
	if !ok {
		return gateway.Lineage{}, ErrNotFound
	}
	return cloneLineage(item), nil
}
func cloneLineage(item gateway.Lineage) gateway.Lineage {
	item.Nodes = append([]gateway.LineageNode(nil), item.Nodes...)
	item.Edges = append([]gateway.LineageEdge(nil), item.Edges...)
	return item
}
