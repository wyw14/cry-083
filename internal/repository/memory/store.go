package memory

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/audit"
	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/domain/quality"
	"github.com/wyw14/cry-083/internal/domain/quarantine"
	"github.com/wyw14/cry-083/internal/domain/reporting"
	"github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/domain/security"
)

var ErrNotFound = errors.New("record not found")
var ErrConflict = errors.New("record already exists or version conflicts")

type Store struct {
	mu            sync.RWMutex
	sequence      atomic.Uint64
	sources       map[string]catalog.DataSource
	sensors       map[string]catalog.Sensor
	schemas       map[string]catalog.Schema
	rules         map[string]rules.Version
	observations  map[string]observation.Observation
	scores        map[string]quality.Score
	verdicts      map[string]adjudication.Verdict
	quarantine    map[string]quarantine.Item
	reports       map[string]reporting.DailyReport
	consumers     map[string]gateway.Consumer
	accessRecords map[string]gateway.AccessRecord
	lineages      map[string]gateway.Lineage
	audits        []audit.Entry
	users         map[string]security.User
	userEmails    map[string]string
	refreshTokens map[string]security.RefreshToken
}

func New() *Store {
	return &Store{
		sources: make(map[string]catalog.DataSource), sensors: make(map[string]catalog.Sensor), schemas: make(map[string]catalog.Schema), rules: make(map[string]rules.Version), observations: make(map[string]observation.Observation), scores: make(map[string]quality.Score), verdicts: make(map[string]adjudication.Verdict), quarantine: make(map[string]quarantine.Item), reports: make(map[string]reporting.DailyReport), consumers: make(map[string]gateway.Consumer), accessRecords: make(map[string]gateway.AccessRecord), lineages: make(map[string]gateway.Lineage), users: make(map[string]security.User), userEmails: make(map[string]string), refreshTokens: make(map[string]security.RefreshToken),
	}
}

func (s *Store) New(prefix string) string { return fmt.Sprintf("%s_%012d", prefix, s.sequence.Add(1)) }
func key(tenantID, id string) string      { return tenantID + "\x1f" + id }
func schemaKey(sensorID string, version int) string {
	return fmt.Sprintf("%s\x1f%d", sensorID, version)
}
func dayKey(tenantID string, day time.Time) string {
	return tenantID + "\x1f" + day.UTC().Format("2006-01-02")
}
