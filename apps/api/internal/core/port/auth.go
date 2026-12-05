package port

import (
	"context"
	"time"

	"zerebro/internal/core/domain"

	"github.com/jackc/pgx/v5"
)

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(password, encodedHash string) (bool, error)
}

type TokenIssuer interface {
	IssueAccessToken(userID int64, email string) (string, time.Time, error)
	ParseAccessToken(token string) (userID int64, email string, err error)
	GenerateRefreshToken() (raw string, hash string, err error)
	HashRefreshToken(raw string) string
}

type AuthRepository interface {
	CreateUser(ctx context.Context, user *domain.User) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id int64) (*domain.User, error)
	MarkOnboardingCompleteTrx(ctx context.Context, tx pgx.Tx, userID int64) error

	CreateSession(ctx context.Context, session *domain.AuthSession) (*domain.AuthSession, error)
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*domain.AuthSession, error)
	RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error
}

type AuthService interface {
	Register(ctx context.Context, input domain.RegisterInput) (*domain.AuthResult, error)
	Login(ctx context.Context, input domain.LoginInput) (*domain.AuthResult, error)
	Refresh(ctx context.Context, refreshToken, userAgent, ipAddress string) (*domain.AuthResult, error)
	Logout(ctx context.Context, refreshToken string) error
	Me(ctx context.Context, userID int64) (*domain.User, error)
	VerifyAccessToken(token string) (int64, error)
}
