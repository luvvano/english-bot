package models

import (
	"database/sql"
	"time"
)

// User represents a bot user
type User struct {
	ID           int64          `db:"id"`
	TelegramID   int64          `db:"telegram_id"`
	Username     sql.NullString `db:"username"`
	FirstName    sql.NullString `db:"first_name"`
	LastName     sql.NullString `db:"last_name"`
	LanguageCode string         `db:"language_code"`
	IsPremium    bool           `db:"is_premium"`
	PremiumUntil sql.NullTime   `db:"premium_until"`
	LastActivity sql.NullTime   `db:"last_activity"`
	StreakDays   int            `db:"streak_days"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}

// Chain represents a learning path (course)
type Chain struct {
	ID            int            `db:"id"`
	Title         string         `db:"title"`
	Description   sql.NullString `db:"description"`
	Slug          string         `db:"slug"`
	CoverImageURL sql.NullString `db:"cover_image_url"`
	Difficulty    string         `db:"difficulty"`
	IsPremium     bool           `db:"is_premium"`
	IsPublished   bool           `db:"is_published"`
	SortOrder     int            `db:"sort_order"`
	LessonsCount  int            `db:"lessons_count"` // Computed field
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     time.Time      `db:"updated_at"`
}

// Lesson represents a single lesson
type Lesson struct {
	ID              int            `db:"id"`
	ChainID         int            `db:"chain_id"`
	Title           string         `db:"title"`
	Description     sql.NullString `db:"description"`
	Content         sql.NullString `db:"content"`
	VideoNoteURL    sql.NullString `db:"video_note_url"`
	VideoNoteFileID sql.NullString `db:"video_note_file_id"`
	SortOrder       int            `db:"sort_order"`
	IsPremium       bool           `db:"is_premium"`
	IsPublished     bool           `db:"is_published"`
	IsCompleted     bool           `db:"is_completed"` // Computed for user view
	CreatedAt       time.Time      `db:"created_at"`
	UpdatedAt       time.Time      `db:"updated_at"`
}

// Test represents a quiz/test
type Test struct {
	ID               int            `db:"id"`
	LessonID         int            `db:"lesson_id"`
	Title            string         `db:"title"`
	Description      sql.NullString `db:"description"`
	PassScore        int            `db:"pass_score"`
	TimeLimitSeconds sql.NullInt32  `db:"time_limit_seconds"`
	SortOrder        int            `db:"sort_order"`
	QuestionsCount   int            `db:"questions_count"` // Computed
	CreatedAt        time.Time      `db:"created_at"`
	UpdatedAt        time.Time      `db:"updated_at"`
}

// Question represents a test question
type Question struct {
	ID           int            `db:"id"`
	TestID       int            `db:"test_id"`
	QuestionText string         `db:"question_text"`
	QuestionType string         `db:"question_type"` // single, multiple, text
	Options      []QuestionOption               // Parsed from JSONB
	OptionsJSON  string         `db:"options"`  // Raw JSONB
	Explanation  sql.NullString `db:"explanation"`
	Points       int            `db:"points"`
	SortOrder    int            `db:"sort_order"`
	CreatedAt    time.Time      `db:"created_at"`
}

// QuestionOption represents an answer option
type QuestionOption struct {
	Text      string `json:"text"`
	IsCorrect bool   `json:"is_correct"`
}

// UserProgress represents user's progress in a chain
type UserProgress struct {
	ID               int64         `db:"id"`
	UserID           int64         `db:"user_id"`
	ChainID          int           `db:"chain_id"`
	CurrentLessonID  sql.NullInt32 `db:"current_lesson_id"`
	CompletedLessons []int         // Parsed from INTEGER[]
	StartedAt        time.Time     `db:"started_at"`
	CompletedAt      sql.NullTime  `db:"completed_at"`
}

// TestAttempt represents a user's test attempt
type TestAttempt struct {
	ID          int64          `db:"id"`
	UserID      int64          `db:"user_id"`
	TestID      int            `db:"test_id"`
	Score       int            `db:"score"`
	MaxScore    int            `db:"max_score"`
	Percentage  int            `db:"percentage"`
	Passed      bool           `db:"passed"`
	AnswersJSON sql.NullString `db:"answers"`
	StartedAt   time.Time      `db:"started_at"`
	CompletedAt sql.NullTime   `db:"completed_at"`
}

// UserStats represents overall user statistics
type UserStats struct {
	TotalChains        int
	CompletedChains    int
	TotalLessons       int
	CompletedLessons   int
	TotalTests         int
	PassedTests        int
	CurrentStreakDays  int
	LongestStreakDays  int
	TotalTimeSpent     int64 // In seconds
	LastActivityAt     *time.Time
}

// ChainProgress represents user's progress for a specific chain
type ChainProgress struct {
	ChainID          int
	ChainTitle       string
	TotalLessons     int
	CompletedLessons int
	Percentage       int
	IsComplete       bool
	CurrentLessonID  *int
}
