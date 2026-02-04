package models

import (
	"encoding/json"
	"time"
)

// User represents a Telegram user
type User struct {
	ID           int64      `json:"id" db:"id"`
	TelegramID   int64      `json:"telegram_id" db:"telegram_id"`
	Username     *string    `json:"username" db:"username"`
	FirstName    *string    `json:"first_name" db:"first_name"`
	LastName     *string    `json:"last_name" db:"last_name"`
	LanguageCode string     `json:"language_code" db:"language_code"`
	IsPremium    bool       `json:"is_premium" db:"is_premium"`
	PremiumUntil *time.Time `json:"premium_until" db:"premium_until"`
	CreatedAt    time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at" db:"updated_at"`
}

// Plan represents a subscription plan
type Plan struct {
	ID           int             `json:"id" db:"id"`
	Name         string          `json:"name" db:"name"`
	Description  *string         `json:"description" db:"description"`
	PriceStars   int             `json:"price_stars" db:"price_stars"`
	DurationDays int             `json:"duration_days" db:"duration_days"`
	Features     json.RawMessage `json:"features" db:"features"`
	IsActive     bool            `json:"is_active" db:"is_active"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

// Subscription represents a user subscription
type Subscription struct {
	ID                int64     `json:"id" db:"id"`
	UserID            int64     `json:"user_id" db:"user_id"`
	PlanID            int       `json:"plan_id" db:"plan_id"`
	TelegramPaymentID *string   `json:"telegram_payment_id" db:"telegram_payment_id"`
	StartedAt         time.Time `json:"started_at" db:"started_at"`
	ExpiresAt         time.Time `json:"expires_at" db:"expires_at"`
	Status            string    `json:"status" db:"status"`
	CreatedAt         time.Time `json:"created_at" db:"created_at"`
}

// Chain represents a lesson chain (learning path)
type Chain struct {
	ID            int       `json:"id" db:"id"`
	Title         string    `json:"title" db:"title"`
	Description   *string   `json:"description" db:"description"`
	Slug          string    `json:"slug" db:"slug"`
	CoverImageURL *string   `json:"cover_image_url" db:"cover_image_url"`
	Difficulty    string    `json:"difficulty" db:"difficulty"`
	IsPremium     bool      `json:"is_premium" db:"is_premium"`
	IsPublished   bool      `json:"is_published" db:"is_published"`
	SortOrder     int       `json:"sort_order" db:"sort_order"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`

	// Computed fields
	LessonsCount int `json:"lessons_count,omitempty" db:"lessons_count"`
}

// Lesson represents a single lesson
type Lesson struct {
	ID              int       `json:"id" db:"id"`
	ChainID         int       `json:"chain_id" db:"chain_id"`
	Title           string    `json:"title" db:"title"`
	Description     *string   `json:"description" db:"description"`
	Content         *string   `json:"content" db:"content"`
	VideoNoteURL    *string   `json:"video_note_url" db:"video_note_url"`
	VideoNoteFileID *string   `json:"video_note_file_id" db:"video_note_file_id"`
	SortOrder       int       `json:"sort_order" db:"sort_order"`
	IsPremium       bool      `json:"is_premium" db:"is_premium"`
	IsPublished     bool      `json:"is_published" db:"is_published"`
	CreatedAt       time.Time `json:"created_at" db:"created_at"`
	UpdatedAt       time.Time `json:"updated_at" db:"updated_at"`

	// Related
	Tests []Test `json:"tests,omitempty"`
}

// Test represents a quiz/test
type Test struct {
	ID               int        `json:"id" db:"id"`
	LessonID         int        `json:"lesson_id" db:"lesson_id"`
	Title            string     `json:"title" db:"title"`
	Description      *string    `json:"description" db:"description"`
	PassScore        int        `json:"pass_score" db:"pass_score"`
	TimeLimitSeconds *int       `json:"time_limit_seconds" db:"time_limit_seconds"`
	SortOrder        int        `json:"sort_order" db:"sort_order"`
	CreatedAt        time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at" db:"updated_at"`

	// Related
	Questions []Question `json:"questions,omitempty"`
}

// Question represents a test question
type Question struct {
	ID           int             `json:"id" db:"id"`
	TestID       int             `json:"test_id" db:"test_id"`
	QuestionText string          `json:"question_text" db:"question_text"`
	QuestionType string          `json:"question_type" db:"question_type"`
	Options      json.RawMessage `json:"options" db:"options"`
	Explanation  *string         `json:"explanation" db:"explanation"`
	Points       int             `json:"points" db:"points"`
	SortOrder    int             `json:"sort_order" db:"sort_order"`
	CreatedAt    time.Time       `json:"created_at" db:"created_at"`
}

// QuestionOption represents an answer option
type QuestionOption struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

// UserProgress represents user's progress in a chain
type UserProgress struct {
	ID               int64      `json:"id" db:"id"`
	UserID           int64      `json:"user_id" db:"user_id"`
	ChainID          int        `json:"chain_id" db:"chain_id"`
	CurrentLessonID  *int       `json:"current_lesson_id" db:"current_lesson_id"`
	CompletedLessons []int      `json:"completed_lessons" db:"completed_lessons"`
	StartedAt        time.Time  `json:"started_at" db:"started_at"`
	CompletedAt      *time.Time `json:"completed_at" db:"completed_at"`
}

// TestAttempt represents a user's test attempt
type TestAttempt struct {
	ID          int64           `json:"id" db:"id"`
	UserID      int64           `json:"user_id" db:"user_id"`
	TestID      int             `json:"test_id" db:"test_id"`
	Score       int             `json:"score" db:"score"`
	MaxScore    int             `json:"max_score" db:"max_score"`
	Percentage  int             `json:"percentage" db:"percentage"`
	Passed      bool            `json:"passed" db:"passed"`
	Answers     json.RawMessage `json:"answers" db:"answers"`
	StartedAt   time.Time       `json:"started_at" db:"started_at"`
	CompletedAt *time.Time      `json:"completed_at" db:"completed_at"`
}

// Admin represents an admin user
type Admin struct {
	ID          int        `json:"id" db:"id"`
	Email       string     `json:"email" db:"email"`
	Password    string     `json:"-" db:"password_hash"`
	Name        *string    `json:"name" db:"name"`
	Role        string     `json:"role" db:"role"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	LastLoginAt *time.Time `json:"last_login_at" db:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
}

// Event represents an analytics event
type Event struct {
	ID        int64           `json:"id" db:"id"`
	UserID    *int64          `json:"user_id" db:"user_id"`
	EventType string          `json:"event_type" db:"event_type"`
	EventData json.RawMessage `json:"event_data" db:"event_data"`
	CreatedAt time.Time       `json:"created_at" db:"created_at"`
}

// Analytics overview response
type AnalyticsOverview struct {
	TotalUsers       int64 `json:"total_users"`
	PremiumUsers     int64 `json:"premium_users"`
	TotalChains      int64 `json:"total_chains"`
	TotalLessons     int64 `json:"total_lessons"`
	TotalTests       int64 `json:"total_tests"`
	ActiveUsersToday int64 `json:"active_users_today"`
}
