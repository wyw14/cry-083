package integration_test

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/repository/postgres"
)

func TestPostgresOptimisticSourceUpdate(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	store, err := postgres.Open(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if err := store.Migrate(ctx, "../../migrations"); err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	source := catalog.DataSource{ID: "integration-source", TenantID: "demo-tenant", Name: "integration", Protocol: "http", Status: catalog.SourceActive, Version: 1, CreatedAt: now, UpdatedAt: now}
	_, _ = store.GetSource(ctx, "demo-tenant", source.ID)
	_ = store.CreateSource(ctx, source)
	current, err := store.GetSource(ctx, "demo-tenant", source.ID)
	if err != nil {
		t.Fatal(err)
	}
	updated := current
	if err := updated.Transition(catalog.SourcePaused, current.Version, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateSource(ctx, updated, current.Version); err != nil {
		t.Fatal(err)
	}
	stale := current
	if err := stale.Transition(catalog.SourceDisabled, current.Version, now.Add(2*time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := store.UpdateSource(ctx, stale, current.Version); err == nil {
		t.Fatal("stale version overwrote source")
	}
}
