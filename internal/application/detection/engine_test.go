package detection

import (
	"context"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/domain/rules"
)

func TestDefaultEngineExplainsAllDetectorKinds(t *testing.T) {
	minimum, maximum := 0.0, 10.0
	start := time.Unix(0, 0).UTC()
	window := quality.Window{Start: start, End: start.Add(10 * time.Minute), Watermark: start.Add(9 * time.Minute)}
	items := []observation.Observation{
		{ID: "1", TenantID: "tenant", SourceID: "src", SensorID: "sensor", PointKey: "temperature", Value: 1, EventTime: start.Add(time.Minute), ReceivedAt: start.Add(time.Minute)},
		{ID: "2", TenantID: "tenant", SourceID: "src", SensorID: "sensor", PointKey: "temperature", Value: 1, EventTime: start.Add(time.Minute), ReceivedAt: start.Add(2 * time.Minute)},
		{ID: "3", TenantID: "tenant", SourceID: "src", SensorID: "sensor", PointKey: "temperature", Value: 20, EventTime: start.Add(30 * time.Second), ReceivedAt: start.Add(3 * time.Minute)},
		{ID: "4", TenantID: "tenant", SourceID: "src", SensorID: "sensor", PointKey: "temperature", Value: 20, EventTime: start.Add(4 * time.Minute), ReceivedAt: start.Add(4 * time.Minute)},
	}
	versions := []rules.Version{
		{ID: "missing", Kind: rules.Missing, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant"}, Threshold: rules.Threshold{Ratio: .4, MinimumSample: 10}, Severity: 2},
		{ID: "duplicate", Kind: rules.Duplicate, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant"}, Threshold: rules.Threshold{Ratio: .2}, Severity: 2},
		{ID: "order", Kind: rules.OutOfOrder, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant"}, Threshold: rules.Threshold{Ratio: .2}, Severity: 2},
		{ID: "range", Kind: rules.OutOfRange, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant"}, Threshold: rules.Threshold{Minimum: &minimum, Maximum: &maximum}, Severity: 3},
		{ID: "drift", Kind: rules.Drift, Status: rules.Published, Scope: rules.Scope{TenantID: "tenant"}, Threshold: rules.Threshold{Deviation: 5, MinimumSample: 4}, Severity: 3},
	}
	findings, err := DefaultEngine().Evaluate(context.Background(), versions, items, window)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]bool{}
	for _, finding := range findings {
		if finding.Explanation == "" || len(finding.Evidence) == 0 {
			t.Fatalf("finding is not explainable: %+v", finding)
		}
		kinds[finding.Kind] = true
	}
	for _, kind := range []string{"missing", "duplicate", "out_of_order", "out_of_range", "drift"} {
		if !kinds[kind] {
			t.Errorf("missing %s finding", kind)
		}
	}
}
