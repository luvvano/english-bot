package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/luvvano/english-bot/backend/internal/models"
)

var (
	ErrQuestionNotFound = errors.New("question not found")
)

// QuestionService handles question operations
type QuestionService struct {
	db *DB
}

// NewQuestionService creates a new QuestionService
func NewQuestionService(db *DB) *QuestionService {
	return &QuestionService{db: db}
}

// ListByTest returns all questions for a test
func (s *QuestionService) ListByTest(ctx context.Context, testID int) ([]models.Question, error) {
	query := `
		SELECT id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
		FROM questions
		WHERE test_id = $1
		ORDER BY sort_order ASC, id ASC
	`

	rows, err := s.db.Pool.Query(ctx, query, testID)
	if err != nil {
		return nil, fmt.Errorf("failed to list questions: %w", err)
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		err := rows.Scan(
			&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType, &q.Options,
			&q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan question: %w", err)
		}
		questions = append(questions, q)
	}

	if questions == nil {
		questions = []models.Question{}
	}

	return questions, nil
}

// Get returns a question by ID
func (s *QuestionService) Get(ctx context.Context, id int) (*models.Question, error) {
	query := `
		SELECT id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
		FROM questions
		WHERE id = $1
	`

	var q models.Question
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType, &q.Options,
		&q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrQuestionNotFound
		}
		return nil, fmt.Errorf("failed to get question: %w", err)
	}

	return &q, nil
}

// CreateQuestionInput for creating a question
type CreateQuestionInput struct {
	TestID       int                     `json:"test_id"`
	QuestionText string                  `json:"question_text"`
	QuestionType string                  `json:"question_type"`
	Options      []models.QuestionOption `json:"options"`
	Explanation  *string                 `json:"explanation"`
	Points       int                     `json:"points"`
	SortOrder    int                     `json:"sort_order"`
}

// Create creates a new question
func (s *QuestionService) Create(ctx context.Context, input CreateQuestionInput) (*models.Question, error) {
	// Validate required fields
	if input.QuestionText == "" {
		return nil, errors.New("question_text is required")
	}
	if input.TestID <= 0 {
		return nil, errors.New("test_id is required")
	}

	// Check if test exists
	var testExists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM tests WHERE id = $1)", input.TestID).Scan(&testExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check test: %w", err)
	}
	if !testExists {
		return nil, ErrTestNotFound
	}

	// Default values
	if input.QuestionType == "" {
		input.QuestionType = "single"
	}
	if input.Points <= 0 {
		input.Points = 1
	}
	if input.Options == nil {
		input.Options = []models.QuestionOption{}
	}

	// Serialize options to JSON
	optionsJSON, err := json.Marshal(input.Options)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal options: %w", err)
	}

	query := `
		INSERT INTO questions (test_id, question_text, question_type, options, explanation, points, sort_order, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
	`

	now := time.Now()
	var q models.Question
	err = s.db.Pool.QueryRow(ctx, query,
		input.TestID, input.QuestionText, input.QuestionType, optionsJSON,
		input.Explanation, input.Points, input.SortOrder, now,
	).Scan(
		&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType, &q.Options,
		&q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create question: %w", err)
	}

	return &q, nil
}

// UpdateQuestionInput for updating a question
type UpdateQuestionInput struct {
	QuestionText *string                  `json:"question_text"`
	QuestionType *string                  `json:"question_type"`
	Options      *[]models.QuestionOption `json:"options"`
	Explanation  *string                  `json:"explanation"`
	Points       *int                     `json:"points"`
	SortOrder    *int                     `json:"sort_order"`
}

// Update updates a question
func (s *QuestionService) Update(ctx context.Context, id int, input UpdateQuestionInput) (*models.Question, error) {
	// Check if question exists
	_, err := s.Get(ctx, id)
	if err != nil {
		return nil, err
	}

	// Build update query dynamically
	var setClauses []string
	var args []interface{}
	argNum := 1

	if input.QuestionText != nil {
		setClauses = append(setClauses, fmt.Sprintf("question_text = $%d", argNum))
		args = append(args, *input.QuestionText)
		argNum++
	}

	if input.QuestionType != nil {
		setClauses = append(setClauses, fmt.Sprintf("question_type = $%d", argNum))
		args = append(args, *input.QuestionType)
		argNum++
	}

	if input.Options != nil {
		optionsJSON, err := json.Marshal(*input.Options)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal options: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("options = $%d", argNum))
		args = append(args, optionsJSON)
		argNum++
	}

	if input.Explanation != nil {
		setClauses = append(setClauses, fmt.Sprintf("explanation = $%d", argNum))
		args = append(args, *input.Explanation)
		argNum++
	}

	if input.Points != nil {
		setClauses = append(setClauses, fmt.Sprintf("points = $%d", argNum))
		args = append(args, *input.Points)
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

	args = append(args, id)

	query := fmt.Sprintf(`
		UPDATE questions SET %s WHERE id = $%d
		RETURNING id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
	`, strings.Join(setClauses, ", "), argNum)

	var q models.Question
	err = s.db.Pool.QueryRow(ctx, query, args...).Scan(
		&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType, &q.Options,
		&q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update question: %w", err)
	}

	return &q, nil
}

// Delete deletes a question
func (s *QuestionService) Delete(ctx context.Context, id int) error {
	result, err := s.db.Pool.Exec(ctx, "DELETE FROM questions WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete question: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrQuestionNotFound
	}

	return nil
}

// ReorderQuestions reorders questions in a test
func (s *QuestionService) ReorderQuestions(ctx context.Context, testID int, questionIDs []int) error {
	// Check if test exists
	var testExists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM tests WHERE id = $1)", testID).Scan(&testExists)
	if err != nil {
		return fmt.Errorf("failed to check test: %w", err)
	}
	if !testExists {
		return ErrTestNotFound
	}

	// Verify all question IDs belong to this test
	placeholders := make([]string, len(questionIDs))
	args := make([]interface{}, len(questionIDs)+1)
	args[0] = testID
	for i, id := range questionIDs {
		placeholders[i] = fmt.Sprintf("$%d", i+2)
		args[i+1] = id
	}

	var count int
	countQuery := fmt.Sprintf(
		"SELECT COUNT(*) FROM questions WHERE test_id = $1 AND id IN (%s)",
		strings.Join(placeholders, ", "),
	)
	err = s.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&count)
	if err != nil {
		return fmt.Errorf("failed to verify questions: %w", err)
	}
	if count != len(questionIDs) {
		return errors.New("some questions do not belong to this test")
	}

	// Update sort_order for each question in a transaction
	tx, err := s.db.Pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	for i, qID := range questionIDs {
		_, err := tx.Exec(ctx, "UPDATE questions SET sort_order = $1 WHERE id = $2", i, qID)
		if err != nil {
			return fmt.Errorf("failed to update question order: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
