package reporting

import (
	"errors"
	"sort"
	"time"
)

type IssueSummary struct {
	Kind          string   `json:"kind"`
	Count         int      `json:"count"`
	SensorCount   int      `json:"sensor_count"`
	AffectedRatio float64  `json:"affected_ratio"`
	Trend         string   `json:"trend"`
	SensorIDs     []string `json:"sensor_ids"`
}

type DailyReport struct {
	ID             string         `json:"id"`
	TenantID       string         `json:"tenant_id"`
	Day            time.Time      `json:"day"`
	WindowStart    time.Time      `json:"window_start"`
	WindowEnd      time.Time      `json:"window_end"`
	InputDigest    string         `json:"input_digest"`
	TotalSensors   int            `json:"total_sensors"`
	HealthySensors int            `json:"healthy_sensors"`
	Issues         []IssueSummary `json:"issues"`
	GeneratedAt    time.Time      `json:"generated_at"`
}

func BuildDaily(id, tenantID string, day time.Time, digest string, total, healthy int, issues []IssueSummary, now time.Time) (DailyReport, error) {
	if id == "" || tenantID == "" || digest == "" {
		return DailyReport{}, errors.New("report identity, tenant and input digest are required")
	}
	if total < 0 || healthy < 0 || healthy > total {
		return DailyReport{}, errors.New("sensor totals are inconsistent")
	}
	start := time.Date(day.UTC().Year(), day.UTC().Month(), day.UTC().Day(), 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	ordered := aggregateIssueRows(issues, total)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].Count != ordered[j].Count {
			return ordered[i].Count > ordered[j].Count
		}
		return ordered[i].Kind < ordered[j].Kind
	})
	return DailyReport{
		ID: id, TenantID: tenantID, Day: start, WindowStart: start, WindowEnd: end,
		InputDigest: digest, TotalSensors: total, HealthySensors: healthy,
		Issues: ordered, GeneratedAt: now.UTC(),
	}, nil
}

// aggregateIssueRows collapses per-sensor issue rows into one summary per issue
// kind. The same quality problem often surfaces across several sensors in a day;
// each sensor contributes its own row from the generator, so we must merge them
// rather than keep only the first one encountered. Otherwise the merged Count,
// SensorCount and AffectedRatio reflect just a single sensor, which both
// understates the blast radius and skews the severity-based ranking.
func aggregateIssueRows(issues []IssueSummary, total int) []IssueSummary {
	type acc struct {
		count   int
		sensors map[string]struct{}
		trend   string
	}
	byKind := make(map[string]*acc)
	kinds := make([]string, 0, len(issues))
	for _, issue := range issues {
		if issue.Kind == "" || issue.Count <= 0 {
			continue
		}
		entry, exists := byKind[issue.Kind]
		if !exists {
			entry = &acc{sensors: make(map[string]struct{})}
			byKind[issue.Kind] = entry
			kinds = append(kinds, issue.Kind)
			entry.trend = issue.Trend
		}
		entry.count += issue.Count
		for _, sensorID := range issue.SensorIDs {
			if sensorID == "" {
				continue
			}
			entry.sensors[sensorID] = struct{}{}
		}
	}
	result := make([]IssueSummary, 0, len(kinds))
	for _, kind := range kinds {
		entry := byKind[kind]
		sensorIDs := make([]string, 0, len(entry.sensors))
		for sensorID := range entry.sensors {
			sensorIDs = append(sensorIDs, sensorID)
		}
		sensorIDs = unique(sensorIDs)
		summary := IssueSummary{
			Kind: kind, Count: entry.count, SensorIDs: sensorIDs,
			SensorCount: len(sensorIDs), Trend: entry.trend,
		}
		if total > 0 {
			summary.AffectedRatio = float64(summary.SensorCount) / float64(total)
		}
		result = append(result, summary)
	}
	return result
}

func unique(values []string) []string {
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
