package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email already registered")
	ErrUserNotFound       = errors.New("user not found")
)

// Service handles auth business logic
type Service struct {
	repo       *Repository
	jwtSecret  string
	jwtExpiry  time.Duration
	bcryptCost int
}

// NewService creates a new auth service
func NewService(repo *Repository, jwtSecret string, jwtExpiry string, bcryptCost int) *Service {
	duration, err := time.ParseDuration(jwtExpiry)
	if err != nil {
		duration = 24 * time.Hour
	}

	return &Service{
		repo:       repo,
		jwtSecret:  jwtSecret,
		jwtExpiry:  duration,
		bcryptCost: bcryptCost,
	}
}

// Register creates a new user
func (s *Service) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	// Check if email is taken
	existing, _ := s.repo.GetUserByEmail(ctx, req.Email)
	if existing != nil {
		return nil, ErrEmailTaken
	}

	// Hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), s.bcryptCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	user := &User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hash),
	}

	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *Service) Login(ctx context.Context, req LoginRequest) (*TokenResponse, *User, error) {
	user, err := s.repo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil, ErrInvalidCredentials
		}
		return nil, nil, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, nil, ErrInvalidCredentials
	}

	if !user.IsActive {
		return nil, nil, errors.New("account is deactivated")
	}

	token, err := s.generateToken(user)
	if err != nil {
		return nil, nil, err
	}

	return token, user, nil
}

// GetUserByID retrieves a user by ID
func (s *Service) GetUserByID(ctx context.Context, id uuid.UUID) (*UserResponse, error) {
	user, err := s.repo.GetUserByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	roles, _ := s.repo.GetUserRoles(ctx, id)
	roleNames := make([]string, len(roles))
	for i, r := range roles {
		roleNames[i] = r.Name
	}

	return &UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		IsActive:  user.IsActive,
		Roles:     roleNames,
		CreatedAt: user.CreatedAt,
	}, nil
}

// ValidateToken validates a JWT token and returns the user ID
func (s *Service) ValidateToken(tokenString string) (uuid.UUID, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil {
		return uuid.Nil, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userIDStr, ok := claims["sub"].(string)
		if !ok {
			return uuid.Nil, errors.New("invalid token claims")
		}
		return uuid.Parse(userIDStr)
	}

	return uuid.Nil, errors.New("invalid token")
}

// HasRole checks if a user has a specific role
func (s *Service) HasRole(ctx context.Context, userID uuid.UUID, roleName string) bool {
	roles, err := s.repo.GetUserRoles(ctx, userID)
	if err != nil {
		return false
	}
	for _, r := range roles {
		if r.Name == roleName || r.Name == "super-admin" {
			return true
		}
	}
	return false
}

// HasPermission checks if a user has a specific permission
func (s *Service) HasPermission(ctx context.Context, userID uuid.UUID, permName string) bool {
	perms, err := s.repo.GetUserPermissions(ctx, userID)
	if err != nil {
		return false
	}
	// Super-admin bypasses permission checks
	if s.HasRole(ctx, userID, "super-admin") {
		return true
	}
	for _, p := range perms {
		if p.Name == permName {
			return true
		}
	}
	return false
}

func (s *Service) generateToken(user *User) (*TokenResponse, error) {
	expiresAt := time.Now().Add(s.jwtExpiry)

	claims := jwt.MapClaims{
		"sub":   user.ID.String(),
		"email": user.Email,
		"name":  user.Name,
		"iat":   time.Now().Unix(),
		"exp":   expiresAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.jwtSecret))
	if err != nil {
		return nil, fmt.Errorf("failed to sign token: %w", err)
	}

	return &TokenResponse{
		Token:     signed,
		ExpiresAt: expiresAt.Unix(),
	}, nil
}
