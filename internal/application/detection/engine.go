package detection

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/domain/rules"
)

type Detector interface {
	Kind() rules.Kind
	Detect(context.Context, rules.Version, []observation.Observation, quality.Window) ([]quality.Finding, error)
}

type Engine struct{ detectors map[rules.Kind]Detector }

func NewEngine(detectors ...Detector) *Engine {
	index := make(map[rules.Kind]Detector, len(detectors))
	for _, detector := range detectors {
		index[detector.Kind()] = detector
	}
	return &Engine{detectors: index}
}

func DefaultEngine() *Engine {
	return NewEngine(MissingDetector{}, DuplicateDetector{}, OrderDetector{}, RangeDetector{}, DriftDetector{})
}

func (e *Engine) Evaluate(ctx context.Context, versions []rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	if err := quality.ValidateWindow(window); err != nil {
		return nil, err
	}
	findings := make([]quality.Finding, 0)
	for _, version := range versions {
		if version.Status != rules.Published {
			continue
		}
		detector, ok := e.detectors[version.Kind]
		if !ok {
			return nil, fmt.Errorf("detector for %s is not registered", version.Kind)
		}
		result, err := detector.Detect(ctx, version, items, window)
		if err != nil {
			return nil, fmt.Errorf("run %s detector: %w", version.Kind, err)
		}
		findings = append(findings, result...)
	}
	sort.Slice(findings, func(i, j int) bool {
		if findings[i].EventTime.Equal(findings[j].EventTime) {
			return findings[i].ID < findings[j].ID
		}
		return findings[i].EventTime.Before(findings[j].EventTime)
	})
	return findings, nil
}

type MissingDetector struct{}

func (MissingDetector) Kind() rules.Kind { return rules.Missing }
func (MissingDetector) Detect(ctx context.Context, version rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	expected := version.Threshold.MinimumSample
	if expected <= 0 {
		expected = int(window.End.Sub(window.Start) / time.Minute)
	}
	received := 0
	for _, item := range items {
		if inScope(version.Scope, item) && !item.EventTime.Before(window.Start) && item.EventTime.Before(window.End) {
			received++
		}
	}
	missing := expected - received
	if missing <= 0 {
		return nil, nil
	}
	ratio := float64(missing) / float64(expected)
	if ratio < version.Threshold.Ratio {
		return nil, nil
	}
	return []quality.Finding{finding(version, "all", "all", ratio, version.Threshold.Ratio, window.End, map[string]any{"expected": expected, "received": received}, "expected observations did not arrive before the event-time window closed")}, nil
}

type DuplicateDetector struct{}

func (DuplicateDetector) Kind() rules.Kind { return rules.Duplicate }
func (DuplicateDetector) Detect(ctx context.Context, version rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	seen := make(map[string]int)
	duplicates := 0
	total := 0
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !inScope(version.Scope, item) || item.EventTime.Before(window.Start) || !item.EventTime.Before(window.End) {
			continue
		}
		key := item.SensorID + "|" + item.PointKey + "|" + item.EventTime.Format(time.RFC3339Nano) + fmt.Sprintf("|%g", item.Value)
		seen[key]++
		if seen[key] > 1 {
			duplicates++
		}
		total++
	}
	if total == 0 {
		return nil, nil
	}
	ratio := float64(duplicates) / float64(total)
	if ratio < version.Threshold.Ratio {
		return nil, nil
	}
	return []quality.Finding{finding(version, "all", "all", ratio, version.Threshold.Ratio, window.End, map[string]any{"duplicates": duplicates, "total": total}, "duplicate event identity and payload exceeded the accepted ratio")}, nil
}

type OrderDetector struct{}

func (OrderDetector) Kind() rules.Kind { return rules.OutOfOrder }
func (OrderDetector) Detect(ctx context.Context, version rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	last := make(map[string]time.Time)
	outOfOrder := 0
	total := 0
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !inScope(version.Scope, item) || item.EventTime.Before(window.Start) || !item.EventTime.Before(window.End) {
			continue
		}
		key := item.SensorID + "|" + item.PointKey
		if previous, ok := last[key]; ok && item.EventTime.Before(previous) {
			outOfOrder++
		}
		if item.EventTime.After(last[key]) {
			last[key] = item.EventTime
		}
		total++
	}
	if total == 0 {
		return nil, nil
	}
	ratio := float64(outOfOrder) / float64(total)
	if ratio < version.Threshold.Ratio {
		return nil, nil
	}
	return []quality.Finding{finding(version, "all", "all", ratio, version.Threshold.Ratio, window.End, map[string]any{"out_of_order": outOfOrder, "total": total}, "arrival order contradicted event time beyond the allowed ratio")}, nil
}

type RangeDetector struct{}

func (RangeDetector) Kind() rules.Kind { return rules.OutOfRange }
func (RangeDetector) Detect(ctx context.Context, version rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	if version.Threshold.Minimum == nil || version.Threshold.Maximum == nil {
		return nil, errors.New("range bounds are missing")
	}
	result := make([]quality.Finding, 0)
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !inScope(version.Scope, item) || item.EventTime.Before(window.Start) || !item.EventTime.Before(window.End) {
			continue
		}
		if item.Value < *version.Threshold.Minimum || item.Value > *version.Threshold.Maximum {
			result = append(result, finding(version, item.SensorID, item.PointKey, item.Value, nearest(item.Value, *version.Threshold.Minimum, *version.Threshold.Maximum), item.EventTime, map[string]any{"minimum": *version.Threshold.Minimum, "maximum": *version.Threshold.Maximum}, "measurement is outside the published operating range"))
		}
	}
	return result, nil
}

type DriftDetector struct{}

func (DriftDetector) Kind() rules.Kind { return rules.Drift }
func (DriftDetector) Detect(ctx context.Context, version rules.Version, items []observation.Observation, window quality.Window) ([]quality.Finding, error) {
	groups := make(map[string][]float64)
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if !inScope(version.Scope, item) || item.EventTime.Before(window.Start) || !item.EventTime.Before(window.End) {
			continue
		}
		groups[item.SensorID+"|"+item.PointKey] = append(groups[item.SensorID+"|"+item.PointKey], item.Value)
	}
	result := make([]quality.Finding, 0)
	for key, values := range groups {
		if len(values) < version.Threshold.MinimumSample {
			continue
		}
		mid := len(values) / 2
		baseline, current := mean(values[:mid]), mean(values[mid:])
		shift := math.Abs(current - baseline)
		if shift < version.Threshold.Deviation {
			continue
		}
		parts := splitKey(key)
		result = append(result, finding(version, parts[0], parts[1], shift, version.Threshold.Deviation, window.End, map[string]any{"baseline_mean": baseline, "current_mean": current, "samples": len(values)}, "window distribution shifted beyond the published deviation"))
	}
	return result, nil
}

func finding(version rules.Version, sensorID, pointKey string, observed, threshold float64, eventTime time.Time, evidence map[string]any, explanation string) quality.Finding {
	payload := fmt.Sprintf("%s|%s|%s|%g|%s", version.ID, sensorID, pointKey, observed, eventTime.UTC().Format(time.RFC3339Nano))
	hash := sha256.Sum256([]byte(payload))
	return quality.Finding{ID: "finding_" + hex.EncodeToString(hash[:8]), RuleVersionID: version.ID, Kind: string(version.Kind), SensorID: sensorID, PointKey: pointKey, Observed: observed, Threshold: threshold, Severity: version.Severity, Evidence: evidence, EventTime: eventTime.UTC(), Explanation: explanation}
}

func inScope(scope rules.Scope, item observation.Observation) bool {
	if scope.TenantID != item.TenantID {
		return false
	}
	return containsOrEmpty(scope.SourceIDs, item.SourceID) && containsOrEmpty(scope.SensorIDs, item.SensorID) && containsOrEmpty(scope.PointKeys, item.PointKey)
}
func containsOrEmpty(values []string, target string) bool {
	if len(values) == 0 {
		return true
	}
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
func nearest(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	return maximum
}
func mean(values []float64) float64 {
	total := 0.0
	for _, value := range values {
		total += value
	}
	return total / float64(len(values))
}
func splitKey(value string) [2]string {
	for i, char := range value {
		if char == '|' {
			return [2]string{value[:i], value[i+1:]}
		}
	}
	return [2]string{value, ""}
}

func (e *Engine) EvaluateReplay(ctx context.Context, version rules.Version, replay rules.ReplayCase) (bool, error) {
	detector, ok := e.detectors[version.Kind]
	if !ok {
		return false, fmt.Errorf("detector for %s is not registered", version.Kind)
	}
	start := replay.EventTime.UTC()
	if start.IsZero() {
		start = time.Unix(0, 0).UTC()
	}
	items := make([]observation.Observation, 0, len(replay.Values))
	for index, value := range replay.Values {
		items = append(items, observation.Observation{ID: fmt.Sprintf("replay-%d", index), TenantID: version.Scope.TenantID, SensorID: "replay-sensor", SourceID: "replay-source", PointKey: replay.PointKey, Value: value, Unit: "unit", EventTime: start.Add(time.Duration(index) * time.Second), ReceivedAt: start.Add(time.Duration(index) * time.Second), SchemaVersion: 1, ResultVersion: 1})
	}
	window := quality.Window{Start: start, End: start.Add(time.Duration(max(1, len(items)+1)) * time.Second), Watermark: start.Add(time.Duration(max(1, len(items))) * time.Second)}
	findings, err := detector.Detect(ctx, version, items, window)
	return len(findings) > 0, err
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
