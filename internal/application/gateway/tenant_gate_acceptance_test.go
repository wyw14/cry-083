package gateway

import (
	"context"
	"testing"
	"time"

	domain "github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestEvaluateRejectsConsumerAndScoreFromAnotherTenant(t *testing.T) {
	ctx := context.Background()
	store := memory.New()
	now := time.Date(2026, 8, 22, 12, 0, 0, 0, time.UTC)
	consumer, err := domain.NewConsumer("shared-consumer", "tenant-b", "Tenant B analytics", 70, true, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveConsumer(ctx, consumer); err != nil {
		t.Fatal(err)
	}
	score := quality.Score{
		ID: "shared-score", TenantID: "tenant-b", SensorID: "sensor-b",
		Window: quality.Window{Start: now.Add(-time.Hour), End: now, Watermark: now.Add(-time.Minute)},
		InputDigest: "tenant-b-digest", Value: 96, Confidence: quality.ConfidenceHigh,
		Grade: quality.GradeHealthy, ComputedAt: now,
	}
	if err := store.SaveScore(ctx, score); err != nil {
		t.Fatal(err)
	}
	service := NewService(store, clock.NewManualTimeline(now), store)
	if _, err := service.Evaluate(ctx, "tenant-a", consumer.ID, score.ID, "request-a"); err == nil {
		t.Fatal("cross-tenant consumer and score were accepted")
	}
}
