package rules

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/application/detection"
	domain "github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/repository/memory"
)

func TestRuleCannotPublishBeforeFixedReplay(t *testing.T) {
	store := memory.New()
	now := time.Unix(1000, 0).UTC()
	service := NewService(store, store, clock.NewManualTimeline(now), store, detection.DefaultEngine())
	minimum, maximum := 0.0, 10.0
	draft, err := service.CreateDraft(context.Background(), domain.Version{RuleID: "range", Number: 1, Kind: domain.OutOfRange, Scope: domain.Scope{TenantID: "tenant", PointKeys: []string{"temperature"}}, Threshold: domain.Threshold{Minimum: &minimum, Maximum: &maximum}, Window: time.Minute, Severity: 3, CreatedBy: "actor"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Publish(context.Background(), "tenant", draft.ID, "actor", "request"); err == nil {
		t.Fatal("draft rule was published without replay")
	}
	validated, results, err := service.ReplayAndValidate(context.Background(), "tenant", draft.ID, []domain.ReplayCase{{Name: "normal", Values: []float64{1, 2}, Expected: false, PointKey: "temperature", EventTime: now}, {Name: "high", Values: []float64{20}, Expected: true, PointKey: "temperature", EventTime: now}}, "actor", "request")
	if err != nil {
		t.Fatal(err)
	}
	if validated.Status != domain.Validated || len(results) != 2 {
		t.Fatalf("unexpected replay result: %+v %+v", validated, results)
	}
	published, err := service.Publish(context.Background(), "tenant", draft.ID, "actor", "request")
	if err != nil {
		t.Fatal(err)
	}
	if published.Status != domain.Published || published.ReplayDigest == "" {
		t.Fatalf("invalid published rule: %+v", published)
	}
}
