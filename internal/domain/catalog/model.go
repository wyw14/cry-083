package catalog

import (
	"errors"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var identifierPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{2,63}$`)

type SourceStatus string

const (
	SourceActive   SourceStatus = "active"
	SourcePaused   SourceStatus = "paused"
	SourceDisabled SourceStatus = "disabled"
)

type FieldType string

const (
	FieldNumber  FieldType = "number"
	FieldInteger FieldType = "integer"
	FieldBoolean FieldType = "boolean"
	FieldText    FieldType = "text"
)

type DataSource struct {
	ID          string       `json:"id"`
	TenantID    string       `json:"tenant_id"`
	Name        string       `json:"name"`
	Protocol    string       `json:"protocol"`
	Status      SourceStatus `json:"status"`
	Description string       `json:"description"`
	Version     int64        `json:"version"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

type Sensor struct {
	ID            string    `json:"id"`
	TenantID      string    `json:"tenant_id"`
	SourceID      string    `json:"source_id"`
	ExternalKey   string    `json:"external_key"`
	Name          string    `json:"name"`
	Location      string    `json:"location"`
	OwnerTeam     string    `json:"owner_team"`
	Enabled       bool      `json:"enabled"`
	SchemaVersion int       `json:"schema_version"`
	Version       int64     `json:"version"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type MeasurementPoint struct {
	ID         string    `json:"id"`
	SensorID   string    `json:"sensor_id"`
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	UnitSymbol string    `json:"unit_symbol"`
	FieldType  FieldType `json:"field_type"`
	MinValue   *float64  `json:"min_value,omitempty"`
	MaxValue   *float64  `json:"max_value,omitempty"`
	Required   bool      `json:"required"`
}

type Schema struct {
	SensorID string             `json:"sensor_id"`
	Version  int                `json:"version"`
	Fields   []MeasurementPoint `json:"fields"`
	Digest   string             `json:"digest"`
	Active   bool               `json:"active"`
	Created  time.Time          `json:"created_at"`
}

func NewSource(id, tenantID, name, protocol string, now time.Time) (DataSource, error) {
	if !identifierPattern.MatchString(id) || !identifierPattern.MatchString(tenantID) {
		return DataSource{}, errors.New("source and tenant identifiers must be stable slugs")
	}
	if strings.TrimSpace(name) == "" {
		return DataSource{}, errors.New("source name is required")
	}
	protocol = strings.ToLower(strings.TrimSpace(protocol))
	if protocol != "http" && protocol != "mqtt-local" && protocol != "file" {
		return DataSource{}, errors.New("unsupported source protocol")
	}
	return DataSource{
		ID: id, TenantID: tenantID, Name: strings.TrimSpace(name), Protocol: protocol,
		Status: SourceActive, Version: 1, CreatedAt: now.UTC(), UpdatedAt: now.UTC(),
	}, nil
}

func (s *DataSource) Transition(target SourceStatus, expectedVersion int64, now time.Time) error {
	if !validSourceStatus(s.Status) || !validSourceStatus(target) {
		return errors.New("source status is invalid")
	}
	if expectedVersion > s.Version {
		return errors.New("source version conflict")
	}
	if !canMoveSource(s.Status, target) {
		return fmt.Errorf("invalid source transition %s to %s", s.Status, target)
	}
	s.Status = target
	s.Version = nextSourceVersion(s.Version, expectedVersion)
	s.UpdatedAt = now.UTC()
	return nil
}

func validSourceStatus(status SourceStatus) bool {
	switch status {
	case SourceActive, SourcePaused, SourceDisabled:
		return true
	default:
		return false
	}
}

func canMoveSource(current, target SourceStatus) bool {
	switch current {
	case SourceActive:
		return target == SourcePaused || target == SourceDisabled
	case SourcePaused:
		return target == SourceActive || target == SourceDisabled
	case SourceDisabled:
		return target == SourceActive
	default:
		return false
	}
}

func nextSourceVersion(current, requested int64) int64 {
	if requested > current {
		return requested + 1
	}
	return current + 1
}

func ValidateSchema(schema Schema) error {
	if schema.SensorID == "" || schema.Version <= 0 {
		return errors.New("sensor and positive schema version are required")
	}
	if len(schema.Fields) == 0 {
		return errors.New("schema must contain at least one measurement point")
	}
	seen := make(map[string]struct{}, len(schema.Fields))
	for _, field := range schema.Fields {
		if !identifierPattern.MatchString(field.Key) {
			return fmt.Errorf("invalid measurement key %q", field.Key)
		}
		if _, duplicate := seen[field.Key]; duplicate {
			return fmt.Errorf("duplicate measurement key %q", field.Key)
		}
		seen[field.Key] = struct{}{}
		if field.UnitSymbol == "" {
			return fmt.Errorf("measurement %q has no unit", field.Key)
		}
		if field.MinValue != nil && field.MaxValue != nil && *field.MinValue >= *field.MaxValue {
			return fmt.Errorf("measurement %q has invalid range", field.Key)
		}
	}
	return nil
}

func CanonicalFieldKeys(schema Schema) []string {
	keys := make([]string, 0, len(schema.Fields))
	for _, field := range schema.Fields {
		keys = append(keys, field.Key)
	}
	sort.Strings(keys)
	return keys
}
