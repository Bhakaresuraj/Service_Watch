package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Bhakaresuraj/Service_Watch/Server/internal/models"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/repositories"
	"github.com/Bhakaresuraj/Service_Watch/Server/internal/utils"
)

// AuthService handles registration and login.
type AuthService struct {
	users     *repositories.UserRepository
	settings  *repositories.UserSettingsRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthService(
	users *repositories.UserRepository,
	settings *repositories.UserSettingsRepository,
	jwtSecret string,
	tokenTTL time.Duration,
) *AuthService {
	return &AuthService{users: users, settings: settings, jwtSecret: jwtSecret, tokenTTL: tokenTTL}
}

// Register creates a user, creates default alert settings and returns a token.
func (s *AuthService) Register(
	ctx context.Context,
	name, email, password string,
) (*models.User, string, error) {
	name = strings.TrimSpace(name)
	email = strings.ToLower(strings.TrimSpace(email))

	if len(name) < 2 || len(name) > 100 {
		return nil, "", invalid("name must be between 2 and 100 characters")
	}
	if err := utils.ValidateEmail(email); err != nil {
		return nil, "", invalid(err.Error())
	}
	// bcrypt only reads the first 72 bytes, so we limit the length.
	if len(password) < 8 || len(password) > 72 {
		return nil, "", invalid("password must be between 8 and 72 characters")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, "", fmt.Errorf("failed to hash password: %w", err)
	}

	user := &models.User{Name: name, Email: email, PasswordHash: hash}

	if err := s.users.CreateUser(ctx, user); err != nil {
		if errors.Is(err, repositories.ErrEmailAlreadyExists) {
			return nil, "", ErrEmailTaken
		}
		return nil, "", err
	}

	// Every user gets a default settings row (all alerts ON).
	if err := s.settings.CreateUserSettings(ctx, &models.UserSettings{UserID: user.ID}); err != nil {
		// Do not leave a half-created account behind.
		_ = s.users.DeleteUser(ctx, user.ID)
		return nil, "", err
	}

	token, err := utils.GenerateToken(user.ID, s.jwtSecret, s.tokenTTL)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create token: %w", err)
	}

	return user, token, nil
}

// Login checks the password and returns a token.
func (s *AuthService) Login(
	ctx context.Context,
	email, password string,
) (*models.User, string, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	user, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repositories.ErrUserNotFound) {
			// Same error as a wrong password, so attackers cannot
			// find out which emails are registered.
			return nil, "", ErrInvalidCredentials
		}
		return nil, "", err
	}

	if !utils.CheckPassword(user.PasswordHash, password) {
		return nil, "", ErrInvalidCredentials
	}

	token, err := utils.GenerateToken(user.ID, s.jwtSecret, s.tokenTTL)
	if err != nil {
		return nil, "", fmt.Errorf("failed to create token: %w", err)
	}

	return user, token, nil
}

// GetUser returns the profile of a logged-in user.
func (s *AuthService) GetUser(ctx context.Context, userID string) (*models.User, error) {
	return s.users.GetUserByID(ctx, userID)
}
