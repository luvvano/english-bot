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
	ErrChainNotFound = errors.New("chain not found")
	ErrSlugExists    = errors.New("chain with this slug already exists")
)

// ChainFilters for filtering chains
type ChainFilters struct {
	Difficulty  string
	IsPublished *bool
	IsPremium   *bool
	Search      string
	Limit       int
	Offset      int
}

// ChainListResult contains paginated chain results
type ChainListResult struct {
	Chains     []models.Chain `json:"chains"`
	Total      int            `json:"total"`
	Limit      int            `json:"limit"`
	Offset     int            `json:"offset"`
	HasMore    bool           `json:"has_more"`
}

// List returns chains with filters and pagination
func (s *ChainService) List(ctx context.Context, filters ChainFilters) (*ChainListResult, error) {
	// Set defaults
	if filters.Limit <= 0 || filters.Limit > 100 {
		filters.Limit = 20
	}
	if filters.Offset < 0 {
		filters.Offset = 0
	}

	// Build query
	var conditions []string
	var args []interface{}
	argNum := 1

	if filters.Difficulty != "" {
		conditions = append(conditions, fmt.Sprintf("difficulty = $%d", argNum))
		args = append(args, filters.Difficulty)
		argNum++
	}

	if filters.IsPublished != nil {
		conditions = append(conditions, fmt.Sprintf("is_published = $%d", argNum))
		args = append(args, *filters.IsPublished)
		argNum++
	}

	if filters.IsPremium != nil {
		conditions = append(conditions, fmt.Sprintf("is_premium = $%d", argNum))
		args = append(args, *filters.IsPremium)
		argNum++
	}

	if filters.Search != "" {
		conditions = append(conditions, fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", argNum, argNum))
		args = append(args, "%"+filters.Search+"%")
		argNum++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	// Get total count
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM chains %s", whereClause)
	var total int
	err := s.db.Pool.QueryRow(ctx, countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to count chains: %w", err)
	}

	// Get chains with lesson count
	query := fmt.Sprintf(`
		SELECT c.id, c.title, c.description, c.slug, c.cover_image_url, c.difficulty,
			   c.is_premium, c.is_published, c.sort_order, c.created_at, c.updated_at,
			   COALESCE(lc.lessons_count, 0) as lessons_count
		FROM chains c
		LEFT JOIN (
			SELECT chain_id, COUNT(*) as lessons_count
			FROM lessons
			GROUP BY chain_id
		) lc ON c.id = lc.chain_id
		%s
		ORDER BY c.sort_order ASC, c.created_at DESC
		LIMIT $%d OFFSET $%d
	`, whereClause, argNum, argNum+1)

	args = append(args, filters.Limit, filters.Offset)

	rows, err := s.db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list chains: %w", err)
	}
	defer rows.Close()

	var chains []models.Chain
	for rows.Next() {
		var chain models.Chain
		err := rows.Scan(
			&chain.ID, &chain.Title, &chain.Description, &chain.Slug, &chain.CoverImageURL,
			&chain.Difficulty, &chain.IsPremium, &chain.IsPublished, &chain.SortOrder,
			&chain.CreatedAt, &chain.UpdatedAt, &chain.LessonsCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan chain: %w", err)
		}
		chains = append(chains, chain)
	}

	if chains == nil {
		chains = []models.Chain{}
	}

	return &ChainListResult{
		Chains:  chains,
		Total:   total,
		Limit:   filters.Limit,
		Offset:  filters.Offset,
		HasMore: filters.Offset+len(chains) < total,
	}, nil
}

// Get returns a chain by ID
func (s *ChainService) Get(ctx context.Context, id int) (*models.Chain, error) {
	query := `
		SELECT c.id, c.title, c.description, c.slug, c.cover_image_url, c.difficulty,
			   c.is_premium, c.is_published, c.sort_order, c.created_at, c.updated_at,
			   COALESCE(lc.lessons_count, 0) as lessons_count
		FROM chains c
		LEFT JOIN (
			SELECT chain_id, COUNT(*) as lessons_count
			FROM lessons
			GROUP BY chain_id
		) lc ON c.id = lc.chain_id
		WHERE c.id = $1
	`

	var chain models.Chain
	err := s.db.Pool.QueryRow(ctx, query, id).Scan(
		&chain.ID, &chain.Title, &chain.Description, &chain.Slug, &chain.CoverImageURL,
		&chain.Difficulty, &chain.IsPremium, &chain.IsPublished, &chain.SortOrder,
		&chain.CreatedAt, &chain.UpdatedAt, &chain.LessonsCount,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrChainNotFound
		}
		return nil, fmt.Errorf("failed to get chain: %w", err)
	}

	return &chain, nil
}

// CreateChainInput for creating a chain
type CreateChainInput struct {
	Title         string  `json:"title"`
	Description   *string `json:"description"`
	Slug          string  `json:"slug"`
	CoverImageURL *string `json:"cover_image_url"`
	Difficulty    string  `json:"difficulty"`
	IsPremium     bool    `json:"is_premium"`
	IsPublished   bool    `json:"is_published"`
	SortOrder     int     `json:"sort_order"`
}

// Create creates a new chain
func (s *ChainService) Create(ctx context.Context, input CreateChainInput) (*models.Chain, error) {
	// Validate required fields
	if input.Title == "" {
		return nil, errors.New("title is required")
	}
	if input.Slug == "" {
		return nil, errors.New("slug is required")
	}

	// Default difficulty
	if input.Difficulty == "" {
		input.Difficulty = "beginner"
	}

	// Check slug uniqueness
	var exists bool
	err := s.db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM chains WHERE slug = $1)", input.Slug).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check slug: %w", err)
	}
	if exists {
		return nil, ErrSlugExists
	}

	query := `
		INSERT INTO chains (title, description, slug, cover_image_url, difficulty, is_premium, is_published, sort_order, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $9)
		RETURNING id, title, description, slug, cover_image_url, difficulty, is_premium, is_published, sort_order, created_at, updated_at
	`

	now := time.Now()
	var chain models.Chain
	err = s.db.Pool.QueryRow(ctx, query,
		input.Title, input.Description, input.Slug, input.CoverImageURL,
		input.Difficulty, input.IsPremium, input.IsPublished, input.SortOrder, now,
	).Scan(
		&chain.ID, &chain.Title, &chain.Description, &chain.Slug, &chain.CoverImageURL,
		&chain.Difficulty, &chain.IsPremium, &chain.IsPublished, &chain.SortOrder,
		&chain.CreatedAt, &chain.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create chain: %w", err)
	}

	return &chain, nil
}

// UpdateChainInput for updating a chain
type UpdateChainInput struct {
	Title         *string `json:"title"`
	Description   *string `json:"description"`
	Slug          *string `json:"slug"`
	CoverImageURL *string `json:"cover_image_url"`
	Difficulty    *string `json:"difficulty"`
	IsPremium     *bool   `json:"is_premium"`
	IsPublished   *bool   `json:"is_published"`
	SortOrder     *int    `json:"sort_order"`
}

// Update updates a chain
func (s *ChainService) Update(ctx context.Context, id int, input UpdateChainInput) (*models.Chain, error) {
	// Check if chain exists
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

	if input.Slug != nil {
		// Check slug uniqueness
		var existingID int
		err := s.db.Pool.QueryRow(ctx, "SELECT id FROM chains WHERE slug = $1 AND id != $2", *input.Slug, id).Scan(&existingID)
		if err == nil {
			return nil, ErrSlugExists
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("failed to check slug: %w", err)
		}

		setClauses = append(setClauses, fmt.Sprintf("slug = $%d", argNum))
		args = append(args, *input.Slug)
		argNum++
	}

	if input.CoverImageURL != nil {
		setClauses = append(setClauses, fmt.Sprintf("cover_image_url = $%d", argNum))
		args = append(args, *input.CoverImageURL)
		argNum++
	}

	if input.Difficulty != nil {
		setClauses = append(setClauses, fmt.Sprintf("difficulty = $%d", argNum))
		args = append(args, *input.Difficulty)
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
		UPDATE chains SET %s WHERE id = $%d
		RETURNING id, title, description, slug, cover_image_url, difficulty, is_premium, is_published, sort_order, created_at, updated_at
	`, strings.Join(setClauses, ", "), argNum)

	var chain models.Chain
	err = s.db.Pool.QueryRow(ctx, query, args...).Scan(
		&chain.ID, &chain.Title, &chain.Description, &chain.Slug, &chain.CoverImageURL,
		&chain.Difficulty, &chain.IsPremium, &chain.IsPublished, &chain.SortOrder,
		&chain.CreatedAt, &chain.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to update chain: %w", err)
	}

	return &chain, nil
}

// Delete deletes a chain
func (s *ChainService) Delete(ctx context.Context, id int) error {
	result, err := s.db.Pool.Exec(ctx, "DELETE FROM chains WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete chain: %w", err)
	}

	if result.RowsAffected() == 0 {
		return ErrChainNotFound
	}

	return nil
}
