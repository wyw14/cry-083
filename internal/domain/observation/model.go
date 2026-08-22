package observation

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

type IngestMode string

const (
	Stream IngestMode = "stream"
	Batch  IngestMode = "batch"
)

type Disposition string

const (
	RawAccepted Disposition = "raw_accepted"
	Marked      Disposition = "marked"
	Quarantined Disposition = "quarantined"
	Reprocessed Disposition = "reprocessed"
)

type Observation struct {
	ID            string            `json:"id"`
	TenantID      string            `json:"tenant_id"`
	SourceID      string            `json:"source_id"`
	SensorID      string            `json:"sensor_id"`
	PointKey      string            `json:"point_key"`
	Value         float64           `json:"value"`
	Unit          string            `json:"unit"`
	EventTime     time.Time         `json:"event_time"`
	ReceivedAt    time.Time         `json:"received_at"`
	Sequence      int64             `json:"sequence"`
	SchemaVersion int               `json:"schema_version"`
	Attributes    map[string]string `json:"attributes,omitempty"`
	Disposition   Disposition       `json:"disposition"`
	ParentID      string            `json:"parent_id,omitempty"`
	ResultVersion int               `json:"result_version"`
	Issues        []string          `json:"issues,omitempty"`
}

type Envelope struct {
	Mode           IngestMode    `json:"mode"`
	IdempotencyKey string        `json:"idempotency_key"`
	Observations   []Observation `json:"observations"`
}

func Validate(item Observation) error {
	if item.ID == "" || item.TenantID == "" || item.SourceID == "" || item.SensorID == "" || item.PointKey == "" {
		return errors.New("observation identity and ownership fields are required")
	}
	if item.Unit == "" || item.EventTime.IsZero() || item.ReceivedAt.IsZero() {
		return errors.New("unit and timestamps are required")
	}
	if item.EventTime.Location() != time.UTC || item.ReceivedAt.Location() != time.UTC {
		return errors.New("observation timestamps must use UTC")
	}
	if item.SchemaVersion <= 0 || item.ResultVersion <= 0 {
		return errors.New("schema and result versions must be positive")
	}
	return nil
}

func Digest(items []Observation) string {
	ordered := append([]Observation(nil), items...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i].SensorID != ordered[j].SensorID {
			return ordered[i].SensorID < ordered[j].SensorID
		}
		if !ordered[i].EventTime.Equal(ordered[j].EventTime) {
			return ordered[i].EventTime.Before(ordered[j].EventTime)
		}
		return ordered[i].ID < ordered[j].ID
	})
	hash := sha256.New()
	for _, item := range ordered {
		values := []string{
			item.ID, item.TenantID, item.SourceID, item.SensorID, item.PointKey,
			strconv.FormatFloat(item.Value, 'g', -1, 64), item.Unit,
			item.EventTime.UTC().Format(time.RFC3339Nano), strconv.FormatInt(item.Sequence, 10),
			strconv.Itoa(item.SchemaVersion), strconv.Itoa(item.ResultVersion),
		}
		hash.Write([]byte(strings.Join(values, "\x1f")))
		hash.Write([]byte("\x1e"))
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func NextResult(previous Observation, newID string, now time.Time) (Observation, error) {
	if previous.Disposition != Quarantined && previous.Disposition != Marked {
		return Observation{}, fmt.Errorf("observation %s is not eligible for reprocessing", previous.ID)
	}
	if newID == "" || newID == previous.ID {
		return Observation{}, errors.New("reprocessing needs a new observation id")
	}
	result := previous
	result.ID = newID
	result.ParentID = previous.ID
	result.ResultVersion++
	result.ReceivedAt = now.UTC()
	result.Disposition = Reprocessed
	result.Issues = nil
	result.Attributes = cloneAttributes(previous.Attributes)
	return result, nil
}

func cloneAttributes(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	clone := make(map[string]string, len(source))
	for key, value := range source {
		clone[key] = value
	}
	return clone
}
