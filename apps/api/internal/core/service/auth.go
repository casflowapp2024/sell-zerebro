package service

import (
	"context"
	"time"

	"zerebro/internal/core/domain"
	"zerebro/internal/core/port"
)

type AuthService struct {
	repo       port.AuthRepository
	hasher     port.PasswordHasher
	tokens     port.TokenIssuer
	refreshTTL time.Duration
}

func NewAuthService(
	repo port.AuthRepository,
	hasher port.PasswordHasher,
	tokens port.TokenIssuer,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		repo:       repo,
		hasher:     hasher,
		tokens:     tokens,
		refreshTTL: refreshTTL,
	}
}

func (s *AuthService) Register(ctx context.Context, input domain.RegisterInput) (*domain.AuthResult, error) {
	if err := domain.ValidatePassword(input.Password); err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:    input.Email,
		FullName: input.FullName,
		Phone:    input.Phone,
	}
	user.Normalize()
	if err := user.Validate(); err != nil {
		return nil, err
	}

	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = hash

	created, err := s.repo.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.issueSession(ctx, created, input.UserAgent, input.IPAddress)
}

func (s *AuthService) Login(ctx context.Context, input domain.LoginInput) (*domain.AuthResult, error) {
	probe := domain.User{Email: input.Email}
	probe.Normalize()

	user, err := s.repo.GetUserByEmail(ctx, probe.Email)
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}

	ok, err := s.hasher.Verify(input.Password, user.PasswordHash)
	if err != nil || !ok {
		return nil, domain.ErrInvalidCredentials
	}

	return s.issueSession(ctx, user, input.UserAgent, input.IPAddress)
}

func (s *AuthService) Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (*domain.AuthResult, error) {
	tokenHash := s.tokens.HashRefreshToken(refreshToken)
	session, err := s.repo.GetSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return nil, domain.ErrInvalidSession
	}
	if !session.IsActive(time.Now().UTC()) {
		return nil, domain.ErrInvalidSession
	}

	user, err := s.repo.GetUserByID(ctx, session.UserID)
	if err != nil {
		return nil, domain.ErrInvalidSession
	}

	_ = s.repo.RevokeSessionByTokenHash(ctx, tokenHash)
	return s.issueSession(ctx, user, userAgent, ipAddress)
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	if refreshToken == "" {
		return nil
	}
	return s.repo.RevokeSessionByTokenHash(ctx, s.tokens.HashRefreshToken(refreshToken))
}

func (s *AuthService) Me(ctx context.Context, userID int64) (*domain.User, error) {
	return s.repo.GetUserByID(ctx, userID)
}

func (s *AuthService) VerifyAccessToken(token string) (int64, error) {
	uid, _, err := s.tokens.ParseAccessToken(token)
	return uid, err
}

func (s *AuthService) issueSession(ctx context.Context, user *domain.User, userAgent, ipAddress string) (*domain.AuthResult, error) {
	accessToken, expiresAt, err := s.tokens.IssueAccessToken(user.ID, user.Email)
	if err != nil {
		return nil, err
	}

	rawRefresh, hashRefresh, err := s.tokens.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	_, err = s.repo.CreateSession(ctx, &domain.AuthSession{
		UserID:    user.ID,
		TokenHash: hashRefresh,
		UserAgent: userAgent,
		IPAddress: ipAddress,
		ExpiresAt: time.Now().UTC().Add(s.refreshTTL),
	})
	if err != nil {
		return nil, err
	}

	return &domain.AuthResult{
		User: user,
		Tokens: domain.TokenPair{
			AccessToken:  accessToken,
			RefreshToken: rawRefresh,
			ExpiresAt:    expiresAt,
		},
	}, nil
}
