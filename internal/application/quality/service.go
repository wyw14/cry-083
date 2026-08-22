package quality

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/application/detection"
	"github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/observation"
	domain "github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	FindObservations(context.Context, string, string, time.Time, time.Time) ([]observation.Observation, error)
	ListPublishedRules(context.Context, string) ([]rules.Version, error)
	SaveScore(context.Context, domain.Score) error
	GetScore(context.Context, string, string) (domain.Score, error)
	SaveLineage(context.Context, string, string, gateway.Lineage) error
}

type Service struct {
	repository Repository
	engine     *detection.Engine
	clock      clock.TimeSource
}

func NewService(repository Repository, engine *detection.Engine, clk clock.TimeSource) *Service {
	return &Service{repository: repository, engine: engine, clock: clk}
}

type Compute struct {
	TenantID        string
	SensorID        string
	Start           time.Time
	End             time.Time
	AllowedLateness time.Duration
}

func (s *Service) Compute(ctx context.Context, command Compute) (domain.Score, error) {
	if command.TenantID == "" || command.SensorID == "" {
		return domain.Score{}, errors.New("tenant and sensor are required")
	}
	if !command.Start.Before(command.End) {
		return domain.Score{}, errors.New("score window is invalid")
	}
	watermark := command.End.Add(-command.AllowedLateness)
	window := domain.Window{Start: command.Start.UTC(), End: command.End.UTC(), Watermark: watermark.UTC()}
	if err := domain.ValidateWindow(window); err != nil {
		return domain.Score{}, err
	}
	items, err := s.repository.FindObservations(ctx, command.TenantID, command.SensorID, window.Start, window.End)
	if err != nil {
		return domain.Score{}, fmt.Errorf("load score input: %w", err)
	}
	eligible := make([]observation.Observation, 0, len(items))
	for _, item := range items {
		if item.EventTime.After(window.Watermark) {
			continue
		}
		eligible = append(eligible, item)
	}
	ruleVersions, err := s.repository.ListPublishedRules(ctx, command.TenantID)
	if err != nil {
		return domain.Score{}, fmt.Errorf("load published rules: %w", err)
	}
	sort.Slice(ruleVersions, func(i, j int) bool { return ruleVersions[i].ID < ruleVersions[j].ID })
	findings, err := s.engine.Evaluate(ctx, ruleVersions, eligible, window)
	if err != nil {
		return domain.Score{}, err
	}
	digest := observation.Digest(eligible)
	versions := make([]string, 0, len(ruleVersions))
	for _, version := range ruleVersions {
		versions = append(versions, version.ID)
	}
	score, err := domain.BuildScore(command.SensorID, window, versions, digest, findings, len(eligible), s.clock.UTCNow())
	if err != nil {
		return domain.Score{}, err
	}
	score.TenantID = command.TenantID
	for index := range score.Findings {
		score.Findings[index].InputDigest = digest
	}
	if err := s.repository.SaveScore(ctx, score); err != nil {
		return domain.Score{}, fmt.Errorf("save score: %w", err)
	}
	lineage := gateway.Lineage{Nodes: []gateway.LineageNode{
		{ID: "input:" + digest, Kind: "observation_window", Version: "1", Digest: digest, CreatedAt: s.clock.UTCNow()},
		{ID: "score:" + score.ID, Kind: "quality_score", Version: "1", Digest: score.ID, CreatedAt: s.clock.UTCNow()},
	}, Edges: []gateway.LineageEdge{{FromID: "input:" + digest, ToID: "score:" + score.ID, Role: "evaluated_as"}}}
	for _, version := range versions {
		nodeID := "rule:" + version
		lineage.Nodes = append(lineage.Nodes, gateway.LineageNode{ID: nodeID, Kind: "rule_version", Version: version, Digest: version, CreatedAt: s.clock.UTCNow()})
		lineage.Edges = append(lineage.Edges, gateway.LineageEdge{FromID: nodeID, ToID: "score:" + score.ID, Role: "governed"})
	}
	if err := s.repository.SaveLineage(ctx, command.TenantID, score.ID, lineage); err != nil {
		return domain.Score{}, fmt.Errorf("save score lineage: %w", err)
	}
	return score, nil
}

func (s *Service) Get(ctx context.Context, tenantID, scoreID string) (domain.Score, error) {
	return s.repository.GetScore(ctx, tenantID, scoreID)
}
