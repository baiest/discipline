package domain

import "time"

// AuthUser represents a registered user in the auth system.
// This is separate from the Telegram-centric domain.User used by the bot.
type AuthUser struct {
	ID           int64
	Email        string
	PasswordHash string
	FirstName    string
	LastName     string
	TelegramID   *int64 // linked Telegram account; nil = not linked
	RoleID       int64
	PlanID       *int64 // nil = free tier
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// Credentials carries login/register input.
type Credentials struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// RegisterInput carries all fields needed to create a new user.
type RegisterInput struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

// TokenClaims are the custom claims embedded in every JWT.
type TokenClaims struct {
	UserID    int64    `json:"user_id"`
	Email     string   `json:"email"`
	Role      string   `json:"role"`
	PlanSlug  string   `json:"plan_slug"`
	Permissions []string `json:"permissions"`
}

// TokenPair holds the access and refresh tokens returned on login.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int64  `json:"expires_in"` // seconds
}

// TelegramRegisterInput carries the fields for registering from Telegram.
type TelegramRegisterInput struct {
	TelegramToken string `json:"telegram_token"` // JWT signed by the bot
	Email         string `json:"email"`
	Password      string `json:"password"`
	FirstName     string `json:"first_name"`
	LastName      string `json:"last_name"`
}

// TelegramLinkClaims are embedded in the JWT the bot generates for /link.
type TelegramLinkClaims struct {
	TelegramID int64  `json:"telegram_id"`
	Username   string `json:"username"`
	FirstName  string `json:"first_name"`
}

// UserProfile is the public-facing representation returned by GET /auth/me.
type UserProfile struct {
	ID         int64  `json:"id"`
	Email      string `json:"email"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	TelegramID *int64 `json:"telegram_id,omitempty"`
	Role       string `json:"role"`
	Plan       string `json:"plan"`
	IsActive   bool   `json:"is_active"`
	CreatedAt  string `json:"created_at"`
}
