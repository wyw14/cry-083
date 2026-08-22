package rules

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

type Kind string

const (
	Missing    Kind = "missing"
	Duplicate  Kind = "duplicate"
	OutOfOrder Kind = "out_of_order"
	OutOfRange Kind = "out_of_range"
	Drift      Kind = "drift"
)

type Status string

const (
	Draft     Status = "draft"
	Validated Status = "validated"
	Published Status = "published"
	Retired   Status = "retired"
)

type Scope struct {
	TenantID    string   `json:"tenant_id"`
	SourceIDs   []string `json:"source_ids,omitempty"`
	SensorIDs   []string `json:"sensor_ids,omitempty"`
	PointKeys   []string `json:"point_keys,omitempty"`
	LocationTag string   `json:"location_tag,omitempty"`
}

type Threshold struct {
	Minimum       *float64 `json:"minimum,omitempty"`
	Maximum       *float64 `json:"maximum,omitempty"`
	Ratio         float64  `json:"ratio,omitempty"`
	Deviation     float64  `json:"deviation,omitempty"`
	MinimumSample int      `json:"minimum_sample,omitempty"`
}

type Version struct {
	ID              string        `json:"id"`
	RuleID          string        `json:"rule_id"`
	Number          int           `json:"number"`
	Kind            Kind          `json:"kind"`
	Status          Status        `json:"status"`
	Scope           Scope         `json:"scope"`
	Threshold       Threshold     `json:"threshold"`
	Window          time.Duration `json:"window"`
	AllowedLateness time.Duration `json:"allowed_lateness"`
	Severity        int           `json:"severity"`
	ReplayDigest    string        `json:"replay_digest,omitempty"`
	CreatedBy       string        `json:"created_by"`
	CreatedAt       time.Time     `json:"created_at"`
	PublishedAt     *time.Time    `json:"published_at,omitempty"`
}

type ReplayCase struct {
	Name      string    `json:"name"`
	Values    []float64 `json:"values"`
	Expected  bool      `json:"expected"`
	PointKey  string    `json:"point_key"`
	EventTime time.Time `json:"event_time"`
}

type ReplayResult struct {
	CaseName string `json:"case_name"`
	Matched  bool   `json:"matched"`
	Expected bool   `json:"expected"`
}

func Validate(version Version) error {
	if version.ID == "" || version.RuleID == "" || version.Number <= 0 {
		return errors.New("rule identity and version number are required")
	}
	if version.Scope.TenantID == "" {
		return errors.New("rule tenant scope is required")
	}
	if version.Window <= 0 || version.AllowedLateness < 0 || version.AllowedLateness > version.Window {
		return errors.New("rule window or lateness is invalid")
	}
	if version.Severity < 1 || version.Severity > 5 {
		return errors.New("rule severity must be between 1 and 5")
	}
	switch version.Kind {
	case Missing, Duplicate, OutOfOrder:
		if version.Threshold.Ratio <= 0 || version.Threshold.Ratio > 1 {
			return errors.New("ratio threshold must be within (0,1]")
		}
	case OutOfRange:
		if version.Threshold.Minimum == nil || version.Threshold.Maximum == nil || *version.Threshold.Minimum >= *version.Threshold.Maximum {
			return errors.New("range detector needs an ordered minimum and maximum")
		}
	case Drift:
		if version.Threshold.Deviation <= 0 || version.Threshold.MinimumSample < 2 {
			return errors.New("drift detector needs deviation and minimum sample")
		}
	default:
		return fmt.Errorf("unknown rule kind %q", version.Kind)
	}
	return nil
}

func (v *Version) MarkValidated(replayDigest string) error {
	if v.Status != Draft {
		return errors.New("only draft rules may be validated")
	}
	if replayDigest == "" {
		return errors.New("fixed replay digest is required")
	}
	v.Status = Validated
	v.ReplayDigest = replayDigest
	return nil
}

func (v *Version) Publish(now time.Time) error {
	if v.Status != Validated || v.ReplayDigest == "" {
		return errors.New("rule must pass fixed replay before publishing")
	}
	published := now.UTC()
	v.Status = Published
	v.PublishedAt = &published
	return nil
}

func (v *Version) Retire() error {
	if v.Status != Published {
		return errors.New("only published rules may be retired")
	}
	v.Status = Retired
	return nil
}

func NormalizeScope(scope Scope) Scope {
	clone := scope
	clone.SourceIDs = uniqueSorted(scope.SourceIDs)
	clone.SensorIDs = uniqueSorted(scope.SensorIDs)
	clone.PointKeys = uniqueSorted(scope.PointKeys)
	return clone
}

func uniqueSorted(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}
