package memory

import (
	"context"
	"sort"
	"time"

	"github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/quality"
)

func (s *Store) SaveScore(ctx context.Context, item quality.Score) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.scores[item.ID] = cloneScore(item)
	return nil
}
func (s *Store) GetScore(ctx context.Context, tenantID, id string) (quality.Score, error) {
	if err := ctx.Err(); err != nil {
		return quality.Score{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.scores[id]
	if !ok || item.TenantID != tenantID {
		return quality.Score{}, ErrNotFound
	}
	return cloneScore(item), nil
}
func (s *Store) ListScores(ctx context.Context, tenantID string, start, end time.Time) ([]quality.Score, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make([]quality.Score, 0)
	for _, item := range s.scores {
		if item.TenantID == tenantID && !item.ComputedAt.Before(start) && item.ComputedAt.Before(end) {
			result = append(result, cloneScore(item))
		}
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}
func (s *Store) SaveVerdict(ctx context.Context, item adjudication.Verdict) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.verdicts[item.ID] = item
	return nil
}
func (s *Store) GetVerdict(ctx context.Context, tenantID, id string) (adjudication.Verdict, error) {
	if err := ctx.Err(); err != nil {
		return adjudication.Verdict{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.verdicts[id]
	if !ok {
		return adjudication.Verdict{}, ErrNotFound
	}
	return item, nil
}
func cloneScore(item quality.Score) quality.Score {
	item.RuleVersions = append([]string(nil), item.RuleVersions...)
	item.Findings = append([]quality.Finding(nil), item.Findings...)
	for index := range item.Findings {
		if item.Findings[index].Evidence != nil {
			evidence := make(map[string]any, len(item.Findings[index].Evidence))
			for k, v := range item.Findings[index].Evidence {
				evidence[k] = v
			}
			item.Findings[index].Evidence = evidence
		}
	}
	return item
}
