package domain

import (
	"net/mail"
	"strings"
	"time"

	"zerebro/internal/enums"
)

type User struct {
	ID                     int64
	Email                  string
	PasswordHash           string
	FullName               string
	Phone                  *string
	AvatarKey              *string
	HasCompletedOnboarding bool
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

type AuthSession struct {
	ID        int64
	UserID    int64
	TokenHash string
	UserAgent string
	IPAddress string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type TokenPair struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}

type AuthResult struct {
	User   *User
	Tokens TokenPair
}

type RegisterInput struct {
	Email     string
	Password  string
	FullName  string
	Phone     *string
	UserAgent string
	IPAddress string
}

type LoginInput struct {
	Email     string
	Password  string
	UserAgent string
	IPAddress string
}

// ======================== User ========================

func (u *User) Normalize() {
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.FullName = strings.TrimSpace(u.FullName)
	if u.Phone != nil {
		trimmed := strings.TrimSpace(*u.Phone)
		if trimmed == "" {
			u.Phone = nil
		} else {
			u.Phone = &trimmed
		}
	}
}

func (u User) Validate() error {
	if _, err := mail.ParseAddress(u.Email); err != nil || !strings.Contains(u.Email, ".") {
		return ErrInvalidEmail
	}
	if u.FullName == "" {
		return ErrFullNameRequired
	}
	return nil
}

func ValidatePassword(password string) error {
	if len(password) < enums.MinPasswordLength || len(password) > enums.MaxPasswordLength {
		return ErrWeakPassword
	}
	return nil
}

// ======================== AuthSession ========================

func (s AuthSession) IsActive(now time.Time) bool {
	if s.RevokedAt != nil {
		return false
	}
	return now.Before(s.ExpiresAt)
}
