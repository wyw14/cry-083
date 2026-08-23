package adjudication

import (
	"context"
	"testing"
	"time"

	domain "github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestCorrelatedPeerShiftOverridesLocalCollectionSymptoms(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	start := time.Date(2026, 8, 22, 9, 0, 0, 0, time.UTC)
	score := quality.Score{
		ID: "score-target", TenantID: "tenant-a", SensorID: "sensor-target",
		Window: quality.Window{Start: start, End: start.Add(15 * time.Minute), Watermark: start.Add(12 * time.Minute)},
		InputDigest: "digest-target", Value: 45, Confidence: quality.ConfidenceHigh, Grade: quality.GradeBlocked,
		Findings: []quality.Finding{{ID: "finding-gap", Kind: "missing", SensorID: "sensor-target", Severity: 4}},
		ComputedAt: start.Add(13 * time.Minute),
	}
	if err := store.SaveScore(ctx, score); err != nil {
		t.Fatal(err)
	}
	signals := []domain.Signal{
		{SensorID: "sensor-peer-a", Kind: "range_shift", Severity: 5, Correlated: 3, EventTime: start.Add(8 * time.Minute)},
		{SensorID: "sensor-peer-b", Kind: "range_shift", Severity: 4, Correlated: 3, EventTime: start.Add(9 * time.Minute)},
		{SensorID: "sensor-late", Kind: "range_shift", Severity: 9, Correlated: 4, EventTime: start.Add(14 * time.Minute)},
	}
	service := NewService(store, store, clock.NewManualTimeline(start.Add(20*time.Minute)), store)
	verdict, err := service.Decide(ctx, "tenant-a", score.ID, "reviewer-a", "request-a", signals)
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Classification != domain.BusinessAnomaly {
		t.Fatalf("correlated in-window shift classified as %s", verdict.Classification)
	}
	if verdict.Confidence != quality.ConfidenceHigh {
		t.Fatalf("unexpected confidence %s", verdict.Confidence)
	}
}
