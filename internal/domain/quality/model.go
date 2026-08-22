package quality

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Confidence string

const (
	ConfidenceHigh   Confidence = "high"
	ConfidenceMedium Confidence = "medium"
	ConfidenceLow    Confidence = "low"
)

type Grade string

const (
	GradeHealthy  Grade = "healthy"
	GradeDegraded Grade = "degraded"
	GradeBlocked  Grade = "blocked"
)

type Window struct {
	Start     time.Time `json:"start"`
	End       time.Time `json:"end"`
	Watermark time.Time `json:"watermark"`
}

type Finding struct {
	ID            string         `json:"id"`
	RuleVersionID string         `json:"rule_version_id"`
	Kind          string         `json:"kind"`
	SensorID      string         `json:"sensor_id"`
	PointKey      string         `json:"point_key"`
	Observed      float64        `json:"observed"`
	Threshold     float64        `json:"threshold"`
	Severity      int            `json:"severity"`
	Evidence      map[string]any `json:"evidence"`
	EventTime     time.Time      `json:"event_time"`
	InputDigest   string         `json:"input_digest"`
	Explanation   string         `json:"explanation"`
}

type Score struct {
	ID           string     `json:"id"`
	TenantID     string     `json:"tenant_id"`
	SensorID     string     `json:"sensor_id"`
	Window       Window     `json:"window"`
	RuleVersions []string   `json:"rule_versions"`
	InputDigest  string     `json:"input_digest"`
	Value        int        `json:"value"`
	Confidence   Confidence `json:"confidence"`
	Grade        Grade      `json:"grade"`
	Findings     []Finding  `json:"findings"`
	ComputedAt   time.Time  `json:"computed_at"`
}

type GateDecision struct {
	Allowed      bool      `json:"allowed"`
	Grade        Grade     `json:"grade"`
	Score        int       `json:"score"`
	ReasonCodes  []string  `json:"reason_codes"`
	ScoreID      string    `json:"score_id"`
	Window       Window    `json:"window"`
	RuleVersions []string  `json:"rule_versions"`
	InputDigest  string    `json:"input_digest"`
	EvaluatedAt  time.Time `json:"evaluated_at"`
}

func ValidateWindow(window Window) error {
	if window.Start.IsZero() || window.End.IsZero() || window.Watermark.IsZero() {
		return errors.New("window bounds and watermark are required")
	}
	if !window.Start.Before(window.End) {
		return errors.New("window start must precede end")
	}
	if window.Watermark.Before(window.Start) || window.Watermark.After(window.End) {
		return errors.New("watermark must fall inside the data window")
	}
	return nil
}

func DeterministicID(sensorID string, window Window, ruleVersions []string, inputDigest string) (string, error) {
	if sensorID == "" || inputDigest == "" {
		return "", errors.New("sensor and input digest are required")
	}
	if err := ValidateWindow(window); err != nil {
		return "", err
	}
	versions := append([]string(nil), ruleVersions...)
	sort.Strings(versions)
	payload := strings.Join([]string{
		sensorID,
		window.Start.UTC().Format(time.RFC3339Nano),
		window.End.UTC().Format(time.RFC3339Nano),
		window.Watermark.UTC().Format(time.RFC3339Nano),
		strings.Join(versions, ","),
		inputDigest,
	}, "|")
	hash := sha256.Sum256([]byte(payload))
	return "score_" + hex.EncodeToString(hash[:12]), nil
}

func BuildScore(sensorID string, window Window, versions []string, digest string, findings []Finding, sampleCount int, now time.Time) (Score, error) {
	identifier, err := DeterministicID(sensorID, window, versions, digest)
	if err != nil {
		return Score{}, err
	}
	if sampleCount < 0 {
		return Score{}, errors.New("sample count cannot be negative")
	}
	ordered := append([]Finding(nil), findings...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Severity != ordered[j].Severity {
			return ordered[i].Severity > ordered[j].Severity
		}
		return ordered[i].ID < ordered[j].ID
	})
	penalty := 0
	for _, finding := range ordered {
		penalty += finding.Severity * 7
	}
	value := 100 - penalty
	if value < 0 {
		value = 0
	}
	confidence := ConfidenceHigh
	if sampleCount < 5 {
		confidence = ConfidenceLow
	} else if sampleCount < 20 {
		confidence = ConfidenceMedium
	}
	grade := GradeHealthy
	if value < 60 || confidence == ConfidenceLow {
		grade = GradeBlocked
	} else if value < 85 || confidence == ConfidenceMedium {
		grade = GradeDegraded
	}
	return Score{
		ID: identifier, SensorID: sensorID, Window: window,
		RuleVersions: sortedUnique(versions), InputDigest: digest, Value: value,
		Confidence: confidence, Grade: grade, Findings: ordered, ComputedAt: now.UTC(),
	}, nil
}

func Decide(score Score, minimum int, now time.Time) (GateDecision, error) {
	if minimum < 0 || minimum > 100 {
		return GateDecision{}, fmt.Errorf("minimum score %s is invalid", strconv.Itoa(minimum))
	}
	reasons := make([]string, 0, 3)
	allowed := true
	if score.Value < minimum {
		allowed = false
		reasons = append(reasons, "score_below_minimum")
	}
	if score.Grade == GradeBlocked {
		allowed = false
		reasons = append(reasons, "quality_blocked")
	}
	if score.Confidence == ConfidenceLow {
		allowed = false
		reasons = append(reasons, "insufficient_confidence")
	}
	return GateDecision{
		Allowed: allowed, Grade: score.Grade, Score: score.Value, ReasonCodes: reasons,
		ScoreID: score.ID, Window: score.Window, RuleVersions: append([]string(nil), score.RuleVersions...),
		InputDigest: score.InputDigest, EvaluatedAt: now.UTC(),
	}, nil
}

func sortedUnique(values []string) []string {
	sort.Strings(values)
	result := values[:0]
	for index, value := range values {
		if value == "" || (index > 0 && value == values[index-1]) {
			continue
		}
		result = append(result, value)
	}
	return append([]string(nil), result...)
}
