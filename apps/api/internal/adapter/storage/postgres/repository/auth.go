package repository

import (
	"context"
	"errors"

	"zerebro/internal/adapter/storage/postgres"
	"zerebro/internal/core/domain"
	"zerebro/internal/enums"

	sq "github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type AuthRepository struct {
	db *postgres.DB
}

func NewAuthRepository(db *postgres.DB) *AuthRepository {
	return &AuthRepository{db: db}
}

func (r *AuthRepository) CreateUser(ctx context.Context, u *domain.User) (*domain.User, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("users").
		Columns("email", "password_hash", "full_name", "phone", "has_completed_onboarding").
		Values(u.Email, u.PasswordHash, u.FullName, u.Phone, u.HasCompletedOnboarding).
		Suffix("RETURNING id, email, password_hash, full_name, phone, avatar_key, has_completed_onboarding, created_at, updated_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	out, err := scanUser(r.db.QueryRow(ctx, query, args...))
	if err != nil {
		if r.db.ErrorCode(err) == enums.PgErrUniqueViolation {
			return nil, domain.ErrEmailAlreadyExists
		}
		return nil, err
	}
	return out, nil
}

func (r *AuthRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "email", "password_hash", "full_name", "phone", "avatar_key", "has_completed_onboarding", "created_at", "updated_at").
		From("users").
		Where(sq.Eq{"email": email}).
		ToSql()
	if err != nil {
		return nil, err
	}

	u, err := scanUser(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInvalidCredentials
	}
	return u, err
}

func (r *AuthRepository) GetUserByID(ctx context.Context, id int64) (*domain.User, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "email", "password_hash", "full_name", "phone", "avatar_key", "has_completed_onboarding", "created_at", "updated_at").
		From("users").
		Where(sq.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, err
	}

	u, err := scanUser(r.db.QueryRow(ctx, query, args...))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUnauthorized
	}
	return u, err
}

func (r *AuthRepository) MarkOnboardingCompleteTrx(ctx context.Context, tx pgx.Tx, userID int64) error {
	query, args, err := r.db.QueryBuilder.
		Update("users").
		Set("has_completed_onboarding", true).
		Set("updated_at", sq.Expr("NOW()")).
		Where(sq.Eq{"id": userID}).
		ToSql()
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, query, args...)
	return err
}

func (r *AuthRepository) CreateSession(ctx context.Context, s *domain.AuthSession) (*domain.AuthSession, error) {
	query, args, err := r.db.QueryBuilder.
		Insert("auth_sessions").
		Columns("user_id", "token_hash", "user_agent", "ip_address", "expires_at").
		Values(s.UserID, s.TokenHash, s.UserAgent, s.IPAddress, s.ExpiresAt).
		Suffix("RETURNING id, user_id, token_hash, user_agent, ip_address, expires_at, revoked_at, created_at").
		ToSql()
	if err != nil {
		return nil, err
	}

	var out domain.AuthSession
	err = r.db.QueryRow(ctx, query, args...).Scan(
		&out.ID, &out.UserID, &out.TokenHash, &out.UserAgent, &out.IPAddress,
		&out.ExpiresAt, &out.RevokedAt, &out.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (r *AuthRepository) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*domain.AuthSession, error) {
	query, args, err := r.db.QueryBuilder.
		Select("id", "user_id", "token_hash", "COALESCE(user_agent, '')", "COALESCE(ip_address, '')", "expires_at", "revoked_at", "created_at").
		From("auth_sessions").
		Where(sq.Eq{"token_hash": tokenHash}).
		ToSql()
	if err != nil {
		return nil, err
	}

	var out domain.AuthSession
	err = r.db.QueryRow(ctx, query, args...).Scan(
		&out.ID, &out.UserID, &out.TokenHash, &out.UserAgent, &out.IPAddress,
		&out.ExpiresAt, &out.RevokedAt, &out.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrInvalidSession
	}
	return &out, err
}

func (r *AuthRepository) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	query, args, err := r.db.QueryBuilder.
		Update("auth_sessions").
		Set("revoked_at", sq.Expr("NOW()")).
		Where(sq.Eq{"token_hash": tokenHash}).
		ToSql()
	if err != nil {
		return err
	}
	_, err = r.db.Exec(ctx, query, args...)
	return err
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.FullName, &u.Phone,
		&u.AvatarKey, &u.HasCompletedOnboarding, &u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
