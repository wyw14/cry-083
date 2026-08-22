package adjudication

import (
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/quality"
)

func TestCorrelatedShiftIsBusinessAnomaly(t *testing.T) {
	findings := []quality.Finding{{ID: "f1", Kind: "out_of_range", Severity: 2}}
	signals := []Signal{{SensorID: "s1", Kind: "range_shift", Severity: 3, Correlated: 3, EventTime: time.Unix(0, 0).UTC()}}
	verdict, err := Decide("v1", "s1", findings, signals, time.Unix(10, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Classification != BusinessAnomaly {
		t.Fatalf("expected business anomaly, got %s", verdict.Classification)
	}
}

func TestTransportGapIsCollectionFailure(t *testing.T) {
	findings := []quality.Finding{{ID: "f1", Kind: "missing", Severity: 3}, {ID: "f2", Kind: "out_of_order", Severity: 2}}
	signals := []Signal{{SensorID: "s1", Kind: "transport_gap", Severity: 3, Correlated: 1}}
	verdict, err := Decide("v1", "s1", findings, signals, time.Unix(10, 0).UTC())
	if err != nil {
		t.Fatal(err)
	}
	if verdict.Classification != CollectionFailure {
		t.Fatalf("expected collection failure, got %s", verdict.Classification)
	}
}
