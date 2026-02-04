package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/go-chi/jwtauth/v5"
	"github.com/jackc/pgx/v5"
	"github.com/luvvano/english-bot/backend/internal/models"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrAdminNotFound      = errors.New("admin not found")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrAdminInactive      = errors.New("admin account is inactive")
	ErrEmailExists        = errors.New("email already registered")
	ErrInvalidToken       = errors.New("invalid token")
)

// TokenAuth is the JWT auth instance
var TokenAuth *jwtauth.JWTAuth

// InitJWT initializes the JWT auth
func InitJWT(secret string) {
	if secret == "" {
		secret = os.Getenv("JWT_SECRET")
	}
	if secret == "" {
		secret = "english-bot-super-secret-key-change-in-production"
	}
	TokenAuth = jwtauth.New("HS256", []byte(secret), nil)
}

// Login authenticates an admin and returns a JWT token
func (s *AdminService) Login(ctx context.Context, email, password string) (string, *models.Admin, error) {
	// Validate input
	if email == "" {
		return "", nil, errors.New("email is required")
	}
	if password == "" {
		return "", nil, errors.New("password is required")
	}

	// Find admin by email
	query := `
		SELECT id, email, password_hash, name, role, is_active, last_login_at, created_at
		FROM admins
		WHERE email = $1
	`

	var admin models.Admin
	err := s.db.Pool.QueryRow(ctx, query, email).Scan(
		&admin.ID, &admin.Email, &admin.Password, &admin.Name,
		&admin.Role, &admin.IsActive, &admin.LastLoginAt, &admin.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil, ErrInvalidCredentials
		}
		return "", nil, fmt.Errorf("failed to find admin: %w", err)
	}

	// Check if active
	if !admin.IsActive {
		return "", nil, ErrAdminInactive
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(password)); err != nil {
		return "", nil, ErrInvalidCredentials
	}

	// Update last login time
	_, err = s.db.Pool.Exec(ctx, "UPDATE admins SET last_login_at = $1 WHERE id = $2", time.Now(), admin.ID)
	if err != nil {
		// Log but don't fail
		fmt.Printf("Warning: failed to update last login time: %v\n", err)
	}

	// Generate JWT token
	if TokenAuth == nil {
		InitJWT("")
	}

	claims := map[string]interface{}{
		"admin_id": admin.ID,
		"email":    admin.Email,
		"role":     admin.Role,
	}

	// Set token expiration (24 hours)
	jwtauth.SetExpiry(claims, time.Now().Add(24*time.Hour))
	jwtauth.SetIssuedNow(claims)

	_, tokenString, err := TokenAuth.Encode(claims)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Clear password from response
	admin.Password = ""

	return tokenString, &admin, nil
}

// ValidateToken validates a JWT token and returns admin claims
func (s *AdminService) ValidateToken(tokenString string) (*AdminClaims, error) {
	if TokenAuth == nil {
		InitJWT("")
	}

	token, err := jwtauth.VerifyToken(TokenAuth, tokenString)
	if err != nil {
		return nil, ErrInvalidToken
	}

	if token == nil {
		return nil, ErrInvalidToken
	}

	claims, err := token.AsMap(context.Background())
	if err != nil {
		return nil, ErrInvalidToken
	}

	adminID, ok := claims["admin_id"].(float64)
	if !ok {
		return nil, ErrInvalidToken
	}

	email, ok := claims["email"].(string)
	if !ok {
		return nil, ErrInvalidToken
	}

	role, ok := claims["role"].(string)
	if !ok {
		return nil, ErrInvalidToken
	}

	return &AdminClaims{
		AdminID: int(adminID),
		Email:   email,
		Role:    role,
	}, nil
}

// AdminClaims represents the claims in an admin JWT token
type AdminClaims struct {
	AdminID int    `json:"admin_id"`
	Email   string `json:"email"`
	Role    string `json:"role"`
}

// Register creates a new admin account
func (s *AdminService) Register(ctx context.Context, email, password, name string) (*models.Admin, error) {
	// Validate input
	if email == "" {
		return nil, errors.New("email is required")
	}
	if password == "" {
		return nil, errors.New("password is required")
	}
	if len(password) < 8 {
		return nil, errors.New("password must be at least 8 characters")
	}

	// Check if email exists
	var exists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM admins WHERE email = $1)", email).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check email: %w", err)
	}
	if exists {
		return nil, ErrEmailExists
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Insert admin
	query := `
		INSERT INTO admins (email, password_hash, name, role, is_active, created_at)
		VALUES ($1, $2, $3, 'editor', true, $4)
		RETURNING id, email, name, role, is_active, last_login_at, created_at
	`

	var admin models.Admin
	var namePtr *string
	if name != "" {
		namePtr = &name
	}

	err = s.db.Pool.QueryRow(ctx, query, email, string(hashedPassword), namePtr, time.Now()).Scan(
		&admin.ID, &admin.Email, &admin.Name, &admin.Role,
		&admin.IsActive, &admin.LastLoginAt, &admin.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create admin: %w", err)
	}

	return &admin, nil
}

// GetByID returns an admin by ID
func (s *AdminService) GetByID(ctx context.Context, id int) (*models.Admin, error) {
	query := `
		SELECT id, email, name, role, is_active, last_login_at, created_at
		FROM admins
		WHERE id = $1
	`

	var admin models.Admin
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&admin.ID, &admin.Email, &admin.Name, &admin.Role,
		&admin.IsActive, &admin.LastLoginAt, &admin.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrAdminNotFound
		}
		return nil, fmt.Errorf("failed to get admin: %w", err)
	}

	return &admin, nil
}
