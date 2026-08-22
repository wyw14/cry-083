package quality

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/application/detection"
	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestComputeUsesEventTimeWatermark(t *testing.T) {
	store := memory.New()
	now := time.Unix(3600, 0).UTC()
	seedQualityStore(t, store, now)
	fixed := clock.NewManualTimeline(now.Add(time.Hour))
	service := NewService(store, detection.DefaultEngine(), fixed)
	score, err := service.Compute(context.Background(), Compute{TenantID: "tenant", SensorID: "sensor", Start: now, End: now.Add(10 * time.Minute), AllowedLateness: 2 * time.Minute})
	if err != nil {
		t.Fatal(err)
	}
	if score.InputDigest == "" || score.Window.Watermark != now.Add(8*time.Minute) {
		t.Fatalf("score is not bound to event-time window: %+v", score)
	}
	lineage, err := store.GetLineage(context.Background(), "tenant", score.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lineage.Nodes) < 3 || len(lineage.Edges) < 2 {
		t.Fatalf("lineage is incomplete: %+v", lineage)
	}
}

func seedQualityStore(t *testing.T, store *memory.Store, now time.Time) {
	t.Helper()
	source := catalog.DataSource{ID: "source", TenantID: "tenant", Name: "source", Protocol: "http", Status: catalog.SourceActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateSource(context.Background(), source); err != nil {
		t.Fatal(err)
	}
	sensor := catalog.Sensor{ID: "sensor", TenantID: "tenant", SourceID: "source", ExternalKey: "sensor", Name: "sensor", OwnerTeam: "team", Enabled: true, SchemaVersion: 1, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateSensor(context.Background(), sensor); err != nil {
		t.Fatal(err)
	}
	minimum, maximum := 0.0, 100.0
	rule := rules.Version{ID: "rule-v1", RuleID: "range", Number: 1, Kind: rules.OutOfRange, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant", SensorIDs: []string{"sensor"}}, Threshold: rules.Threshold{Minimum: &minimum, Maximum: &maximum}, Window: 10 * time.Minute, AllowedLateness: 2 * time.Minute, Severity: 3, ReplayDigest: "replay", CreatedAt: now}
	if err := store.SaveRule(context.Background(), rule); err != nil {
		t.Fatal(err)
	}
	items := []observation.Observation{{ID: "eligible", TenantID: "tenant", SourceID: "source", SensorID: "sensor", PointKey: "temperature", Value: 20, Unit: "celsius", EventTime: now.Add(5 * time.Minute), ReceivedAt: now.Add(9 * time.Minute), SchemaVersion: 1, ResultVersion: 1, Disposition: observation.RawAccepted}, {ID: "late", TenantID: "tenant", SourceID: "source", SensorID: "sensor", PointKey: "temperature", Value: 200, Unit: "celsius", EventTime: now.Add(9 * time.Minute), ReceivedAt: now.Add(10 * time.Minute), SchemaVersion: 1, ResultVersion: 1, Disposition: observation.RawAccepted}}
	if err := store.SaveRawObservations(context.Background(), items); err != nil {
		t.Fatal(err)
	}
}
