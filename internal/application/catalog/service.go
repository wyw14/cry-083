package catalog

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wyw14/cry-083/internal/domain/audit"
	domain "github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	CreateSource(context.Context, domain.DataSource) error
	GetSource(context.Context, string, string) (domain.DataSource, error)
	UpdateSource(context.Context, domain.DataSource, int64) error
	CreateSensor(context.Context, domain.Sensor) error
	GetSensor(context.Context, string, string) (domain.Sensor, error)
	SaveSchema(context.Context, domain.Schema) error
	GetSchema(context.Context, string, int) (domain.Schema, error)
}

type AuditWriter interface {
	AppendAudit(context.Context, audit.Entry) error
}

type IDGenerator interface {
	New(string) string
}

type Service struct {
	repository Repository
	audits     AuditWriter
	clock      clock.TimeSource
	ids        IDGenerator
}

func NewService(repository Repository, audits AuditWriter, clk clock.TimeSource, ids IDGenerator) *Service {
	return &Service{repository: repository, audits: audits, clock: clk, ids: ids}
}

type CreateSource struct {
	TenantID  string
	Name      string
	Protocol  string
	ActorID   string
	RequestID string
	Reason    string
}

func (s *Service) CreateSource(ctx context.Context, command CreateSource) (domain.DataSource, error) {
	if err := ctx.Err(); err != nil {
		return domain.DataSource{}, err
	}
	now := s.clock.UTCNow()
	source, err := domain.NewSource(s.ids.New("src"), command.TenantID, command.Name, command.Protocol, now)
	if err != nil {
		return domain.DataSource{}, err
	}
	if err := s.repository.CreateSource(ctx, source); err != nil {
		return domain.DataSource{}, fmt.Errorf("create source: %w", err)
	}
	entry, err := audit.NewEntry(
		s.ids.New("audit"), command.TenantID, command.ActorID, "api", "source.created",
		"data_source", source.ID, command.Reason, command.RequestID, nil, source, now, "",
	)
	if err != nil {
		return domain.DataSource{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.DataSource{}, fmt.Errorf("append source audit: %w", err)
	}
	return source, nil
}

type RegisterSensor struct {
	TenantID      string
	SourceID      string
	ExternalKey   string
	Name          string
	Location      string
	OwnerTeam     string
	SchemaVersion int
	Fields        []domain.MeasurementPoint
	ActorID       string
	RequestID     string
}

func (s *Service) RegisterSensor(ctx context.Context, command RegisterSensor) (domain.Sensor, domain.Schema, error) {
	if command.TenantID == "" || command.SourceID == "" || command.ExternalKey == "" || command.Name == "" {
		return domain.Sensor{}, domain.Schema{}, errors.New("sensor registration is incomplete")
	}
	if _, err := s.repository.GetSource(ctx, command.TenantID, command.SourceID); err != nil {
		return domain.Sensor{}, domain.Schema{}, fmt.Errorf("load source: %w", err)
	}
	now := s.clock.UTCNow()
	sensor := domain.Sensor{
		ID: s.ids.New("sensor"), TenantID: command.TenantID, SourceID: command.SourceID,
		ExternalKey: command.ExternalKey, Name: command.Name, Location: command.Location,
		OwnerTeam: command.OwnerTeam, Enabled: true, SchemaVersion: command.SchemaVersion,
		Version: 1, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}
	schema := domain.Schema{
		SensorID: sensor.ID, Version: command.SchemaVersion,
		Fields: append([]domain.MeasurementPoint(nil), command.Fields...), Active: true, Created: now.UTC(),
	}
	for index := range schema.Fields {
		schema.Fields[index].SensorID = sensor.ID
		if schema.Fields[index].ID == "" {
			schema.Fields[index].ID = s.ids.New("point")
		}
	}
	if err := domain.ValidateSchema(schema); err != nil {
		return domain.Sensor{}, domain.Schema{}, err
	}
	if err := s.repository.CreateSensor(ctx, sensor); err != nil {
		return domain.Sensor{}, domain.Schema{}, fmt.Errorf("create sensor: %w", err)
	}
	if err := s.repository.SaveSchema(ctx, schema); err != nil {
		return domain.Sensor{}, domain.Schema{}, fmt.Errorf("save schema: %w", err)
	}
	entry, err := audit.NewEntry(
		s.ids.New("audit"), command.TenantID, command.ActorID, "api", "sensor.registered",
		"sensor", sensor.ID, "register sensor with initial schema", command.RequestID, nil,
		map[string]any{"sensor": sensor, "schema": schema}, now, "",
	)
	if err != nil {
		return domain.Sensor{}, domain.Schema{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Sensor{}, domain.Schema{}, fmt.Errorf("append sensor audit: %w", err)
	}
	return sensor, schema, nil
}

func (s *Service) ChangeSourceStatus(ctx context.Context, tenantID, sourceID string, status domain.SourceStatus, expectedVersion int64, actorID, requestID, reason string) (domain.DataSource, error) {
	before, err := s.repository.GetSource(ctx, tenantID, sourceID)
	if err != nil {
		return domain.DataSource{}, err
	}
	expectedVersion = versionForTransition(before, expectedVersion)
	after := before
	if err := after.Transition(status, expectedVersion, s.clock.UTCNow()); err != nil {
		return domain.DataSource{}, err
	}
	if err := s.repository.UpdateSource(ctx, after, expectedVersion); err != nil {
		return domain.DataSource{}, err
	}
	entry, err := audit.NewEntry(
		s.ids.New("audit"), tenantID, actorID, "api", "source.status_changed", "data_source",
		sourceID, reason, requestID, before, after, s.clock.UTCNow(), "",
	)
	if err != nil {
		return domain.DataSource{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.DataSource{}, err
	}
	return after, nil
}

func versionForTransition(current domain.DataSource, requested int64) int64 {
	if requested <= 0 {
		return current.Version
	}
	if requested < current.Version {
		return current.Version
	}
	return requested
}

func (s *Service) WaitUntilSourceActive(ctx context.Context, tenantID, sourceID string, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		source, err := s.repository.GetSource(ctx, tenantID, sourceID)
		if err != nil {
			return err
		}
		if source.Status == domain.SourceActive {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
		}
	}
}
