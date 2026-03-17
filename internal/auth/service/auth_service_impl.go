package service

import (
	"context"
	"fmt"
	"strings"

	domain "github.com/baiest/discipline/internal/auth/domain"
	"github.com/baiest/discipline/internal/auth/infrastructure"
	"github.com/baiest/discipline/internal/auth/repository"
)

// BotUserLinker optionally links a bot user to an auth user during registration.
type BotUserLinker interface {
	LinkBotUser(ctx context.Context, telegramID, authUserID int64) error
}

type authService struct {
	users     repository.AuthUserRepository
	roles     repository.RoleRepository
	perms     repository.PermissionRepository
	plans     repository.PlanRepository
	jwt       infrastructure.JWTManager
	hasher    infrastructure.PasswordHasher
	botLinker BotUserLinker
}

// NewAuthService creates a new AuthService.
func NewAuthService(
	users repository.AuthUserRepository,
	roles repository.RoleRepository,
	perms repository.PermissionRepository,
	plans repository.PlanRepository,
	jwt infrastructure.JWTManager,
	hasher infrastructure.PasswordHasher,
	opts ...AuthServiceOption,
) AuthService {
	s := &authService{
		users:  users,
		roles:  roles,
		perms:  perms,
		plans:  plans,
		jwt:    jwt,
		hasher: hasher,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

// AuthServiceOption configures optional AuthService dependencies.
type AuthServiceOption func(*authService)

// WithBotUserLinker sets the optional linker that associates bot users
// with auth users during Telegram registration.
func WithBotUserLinker(linker BotUserLinker) AuthServiceOption {
	return func(s *authService) { s.botLinker = linker }
}

func (s *authService) Register(ctx context.Context, input domain.RegisterInput) (*domain.AuthUser, error) {
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))

	existing, err := s.users.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, fmt.Errorf("check existing email: %w", err)
	}
	if existing != nil {
		return nil, ErrEmailTaken
	}

	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	// Default role: "user" (id=2 from seed).
	userRole, err := s.roles.FindBySlug(ctx, "user")
	if err != nil {
		return nil, fmt.Errorf("find user role: %w", err)
	}

	// Default plan: "free".
	freePlan, err := s.plans.FindBySlug(ctx, "free")
	if err != nil {
		return nil, fmt.Errorf("find free plan: %w", err)
	}

	user := &domain.AuthUser{
		Email:        input.Email,
		PasswordHash: hash,
		FirstName:    input.FirstName,
		LastName:     input.LastName,
		RoleID:       userRole.ID,
		PlanID:       &freePlan.ID,
		IsActive:     true,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *authService) Login(ctx context.Context, creds domain.Credentials) (*domain.TokenPair, error) {
	creds.Email = strings.ToLower(strings.TrimSpace(creds.Email))

	user, err := s.users.FindByEmail(ctx, creds.Email)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrInvalidCredentials
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	if err := s.hasher.Verify(creds.Password, user.PasswordHash); err != nil {
		return nil, ErrInvalidCredentials
	}

	claims, err := s.buildClaims(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.jwt.GenerateTokenPair(*claims)
}

func (s *authService) ValidateToken(ctx context.Context, token string) (*domain.TokenClaims, error) {
	claims, err := s.jwt.ParseToken(token)
	if err != nil {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

func (s *authService) GetProfile(ctx context.Context, userID int64) (*domain.UserProfile, error) {
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}

	role, err := s.roles.FindByID(ctx, user.RoleID)
	if err != nil {
		return nil, fmt.Errorf("find role: %w", err)
	}

	planName := "free"
	if user.PlanID != nil {
		plan, err := s.plans.FindByID(ctx, *user.PlanID)
		if err != nil {
			return nil, fmt.Errorf("find plan: %w", err)
		}
		if plan != nil {
			planName = plan.Slug
		}
	}

	return &domain.UserProfile{
		ID:         user.ID,
		Email:      user.Email,
		FirstName:  user.FirstName,
		LastName:   user.LastName,
		TelegramID: user.TelegramID,
		Role:       role.Slug,
		Plan:       planName,
		IsActive:   user.IsActive,
		CreatedAt:  user.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}, nil
}

func (s *authService) RefreshToken(ctx context.Context, refreshToken string) (*domain.TokenPair, error) {
	userID, err := s.jwt.ParseRefreshToken(refreshToken)
	if err != nil {
		return nil, ErrInvalidToken
	}

	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	if user == nil {
		return nil, ErrUserNotFound
	}
	if !user.IsActive {
		return nil, ErrUserInactive
	}

	claims, err := s.buildClaims(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.jwt.GenerateTokenPair(*claims)
}

func (s *authService) RegisterFromTelegram(ctx context.Context, input domain.TelegramRegisterInput) (*domain.TokenPair, error) {
	// Validate the link token signed by the bot.
	tgClaims, err := s.jwt.ParseTelegramLinkToken(input.TelegramToken)
	if err != nil {
		return nil, ErrInvalidLinkToken
	}

	// Check if Telegram account is already linked.
	existing, err := s.users.FindByTelegramID(ctx, tgClaims.TelegramID)
	if err != nil {
		return nil, fmt.Errorf("check existing telegram link: %w", err)
	}
	if existing != nil {
		return nil, ErrTelegramAlreadyLinked
	}

	// Register with the standard flow + link telegram_id.
	input.Email = strings.ToLower(strings.TrimSpace(input.Email))
	existingEmail, err := s.users.FindByEmail(ctx, input.Email)
	if err != nil {
		return nil, fmt.Errorf("check existing email: %w", err)
	}
	if existingEmail != nil {
		return nil, ErrEmailTaken
	}

	hash, err := s.hasher.Hash(input.Password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	userRole, err := s.roles.FindBySlug(ctx, "user")
	if err != nil {
		return nil, fmt.Errorf("find user role: %w", err)
	}
	freePlan, err := s.plans.FindBySlug(ctx, "free")
	if err != nil {
		return nil, fmt.Errorf("find free plan: %w", err)
	}

	firstName := input.FirstName
	if firstName == "" {
		firstName = tgClaims.FirstName
	}

	user := &domain.AuthUser{
		Email:        input.Email,
		PasswordHash: hash,
		FirstName:    firstName,
		LastName:     input.LastName,
		TelegramID:   &tgClaims.TelegramID,
		RoleID:       userRole.ID,
		PlanID:       &freePlan.ID,
		IsActive:     true,
	}

	if err := s.users.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	// Link the bot user to the newly created auth user.
	if s.botLinker != nil {
		if err := s.botLinker.LinkBotUser(ctx, tgClaims.TelegramID, user.ID); err != nil {
			// Non-fatal: log and continue — the user can still authenticate.
			fmt.Printf("auth: link bot user telegram_id=%d auth_id=%d: %v\n", tgClaims.TelegramID, user.ID, err)
		}
	}

	claims, err := s.buildClaims(ctx, user)
	if err != nil {
		return nil, err
	}

	return s.jwt.GenerateTokenPair(*claims)
}

// buildClaims assembles TokenClaims from a user record.
func (s *authService) buildClaims(ctx context.Context, user *domain.AuthUser) (*domain.TokenClaims, error) {
	role, err := s.roles.FindByID(ctx, user.RoleID)
	if err != nil {
		return nil, fmt.Errorf("find role: %w", err)
	}

	perms, err := s.perms.FindByRoleID(ctx, user.RoleID)
	if err != nil {
		return nil, fmt.Errorf("find permissions: %w", err)
	}

	permSlugs := make([]string, len(perms))
	for i, p := range perms {
		permSlugs[i] = p.Slug
	}

	planSlug := "free"
	if user.PlanID != nil {
		plan, err := s.plans.FindByID(ctx, *user.PlanID)
		if err != nil {
			return nil, fmt.Errorf("find plan: %w", err)
		}
		if plan != nil {
			planSlug = plan.Slug
		}
	}

	return &domain.TokenClaims{
		UserID:      user.ID,
		Email:       user.Email,
		Role:        role.Slug,
		PlanSlug:    planSlug,
		Permissions: permSlugs,
	}, nil
}
