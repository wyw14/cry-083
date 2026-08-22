package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	securityapp "github.com/wyw14/cry-083/internal/application/security"
)

type handler struct{ services Services }

func (h *handler) login(c *gin.Context) {
	var request struct {
		TenantID string `json:"tenant_id" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tokens, err := h.services.Security.Login(c.Request.Context(), request.TenantID, request.Email, request.Password)
	if err != nil {
		if err == securityapp.ErrUnauthorized {
			respondError(c, 401, "UNAUTHORIZED", "invalid credentials", nil)
			return
		}
		mapError(c, err)
		return
	}
	c.JSON(http.StatusOK, tokens)
}
func (h *handler) refresh(c *gin.Context) {
	var request struct {
		RefreshToken string `json:"refresh_token" binding:"required"`
	}
	if !bindJSON(c, &request) {
		return
	}
	tokens, err := h.services.Security.Refresh(c.Request.Context(), request.RefreshToken)
	if err != nil {
		respondError(c, 401, "UNAUTHORIZED", "refresh token is invalid or expired", nil)
		return
	}
	c.JSON(http.StatusOK, tokens)
}
