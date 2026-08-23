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

func TestFailedReplayCannotValidateOrPublishRuleVersion(t *testing.T) {
	store := memory.New()
	now := time.Unix(7000, 0).UTC()
	service := NewService(store, store, clock.NewManualTimeline(now), store, detection.DefaultEngine())
	minimum, maximum := 0.0, 10.0
	draft, err := service.CreateDraft(context.Background(), domain.Version{
		RuleID: "range", Number: 3, Kind: domain.OutOfRange,
		Scope: domain.Scope{TenantID: "tenant", PointKeys: []string{"temperature"}},
		Threshold: domain.Threshold{Minimum: &minimum, Maximum: &maximum}, Window: time.Minute,
		Severity: 3, CreatedBy: "engineer",
	})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = service.ReplayAndValidate(context.Background(), "tenant", draft.ID, []domain.ReplayCase{
		{Name: "normal", Values: []float64{2, 3}, Expected: false, PointKey: "temperature", EventTime: now},
		{Name: "mismatched", Values: []float64{25}, Expected: false, PointKey: "temperature", EventTime: now},
	}, "engineer", "request-replay")
	if err == nil {
		t.Fatal("mismatched replay unexpectedly validated the rule")
	}
	stored, loadErr := store.GetRule(context.Background(), "tenant", draft.ID)
	if loadErr != nil {
		t.Fatal(loadErr)
	}
	if stored.Status != domain.Draft || stored.ReplayDigest != "" {
		t.Fatalf("failed replay changed the version state: %+v", stored)
	}
	if _, publishErr := service.Publish(context.Background(), "tenant", draft.ID, "engineer", "request-publish"); publishErr == nil {
		t.Fatal("rule without successful fixed replay was published")
	}
}
