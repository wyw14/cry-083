package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-083/internal/domain/observation"
)

func (s *Store) SaveRawObservations(ctx context.Context, items []observation.Observation) error {
	return s.withinTx(ctx, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, item := range items {
			payload, err := json.Marshal(item)
			if err != nil {
				return err
			}
			batch.Queue(`INSERT INTO observations(tenant_id,id,source_id,sensor_id,point_key,event_time,received_at,result_version,disposition,parent_id,payload) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,''),$11)`, item.TenantID, item.ID, item.SourceID, item.SensorID, item.PointKey, item.EventTime, item.ReceivedAt, item.ResultVersion, item.Disposition, item.ParentID, payload)
		}
		results := tx.SendBatch(ctx, batch)
		defer results.Close()
		for range items {
			if _, err := results.Exec(); err != nil {
				return err
			}
		}
		return results.Close()
	})
}
func (s *Store) SaveObservation(ctx context.Context, item observation.Observation) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO observations(tenant_id,id,source_id,sensor_id,point_key,event_time,received_at,result_version,disposition,parent_id,payload) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,NULLIF($10,''),$11) ON CONFLICT(tenant_id,id) DO UPDATE SET result_version=EXCLUDED.result_version,disposition=EXCLUDED.disposition,parent_id=EXCLUDED.parent_id,payload=EXCLUDED.payload`, item.TenantID, item.ID, item.SourceID, item.SensorID, item.PointKey, item.EventTime, item.ReceivedAt, item.ResultVersion, item.Disposition, item.ParentID, payload)
	return err
}
func (s *Store) GetObservation(ctx context.Context, tenantID, id string) (observation.Observation, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM observations WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return observation.Observation{}, err
	}
	var item observation.Observation
	if err := json.Unmarshal(payload, &item); err != nil {
		return observation.Observation{}, err
	}
	return item, nil
}
func (s *Store) FindObservations(ctx context.Context, tenantID, sensorID string, start, end time.Time) ([]observation.Observation, error) {
	rows, err := s.pool.Query(ctx, `SELECT payload FROM observations WHERE tenant_id=$1 AND sensor_id=$2 AND event_time >= $3 AND event_time < $4 ORDER BY received_at,id`, tenantID, sensorID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]observation.Observation, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var item observation.Observation
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}
