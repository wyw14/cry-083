package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wyw14/cry-083/internal/domain/audit"
	"github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/quarantine"
	"github.com/wyw14/cry-083/internal/domain/reporting"
)

func (s *Store) SaveQuarantine(ctx context.Context, item quarantine.Item) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO quarantine_items(tenant_id,id,observation_id,status,reviewer_id,result_version,version,payload,created_at,updated_at) VALUES($1,$2,$3,$4,NULLIF($5,''),$6,$7,$8,$9,$10) ON CONFLICT(tenant_id,id) DO UPDATE SET status=EXCLUDED.status,reviewer_id=EXCLUDED.reviewer_id,result_version=EXCLUDED.result_version,version=EXCLUDED.version,payload=EXCLUDED.payload,updated_at=EXCLUDED.updated_at WHERE quarantine_items.version < EXCLUDED.version`, item.TenantID, item.ID, item.ObservationID, item.Status, item.ReviewerID, item.ResultVersion, item.Version, payload, item.CreatedAt, item.UpdatedAt)
	return err
}
func (s *Store) GetQuarantine(ctx context.Context, tenantID, id string) (quarantine.Item, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM quarantine_items WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return quarantine.Item{}, err
	}
	var item quarantine.Item
	if err := json.Unmarshal(payload, &item); err != nil {
		return quarantine.Item{}, err
	}
	return item, nil
}
func (s *Store) SaveDailyReport(ctx context.Context, item reporting.DailyReport) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO daily_reports(tenant_id,id,report_day,input_digest,payload,generated_at) VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT(tenant_id,report_day) DO UPDATE SET id=EXCLUDED.id,input_digest=EXCLUDED.input_digest,payload=EXCLUDED.payload,generated_at=EXCLUDED.generated_at`, item.TenantID, item.ID, item.Day, item.InputDigest, payload, item.GeneratedAt)
	return err
}
func (s *Store) GetDailyReport(ctx context.Context, tenantID string, day time.Time) (reporting.DailyReport, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM daily_reports WHERE tenant_id=$1 AND report_day=$2`, tenantID, day.UTC().Truncate(24*time.Hour)).Scan(&payload)
	if err != nil {
		return reporting.DailyReport{}, err
	}
	var item reporting.DailyReport
	if err := json.Unmarshal(payload, &item); err != nil {
		return reporting.DailyReport{}, err
	}
	return item, nil
}
func (s *Store) SaveConsumer(ctx context.Context, item gateway.Consumer) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO consumers(tenant_id,id,name,minimum_score,allow_marked,enabled,version,payload,created_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.TenantID, item.ID, item.Name, item.MinimumScore, item.AllowMarked, item.Enabled, item.Version, payload, item.CreatedAt)
	return err
}
func (s *Store) GetConsumer(ctx context.Context, tenantID, id string) (gateway.Consumer, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM consumers WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return gateway.Consumer{}, err
	}
	var item gateway.Consumer
	if err := json.Unmarshal(payload, &item); err != nil {
		return gateway.Consumer{}, err
	}
	return item, nil
}
func (s *Store) SaveAccessRecord(ctx context.Context, item gateway.AccessRecord) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO gate_access_records(tenant_id,id,consumer_id,sensor_id,allowed,score_id,request_id,payload,requested_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.TenantID, item.ID, item.ConsumerID, item.SensorID, item.Decision.Allowed, item.Decision.ScoreID, item.RequestID, payload, item.RequestedAt)
	return err
}
func (s *Store) SaveLineage(ctx context.Context, tenantID, scoreID string, item gateway.Lineage) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO score_lineage(tenant_id,score_id,payload) VALUES($1,$2,$3) ON CONFLICT(tenant_id,score_id) DO UPDATE SET payload=EXCLUDED.payload`, tenantID, scoreID, payload)
	return err
}
func (s *Store) GetLineage(ctx context.Context, tenantID, scoreID string) (gateway.Lineage, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM score_lineage WHERE tenant_id=$1 AND score_id=$2`, tenantID, scoreID).Scan(&payload)
	if err != nil {
		return gateway.Lineage{}, err
	}
	var item gateway.Lineage
	if err := json.Unmarshal(payload, &item); err != nil {
		return gateway.Lineage{}, err
	}
	return item, nil
}
func (s *Store) AppendAudit(ctx context.Context, item audit.Entry) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO audit_entries(tenant_id,id,actor_id,source,action,resource_type,resource_id,reason,request_id,occurred_at,previous_hash,entry_hash,before_state,after_state) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,NULLIF($11,''),$12,$13,$14)`, item.TenantID, item.ID, item.ActorID, item.Source, item.Action, item.ResourceType, item.ResourceID, item.Reason, item.RequestID, item.OccurredAt, item.PreviousHash, item.Hash, item.Before, item.After)
	return err
}
