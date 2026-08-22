package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/wyw14/cry-083/internal/domain/quarantine"
	"github.com/wyw14/cry-083/internal/middleware"
)

func (h *handler) openQuarantine(c *gin.Context) {
	var request struct {
		ObservationID string                  `json:"observation_id" binding:"required"`
		Reasons       []string                `json:"reasons" binding:"required,min=1"`
		Suggestions   []quarantine.Suggestion `json:"suggestions"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	item, err := h.services.Quarantine.Open(c.Request.Context(), tenantID, request.ObservationID, userID, middleware.CurrentRequestID(c), request.Reasons, request.Suggestions)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, item)
}

func (h *handler) startReview(c *gin.Context) {
	var request struct {
		ExpectedVersion int64 `json:"expected_version" binding:"required,min=1"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	item, err := h.services.Quarantine.StartReview(c.Request.Context(), tenantID, c.Param("id"), userID, middleware.CurrentRequestID(c), request.ExpectedVersion)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *handler) resolveReview(c *gin.Context) {
	var request struct {
		ExpectedVersion int64  `json:"expected_version" binding:"required,min=1"`
		Approve         bool   `json:"approve"`
		Reason          string `json:"reason" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	item, err := h.services.Quarantine.Resolve(c.Request.Context(), tenantID, c.Param("id"), userID, middleware.CurrentRequestID(c), request.Reason, request.Approve, request.ExpectedVersion)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (h *handler) reprocess(c *gin.Context) {
	var request struct {
		ExpectedVersion int64    `json:"expected_version" binding:"required,min=1"`
		CorrectedValue  *float64 `json:"corrected_value"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	item, result, err := h.services.Quarantine.Reprocess(c.Request.Context(), tenantID, c.Param("id"), userID, middleware.CurrentRequestID(c), request.ExpectedVersion, request.CorrectedValue)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"quarantine": item, "result": result})
}

func (h *handler) generateDaily(c *gin.Context) {
	var request struct {
		Day string `json:"day" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	day, err := time.Parse("2006-01-02", request.Day)
	if err != nil {
		respondError(c, 400, "INVALID_DAY", "day must use YYYY-MM-DD", nil)
		return
	}
	tenantID, _ := actor(c)
	report, err := h.services.Reporting.GenerateDaily(c.Request.Context(), tenantID, day)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, report)
}

func (h *handler) gate(c *gin.Context) {
	tenantID, _ := actor(c)
	record, err := h.services.Gateway.Evaluate(c.Request.Context(), tenantID, c.Param("consumer_id"), c.Param("score_id"), middleware.CurrentRequestID(c))
	if err != nil {
		mapError(c, err)
		return
	}
	status := http.StatusOK
	if !record.Decision.Allowed {
		status = http.StatusUnprocessableEntity
	}
	c.JSON(status, record)
}
func (h *handler) lineage(c *gin.Context) {
	tenantID, _ := actor(c)
	lineage, err := h.services.Gateway.Lineage(c.Request.Context(), tenantID, c.Param("score_id"))
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, lineage)
}
