package gateway

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	GetConsumer(context.Context, string, string) (domain.Consumer, error)
	GetScore(context.Context, string, string) (quality.Score, error)
	SaveAccessRecord(context.Context, domain.AccessRecord) error
	GetLineage(context.Context, string, string) (domain.Lineage, error)
}
type IDGenerator interface{ New(string) string }
type Service struct {
	repository Repository
	clock      clock.TimeSource
	ids        IDGenerator
}

func NewService(repository Repository, clk clock.TimeSource, ids IDGenerator) *Service {
	return &Service{repository, clk, ids}
}

func (s *Service) Evaluate(ctx context.Context, tenantID, consumerID, scoreID, requestID string) (domain.AccessRecord, error) {
	if tenantID == "" || consumerID == "" || scoreID == "" {
		return domain.AccessRecord{}, errors.New("tenant, consumer and score are required")
	}
	// The gate decision and the access trail must be bound to the tenant that
	// issued the request. The consumer and score are therefore loaded under the
	// caller's tenant scope and rejected when they belong to another tenant,
	// so a caller cannot reach another tenant's data by simply knowing its ids.
	consumer, err := s.repository.GetConsumer(ctx, tenantID, consumerID)
	if err != nil {
		return domain.AccessRecord{}, fmt.Errorf("load consumer: %w", err)
	}
	if consumer.TenantID != tenantID {
		return domain.AccessRecord{}, errors.New("consumer does not belong to requesting tenant")
	}
	if !consumer.Enabled {
		return domain.AccessRecord{}, errors.New("consumer gate is disabled")
	}
	score, err := s.repository.GetScore(ctx, tenantID, scoreID)
	if err != nil {
		return domain.AccessRecord{}, fmt.Errorf("load score: %w", err)
	}
	if score.TenantID != tenantID {
		return domain.AccessRecord{}, errors.New("score does not belong to requesting tenant")
	}
	decision, err := quality.Decide(score, consumer.MinimumScore, s.clock.UTCNow())
	if err != nil {
		return domain.AccessRecord{}, err
	}
	if score.Grade == quality.GradeDegraded && !consumer.AllowMarked {
		decision.Allowed = false
		decision.ReasonCodes = append(decision.ReasonCodes, "consumer_rejects_marked_data")
	}
	record := domain.AccessRecord{ID: s.ids.New("access"), TenantID: tenantID, ConsumerID: consumerID, SensorID: score.SensorID, Decision: decision, RequestedAt: s.clock.UTCNow(), RequestID: requestID}
	if err := s.repository.SaveAccessRecord(ctx, record); err != nil {
		return domain.AccessRecord{}, err
	}
	return record, nil
}

func (s *Service) Lineage(ctx context.Context, tenantID, scoreID string) (domain.Lineage, error) {
	lineage, err := s.repository.GetLineage(ctx, tenantID, scoreID)
	if err != nil {
		return domain.Lineage{}, err
	}
	if err := domain.ValidateLineage(lineage); err != nil {
		return domain.Lineage{}, err
	}
	return lineage, nil
}
