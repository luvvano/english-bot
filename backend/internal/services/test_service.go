package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luvvano/english-bot/backend/internal/models"
)

var (
	ErrTestNotFound = errors.New("test not found")
)

// ListByLesson returns all tests for a lesson
func (s *TestService) ListByLesson(ctx context.Context, lessonID int) ([]models.Test, error) {
	query := `
		SELECT id, lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at
		FROM tests
		WHERE lesson_id = $1
		ORDER BY sort_order ASC, id ASC
	`

	rows, err := s.db.Pool.Query(ctx, query, lessonID)
	if err != nil {
		return nil, fmt.Errorf("failed to list tests: %w", err)
	}
	defer rows.Close()

	var tests []models.Test
	for rows.Next() {
		var test models.Test
		err := rows.Scan(
			&test.ID, &test.LessonID, &test.Title, &test.Description, &test.PassScore,
			&test.TimeLimitSeconds, &test.SortOrder, &test.CreatedAt, &test.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test: %w", err)
		}
		tests = append(tests, test)
	}

	if tests == nil {
		tests = []models.Test{}
	}

	return tests, nil
}

// Get returns a test by ID with its questions
func (s *TestService) Get(ctx context.Context, id int) (*models.Test, error) {
	query := `
		SELECT id, lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at
		FROM tests
		WHERE id = $1
	`

	var test models.Test
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&test.ID, &test.LessonID, &test.Title, &test.Description, &test.PassScore,
		&test.TimeLimitSeconds, &test.SortOrder, &test.CreatedAt, &test.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrTestNotFound
		}
		return nil, fmt.Errorf("failed to get test: %w", err)
	}

	// Load questions
	questionsQuery := `
		SELECT id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
		FROM questions
		WHERE test_id = $1
		ORDER BY sort_order ASC, id ASC
	`
	rows, err := s.db.Pool.Query(ctx, questionsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to load questions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var q models.Question
		err := rows.Scan(
			&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType, &q.Options,
			&q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan question: %w", err)
		}
		test.Questions = append(test.Questions, q)
	}

	return &test, nil
}

// CreateTestInput for creating a test
type CreateTestInput struct {
	LessonID         int     `json:"lesson_id"`
	Title            string  `json:"title"`
	Description      *string `json:"description"`
	PassScore        int     `json:"pass_score"`
	TimeLimitSeconds *int    `json:"time_limit_seconds"`
	SortOrder        int     `json:"sort_order"`
}

// Create creates a new test
func (s *TestService) Create(ctx context.Context, input CreateTestInput) (*models.Test, error) {
	// Validate required fields
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.LessonID <= 0 {
		return nil, errors.New("lesson_id is required")
	}

	// Check if lesson exists
	var lessonExists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM lessons WHERE id = $1)", input.LessonID).Scan(&lessonExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check lesson: %w", err)
	}
	if !lessonExists {
		return nil, ErrLessonNotFound
	}

	// Default pass score
	if input.PassScore <= 0 {
		input.PassScore = 70
	}

	query := `
		INSERT INTO tests (lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $7)
		RETURNING id, lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at
	`

	now := time.Now()
	var test models.Test
	err = s.db.Pool.QueryRow(ctx, query,
		input.LessonID, input.Title, input.Description, input.PassScore,
		input.TimeLimitSeconds, input.SortOrder, now,
	).Scan(
		&test.ID, &test.LessonID, &test.Title, &test.Description, &test.PassScore,
		&test.TimeLimitSeconds, &test.SortOrder, &test.CreatedAt, &test.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create test: %w", err)
	}

	return &test, nil
}

// UpdateTestInput for updating a test
type UpdateTestInput struct {
	Title            *string `json:"title"`
	Description      *string `json:"description"`
	PassScore        *int    `json:"pass_score"`
	TimeLimitSeconds *int    `json:"time_limit_seconds"`
	SortOrder        *int    `json:"sort_order"`
}

// Update updates a test
func (s *TestService) Update(ctx context.Context, id int, input UpdateTestInput) (*models.Test, error) {
	// Check if test exists
	_, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// Build update query dynamically
	var setClauses []string
	var args []interface{}
	argNum := 1

	if input.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argNum))
		args = append(args, *input.Title)
		argNum++
	}

	if input.Description != nil {
		setClauses = append(setClauses, fmt.Sprintf("description = $%d", argNum))
		args = append(args, *input.Description)
		argNum++
	}

	if input.PassScore != nil {
		setClauses = append(setClauses, fmt.Sprintf("pass_score = $%d", argNum))
		args = append(args, *input.PassScore)
		argNum++
	}

	if input.TimeLimitSeconds != nil {
		setClauses = append(setClauses, fmt.Sprintf("time_limit_seconds = $%d", argNum))
		args = append(args, *input.TimeLimitSeconds)
		argNum++
	}

	if input.SortOrder != nil {
		setClauses = append(setClauses, fmt.Sprintf("sort_order = $%d", argNum))
		args = append(args, *input.SortOrder)
		argNum++
	}

	if len(setClauses) == 0 {
		return s.Get(ctx, id)
	}

	// Always update updated_at
	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argNum))
	args = append(args, time.Now())
	argNum++

	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE tests SET %s WHERE id = $%d
		RETURNING id, lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at
	`, strings.Join(setClauses, ", "), argNum)

	var test models.Test
	err = s.db.Pool.QueryRow(ctx, query, args...).Scan(
		&test.ID, &test.LessonID, &test.Title, &test.Description, &test.PassScore,
		&test.TimeLimitSeconds, &test.SortOrder, &test.CreatedAt, &test.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update test: %w", err)
	}

	return &test, nil
}

// Delete deletes a test
func (s *TestService) Delete(ctx context.Context, id int) error {
	result, err := s.db.Pool.Exec(ctx, "DELETE FROM tests WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete test: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrTestNotFound
	}

	return nil
}
