package reporting

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/quality"
	domain "github.com/wyw14/cry-083/internal/domain/reporting"
	"github.com/wyw14/cry-083/internal/platform/clock"
)

type rankingScenarioRepository struct {
	scores []quality.Score
	saved  domain.DailyReport
}

func (r *rankingScenarioRepository) ListScores(context.Context, string, time.Time, time.Time) ([]quality.Score, error) {
	return append([]quality.Score(nil), r.scores...), nil
}

func (r *rankingScenarioRepository) SaveDailyReport(_ context.Context, report domain.DailyReport) error {
	r.saved = report
	return nil
}

func (r *rankingScenarioRepository) GetDailyReport(context.Context, string, time.Time) (domain.DailyReport, error) {
	return r.saved, nil
}

func (r *rankingScenarioRepository) New(prefix string) string { return prefix + "-fixture" }

func repeatedFindings(kind, sensor string, count int) []quality.Finding {
	findings := make([]quality.Finding, 0, count)
	for index := 0; index < count; index++ {
		findings = append(findings, quality.Finding{
			ID: fmt.Sprintf("%s-%s-%d", kind, sensor, index), Kind: kind,
			SensorID: sensor, Severity: index + 1,
		})
	}
	return findings
}

func TestDailyReportAggregatesIssueEvidenceBeforeRanking(t *testing.T) {
	ctx := context.Background()
	day := time.Date(2026, 8, 22, 0, 0, 0, 0, time.UTC)
	sensorA := append(repeatedFindings("drift", "sensor-a", 2), repeatedFindings("missing", "sensor-a", 1)...)
	sensorB := append(repeatedFindings("drift", "sensor-b", 2), repeatedFindings("duplicate", "sensor-b", 3)...)
	repository := &rankingScenarioRepository{scores: []quality.Score{
		{ID: "score-a", TenantID: "tenant-a", SensorID: "sensor-a", InputDigest: "digest-a", Grade: quality.GradeDegraded, Findings: sensorA, ComputedAt: day.Add(8 * time.Hour)},
		{ID: "score-b", TenantID: "tenant-a", SensorID: "sensor-b", InputDigest: "digest-b", Grade: quality.GradeBlocked, Findings: sensorB, ComputedAt: day.Add(9 * time.Hour)},
	}}
	service := NewService(repository, clock.NewManualTimeline(day.Add(25*time.Hour)), repository)
	report, err := service.GenerateDaily(ctx, "tenant-a", day)
	if err != nil {
		t.Fatal(err)
	}
	if len(report.Issues) != 3 {
		t.Fatalf("unexpected issue groups: %+v", report.Issues)
	}
	drift := report.Issues[0]
	if drift.Kind != "drift" || drift.Count != 4 {
		t.Fatalf("cross-sensor issue did not lead the ranking: %+v", report.Issues)
	}
	if drift.SensorCount != 2 || drift.AffectedRatio != 1 {
		t.Fatalf("cross-sensor impact was undercounted: %+v", drift)
	}
	if report.Issues[1].Kind != "duplicate" || report.Issues[1].Count != 3 {
		t.Fatalf("remaining issues are not globally ranked: %+v", report.Issues)
	}
}
