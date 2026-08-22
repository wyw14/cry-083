package quarantine

import (
	"context"
	"errors"
	"fmt"

	"github.com/wyw14/cry-083/internal/domain/audit"
	"github.com/wyw14/cry-083/internal/domain/observation"
	domain "github.com/wyw14/cry-083/internal/domain/quarantine"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	GetObservation(context.Context, string, string) (observation.Observation, error)
	SaveObservation(context.Context, observation.Observation) error
	SaveQuarantine(context.Context, domain.Item) error
	GetQuarantine(context.Context, string, string) (domain.Item, error)
}
type AuditWriter interface {
	AppendAudit(context.Context, audit.Entry) error
}
type IDGenerator interface{ New(string) string }

type Service struct {
	repository Repository
	audits     AuditWriter
	clock      clock.TimeSource
	ids        IDGenerator
}

func NewService(repository Repository, audits AuditWriter, clk clock.TimeSource, ids IDGenerator) *Service {
	return &Service{repository, audits, clk, ids}
}

func (s *Service) Open(ctx context.Context, tenantID, observationID, actorID, requestID string, reasons []string, suggestions []domain.Suggestion) (domain.Item, error) {
	item, err := s.repository.GetObservation(ctx, tenantID, observationID)
	if err != nil {
		return domain.Item{}, fmt.Errorf("load observation: %w", err)
	}
	if item.Disposition == observation.Quarantined {
		return domain.Item{}, errors.New("observation is already quarantined")
	}
	before := item
	item.Disposition = observation.Quarantined
	item.Issues = append(item.Issues, reasons...)
	quarantined, err := domain.New(s.ids.New("quarantine"), tenantID, observationID, reasons, suggestions, s.clock.UTCNow())
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.repository.SaveObservation(ctx, item); err != nil {
		return domain.Item{}, err
	}
	if err := s.repository.SaveQuarantine(ctx, quarantined); err != nil {
		return domain.Item{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, actorID, "api", "observation.quarantined", "observation", observationID, "quality finding requires isolation", requestID, before, item, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Item{}, err
	}
	return quarantined, nil
}

func (s *Service) StartReview(ctx context.Context, tenantID, itemID, reviewerID, requestID string, expected int64) (domain.Item, error) {
	item, err := s.repository.GetQuarantine(ctx, tenantID, itemID)
	if err != nil {
		return domain.Item{}, err
	}
	before := item
	if err := item.StartReview(reviewerID, expected, s.clock.UTCNow()); err != nil {
		return domain.Item{}, err
	}
	if err := s.repository.SaveQuarantine(ctx, item); err != nil {
		return domain.Item{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, reviewerID, "api", "quarantine.review_started", "quarantine", itemID, "claim manual review", requestID, before, item, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Item{}, err
	}
	return item, nil
}

func (s *Service) Resolve(ctx context.Context, tenantID, itemID, reviewerID, requestID, reason string, approve bool, expected int64) (domain.Item, error) {
	item, err := s.repository.GetQuarantine(ctx, tenantID, itemID)
	if err != nil {
		return domain.Item{}, err
	}
	if item.ReviewerID != reviewerID {
		return domain.Item{}, errors.New("only the assigned reviewer may resolve the item")
	}
	before := item
	if err := item.Resolve(approve, reason, expected, s.clock.UTCNow()); err != nil {
		return domain.Item{}, err
	}
	if err := s.repository.SaveQuarantine(ctx, item); err != nil {
		return domain.Item{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, reviewerID, "api", "quarantine.review_resolved", "quarantine", itemID, reason, requestID, before, item, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Item{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Item{}, err
	}
	return item, nil
}

func (s *Service) Reprocess(ctx context.Context, tenantID, itemID, actorID, requestID string, expected int64, correctedValue *float64) (domain.Item, observation.Observation, error) {
	item, err := s.repository.GetQuarantine(ctx, tenantID, itemID)
	if err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	if item.Status != domain.Approved {
		return domain.Item{}, observation.Observation{}, errors.New("manual approval is required before reprocessing")
	}
	original, err := s.repository.GetObservation(ctx, tenantID, item.ObservationID)
	if err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	result, err := observation.NextResult(original, s.ids.New("obs"), s.clock.UTCNow())
	if err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	if correctedValue != nil {
		result.Value = *correctedValue
	}
	before := item
	if err := item.MarkReprocessed(result.ID, result.ResultVersion, expected, s.clock.UTCNow()); err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	if err := s.repository.SaveObservation(ctx, result); err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	if err := s.repository.SaveQuarantine(ctx, item); err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, actorID, "api", "quarantine.reprocessed", "quarantine", itemID, "approved safe reprocessing created a new result version", requestID, before, map[string]any{"item": item, "result": result}, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Item{}, observation.Observation{}, err
	}
	return item, result, nil
}
