package services

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Services holds all service instances
type Services struct {
	DB      *pgxpool.Pool
	Users   *UserService
	Chains  *ChainService
	Lessons *LessonService
	Tests   *TestService
}

func NewServices(pool *pgxpool.Pool) *Services {
	return &Services{
		DB:      pool,
		Users:   NewUserService(pool),
		Chains:  NewChainService(pool),
		Lessons: NewLessonService(pool),
		Tests:   NewTestService(pool),
	}
}

// UserService handles user operations
type UserService struct {
	db *pgxpool.Pool
}

func NewUserService(db *pgxpool.Pool) *UserService {
	return &UserService{db: db}
}

func (s *UserService) GetOrCreate(ctx context.Context, telegramID int64, username, firstName, lastName string) (int64, error) {
	var userID int64
	err := s.db.QueryRow(ctx, `
		INSERT INTO users (telegram_id, username, first_name, last_name)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (telegram_id) DO UPDATE SET
			username = EXCLUDED.username,
			first_name = EXCLUDED.first_name,
			last_name = EXCLUDED.last_name,
			updated_at = CURRENT_TIMESTAMP
		RETURNING id
	`, telegramID, username, firstName, lastName).Scan(&userID)
	return userID, err
}

func (s *UserService) IsPremium(ctx context.Context, telegramID int64) (bool, error) {
	var isPremium bool
	err := s.db.QueryRow(ctx, `
		SELECT is_premium AND (premium_until IS NULL OR premium_until > CURRENT_TIMESTAMP)
		FROM users WHERE telegram_id = $1
	`, telegramID).Scan(&isPremium)
	return isPremium, err
}

// ChainService handles chain operations
type ChainService struct {
	db *pgxpool.Pool
}

func NewChainService(db *pgxpool.Pool) *ChainService {
	return &ChainService{db: db}
}

// LessonService handles lesson operations
type LessonService struct {
	db *pgxpool.Pool
}

func NewLessonService(db *pgxpool.Pool) *LessonService {
	return &LessonService{db: db}
}

// TestService handles test operations
type TestService struct {
	db *pgxpool.Pool
}

func NewTestService(db *pgxpool.Pool) *TestService {
	return &TestService{db: db}
}
