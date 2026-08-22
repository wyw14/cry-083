package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/quality"
)

func (s *Store) SaveScore(ctx context.Context, item quality.Score) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO quality_scores(tenant_id,id,sensor_id,window_start,window_end,watermark,input_digest,grade,score,computed_at,payload) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT(tenant_id,id) DO UPDATE SET payload=EXCLUDED.payload,computed_at=EXCLUDED.computed_at`, item.TenantID, item.ID, item.SensorID, item.Window.Start, item.Window.End, item.Window.Watermark, item.InputDigest, item.Grade, item.Value, item.ComputedAt, payload)
	return err
}
func (s *Store) GetScore(ctx context.Context, tenantID, id string) (quality.Score, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM quality_scores WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return quality.Score{}, err
	}
	var item quality.Score
	if err := json.Unmarshal(payload, &item); err != nil {
		return quality.Score{}, err
	}
	return item, nil
}
func (s *Store) ListScores(ctx context.Context, tenantID string, start, end time.Time) ([]quality.Score, error) {
	rows, err := s.pool.Query(ctx, `SELECT payload FROM quality_scores WHERE tenant_id=$1 AND computed_at >= $2 AND computed_at < $3 ORDER BY computed_at,id`, tenantID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]quality.Score, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var item quality.Score
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
func (s *Store) SaveVerdict(ctx context.Context, item adjudication.Verdict) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO anomaly_verdicts(tenant_id,id,sensor_id,classification,decided_at,payload) VALUES($1,$2,$3,$4,$5,$6)`, item.TenantID, item.ID, item.SensorID, item.Classification, item.DecidedAt, payload)
	return err
}
func (s *Store) GetVerdict(ctx context.Context, tenantID, id string) (adjudication.Verdict, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM anomaly_verdicts WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return adjudication.Verdict{}, err
	}
	var item adjudication.Verdict
	if err := json.Unmarshal(payload, &item); err != nil {
		return adjudication.Verdict{}, err
	}
	return item, nil
}
