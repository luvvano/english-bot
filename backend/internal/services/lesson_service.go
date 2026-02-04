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
	ErrLessonNotFound = errors.New("lesson not found")
)

// ListByChain returns all lessons for a chain
func (s *LessonService) ListByChain(ctx context.Context, chainID int) ([]models.Lesson, error) {
	query := `
		SELECT id, chain_id, title, description, content, video_note_url, video_note_file_id,
			   sort_order, is_premium, is_published, created_at, updated_at
		FROM lessons
		WHERE chain_id = $1
		ORDER BY sort_order ASC, id ASC
	`

	rows, err := s.db.Pool.Query(ctx, query, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to list lessons: %w", err)
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		var lesson models.Lesson
		err := rows.Scan(
			&lesson.ID, &lesson.ChainID, &lesson.Title, &lesson.Description, &lesson.Content,
			&lesson.VideoNoteURL, &lesson.VideoNoteFileID, &lesson.SortOrder,
			&lesson.IsPremium, &lesson.IsPublished, &lesson.CreatedAt, &lesson.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan lesson: %w", err)
		}
		lessons = append(lessons, lesson)
	}

	if lessons == nil {
		lessons = []models.Lesson{}
	}

	return lessons, nil
}

// Get returns a lesson by ID with its tests
func (s *LessonService) Get(ctx context.Context, id int) (*models.Lesson, error) {
	query := `
		SELECT id, chain_id, title, description, content, video_note_url, video_note_file_id,
			   sort_order, is_premium, is_published, created_at, updated_at
		FROM lessons
		WHERE id = $1
	`

	var lesson models.Lesson
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&lesson.ID, &lesson.ChainID, &lesson.Title, &lesson.Description, &lesson.Content,
		&lesson.VideoNoteURL, &lesson.VideoNoteFileID, &lesson.SortOrder,
		&lesson.IsPremium, &lesson.IsPublished, &lesson.CreatedAt, &lesson.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrLessonNotFound
		}
		return nil, fmt.Errorf("failed to get lesson: %w", err)
	}

	// Load tests
	testsQuery := `
		SELECT id, lesson_id, title, description, pass_score, time_limit_seconds, sort_order, created_at, updated_at
		FROM tests
		WHERE lesson_id = $1
		ORDER BY sort_order ASC, id ASC
	`
	rows, err := s.db.Pool.Query(ctx, testsQuery, id)
	if err != nil {
		return nil, fmt.Errorf("failed to load tests: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var test models.Test
		err := rows.Scan(
			&test.ID, &test.LessonID, &test.Title, &test.Description, &test.PassScore,
			&test.TimeLimitSeconds, &test.SortOrder, &test.CreatedAt, &test.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan test: %w", err)
		}
		lesson.Tests = append(lesson.Tests, test)
	}

	return &lesson, nil
}

// CreateLessonInput for creating a lesson
type CreateLessonInput struct {
	ChainID         int     `json:"chain_id"`
	Title           string  `json:"title"`
	Description     *string `json:"description"`
	Content         *string `json:"content"`
	VideoNoteURL    *string `json:"video_note_url"`
	VideoNoteFileID *string `json:"video_note_file_id"`
	SortOrder       int     `json:"sort_order"`
	IsPremium       bool    `json:"is_premium"`
	IsPublished     bool    `json:"is_published"`
}

// Create creates a new lesson
func (s *LessonService) Create(ctx context.Context, input CreateLessonInput) (*models.Lesson, error) {
	// Validate required fields
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.ChainID <= 0 {
		return nil, errors.New("chain_id is required")
	}

	// Check if chain exists
	var chainExists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM chains WHERE id = $1)", input.ChainID).Scan(&chainExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check chain: %w", err)
	}
	if !chainExists {
		return nil, ErrChainNotFound
	}

	query := `
		INSERT INTO lessons (chain_id, title, description, content, video_note_url, video_note_file_id, sort_order, is_premium, is_published, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $10)
		RETURNING id, chain_id, title, description, content, video_note_url, video_note_file_id, sort_order, is_premium, is_published, created_at, updated_at
	`

	now := time.Now()
	var lesson models.Lesson
	err = s.db.Pool.QueryRow(ctx, query,
		input.ChainID, input.Title, input.Description, input.Content,
		input.VideoNoteURL, input.VideoNoteFileID, input.SortOrder,
		input.IsPremium, input.IsPublished, now,
	).Scan(
		&lesson.ID, &lesson.ChainID, &lesson.Title, &lesson.Description, &lesson.Content,
		&lesson.VideoNoteURL, &lesson.VideoNoteFileID, &lesson.SortOrder,
		&lesson.IsPremium, &lesson.IsPublished, &lesson.CreatedAt, &lesson.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create lesson: %w", err)
	}

	return &lesson, nil
}

// UpdateLessonInput for updating a lesson
type UpdateLessonInput struct {
	Title           *string `json:"title"`
	Description     *string `json:"description"`
	Content         *string `json:"content"`
	VideoNoteURL    *string `json:"video_note_url"`
	VideoNoteFileID *string `json:"video_note_file_id"`
	SortOrder       *int    `json:"sort_order"`
	IsPremium       *bool   `json:"is_premium"`
	IsPublished     *bool   `json:"is_published"`
}

// Update updates a lesson
func (s *LessonService) Update(ctx context.Context, id int, input UpdateLessonInput) (*models.Lesson, error) {
	// Check if lesson exists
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

	if input.Content != nil {
		setClauses = append(setClauses, fmt.Sprintf("content = $%d", argNum))
		args = append(args, *input.Content)
		argNum++
	}

	if input.VideoNoteURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("video_note_url = $%d", argNum))
		args = append(args, *input.VideoNoteURL)
		argNum++
	}

	if input.VideoNoteFileID != nil {
		setClauses = append(setClauses, fmt.Sprintf("video_note_file_id = $%d", argNum))
		args = append(args, *input.VideoNoteFileID)
		argNum++
	}

	if input.SortOrder != nil {
		setClauses = append(setClauses, fmt.Sprintf("sort_order = $%d", argNum))
		args = append(args, *input.SortOrder)
		argNum++
	}

	if input.IsPremium != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_premium = $%d", argNum))
		args = append(args, *input.IsPremium)
		argNum++
	}

	if input.IsPublished != nil {
		setClauses = append(setClauses, fmt.Sprintf("is_published = $%d", argNum))
		args = append(args, *input.IsPublished)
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
		UPDATE lessons SET %s WHERE id = $%d
		RETURNING id, chain_id, title, description, content, video_note_url, video_note_file_id, sort_order, is_premium, is_published, created_at, updated_at
	`, strings.Join(setClauses, ", "), argNum)

	var lesson models.Lesson
	err = s.db.Pool.QueryRow(ctx, query, args...).Scan(
		&lesson.ID, &lesson.ChainID, &lesson.Title, &lesson.Description, &lesson.Content,
		&lesson.VideoNoteURL, &lesson.VideoNoteFileID, &lesson.SortOrder,
		&lesson.IsPremium, &lesson.IsPublished, &lesson.CreatedAt, &lesson.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update lesson: %w", err)
	}

	return &lesson, nil
}

// Delete deletes a lesson
func (s *LessonService) Delete(ctx context.Context, id int) error {
	result, err := s.db.Pool.Exec(ctx, "DELETE FROM lessons WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete lesson: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrLessonNotFound
	}

	return nil
}
