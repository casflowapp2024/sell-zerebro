package httphandler

import (
	"net/http"
	"time"

	"zerebro/internal/adapter/config"
	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
	"zerebro/internal/enums"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	svc     port.AuthService
	authCfg config.Auth
}

func NewAuthHandler(svc port.AuthService, authCfg config.Auth) *AuthHandler {
	return &AuthHandler{svc: svc, authCfg: authCfg}
}

type registerRequest struct {
	Email    string  `json:"email" binding:"required,email"`
	Password string  `json:"password" binding:"required,min=8,max=128"`
	FullName string  `json:"full_name" binding:"required,min=2,max=160"`
	Phone    *string `json:"phone" binding:"omitempty,max=32"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type userResponse struct {
	ID                     int64     `json:"id"`
	Email                  string    `json:"email"`
	FullName               string    `json:"full_name"`
	Phone                  *string   `json:"phone,omitempty"`
	HasCompletedOnboarding bool      `json:"has_completed_onboarding"`
	CreatedAt              time.Time `json:"created_at"`
}

func toUserResponse(u *domain.User) userResponse {
	return userResponse{
		ID:                     u.ID,
		Email:                  u.Email,
		FullName:               u.FullName,
		Phone:                  u.Phone,
		HasCompletedOnboarding: u.HasCompletedOnboarding,
		CreatedAt:              u.CreatedAt,
	}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	res, err := h.svc.Register(c.Request.Context(), domain.RegisterInput{
		Email:     req.Email,
		Password:  req.Password,
		FullName:  req.FullName,
		Phone:     req.Phone,
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	})
	if err != nil {
		handleError(c, err)
		return
	}

	h.setAuthCookies(c, res.Tokens)
	handleSuccess(c, http.StatusCreated, gin.H{
		"user": toUserResponse(res.User),
	})
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		handleError(c, domain.ErrBadInput)
		return
	}

	res, err := h.svc.Login(c.Request.Context(), domain.LoginInput{
		Email:     req.Email,
		Password:  req.Password,
		UserAgent: c.Request.UserAgent(),
		IPAddress: c.ClientIP(),
	})
	if err != nil {
		handleError(c, err)
		return
	}

	h.setAuthCookies(c, res.Tokens)
	handleSuccess(c, http.StatusOK, gin.H{
		"user": toUserResponse(res.User),
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	refreshToken, err := c.Cookie(enums.CookieRefreshToken)
	if err != nil || refreshToken == "" {
		handleError(c, domain.ErrInvalidSession)
		return
	}

	res, err := h.svc.Refresh(c.Request.Context(), refreshToken, c.Request.UserAgent(), c.ClientIP())
	if err != nil {
		h.clearAuthCookies(c)
		handleError(c, err)
		return
	}

	h.setAuthCookies(c, res.Tokens)
	handleSuccess(c, http.StatusOK, gin.H{
		"user": toUserResponse(res.User),
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	refreshToken, _ := c.Cookie(enums.CookieRefreshToken)
	_ = h.svc.Logout(c.Request.Context(), refreshToken)
	h.clearAuthCookies(c)
	handleSuccess(c, http.StatusOK, gin.H{"logged_out": true})
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetInt64(enums.ContextKeyUserID)
	user, err := h.svc.Me(c.Request.Context(), userID)
	if err != nil {
		handleError(c, err)
		return
	}
	handleSuccess(c, http.StatusOK, gin.H{
		"user": toUserResponse(user),
	})
}

func (h *AuthHandler) setAuthCookies(c *gin.Context, tokens domain.TokenPair) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(
		enums.CookieAccessToken,
		tokens.AccessToken,
		int(h.authCfg.AccessTTL.Seconds()),
		"/",
		h.authCfg.CookieDomain,
		h.authCfg.CookieSecure,
		true,
	)
	c.SetCookie(
		enums.CookieRefreshToken,
		tokens.RefreshToken,
		int(h.authCfg.RefreshTTL.Seconds()),
		"/",
		h.authCfg.CookieDomain,
		h.authCfg.CookieSecure,
		true,
	)
}

func (h *AuthHandler) clearAuthCookies(c *gin.Context) {
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(enums.CookieAccessToken, "", -1, "/", h.authCfg.CookieDomain, h.authCfg.CookieSecure, true)
	c.SetCookie(enums.CookieRefreshToken, "", -1, "/", h.authCfg.CookieDomain, h.authCfg.CookieSecure, true)
}
