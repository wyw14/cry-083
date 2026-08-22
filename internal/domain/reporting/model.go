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
	ordered := append([]IssueSummary(nil), issues...)
	for index := range ordered {
		ordered[index].SensorIDs = unique(ordered[index].SensorIDs)
		if total > 0 {
			ordered[index].AffectedRatio = float64(ordered[index].SensorCount) / float64(total)
		}
	}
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
