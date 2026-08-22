package bootstrap

import (
	"context"
	"fmt"
	"time"

	adjudicationapp "github.com/wyw14/cry-083/internal/application/adjudication"
	catalogapp "github.com/wyw14/cry-083/internal/application/catalog"
	"github.com/wyw14/cry-083/internal/application/detection"
	gatewayapp "github.com/wyw14/cry-083/internal/application/gateway"
	ingestapp "github.com/wyw14/cry-083/internal/application/ingest"
	"github.com/wyw14/cry-083/internal/application/jobs"
	qualityapp "github.com/wyw14/cry-083/internal/application/quality"
	quarantineapp "github.com/wyw14/cry-083/internal/application/quarantine"
	reportingapp "github.com/wyw14/cry-083/internal/application/reporting"
	rulesapp "github.com/wyw14/cry-083/internal/application/rules"
	securityapp "github.com/wyw14/cry-083/internal/application/security"
	"github.com/wyw14/cry-083/internal/config"
	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/domain/gateway"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/domain/rules"
	securitydomain "github.com/wyw14/cry-083/internal/domain/security"
	"github.com/wyw14/cry-083/internal/platform/clock"
	"github.com/wyw14/cry-083/internal/platform/idempotency"
	"github.com/wyw14/cry-083/internal/platform/outbox"
	"github.com/wyw14/cry-083/internal/repository/memory"
	"github.com/wyw14/cry-083/internal/repository/postgres"
	transport "github.com/wyw14/cry-083/internal/transport/http"
	"go.uber.org/zap"
)

type Repository interface {
	catalogapp.Repository
	rulesapp.Repository
	ingestapp.Repository
	qualityapp.Repository
	adjudicationapp.Repository
	quarantineapp.Repository
	reportingapp.Repository
	gatewayapp.Repository
	securityapp.Repository
	catalogapp.AuditWriter
	SaveConsumer(context.Context, gateway.Consumer) error
}

type App struct {
	Services transport.Services
	Logger   *zap.Logger
	Worker   *jobs.Worker
	close    func()
}

func (a *App) Close() {
	if a.close != nil {
		a.close()
	}
	_ = a.Logger.Sync()
}

func Build(ctx context.Context, cfg config.Config) (*App, error) {
	logger, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	timeSource := clock.NewUTCSource()
	ids := memory.New()
	var repository Repository
	ready := func() error { return nil }
	closeRepository := func() {}
	if cfg.DatabaseURL != "" {
		store, err := postgres.Open(ctx, cfg.DatabaseURL)
		if err != nil {
			_ = logger.Sync()
			return nil, err
		}
		if err := store.Migrate(ctx, "migrations"); err != nil {
			store.Close()
			return nil, err
		}
		repository = store
		closeRepository = store.Close
		ready = func() error {
			checkCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return store.Ping(checkCtx)
		}
	} else {
		repository = ids
	}
	keys := idempotency.NewMemoryWithClock(timeSource.UTCNow)
	queue := outbox.NewMemory()
	engine := detection.DefaultEngine()
	securityService := securityapp.NewService(repository, timeSource, ids, cfg.TokenSigningKey, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	services := transport.Services{
		Catalog:      catalogapp.NewService(repository, repository, timeSource, ids),
		Rules:        rulesapp.NewService(repository, repository, timeSource, ids, engine),
		Ingest:       ingestapp.NewService(repository, keys, queue, repository, timeSource, ids),
		Quality:      qualityapp.NewService(repository, engine, timeSource),
		Adjudication: adjudicationapp.NewService(repository, repository, timeSource, ids),
		Quarantine:   quarantineapp.NewService(repository, repository, timeSource, ids),
		Reporting:    reportingapp.NewService(repository, timeSource, ids),
		Gateway:      gatewayapp.NewService(repository, timeSource, ids),
		Security:     securityService, Ready: ready,
	}
	if err := seed(ctx, repository, securityService, timeSource); err != nil {
		closeRepository()
		return nil, fmt.Errorf("seed demo data: %w", err)
	}
	worker := jobs.NewWorker(queue, jobs.NewLocalPublisher(logger), timeSource, logger)
	return &App{Services: services, Logger: logger, Worker: worker, close: closeRepository}, nil
}

func seed(ctx context.Context, repository Repository, securityService *securityapp.Service, timeSource clock.TimeSource) error {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := repository.GetUserByEmail(ctx, "demo-tenant", "admin@example.local"); err != nil {
		if _, err := securityService.Register(ctx, "demo-tenant", "admin@example.local", "SensorDemo2026!", []securitydomain.Role{securitydomain.Admin}); err != nil {
			return err
		}
	}
	if _, err := repository.GetSource(ctx, "demo-tenant", "src-demo"); err != nil {
		source := catalog.DataSource{ID: "src-demo", TenantID: "demo-tenant", Name: "本地环境采集器", Protocol: "http", Status: catalog.SourceActive, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := repository.CreateSource(ctx, source); err != nil {
			return err
		}
		minimum, maximum := -40.0, 125.0
		sensor := catalog.Sensor{ID: "sensor-demo", TenantID: "demo-tenant", SourceID: source.ID, ExternalKey: "factory-a-temperature", Name: "A区温度", Location: "factory-a", OwnerTeam: "operations", Enabled: true, SchemaVersion: 1, Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := repository.CreateSensor(ctx, sensor); err != nil {
			return err
		}
		schema := catalog.Schema{SensorID: sensor.ID, Version: 1, Digest: "demo-temperature-schema-v1", Active: true, Created: now, Fields: []catalog.MeasurementPoint{{ID: "point-demo", SensorID: sensor.ID, Key: "temperature", Name: "温度", UnitSymbol: "celsius", FieldType: catalog.FieldNumber, MinValue: &minimum, MaxValue: &maximum, Required: true}}}
		if err := repository.SaveSchema(ctx, schema); err != nil {
			return err
		}
		rule := rules.Version{ID: "rulev-demo-range-1", RuleID: "rule-demo-range", Number: 1, Kind: rules.OutOfRange, Status: rules.Published, Scope: rules.Scope{TenantID: "demo-tenant", SensorIDs: []string{sensor.ID}, PointKeys: []string{"temperature"}}, Threshold: rules.Threshold{Minimum: &minimum, Maximum: &maximum}, Window: 15 * time.Minute, AllowedLateness: time.Minute, Severity: 4, ReplayDigest: "fixed-demo-replay", CreatedBy: "seed", CreatedAt: now, PublishedAt: &now}
		if err := repository.SaveRule(ctx, rule); err != nil {
			return err
		}
		item := observation.Observation{ID: "obs-demo-1", TenantID: "demo-tenant", SourceID: source.ID, SensorID: sensor.ID, PointKey: "temperature", Value: 22.5, Unit: "celsius", EventTime: now.Add(5 * time.Minute), ReceivedAt: now.Add(5 * time.Minute), Sequence: 1, SchemaVersion: 1, Disposition: observation.RawAccepted, ResultVersion: 1}
		if err := repository.SaveRawObservations(ctx, []observation.Observation{item}); err != nil {
			return err
		}
	}
	if _, err := repository.GetConsumer(ctx, "demo-tenant", "consumer-demo"); err != nil {
		consumer, err := gateway.NewConsumer("consumer-demo", "demo-tenant", "本地分析任务", 80, false, now)
		if err != nil {
			return err
		}
		if err := repository.SaveConsumer(ctx, consumer); err != nil {
			return err
		}
	}
	return nil
}
