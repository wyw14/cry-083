package reporting

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/quality"
	domain "github.com/wyw14/cry-083/internal/domain/reporting"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type Repository interface {
	ListScores(context.Context, string, time.Time, time.Time) ([]quality.Score, error)
	SaveDailyReport(context.Context, domain.DailyReport) error
	GetDailyReport(context.Context, string, time.Time) (domain.DailyReport, error)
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

func (s *Service) GenerateDaily(ctx context.Context, tenantID string, day time.Time) (domain.DailyReport, error) {
	start := time.Date(day.UTC().Year(), day.UTC().Month(), day.UTC().Day(), 0, 0, 0, 0, time.UTC)
	scores, err := s.repository.ListScores(ctx, tenantID, start, start.Add(24*time.Hour))
	if err != nil {
		return domain.DailyReport{}, fmt.Errorf("list daily scores: %w", err)
	}
	sensors := make(map[string]quality.Score)
	issueSensors := make(map[string]map[string]struct{})
	issueCounts := make(map[string]int)
	for _, score := range scores {
		if current, ok := sensors[score.SensorID]; !ok || score.ComputedAt.After(current.ComputedAt) {
			sensors[score.SensorID] = score
		}
		for _, finding := range score.Findings {
			issueCounts[finding.Kind]++
			if issueSensors[finding.Kind] == nil {
				issueSensors[finding.Kind] = make(map[string]struct{})
			}
			issueSensors[finding.Kind][score.SensorID] = struct{}{}
		}
	}
	healthy := 0
	for _, score := range sensors {
		if score.Grade == quality.GradeHealthy {
			healthy++
		}
	}
	issues := make([]domain.IssueSummary, 0, len(issueCounts))
	for kind, count := range issueCounts {
		ids := make([]string, 0, len(issueSensors[kind]))
		for id := range issueSensors[kind] {
			ids = append(ids, id)
		}
		sort.Strings(ids)
		issues = append(issues, domain.IssueSummary{Kind: kind, Count: count, SensorCount: len(ids), SensorIDs: ids, Trend: "stable"})
	}
	digest := dailyDigest(scores)
	report, err := domain.BuildDaily(s.ids.New("report"), tenantID, start, digest, len(sensors), healthy, issues, s.clock.UTCNow())
	if err != nil {
		return domain.DailyReport{}, err
	}
	if err := s.repository.SaveDailyReport(ctx, report); err != nil {
		return domain.DailyReport{}, err
	}
	return report, nil
}

func dailyDigest(scores []quality.Score) string {
	ids := make([]string, 0, len(scores))
	for _, score := range scores {
		ids = append(ids, score.ID+":"+score.InputDigest)
	}
	sort.Strings(ids)
	if len(ids) == 0 {
		return "empty-day"
	}
	result := ""
	for _, id := range ids {
		result += id + "|"
	}
	return result
}
