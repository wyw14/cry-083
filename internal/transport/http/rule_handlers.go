package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-083/internal/domain/rules"
	"github.com/wyw14/cry-083/internal/middleware"
)

func (h *handler) createRule(c *gin.Context) {
	var request struct {
		RuleID          string          `json:"rule_id" binding:"required"`
		Number          int             `json:"number" binding:"required,min=1"`
		Kind            rules.Kind      `json:"kind" binding:"required"`
		Scope           rules.Scope     `json:"scope" binding:"required"`
		Threshold       rules.Threshold `json:"threshold" binding:"required"`
		Window          string          `json:"window" binding:"required"`
		AllowedLateness string          `json:"allowed_lateness"`
		Severity        int             `json:"severity" binding:"required,min=1,max=5"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	request.Scope.TenantID = tenantID
	window, err := time.ParseDuration(request.Window)
	if err != nil {
		respondError(c, 400, "INVALID_WINDOW", "window is not a valid duration", map[string]string{"window": err.Error()})
		return
	}
	lateness := time.Duration(0)
	if request.AllowedLateness != "" {
		lateness, err = time.ParseDuration(request.AllowedLateness)
		if err != nil {
			respondError(c, 400, "INVALID_LATENESS", "allowed_lateness is invalid", nil)
			return
		}
	}
	version, err := h.services.Rules.CreateDraft(c.Request.Context(), rules.Version{RuleID: request.RuleID, Number: request.Number, Kind: request.Kind, Scope: request.Scope, Threshold: request.Threshold, Window: window, AllowedLateness: lateness, Severity: request.Severity, CreatedBy: userID})
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, version)
}

func (h *handler) replayRule(c *gin.Context) {
	var request struct {
		Cases []rules.ReplayCase `json:"cases" binding:"required,min=1"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	version, results, err := h.services.Rules.ReplayAndValidate(c.Request.Context(), tenantID, c.Param("id"), request.Cases, userID, middleware.CurrentRequestID(c))
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"rule": version, "results": results})
}
func (h *handler) publishRule(c *gin.Context) {
	tenantID, userID := actor(c)
	version, err := h.services.Rules.Publish(c.Request.Context(), tenantID, c.Param("id"), userID, middleware.CurrentRequestID(c))
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, version)
}
