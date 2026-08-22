package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	catalogapp "github.com/wyw14/cry-083/internal/application/catalog"
	"github.com/wyw14/cry-083/internal/domain/catalog"
	"github.com/wyw14/cry-083/internal/middleware"
)

func actor(c *gin.Context) (tenantID, userID string) {
	claims, _ := middleware.CurrentClaims(c)
	return claims.TenantID, claims.Subject
}

func (h *handler) createSource(c *gin.Context) {
	var request struct {
		Name     string `json:"name" binding:"required"`
		Protocol string `json:"protocol" binding:"required"`
		Reason   string `json:"reason" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	item, err := h.services.Catalog.CreateSource(c.Request.Context(), catalogapp.CreateSource{TenantID: tenantID, Name: request.Name, Protocol: request.Protocol, ActorID: userID, RequestID: middleware.CurrentRequestID(c), Reason: request.Reason})
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) registerSensor(c *gin.Context) {
	var request struct {
		SourceID      string                     `json:"source_id" binding:"required"`
		ExternalKey   string                     `json:"external_key" binding:"required"`
		Name          string                     `json:"name" binding:"required"`
		Location      string                     `json:"location"`
		OwnerTeam     string                     `json:"owner_team" binding:"required"`
		SchemaVersion int                        `json:"schema_version" binding:"required,min=1"`
		Fields        []catalog.MeasurementPoint `json:"fields" binding:"required,min=1"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	sensor, schema, err := h.services.Catalog.RegisterSensor(c.Request.Context(), catalogapp.RegisterSensor{TenantID: tenantID, SourceID: request.SourceID, ExternalKey: request.ExternalKey, Name: request.Name, Location: request.Location, OwnerTeam: request.OwnerTeam, SchemaVersion: request.SchemaVersion, Fields: request.Fields, ActorID: userID, RequestID: middleware.CurrentRequestID(c)})
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"sensor": sensor, "schema": schema})
}
