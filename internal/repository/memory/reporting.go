package memory

import (
	"context"
	"time"

	"github.com/wyw14/cry-083/internal/domain/reporting"
)

func (s *Store) SaveDailyReport(ctx context.Context, item reporting.DailyReport) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports[dayKey(item.TenantID, item.Day)] = cloneReport(item)
	return nil
}
func (s *Store) GetDailyReport(ctx context.Context, tenantID string, day time.Time) (reporting.DailyReport, error) {
	if err := ctx.Err(); err != nil {
		return reporting.DailyReport{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.reports[dayKey(tenantID, day)]
	if !ok {
		return reporting.DailyReport{}, ErrNotFound
	}
	return cloneReport(item), nil
}
func cloneReport(item reporting.DailyReport) reporting.DailyReport {
	item.Issues = append([]reporting.IssueSummary(nil), item.Issues...)
	for index := range item.Issues {
		item.Issues[index].SensorIDs = append([]string(nil), item.Issues[index].SensorIDs...)
	}
	return item
}
