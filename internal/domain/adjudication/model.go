package adjudication

import (
	"errors"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/quality"
)

type Classification string

const (
	BusinessAnomaly   Classification = "business_anomaly"
	CollectionFailure Classification = "collection_failure"
	MixedCause        Classification = "mixed_cause"
	NeedsReview       Classification = "needs_review"
)

type Signal struct {
	SensorID   string    `json:"sensor_id"`
	Kind       string    `json:"kind"`
	Severity   int       `json:"severity"`
	Correlated int       `json:"correlated_sensors"`
	EventTime  time.Time `json:"event_time"`
	Details    string    `json:"details"`
}

type Verdict struct {
	ID             string             `json:"id"`
	TenantID       string             `json:"tenant_id"`
	SensorID       string             `json:"sensor_id"`
	Classification Classification     `json:"classification"`
	Confidence     quality.Confidence `json:"confidence"`
	Reasons        []string           `json:"reasons"`
	FindingIDs     []string           `json:"finding_ids"`
	DecidedAt      time.Time          `json:"decided_at"`
}

func Decide(id, sensorID string, findings []quality.Finding, signals []Signal, now time.Time) (Verdict, error) {
	if id == "" || sensorID == "" {
		return Verdict{}, errors.New("verdict and sensor identities are required")
	}
	collectionEvidence := 0
	businessEvidence := 0
	reasons := make([]string, 0)
	findingIDs := make([]string, 0, len(findings))
	for _, finding := range findings {
		findingIDs = append(findingIDs, finding.ID)
		switch finding.Kind {
		case "missing", "duplicate", "out_of_order":
			collectionEvidence += finding.Severity
		default:
			businessEvidence += finding.Severity
		}
	}
	for _, signal := range signals {
		if signal.Correlated >= 2 && signal.Kind == "range_shift" {
			businessEvidence += signal.Severity * 2
			reasons = append(reasons, "correlated_sensor_shift")
		} else if signal.Kind == "transport_gap" || signal.Kind == "clock_skew" {
			collectionEvidence += signal.Severity * 2
			reasons = append(reasons, signal.Kind)
		}
	}
	classification := NeedsReview
	confidence := quality.ConfidenceLow
	switch {
	case businessEvidence >= collectionEvidence*2 && businessEvidence >= 4:
		classification = BusinessAnomaly
		confidence = quality.ConfidenceHigh
	case collectionEvidence >= businessEvidence*2 && collectionEvidence >= 4:
		classification = CollectionFailure
		confidence = quality.ConfidenceHigh
	case businessEvidence > 0 && collectionEvidence > 0:
		classification = MixedCause
		confidence = quality.ConfidenceMedium
	}
	if len(reasons) == 0 {
		reasons = append(reasons, "finding_balance_inconclusive")
	}
	sort.Strings(reasons)
	sort.Strings(findingIDs)
	return Verdict{
		ID: id, SensorID: sensorID, Classification: classification, Confidence: confidence,
		Reasons: reasons, FindingIDs: findingIDs, DecidedAt: now.UTC(),
	}, nil
}

// isCrossSensorCoMovement reports whether a signal captures a change shared by
// several sensors rather than a defect on one sensor. Such a signal is evidence
// about a sensor group and must reach the target's decision even when it was
// filed under a neighbour's identifier; the SensorID field only records where
// the co-movement was first observed.
func isCrossSensorCoMovement(signal Signal) bool {
	return signal.Kind == "range_shift" && signal.Correlated >= 2
}

// DecideForScore filters the supplied signals down to those that bear on the
// target sensor within the score's event-time window. Cross-sensor co-movement
// signals are kept regardless of which sensor identifier they carry, because
// they describe the whole correlated group. Per-sensor collection signals
// (transport gaps, clock skew, ...) are only relevant when they name the target.
// Signals before the window start or after the watermark are dropped so that
// late arrivals cannot steer the verdict.
func DecideForScore(id string, score quality.Score, signals []Signal, now time.Time) (Verdict, error) {
	local := make([]Signal, 0, len(signals))
	for _, signal := range signals {
		if !isCrossSensorCoMovement(signal) && signal.SensorID != score.SensorID {
			continue
		}
		if !score.Window.Start.IsZero() && signal.EventTime.Before(score.Window.Start) {
			continue
		}
		if !score.Window.Watermark.IsZero() && signal.EventTime.After(score.Window.Watermark) {
			continue
		}
		local = append(local, signal)
	}
	return Decide(id, score.SensorID, score.Findings, local, now)
}
