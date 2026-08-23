package adjudication

import (
	"context"
	"errors"
	"fmt"

	domain "github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/audit"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	GetScore(context.Context, string, string) (quality.Score, error)
	SaveVerdict(context.Context, domain.Verdict) error
	GetVerdict(context.Context, string, string) (domain.Verdict, error)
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

func (s *Service) Decide(ctx context.Context, tenantID, scoreID, actorID, requestID string, signals []domain.Signal) (domain.Verdict, error) {
	if tenantID == "" || scoreID == "" || actorID == "" {
		return domain.Verdict{}, errors.New("adjudication attribution is required")
	}
	score, err := s.repository.GetScore(ctx, tenantID, scoreID)
	if err != nil {
		return domain.Verdict{}, fmt.Errorf("load quality score: %w", err)
	}
	verdict, err := domain.DecideForScore(s.ids.New("verdict"), score, signalsForTarget(score.SensorID, signals), s.clock.UTCNow())
	if err != nil {
		return domain.Verdict{}, err
	}
	verdict.TenantID = tenantID
	if err := s.repository.SaveVerdict(ctx, verdict); err != nil {
		return domain.Verdict{}, err
	}
	entry, err := audit.NewEntry(s.ids.New("audit"), tenantID, actorID, "api", "anomaly.adjudicated", "quality_score", score.ID, "classify business or collection anomaly", requestID, score, verdict, s.clock.UTCNow(), "")
	if err != nil {
		return domain.Verdict{}, err
	}
	if err := s.audits.AppendAudit(ctx, entry); err != nil {
		return domain.Verdict{}, err
	}
	return verdict, nil
}

func signalsForTarget(sensorID string, signals []domain.Signal) []domain.Signal {
	selected := make([]domain.Signal, 0, len(signals))
	for _, signal := range signals {
		// Cross-sensor co-movement signals describe the correlated group rather
		// than a single sensor, so they must reach the decision regardless of
		// which neighbour identifier they were filed under.
		if signal.Kind == "range_shift" && signal.Correlated >= 2 {
			selected = append(selected, signal)
			continue
		}
		if signal.SensorID != sensorID {
			continue
		}
		selected = append(selected, signal)
	}
	return selected
}
