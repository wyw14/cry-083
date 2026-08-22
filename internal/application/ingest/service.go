package ingest

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/audit"
	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/platform/idempotency"
	"github.com/wyw14/cry-083/internal/platform/outbox"
)

type Repository interface {
	GetSensor(context.Context, string, string) (catalog.Sensor, error)
	GetSchema(context.Context, string, int) (catalog.Schema, error)
	SaveRawObservations(context.Context, []observation.Observation) error
	FindObservations(context.Context, string, string, time.Time, time.Time) ([]observation.Observation, error)
}

type AuditWriter interface {
	AppendAudit(context.Context, audit.Entry) error
}
type IDGenerator interface{ New(string) string }

type Service struct {
	repository  Repository
	idempotency idempotency.Store
	outbox      outbox.Queue
	audits      AuditWriter
	clock       clock.TimeSource
	ids         IDGenerator
}

func NewService(repository Repository, keys idempotency.Store, queue outbox.Queue, audits AuditWriter, clk clock.TimeSource, ids IDGenerator) *Service {
	return &Service{repository: repository, idempotency: keys, outbox: queue, audits: audits, clock: clk, ids: ids}
}

type Result struct {
	Accepted       int      `json:"accepted"`
	Duplicates     int      `json:"duplicates"`
	Marked         int      `json:"marked"`
	ObservationIDs []string `json:"observation_ids"`
	InputDigest    string   `json:"input_digest"`
}

func (s *Service) Ingest(ctx context.Context, tenantID, actorID, requestID string, envelope observation.Envelope) (Result, error) {
	if tenantID == "" || actorID == "" || requestID == "" {
		return Result{}, errors.New("ingest attribution is required")
	}
	if envelope.Mode != observation.Stream && envelope.Mode != observation.Batch {
		return Result{}, errors.New("ingest mode must be stream or batch")
	}
	if envelope.IdempotencyKey == "" || len(envelope.Observations) == 0 {
		return Result{}, errors.New("idempotency key and observations are required")
	}
	payload, err := json.Marshal(envelope.Observations)
	if err != nil {
		return Result{}, err
	}
	hash := sha256.Sum256(payload)
	digest := hex.EncodeToString(hash[:])
	entry, replay, err := s.idempotency.Reserve(ctx, tenantID+":"+envelope.IdempotencyKey, digest, s.clock.UTCNow().Add(24*time.Hour))
	if err != nil {
		return Result{}, err
	}
	if replay && len(entry.Response) > 0 {
		var cached Result
		if err := json.Unmarshal(entry.Response, &cached); err != nil {
			return Result{}, err
		}
		return cached, nil
	}
	committed := false
	defer func() {
		if !committed {
			_ = s.idempotency.Abort(context.Background(), entry)
		}
	}()
	items := append([]observation.Observation(nil), envelope.Observations...)
	result := Result{InputDigest: digest, ObservationIDs: make([]string, 0, len(items))}
	seen := make(map[string]struct{}, len(items))
	for index := range items {
		if err := ctx.Err(); err != nil {
			return Result{}, err
		}
		items[index].TenantID = tenantID
		items[index].ReceivedAt = s.clock.UTCNow()
		if items[index].ID == "" {
			items[index].ID = s.ids.New("obs")
		}
		if items[index].ResultVersion == 0 {
			items[index].ResultVersion = 1
		}
		if items[index].Disposition == "" {
			items[index].Disposition = observation.RawAccepted
		}
		sensor, err := s.repository.GetSensor(ctx, tenantID, items[index].SensorID)
		if err != nil {
			return Result{}, fmt.Errorf("load sensor %s: %w", items[index].SensorID, err)
		}
		if !sensor.Enabled || sensor.SourceID != items[index].SourceID {
			return Result{}, errors.New("sensor is disabled or belongs to another source")
		}
		schema, err := s.repository.GetSchema(ctx, sensor.ID, items[index].SchemaVersion)
		if err != nil {
			return Result{}, fmt.Errorf("load observation schema: %w", err)
		}
		if issue := validateAgainstSchema(items[index], schema); issue != "" {
			items[index].Disposition = observation.Marked
			items[index].Issues = append(items[index].Issues, issue)
			result.Marked++
		}
		identity := items[index].SensorID + "|" + items[index].PointKey + "|" + items[index].EventTime.Format(time.RFC3339Nano) + fmt.Sprintf("|%g", items[index].Value)
		if _, duplicate := seen[identity]; duplicate {
			items[index].Disposition = observation.Marked
			items[index].Issues = append(items[index].Issues, "duplicate_in_envelope")
			result.Duplicates++
		}
		seen[identity] = struct{}{}
		if err := observation.Validate(items[index]); err != nil {
			return Result{}, fmt.Errorf("observation %d: %w", index, err)
		}
		if items[index].Disposition == observation.RawAccepted {
			result.ObservationIDs = append(result.ObservationIDs, items[index].ID)
		}
	}
	sort.Strings(result.ObservationIDs)
	if err := s.repository.SaveRawObservations(ctx, items); err != nil {
		return Result{}, fmt.Errorf("save raw observations: %w", err)
	}
	result.Accepted = len(result.ObservationIDs)
	response, err := json.Marshal(result)
	if err != nil {
		return Result{}, err
	}
	entry.Response = response
	if err := s.idempotency.Commit(ctx, entry); err != nil {
		return Result{}, err
	}
	committed = true
	message, err := json.Marshal(map[string]any{"tenant_id": tenantID, "observation_ids": result.ObservationIDs, "input_digest": digest})
	if err != nil {
		return Result{}, err
	}
	if err := s.outbox.Enqueue(ctx, outbox.Message{ID: s.ids.New("event"), Topic: "observations.accepted", AggregateID: tenantID, Payload: message, CreatedAt: s.clock.UTCNow(), NextAttempt: s.clock.UTCNow()}); err != nil {
		return Result{}, err
	}
	auditEntry, err := audit.NewEntry(s.ids.New("audit"), tenantID, actorID, "ingest", "observations.accepted", "observation_batch", envelope.IdempotencyKey, "stream or batch ingestion", requestID, nil, result, s.clock.UTCNow(), "")
	if err != nil {
		return Result{}, err
	}
	if err := s.audits.AppendAudit(ctx, auditEntry); err != nil {
		return Result{}, err
	}
	return result, nil
}

func validateAgainstSchema(item observation.Observation, schema catalog.Schema) string {
	for _, field := range schema.Fields {
		if field.Key != item.PointKey {
			continue
		}
		if field.UnitSymbol != item.Unit {
			return "unit_mismatch"
		}
		if field.MinValue != nil && item.Value < *field.MinValue {
			return "below_schema_minimum"
		}
		if field.MaxValue != nil && item.Value > *field.MaxValue {
			return "above_schema_maximum"
		}
		return ""
	}
	return "unknown_measurement_point"
}
