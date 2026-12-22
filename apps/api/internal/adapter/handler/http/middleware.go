package httphandler

import (
	"crypto/subtle"
	"strconv"
	"strings"
	"sync"
	"time"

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

// slidingWindowLimiter is a plain in-memory rate limiter keyed by an arbitrary string
// (typically the client IP). It only works correctly for a single API instance — good
// enough for the current single-container deployment, but it does not coordinate
// across replicas. If the API is ever scaled horizontally, this needs to move to a
// shared store (Redis or similar).
type slidingWindowLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	requests map[string][]time.Time
}

func newSlidingWindowLimiter(limit int, window time.Duration) *slidingWindowLimiter {
	return &slidingWindowLimiter{
		limit:    limit,
		window:   window,
		requests: make(map[string][]time.Time),
	}
}

func (l *slidingWindowLimiter) Allow(key string) bool {
	now := time.Now()
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	kept := l.requests[key][:0]
	for _, t := range l.requests[key] {
		if t.After(cutoff) {
			kept = append(kept, t)
		}
	}
	if len(kept) >= l.limit {
		l.requests[key] = kept
		return false
	}
	l.requests[key] = append(kept, now)
	return true
}

// paymentProofUploadLimiter caps how many payment-proof images a single IP can upload
// in a window. The endpoint is anonymous (any buyer, no account), so an IP-based limit
// is the only practical throttle against someone hammering object storage with junk.
var paymentProofUploadLimiter = newSlidingWindowLimiter(8, 10*time.Minute)

func (m *Middlewares) RateLimitPaymentProofUpload() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !paymentProofUploadLimiter.Allow(c.ClientIP()) {
			handleError(c, domain.ErrTooManyRequests)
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
