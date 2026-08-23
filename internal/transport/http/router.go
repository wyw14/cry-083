package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	adjudicationapp "github.com/wyw14/cry-083/internal/application/adjudication"
	catalogapp "github.com/wyw14/cry-083/internal/application/catalog"
	gatewayapp "github.com/wyw14/cry-083/internal/application/gateway"
	ingestapp "github.com/wyw14/cry-083/internal/application/ingest"
	qualityapp "github.com/wyw14/cry-083/internal/application/quality"
	quarantineapp "github.com/wyw14/cry-083/internal/application/quarantine"
	reportingapp "github.com/wyw14/cry-083/internal/application/reporting"
	rulesapp "github.com/wyw14/cry-083/internal/application/rules"
	securityapp "github.com/wyw14/cry-083/internal/application/security"
	securitydomain "github.com/wyw14/cry-083/internal/domain/security"
	"github.com/wyw14/cry-083/internal/middleware"
	"go.uber.org/zap"
)

type Services struct {
	Catalog      *catalogapp.Service
	Rules        *rulesapp.Service
	Ingest       *ingestapp.Service
	Quality      *qualityapp.Service
	Adjudication *adjudicationapp.Service
	Quarantine   *quarantineapp.Service
	Reporting    *reportingapp.Service
	Gateway      *gatewayapp.Service
	Security     *securityapp.Service
	Ready        func() error
}

type routeDefinition struct {
	method  string
	pattern string
	roles   []securitydomain.Role
	handle  gin.HandlerFunc
}

func NewRouter(services Services, logger *zap.Logger, allowedOrigin string, rateLimit int) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	observer := middleware.NewObserver(logger)
	router.Use(middleware.RequestID(), middleware.SecurityHeaders(allowedOrigin), middleware.NewLimiter(rateLimit).Middleware(), observer.Trace(), observer.Recover())
	mountAvailability(router, services.Ready)

	h := &handler{services: services}
	catalog := routeCatalog(h)
	v1 := router.Group("/api/v1")
	mountRoutes(v1, catalog.public)

	authenticated := v1.Group("")
	authenticated.Use(middleware.Authenticate(services.Security))
	mountRoutes(authenticated, catalog.authenticated)
	mountStatic(router, "web/dist")
	return router
}

type endpointCatalog struct {
	public        []routeDefinition
	authenticated []routeDefinition
}

func routeCatalog(h *handler) endpointCatalog {
	engineer := []securitydomain.Role{securitydomain.Engineer}
	reviewer := []securitydomain.Role{securitydomain.Reviewer}
	consumer := []securitydomain.Role{securitydomain.Consumer}
	return endpointCatalog{
		public: []routeDefinition{
			{method: http.MethodPost, pattern: "/auth/login", handle: h.login},
			{method: http.MethodPost, pattern: "/auth/refresh", handle: h.refresh},
		},
		authenticated: []routeDefinition{
			{http.MethodPost, "/sources", engineer, h.createSource},
			{http.MethodPost, "/sensors", engineer, h.registerSensor},
			{http.MethodPost, "/rules", engineer, h.createRule},
			{http.MethodPost, "/rules/:id/replay", engineer, h.replayRule},
			{http.MethodPost, "/rules/:id/publish", engineer, h.publishRule},
			{http.MethodPost, "/observations:ingest", engineer, h.ingest},
			{http.MethodPost, "/quality/scores", engineer, h.computeScore},
			{http.MethodPost, "/quality/scores/:id/adjudicate", engineer, h.adjudicate},
			{http.MethodPost, "/quarantine", engineer, h.openQuarantine},
			{http.MethodPost, "/quarantine/:id/review", reviewer, h.startReview},
			{http.MethodPost, "/quarantine/:id/resolve", reviewer, h.resolveReview},
			{http.MethodPost, "/quarantine/:id/reprocess", engineer, h.reprocess},
			{http.MethodPost, "/reports/daily", []securitydomain.Role{securitydomain.Engineer, securitydomain.Auditor}, h.generateDaily},
			{http.MethodGet, "/gate/:consumer_id/scores/:score_id", consumer, h.gate},
			{http.MethodGet, "/lineage/scores/:score_id", []securitydomain.Role{securitydomain.Consumer, securitydomain.Auditor}, h.lineage},
		},
	}
}

func mountRoutes(group *gin.RouterGroup, definitions []routeDefinition) {
	for _, definition := range definitions {
		handlers := make([]gin.HandlerFunc, 0, 2)
		if len(definition.roles) != 0 {
			handlers = append(handlers, middleware.RequireRoles(definition.roles...))
		}
		handlers = append(handlers, definition.handle)
		group.Handle(definition.method, definition.pattern, handlers...)
	}
}

func mountAvailability(router *gin.Engine, ready func() error) {
	router.GET("/healthz", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	router.GET("/readyz", func(c *gin.Context) {
		if ready != nil {
			if err := ready(); err != nil {
				respondError(c, 503, "NOT_READY", "database is not ready", nil)
				return
			}
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	})
}
