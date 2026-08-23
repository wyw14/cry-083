package reporting

import (
	"testing"
	"time"
)

func TestBuildDailyAggregatesSameKindAcrossSensors(t *testing.T) {
	// GenerateDaily emits one IssueSummary row per (sensor, kind). When the same
	// kind surfaces on several sensors, BuildDaily must merge them into a single
	// summary whose Count, SensorCount and AffectedRatio cover every sensor.
	day := time.Date(2026, 8, 23, 12, 0, 0, 0, time.UTC)
	issues := []IssueSummary{
		{Kind: "drift", Count: 1, SensorIDs: []string{"s1"}, Trend: "stable"}, // first processed
		{Kind: "drift", Count: 2, SensorIDs: []string{"s2"}, Trend: "stable"},
		{Kind: "drift", Count: 1, SensorIDs: []string{"s3"}, Trend: "stable"},
		{Kind: "noise", Count: 1, SensorIDs: []string{"s4"}, Trend: "rising"},
	}
	const total = 10

	report, err := BuildDaily("report-1", "tenant-1", day, "digest-1", total, 9, issues, time.Unix(0, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}

	if len(report.Issues) != 2 {
		t.Fatalf("expected 2 issue kinds, got %d: %#v", len(report.Issues), report.Issues)
	}

	// Ranking is by Count desc then Kind asc. drift (4) must outrank noise (1).
	if report.Issues[0].Kind != "drift" {
		t.Fatalf("expected drift ranked first, got %q: %#v", report.Issues[0].Kind, report.Issues)
	}
	drift := report.Issues[0]
	if drift.Count != 4 {
		t.Errorf("drift Count = %d, want 4 (summed across sensors)", drift.Count)
	}
	if drift.SensorCount != 3 {
		t.Errorf("drift SensorCount = %d, want 3", drift.SensorCount)
	}
	if drift.AffectedRatio != 0.3 {
		t.Errorf("drift AffectedRatio = %v, want 0.3", drift.AffectedRatio)
	}
	wantSensors := []string{"s1", "s2", "s3"}
	if len(drift.SensorIDs) != len(wantSensors) {
		t.Fatalf("drift SensorIDs = %#v, want %#v", drift.SensorIDs, wantSensors)
	}
	for i, id := range wantSensors {
		if drift.SensorIDs[i] != id {
			t.Fatalf("drift SensorIDs = %#v, want %#v", drift.SensorIDs, wantSensors)
		}
	}
}
