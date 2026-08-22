package quarantine

import (
	"testing"
	"time"
)

func TestQuarantineStateMachineRequiresReviewAndNewResult(t *testing.T) {
	now := time.Unix(0, 0).UTC()
	item, err := New("q1", "tenant", "obs1", []string{"range"}, []Suggestion{{Action: "clamp", Description: "verify calibration before correction", Safe: true}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if err := item.MarkReprocessed("obs2", 2, 1, now); err == nil {
		t.Fatal("unreviewed item was reprocessed")
	}
	if err := item.StartReview("reviewer", 1, now); err != nil {
		t.Fatal(err)
	}
	if err := item.Resolve(true, "calibration confirmed", 2, now); err != nil {
		t.Fatal(err)
	}
	if err := item.MarkReprocessed("obs2", 2, 3, now); err != nil {
		t.Fatal(err)
	}
	if item.Status != Reprocessed || item.ResultVersion != 2 {
		t.Fatalf("unexpected final state: %+v", item)
	}
}
