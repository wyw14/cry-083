package quarantine

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/observation"
	domain "github.com/wyw14/cry-083/internal/domain/quarantine"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestReprocessCreatesNewVersionWithoutDeletingOriginal(t *testing.T) {
	store := memory.New()
	now := time.Unix(100, 0).UTC()
	original := observation.Observation{ID: "obs1", TenantID: "tenant", SourceID: "source", SensorID: "sensor", PointKey: "temperature", Value: 200, Unit: "celsius", EventTime: now, ReceivedAt: now, SchemaVersion: 1, ResultVersion: 1, Disposition: observation.Marked}
	if err := store.SaveObservation(context.Background(), original); err != nil {
		t.Fatal(err)
	}
	service := NewService(store, store, clock.NewManualTimeline(now.Add(time.Minute)), store)
	item, err := service.Open(context.Background(), "tenant", "obs1", "engineer", "request", []string{"out_of_range"}, []domain.Suggestion{{Action: "replace", Description: "use calibrated reading", Safe: true}})
	if err != nil {
		t.Fatal(err)
	}
	item, err = service.StartReview(context.Background(), "tenant", item.ID, "reviewer", "request", item.Version)
	if err != nil {
		t.Fatal(err)
	}
	item, err = service.Resolve(context.Background(), "tenant", item.ID, "reviewer", "request", "evidence checked", true, item.Version)
	if err != nil {
		t.Fatal(err)
	}
	value := 25.0
	item, result, err := service.Reprocess(context.Background(), "tenant", item.ID, "engineer", "request", item.Version, &value)
	if err != nil {
		t.Fatal(err)
	}
	if result.ID == original.ID || result.ParentID != original.ID || result.ResultVersion != 2 || item.ReprocessedID != result.ID {
		t.Fatalf("reprocess did not append a version: %+v %+v", item, result)
	}
	preserved, err := store.GetObservation(context.Background(), "tenant", "obs1")
	if err != nil {
		t.Fatal(err)
	}
	if preserved.Value != 200 {
		t.Fatal("original evidence was mutated")
	}
}
