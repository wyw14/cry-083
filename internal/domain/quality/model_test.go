package quality

import (
	"reflect"
	"testing"
	"time"
)

func TestBuildScoreIsBoundToWindowRulesAndInput(t *testing.T) {
	window := Window{Start: time.Unix(0, 0).UTC(), End: time.Unix(600, 0).UTC(), Watermark: time.Unix(540, 0).UTC()}
	findings := []Finding{{ID: "b", Severity: 2}, {ID: "a", Severity: 4}}
	first, err := BuildScore("sensor-1", window, []string{"rule-2", "rule-1"}, "input-digest", findings, 30, time.Unix(700, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	second, err := BuildScore("sensor-1", window, []string{"rule-1", "rule-2"}, "input-digest", findings, 30, time.Unix(800, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if first.ID != second.ID || first.Value != second.Value || !reflect.DeepEqual(first.RuleVersions, second.RuleVersions) {
		t.Fatalf("same inputs were not deterministic: %#v %#v", first, second)
	}
	changed, err := BuildScore("sensor-1", window, []string{"rule-3"}, "input-digest", findings, 30, time.Unix(800, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if changed.ID == first.ID {
		t.Fatal("rule version did not affect identity")
	}
}

func TestGateBlocksLowConfidenceEvenAtHighNumericScore(t *testing.T) {
	window := Window{Start: time.Unix(0, 0).UTC(), End: time.Unix(60, 0).UTC(), Watermark: time.Unix(50, 0).UTC()}
	score, err := BuildScore("sensor-1", window, []string{"r1"}, "d", nil, 1, time.Unix(70, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	decision, err := Decide(score, 50, time.Unix(80, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if decision.Allowed {
		t.Fatal("low confidence data passed the downstream gate")
	}
}
