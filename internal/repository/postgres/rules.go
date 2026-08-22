package postgres

import (
	"context"
	"encoding/json"

	"github.com/wyw14/cry-083/internal/domain/rules"
)

func (s *Store) SaveRule(ctx context.Context, item rules.Version) error {
	payload, err := json.Marshal(item)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO rule_versions(tenant_id,id,rule_id,version_number,kind,status,replay_digest,payload,created_at,published_at) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10) ON CONFLICT(tenant_id,id) DO UPDATE SET status=EXCLUDED.status,replay_digest=EXCLUDED.replay_digest,payload=EXCLUDED.payload,published_at=EXCLUDED.published_at`, item.Scope.TenantID, item.ID, item.RuleID, item.Number, item.Kind, item.Status, item.ReplayDigest, payload, item.CreatedAt, item.PublishedAt)
	return err
}
func (s *Store) GetRule(ctx context.Context, tenantID, id string) (rules.Version, error) {
	var payload []byte
	err := s.pool.QueryRow(ctx, `SELECT payload FROM rule_versions WHERE tenant_id=$1 AND id=$2`, tenantID, id).Scan(&payload)
	if err != nil {
		return rules.Version{}, err
	}
	var item rules.Version
	if err := json.Unmarshal(payload, &item); err != nil {
		return rules.Version{}, err
	}
	return item, nil
}
func (s *Store) ListPublishedRules(ctx context.Context, tenantID string) ([]rules.Version, error) {
	rows, err := s.pool.Query(ctx, `SELECT payload FROM rule_versions WHERE tenant_id=$1 AND status='published' ORDER BY rule_id,version_number`, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]rules.Version, 0)
	for rows.Next() {
		var payload []byte
		if err := rows.Scan(&payload); err != nil {
			return nil, err
		}
		var item rules.Version
		if err := json.Unmarshal(payload, &item); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}
