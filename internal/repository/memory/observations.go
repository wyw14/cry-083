package memory

import (
	"context"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/observation"
)

func (s *Store) SaveRawObservations(ctx context.Context, items []observation.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range items {
		if _, exists := s.observations[key(item.TenantID, item.ID)]; exists {
			return ErrConflict
		}
	}
	for _, item := range items {
		s.observations[key(item.TenantID, item.ID)] = cloneObservation(item)
	}
	return nil
}
func (s *Store) SaveObservation(ctx context.Context, item observation.Observation) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if item.Disposition == observation.Reprocessed {
		storageID := item.ParentID
		if storageID == "" {
			storageID = item.ID
		}
		if previous, ok := s.observations[key(item.TenantID, storageID)]; ok {
			previous.Value = item.Value
			previous.ReceivedAt = item.ReceivedAt
			previous.ResultVersion = item.ResultVersion
			previous.Disposition = item.Disposition
			previous.Issues = append([]string(nil), item.Issues...)
			s.observations[key(item.TenantID, storageID)] = previous
			return nil
		}
	}
	s.observations[key(item.TenantID, item.ID)] = cloneObservation(item)
	return nil
}
func (s *Store) GetObservation(ctx context.Context, tenantID, id string) (observation.Observation, error) {
	if err := ctx.Err(); err != nil {
		return observation.Observation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.observations[key(tenantID, id)]
	if !ok {
		return observation.Observation{}, ErrNotFound
	}
	return cloneObservation(item), nil
}
func (s *Store) FindObservations(ctx context.Context, tenantID, sensorID string, start, end time.Time) ([]observation.Observation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]observation.Observation, 0)
	for _, item := range s.observations {
		if item.TenantID == tenantID && item.SensorID == sensorID && !item.EventTime.Before(start) && item.EventTime.Before(end) {
			result = append(result, cloneObservation(item))
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].ReceivedAt.Equal(result[j].ReceivedAt) {
			return result[i].ID < result[j].ID
		}
		return result[i].ReceivedAt.Before(result[j].ReceivedAt)
	})
	return result, nil
}
func cloneObservation(item observation.Observation) observation.Observation {
	item.Issues = append([]string(nil), item.Issues...)
	if item.Attributes != nil {
		attrs := make(map[string]string, len(item.Attributes))
		for k, v := range item.Attributes {
			attrs[k] = v
		}
		item.Attributes = attrs
	}
	return item
}
