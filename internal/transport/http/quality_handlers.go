package http

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	qualityapp "github.com/wyw14/cry-083/internal/application/quality"
	"github.com/wyw14/cry-083/internal/domain/adjudication"
	"github.com/wyw14/cry-083/internal/domain/observation"
	"github.com/wyw14/cry-083/internal/middleware"
)

func (h *handler) ingest(c *gin.Context) {
	var request observation.Envelope
	if !bindJSON(c, &request) {
		return
	}
	request.IdempotencyKey = c.GetHeader("X-Idempotency-Key")
	tenantID, userID := actor(c)
	result, err := h.services.Ingest.Ingest(c.Request.Context(), tenantID, userID, middleware.CurrentRequestID(c), request)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusAccepted, result)
}

func (h *handler) computeScore(c *gin.Context) {
	var request struct {
		SensorID        string    `json:"sensor_id" binding:"required"`
		Start           time.Time `json:"start" binding:"required"`
		End             time.Time `json:"end" binding:"required"`
		AllowedLateness string    `json:"allowed_lateness"`
	}
	if !bindJSON(c, &request) {
		return
	}
	lateness := time.Duration(0)
	var err error
	if request.AllowedLateness != "" {
		lateness, err = time.ParseDuration(request.AllowedLateness)
		if err != nil {
			respondError(c, 400, "INVALID_LATENESS", "allowed_lateness is invalid", nil)
			return
		}
	}
	tenantID, _ := actor(c)
	score, err := h.services.Quality.Compute(c.Request.Context(), qualityapp.Compute{TenantID: tenantID, SensorID: request.SensorID, Start: request.Start, End: request.End, AllowedLateness: lateness})
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, score)
}

func (h *handler) adjudicate(c *gin.Context) {
	var request struct {
		Signals []adjudication.Signal `json:"signals"`
		Reason  string                `json:"reason" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tenantID, userID := actor(c)
	verdict, err := h.services.Adjudication.Decide(c.Request.Context(), tenantID, c.Param("id"), userID, middleware.CurrentRequestID(c), request.Signals)
	if err != nil {
		mapError(c, err)
		return
	}
	c.JSON(http.StatusCreated, verdict)
}
