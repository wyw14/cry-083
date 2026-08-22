package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	securityapp "github.com/wyw14/cry-083/internal/application/security"
	securitydomain "github.com/wyw14/cry-083/internal/domain/security"
)

const ClaimsKey = "auth_claims"

type TokenParser interface {
	ParseAccess(string) (securityapp.Claims, error)
}

func Authenticate(parser TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		scheme, token, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
			abortUnauthorized(c)
			return
		}
		claims, err := parser.ParseAccess(token)
		if err != nil {
			abortUnauthorized(c)
			return
		}
		c.Set(ClaimsKey, claims)
		c.Next()
	}
}

func RequireRoles(roles ...securitydomain.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := CurrentClaims(c)
		if !ok {
			abortUnauthorized(c)
			return
		}
		allowed := false
		for _, required := range roles {
			for _, actual := range claims.Roles {
				if actual == securitydomain.Admin || actual == required {
					allowed = true
					break
				}
			}
		}
		if !allowed {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": gin.H{"code": "FORBIDDEN", "message": "role does not allow this operation", "fields": gin.H{}, "request_id": CurrentRequestID(c)}})
			return
		}
		c.Next()
	}
}

func CurrentClaims(c *gin.Context) (securityapp.Claims, bool) {
	value, ok := c.Get(ClaimsKey)
	if !ok {
		return securityapp.Claims{}, false
	}
	claims, ok := value.(securityapp.Claims)
	return claims, ok
}
func abortUnauthorized(c *gin.Context) {
	c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": gin.H{"code": "UNAUTHORIZED", "message": "authentication is required", "fields": gin.H{}, "request_id": CurrentRequestID(c)}})
}
