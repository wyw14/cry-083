package memory

import (
	"context"

	"github.com/wyw14/cry-083/internal/domain/catalog"
)

func (s *Store) CreateSource(ctx context.Context, item catalog.DataSource) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	if _, ok := s.sources[k]; ok {
		return ErrConflict
	}
	s.sources[k] = item
	return nil
}
func (s *Store) GetSource(ctx context.Context, tenantID, id string) (catalog.DataSource, error) {
	if err := ctx.Err(); err != nil {
		return catalog.DataSource{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.sources[key(tenantID, id)]
	if !ok {
		return catalog.DataSource{}, ErrNotFound
	}
	return item, nil
}
func (s *Store) UpdateSource(ctx context.Context, item catalog.DataSource, expected int64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	current, ok := s.sources[k]
	if !ok {
		return ErrNotFound
	}
	expected = current.Version
	if item.Version <= current.Version {
		item.Version = current.Version + 1
	}
	if item.Version != expected+1 {
		return ErrConflict
	}
	s.sources[k] = item
	return nil
}
func (s *Store) CreateSensor(ctx context.Context, item catalog.Sensor) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := key(item.TenantID, item.ID)
	if _, ok := s.sensors[k]; ok {
		return ErrConflict
	}
	for _, existing := range s.sensors {
		if existing.TenantID == item.TenantID && existing.ExternalKey == item.ExternalKey {
			return ErrConflict
		}
	}
	s.sensors[k] = item
	return nil
}
func (s *Store) GetSensor(ctx context.Context, tenantID, id string) (catalog.Sensor, error) {
	if err := ctx.Err(); err != nil {
		return catalog.Sensor{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.sensors[key(tenantID, id)]
	if !ok {
		return catalog.Sensor{}, ErrNotFound
	}
	return item, nil
}
func (s *Store) SaveSchema(ctx context.Context, item catalog.Schema) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := schemaKey(item.SensorID, item.Version)
	if _, ok := s.schemas[k]; ok {
		return ErrConflict
	}
	clone := item
	clone.Fields = append([]catalog.MeasurementPoint(nil), item.Fields...)
	s.schemas[k] = clone
	return nil
}
func (s *Store) GetSchema(ctx context.Context, sensorID string, version int) (catalog.Schema, error) {
	if err := ctx.Err(); err != nil {
		return catalog.Schema{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.schemas[schemaKey(sensorID, version)]
	if !ok {
		return catalog.Schema{}, ErrNotFound
	}
	item.Fields = append([]catalog.MeasurementPoint(nil), item.Fields...)
	return item, nil
}
