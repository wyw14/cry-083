package postgres

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5"
	"github.com/wyw14/cry-083/internal/domain/catalog"
)

func (s *Store) CreateSource(ctx context.Context, item catalog.DataSource) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO data_sources(tenant_id,id,name,protocol,status,version,payload,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9)`, item.TenantID, item.ID, item.Name, item.Protocol, item.Status, item.Version, payload, item.CreatedAt, item.UpdatedAt)
	return err
}
func (s *Store) GetSource(ctx context.Context, tenantID, id string) (catalog.DataSource, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM data_sources WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return catalog.DataSource{}, err
	}
	var item catalog.DataSource
	if err := json.Unmarshal(payload, &item); err != nil {
		return catalog.DataSource{}, err
	}
	return item, nil
}
func (s *Store) UpdateSource(ctx context.Context, item catalog.DataSource, expected int64) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	tag, err := s.pool.Exec(ctx, `UPDATE data_sources SET name=$3,protocol=$4,status=$5,version=$6,payload=$7,updated_at=$8 WHERE tenant_id=$1 AND id=$2 AND version=$9`, item.TenantID, item.ID, item.Name, item.Protocol, item.Status, item.Version, payload, item.UpdatedAt, expected)
	if err != nil {
		return err
	}
	return affectedOne(tag)
}
func (s *Store) CreateSensor(ctx context.Context, item catalog.Sensor) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO sensors(tenant_id,id,source_id,external_key,name,enabled,schema_version,version,payload,created_at,updated_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`, item.TenantID, item.ID, item.SourceID, item.ExternalKey, item.Name, item.Enabled, item.SchemaVersion, item.Version, payload, item.CreatedAt, item.UpdatedAt)
	return err
}
func (s *Store) GetSensor(ctx context.Context, tenantID, id string) (catalog.Sensor, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM sensors WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return catalog.Sensor{}, err
	}
	var item catalog.Sensor
	if err := json.Unmarshal(payload, &item); err != nil {
		return catalog.Sensor{}, err
	}
	return item, nil
}
func (s *Store) SaveSchema(ctx context.Context, item catalog.Schema) error {
	if err := catalog.ValidateSchema(item); err != nil {
		return err
	}
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return s.withinTx(ctx, func(tx pgx.Tx) error {
		if item.Active {
			if _, err := tx.Exec(ctx, `UPDATE sensor_schemas SET active=false WHERE sensor_id=$1`, item.SensorID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO sensor_schemas(sensor_id,version,digest,active,payload,created_at) VALUES($1,$2,$3,$4,$5,$6)`, item.SensorID, item.Version, item.Digest, item.Active, payload, item.Created)
		return err
	})
}
func (s *Store) GetSchema(ctx context.Context, sensorID string, version int) (catalog.Schema, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM sensor_schemas WHERE sensor_id=$1 AND version=$2`, sensorID, version).Scan(&payload)
	if err != nil {
		return catalog.Schema{}, err
	}
	var item catalog.Schema
	if err := json.Unmarshal(payload, &item); err != nil {
		return catalog.Schema{}, err
	}
	return item, nil
}
