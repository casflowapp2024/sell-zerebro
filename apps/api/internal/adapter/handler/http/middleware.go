package httphandler

import (
	"crypto/subtle"
	"strconv"
	"strings"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type Middlewares struct {
	authSvc        port.AuthService
	orgSvc         port.OrganizationService
	internalSecret string
}

func NewMiddlewares(authSvc port.AuthService, orgSvc port.OrganizationService, internalSecret string) *Middlewares {
	return &Middlewares{
		authSvc:        authSvc,
		orgSvc:         orgSvc,
		internalSecret: internalSecret,
	}
}

func (m *Middlewares) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := extractAccessToken(c)
		if token == "" {
			handleError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}

		userID, err := m.authSvc.VerifyAccessToken(token)
		if err != nil {
			handleError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}

		c.Set(enums.ContextKeyUserID, userID)
		c.Next()
	}
}

func (m *Middlewares) RequireOrgMember() gin.HandlerFunc {
	return func(c *gin.Context) {
		orgID, err := strconv.ParseInt(c.Param("org_id"), 10, 64)
		if err != nil || orgID <= 0 {
			handleError(c, domain.ErrBadInput)
			c.Abort()
			return
		}

		userID := c.GetInt64(enums.ContextKeyUserID)
		role, err := m.orgSvc.ResolveMemberRole(c.Request.Context(), orgID, userID)
		if err != nil {
			handleError(c, err)
			c.Abort()
			return
		}

		c.Set(enums.ContextKeyOrgID, orgID)
		c.Set(enums.ContextKeyOrgRole, role)
		c.Next()
	}
}

func (m *Middlewares) RequireOrgAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString(enums.ContextKeyOrgRole)
		if !domain.IsAdminRole(role) {
			handleError(c, domain.ErrOrgAdminRequired)
			c.Abort()
			return
		}
		c.Next()
	}
}

func (m *Middlewares) RequireInternalSecret() gin.HandlerFunc {
	return func(c *gin.Context) {
		provided := c.GetHeader(enums.HeaderInternalSecret)
		if provided == "" || subtle.ConstantTimeCompare([]byte(provided), []byte(m.internalSecret)) != 1 {
			handleError(c, domain.ErrUnauthorized)
			c.Abort()
			return
		}
		c.Next()
	}
}

func extractAccessToken(c *gin.Context) string {
	if cookie, err := c.Cookie(enums.CookieAccessToken); err == nil && cookie != "" {
		return cookie
	}
	authHeader := c.GetHeader(enums.HeaderAuth)
	if strings.HasPrefix(authHeader, enums.AuthBearerPrefix) {
		return strings.TrimSpace(strings.TrimPrefix(authHeader, enums.AuthBearerPrefix))
	}
	return ""
}
