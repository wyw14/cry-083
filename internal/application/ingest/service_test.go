package ingest

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/platform/idempotency"
	"github.com/wyw14/cry-083/internal/platform/outbox"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestIngestIsIdempotentAndPreservesMarkedRawData(t *testing.T) {
	store, now := seedCatalog(t)
	fixed := clock.NewManualTimeline(now)
	service := NewService(store, idempotency.NewMemoryWithClock(fixed.UTCNow), outbox.NewMemory(), store, fixed, store)
	item := observation.Observation{ID: "obs1", SourceID: "src1", SensorID: "sensor1", PointKey: "temperature", Value: 200, Unit: "celsius", EventTime: now, SchemaVersion: 1, ResultVersion: 1}
	envelope := observation.Envelope{Mode: observation.Batch, IdempotencyKey: "batch-1", Observations: []observation.Observation{item}}
	first, err := service.Ingest(context.Background(), "tenant", "actor", "request-1", envelope)
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.Ingest(context.Background(), "tenant", "actor", "request-2", envelope)
	if err != nil {
		t.Fatal(err)
	}
	if first.InputDigest != second.InputDigest || first.Accepted != 1 || first.Marked != 1 {
		t.Fatalf("unexpected idempotent result: %+v %+v", first, second)
	}
	stored, err := store.GetObservation(context.Background(), "tenant", "obs1")
	if err != nil {
		t.Fatal(err)
	}
	if stored.Disposition != observation.Marked {
		t.Fatalf("low-quality raw observation disappeared: %+v", stored)
	}
}

func TestConcurrentIdempotentIngestDoesNotDuplicateRawRows(t *testing.T) {
	store, now := seedCatalog(t)
	fixed := clock.NewManualTimeline(now)
	service := NewService(store, idempotency.NewMemoryWithClock(fixed.UTCNow), outbox.NewMemory(), store, fixed, store)
	envelope := observation.Envelope{Mode: observation.Stream, IdempotencyKey: "same-key", Observations: []observation.Observation{{ID: "obs-shared", SourceID: "src1", SensorID: "sensor1", PointKey: "temperature", Value: 20, Unit: "celsius", EventTime: now, SchemaVersion: 1, ResultVersion: 1}}}
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for index := 0; index < 2; index++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := service.Ingest(context.Background(), "tenant", "actor", "request", envelope)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	success := 0
	for err := range errs {
		if err == nil {
			success++
		}
	}
	if success == 0 {
		t.Fatal("both idempotent callers failed")
	}
	rows, err := store.FindObservations(context.Background(), "tenant", "sensor1", now.Add(-time.Second), now.Add(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 {
		t.Fatalf("expected one raw row, got %d", len(rows))
	}
}

func seedCatalog(t *testing.T) (*memory.Store, time.Time) {
	t.Helper()
	store := memory.New()
	now := time.Unix(1000, 0).UTC()
	source := catalog.DataSource{ID: "src1", TenantID: "tenant", Name: "source", Protocol: "http", Status: catalog.SourceActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateSource(context.Background(), source); err != nil {
		t.Fatal(err)
	}
	sensor := catalog.Sensor{ID: "sensor1", TenantID: "tenant", SourceID: "src1", ExternalKey: "s1", Name: "sensor", OwnerTeam: "team", Enabled: true, SchemaVersion: 1, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := store.CreateSensor(context.Background(), sensor); err != nil {
		t.Fatal(err)
	}
	minimum, maximum := 0.0, 100.0
	if err := store.SaveSchema(context.Background(), catalog.Schema{SensorID: "sensor1", Version: 1, Digest: "schema", Active: true, Created: now, Fields: []catalog.MeasurementPoint{{ID: "p1", SensorID: "sensor1", Key: "temperature", Name: "temp", UnitSymbol: "celsius", FieldType: catalog.FieldNumber, MinValue: &minimum, MaxValue: &maximum, Required: true}}}); err != nil {
		t.Fatal(err)
	}
	return store, now
}
