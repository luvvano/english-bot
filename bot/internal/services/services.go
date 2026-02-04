package services

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/luvvano/english-bot/bot/internal/models"
)

// Services holds all service instances
type Services struct {
	DB       *pgxpool.Pool
	Users    *UserService
	Chains   *ChainService
	Lessons  *LessonService
	Tests    *TestService
	Progress *ProgressService
}

func NewServices(pool *pgxpool.Pool) *Services {
	return &Services{
		DB:       pool,
		Users:    NewUserService(pool),
		Chains:   NewChainService(pool),
		Lessons:  NewLessonService(pool),
		Tests:    NewTestService(pool),
		Progress: NewProgressService(pool),
	}
}

// ==================== UserService ====================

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

func (s *UserService) GetByTelegramID(ctx context.Context, telegramID int64) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(ctx, `
		SELECT id, telegram_id, username, first_name, last_name, language_code,
		       is_premium, premium_until, 
		       COALESCE(last_activity, created_at) as last_activity,
		       created_at, updated_at
		FROM users WHERE telegram_id = $1
	`, telegramID).Scan(
		&user.ID, &user.TelegramID, &user.Username, &user.FirstName, &user.LastName,
		&user.LanguageCode, &user.IsPremium, &user.PremiumUntil,
		&user.LastActivity, &user.CreatedAt, &user.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *UserService) IsPremium(ctx context.Context, telegramID int64) (bool, error) {
	var isPremium bool
	err := s.db.QueryRow(ctx, `
		SELECT is_premium AND (premium_until IS NULL OR premium_until > CURRENT_TIMESTAMP)
		FROM users WHERE telegram_id = $1
	`, telegramID).Scan(&isPremium)
	return isPremium, err
}

func (s *UserService) HasPremiumAccess(ctx context.Context, userID int64) (bool, error) {
	var hasPremium bool
	err := s.db.QueryRow(ctx, `
		SELECT is_premium AND (premium_until IS NULL OR premium_until > CURRENT_TIMESTAMP)
		FROM users WHERE id = $1
	`, userID).Scan(&hasPremium)
	return hasPremium, err
}

func (s *UserService) UpdateLastActivity(ctx context.Context, userID int64) error {
	_, err := s.db.Exec(ctx, `
		UPDATE users 
		SET last_activity = CURRENT_TIMESTAMP, 
		    updated_at = CURRENT_TIMESTAMP 
		WHERE id = $1
	`, userID)
	return err
}

func (s *UserService) GetStreakDays(ctx context.Context, userID int64) (int, error) {
	var streakDays int
	err := s.db.QueryRow(ctx, `
		WITH activity AS (
			SELECT DISTINCT DATE(last_activity) as activity_date
			FROM users WHERE id = $1 AND last_activity IS NOT NULL
			UNION
			SELECT DISTINCT DATE(started_at) as activity_date
			FROM user_progress WHERE user_id = $1
			UNION
			SELECT DISTINCT DATE(started_at) as activity_date
			FROM test_attempts WHERE user_id = $1
		),
		dates AS (
			SELECT activity_date, 
			       ROW_NUMBER() OVER (ORDER BY activity_date DESC) as rn
			FROM activity
		),
		streak AS (
			SELECT activity_date, rn,
			       activity_date + rn * INTERVAL '1 day' as grp
			FROM dates
		)
		SELECT COUNT(*)::int
		FROM streak
		WHERE grp = (SELECT MAX(grp) FROM streak WHERE activity_date >= CURRENT_DATE - INTERVAL '1 day')
	`, userID).Scan(&streakDays)
	
	if err == pgx.ErrNoRows {
		return 0, nil
	}
	return streakDays, err
}

func (s *UserService) ActivatePremium(ctx context.Context, userID int64, durationDays int) error {
	_, err := s.db.Exec(ctx, `
		UPDATE users 
		SET is_premium = true,
		    premium_until = CASE 
		        WHEN premium_until IS NULL OR premium_until < CURRENT_TIMESTAMP 
		        THEN CURRENT_TIMESTAMP + ($2 || ' days')::interval
		        ELSE premium_until + ($2 || ' days')::interval
		    END,
		    updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, userID, durationDays)
	return err
}

// ==================== ChainService ====================

type ChainService struct {
	db *pgxpool.Pool
}

func NewChainService(db *pgxpool.Pool) *ChainService {
	return &ChainService{db: db}
}

func (s *ChainService) GetPublishedChains(ctx context.Context) ([]models.Chain, error) {
	rows, err := s.db.Query(ctx, `
		SELECT c.id, c.title, c.description, c.slug, c.cover_image_url,
		       c.difficulty, c.is_premium, c.is_published, c.sort_order,
		       COUNT(l.id)::int as lessons_count,
		       c.created_at, c.updated_at
		FROM chains c
		LEFT JOIN lessons l ON l.chain_id = c.id AND l.is_published = true
		WHERE c.is_published = true
		GROUP BY c.id
		ORDER BY c.sort_order ASC, c.created_at ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chains []models.Chain
	for rows.Next() {
		var c models.Chain
		err := rows.Scan(
			&c.ID, &c.Title, &c.Description, &c.Slug, &c.CoverImageURL,
			&c.Difficulty, &c.IsPremium, &c.IsPublished, &c.SortOrder,
			&c.LessonsCount, &c.CreatedAt, &c.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		chains = append(chains, c)
	}
	return chains, rows.Err()
}

func (s *ChainService) GetChain(ctx context.Context, chainID int) (*models.Chain, error) {
	var c models.Chain
	err := s.db.QueryRow(ctx, `
		SELECT c.id, c.title, c.description, c.slug, c.cover_image_url,
		       c.difficulty, c.is_premium, c.is_published, c.sort_order,
		       COUNT(l.id)::int as lessons_count,
		       c.created_at, c.updated_at
		FROM chains c
		LEFT JOIN lessons l ON l.chain_id = c.id AND l.is_published = true
		WHERE c.id = $1
		GROUP BY c.id
	`, chainID).Scan(
		&c.ID, &c.Title, &c.Description, &c.Slug, &c.CoverImageURL,
		&c.Difficulty, &c.IsPremium, &c.IsPublished, &c.SortOrder,
		&c.LessonsCount, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (s *ChainService) GetChainBySlug(ctx context.Context, slug string) (*models.Chain, error) {
	var c models.Chain
	err := s.db.QueryRow(ctx, `
		SELECT c.id, c.title, c.description, c.slug, c.cover_image_url,
		       c.difficulty, c.is_premium, c.is_published, c.sort_order,
		       COUNT(l.id)::int as lessons_count,
		       c.created_at, c.updated_at
		FROM chains c
		LEFT JOIN lessons l ON l.chain_id = c.id AND l.is_published = true
		WHERE c.slug = $1
		GROUP BY c.id
	`, slug).Scan(
		&c.ID, &c.Title, &c.Description, &c.Slug, &c.CoverImageURL,
		&c.Difficulty, &c.IsPremium, &c.IsPublished, &c.SortOrder,
		&c.LessonsCount, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// ==================== LessonService ====================

type LessonService struct {
	db *pgxpool.Pool
}

func NewLessonService(db *pgxpool.Pool) *LessonService {
	return &LessonService{db: db}
}

func (s *LessonService) GetLessonsForChain(ctx context.Context, chainID int) ([]models.Lesson, error) {
	rows, err := s.db.Query(ctx, `
		SELECT id, chain_id, title, description, content, video_note_url, video_note_file_id,
		       sort_order, is_premium, is_published, created_at, updated_at
		FROM lessons
		WHERE chain_id = $1 AND is_published = true
		ORDER BY sort_order ASC, id ASC
	`, chainID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		var l models.Lesson
		err := rows.Scan(
			&l.ID, &l.ChainID, &l.Title, &l.Description, &l.Content,
			&l.VideoNoteURL, &l.VideoNoteFileID, &l.SortOrder,
			&l.IsPremium, &l.IsPublished, &l.CreatedAt, &l.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, l)
	}
	return lessons, rows.Err()
}

func (s *LessonService) GetLessonsForChainWithProgress(ctx context.Context, chainID int, userID int64) ([]models.Lesson, error) {
	rows, err := s.db.Query(ctx, `
		SELECT l.id, l.chain_id, l.title, l.description, l.content, 
		       l.video_note_url, l.video_note_file_id,
		       l.sort_order, l.is_premium, l.is_published, 
		       l.id = ANY(COALESCE(up.completed_lessons, '{}')) as is_completed,
		       l.created_at, l.updated_at
		FROM lessons l
		LEFT JOIN user_progress up ON up.chain_id = l.chain_id AND up.user_id = $2
		WHERE l.chain_id = $1 AND l.is_published = true
		ORDER BY l.sort_order ASC, l.id ASC
	`, chainID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lessons []models.Lesson
	for rows.Next() {
		var l models.Lesson
		err := rows.Scan(
			&l.ID, &l.ChainID, &l.Title, &l.Description, &l.Content,
			&l.VideoNoteURL, &l.VideoNoteFileID, &l.SortOrder,
			&l.IsPremium, &l.IsPublished, &l.IsCompleted,
			&l.CreatedAt, &l.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		lessons = append(lessons, l)
	}
	return lessons, rows.Err()
}

func (s *LessonService) GetLesson(ctx context.Context, lessonID int) (*models.Lesson, error) {
	var l models.Lesson
	err := s.db.QueryRow(ctx, `
		SELECT id, chain_id, title, description, content, video_note_url, video_note_file_id,
		       sort_order, is_premium, is_published, created_at, updated_at
		FROM lessons
		WHERE id = $1
	`, lessonID).Scan(
		&l.ID, &l.ChainID, &l.Title, &l.Description, &l.Content,
		&l.VideoNoteURL, &l.VideoNoteFileID, &l.SortOrder,
		&l.IsPremium, &l.IsPublished, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *LessonService) GetNextLesson(ctx context.Context, chainID int, currentLessonID int) (*models.Lesson, error) {
	var l models.Lesson
	err := s.db.QueryRow(ctx, `
		SELECT id, chain_id, title, description, content, video_note_url, video_note_file_id,
		       sort_order, is_premium, is_published, created_at, updated_at
		FROM lessons
		WHERE chain_id = $1 AND is_published = true
		  AND (sort_order, id) > (SELECT sort_order, id FROM lessons WHERE id = $2)
		ORDER BY sort_order ASC, id ASC
		LIMIT 1
	`, chainID, currentLessonID).Scan(
		&l.ID, &l.ChainID, &l.Title, &l.Description, &l.Content,
		&l.VideoNoteURL, &l.VideoNoteFileID, &l.SortOrder,
		&l.IsPremium, &l.IsPublished, &l.CreatedAt, &l.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &l, nil
}

func (s *LessonService) GetTestForLesson(ctx context.Context, lessonID int) (*models.Test, error) {
	var t models.Test
	err := s.db.QueryRow(ctx, `
		SELECT t.id, t.lesson_id, t.title, t.description, t.pass_score, 
		       t.time_limit_seconds, t.sort_order,
		       COUNT(q.id)::int as questions_count,
		       t.created_at, t.updated_at
		FROM tests t
		LEFT JOIN questions q ON q.test_id = t.id
		WHERE t.lesson_id = $1
		GROUP BY t.id
		ORDER BY t.sort_order ASC
		LIMIT 1
	`, lessonID).Scan(
		&t.ID, &t.LessonID, &t.Title, &t.Description, &t.PassScore,
		&t.TimeLimitSeconds, &t.SortOrder, &t.QuestionsCount,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *LessonService) MarkComplete(ctx context.Context, userID int64, lessonID int) error {
	// First get the chain_id for this lesson
	var chainID int
	err := s.db.QueryRow(ctx, `SELECT chain_id FROM lessons WHERE id = $1`, lessonID).Scan(&chainID)
	if err != nil {
		return err
	}

	// Upsert progress record and add lesson to completed_lessons
	_, err = s.db.Exec(ctx, `
		INSERT INTO user_progress (user_id, chain_id, current_lesson_id, completed_lessons)
		VALUES ($1, $2, $3, ARRAY[$3]::INTEGER[])
		ON CONFLICT (user_id, chain_id) DO UPDATE SET
			current_lesson_id = EXCLUDED.current_lesson_id,
			completed_lessons = CASE 
				WHEN $3 = ANY(user_progress.completed_lessons) 
				THEN user_progress.completed_lessons
				ELSE array_append(user_progress.completed_lessons, $3)
			END
	`, userID, chainID, lessonID)
	return err
}

func (s *LessonService) IsLessonCompleted(ctx context.Context, userID int64, lessonID int) (bool, error) {
	var completed bool
	err := s.db.QueryRow(ctx, `
		SELECT $2 = ANY(COALESCE(up.completed_lessons, '{}'))
		FROM lessons l
		LEFT JOIN user_progress up ON up.chain_id = l.chain_id AND up.user_id = $1
		WHERE l.id = $2
	`, userID, lessonID).Scan(&completed)
	if err == pgx.ErrNoRows {
		return false, nil
	}
	return completed, err
}

func (s *LessonService) UpdateVideoNoteFileID(ctx context.Context, lessonID int, fileID string) error {
	_, err := s.db.Exec(ctx, `
		UPDATE lessons SET video_note_file_id = $2, updated_at = CURRENT_TIMESTAMP
		WHERE id = $1
	`, lessonID, fileID)
	return err
}

// ==================== TestService ====================

type TestService struct {
	db *pgxpool.Pool
}

func NewTestService(db *pgxpool.Pool) *TestService {
	return &TestService{db: db}
}

func (s *TestService) GetTest(ctx context.Context, testID int) (*models.Test, error) {
	var t models.Test
	err := s.db.QueryRow(ctx, `
		SELECT t.id, t.lesson_id, t.title, t.description, t.pass_score, 
		       t.time_limit_seconds, t.sort_order,
		       COUNT(q.id)::int as questions_count,
		       t.created_at, t.updated_at
		FROM tests t
		LEFT JOIN questions q ON q.test_id = t.id
		WHERE t.id = $1
		GROUP BY t.id
	`, testID).Scan(
		&t.ID, &t.LessonID, &t.Title, &t.Description, &t.PassScore,
		&t.TimeLimitSeconds, &t.SortOrder, &t.QuestionsCount,
		&t.CreatedAt, &t.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *TestService) GetTestWithQuestions(ctx context.Context, testID int) (*models.Test, []models.Question, error) {
	test, err := s.GetTest(ctx, testID)
	if err != nil {
		return nil, nil, err
	}

	rows, err := s.db.Query(ctx, `
		SELECT id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
		FROM questions
		WHERE test_id = $1
		ORDER BY sort_order ASC, id ASC
	`, testID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var questions []models.Question
	for rows.Next() {
		var q models.Question
		err := rows.Scan(
			&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType,
			&q.OptionsJSON, &q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
		)
		if err != nil {
			return nil, nil, err
		}
		// Parse options JSON
		if err := json.Unmarshal([]byte(q.OptionsJSON), &q.Options); err != nil {
			return nil, nil, err
		}
		questions = append(questions, q)
	}
	return test, questions, rows.Err()
}

func (s *TestService) GetQuestion(ctx context.Context, questionID int) (*models.Question, error) {
	var q models.Question
	err := s.db.QueryRow(ctx, `
		SELECT id, test_id, question_text, question_type, options, explanation, points, sort_order, created_at
		FROM questions
		WHERE id = $1
	`, questionID).Scan(
		&q.ID, &q.TestID, &q.QuestionText, &q.QuestionType,
		&q.OptionsJSON, &q.Explanation, &q.Points, &q.SortOrder, &q.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal([]byte(q.OptionsJSON), &q.Options); err != nil {
		return nil, err
	}
	return &q, nil
}

type SubmitResult struct {
	Score      int
	MaxScore   int
	Percentage int
	Passed     bool
	AttemptID  int64
}

func (s *TestService) SubmitAttempt(ctx context.Context, userID int64, testID int, answers map[int][]int) (*SubmitResult, error) {
	// Get test info
	test, err := s.GetTest(ctx, testID)
	if err != nil {
		return nil, err
	}

	// Get all questions
	_, questions, err := s.GetTestWithQuestions(ctx, testID)
	if err != nil {
		return nil, err
	}

	// Calculate score
	var score, maxScore int
	for _, q := range questions {
		maxScore += q.Points
		
		userAnswers, ok := answers[q.ID]
		if !ok {
			continue
		}

		// Check if answers are correct
		correct := true
		correctCount := 0
		for _, opt := range q.Options {
			if opt.IsCorrect {
				correctCount++
			}
		}

		if q.QuestionType == "single" {
			// For single choice, check if the selected option is correct
			if len(userAnswers) == 1 && userAnswers[0] < len(q.Options) && q.Options[userAnswers[0]].IsCorrect {
				score += q.Points
			}
		} else {
			// For multiple choice, all correct options must be selected and no incorrect ones
			selectedCorrect := 0
			for _, ansIdx := range userAnswers {
				if ansIdx < len(q.Options) {
					if q.Options[ansIdx].IsCorrect {
						selectedCorrect++
					} else {
						correct = false
						break
					}
				}
			}
			if correct && selectedCorrect == correctCount {
				score += q.Points
			}
		}
	}

	percentage := 0
	if maxScore > 0 {
		percentage = (score * 100) / maxScore
	}
	passed := percentage >= test.PassScore

	// Save attempt
	answersJSON, _ := json.Marshal(answers)
	var attemptID int64
	err = s.db.QueryRow(ctx, `
		INSERT INTO test_attempts (user_id, test_id, score, max_score, percentage, passed, answers, completed_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP)
		RETURNING id
	`, userID, testID, score, maxScore, percentage, passed, string(answersJSON)).Scan(&attemptID)
	if err != nil {
		return nil, err
	}

	return &SubmitResult{
		Score:      score,
		MaxScore:   maxScore,
		Percentage: percentage,
		Passed:     passed,
		AttemptID:  attemptID,
	}, nil
}

func (s *TestService) GetLastAttempt(ctx context.Context, userID int64, testID int) (*models.TestAttempt, error) {
	var a models.TestAttempt
	err := s.db.QueryRow(ctx, `
		SELECT id, user_id, test_id, score, max_score, percentage, passed, answers, started_at, completed_at
		FROM test_attempts
		WHERE user_id = $1 AND test_id = $2
		ORDER BY completed_at DESC
		LIMIT 1
	`, userID, testID).Scan(
		&a.ID, &a.UserID, &a.TestID, &a.Score, &a.MaxScore,
		&a.Percentage, &a.Passed, &a.AnswersJSON, &a.StartedAt, &a.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ==================== ProgressService ====================

type ProgressService struct {
	db *pgxpool.Pool
}

func NewProgressService(db *pgxpool.Pool) *ProgressService {
	return &ProgressService{db: db}
}

func (s *ProgressService) GetUserProgress(ctx context.Context, userID int64, chainID int) (*models.ChainProgress, error) {
	var progress models.ChainProgress
	err := s.db.QueryRow(ctx, `
		SELECT 
			c.id,
			c.title,
			COUNT(l.id)::int as total_lessons,
			COALESCE(array_length(up.completed_lessons, 1), 0)::int as completed_lessons,
			CASE WHEN COUNT(l.id) > 0 
				THEN (COALESCE(array_length(up.completed_lessons, 1), 0) * 100 / COUNT(l.id))::int 
				ELSE 0 
			END as percentage,
			COALESCE(array_length(up.completed_lessons, 1), 0) >= COUNT(l.id) as is_complete,
			up.current_lesson_id
		FROM chains c
		LEFT JOIN lessons l ON l.chain_id = c.id AND l.is_published = true
		LEFT JOIN user_progress up ON up.chain_id = c.id AND up.user_id = $1
		WHERE c.id = $2
		GROUP BY c.id, up.completed_lessons, up.current_lesson_id
	`, userID, chainID).Scan(
		&progress.ChainID, &progress.ChainTitle, &progress.TotalLessons,
		&progress.CompletedLessons, &progress.Percentage, &progress.IsComplete,
		&progress.CurrentLessonID,
	)
	if err != nil {
		return nil, err
	}
	return &progress, nil
}

func (s *ProgressService) GetAllUserProgress(ctx context.Context, userID int64) ([]models.ChainProgress, error) {
	rows, err := s.db.Query(ctx, `
		SELECT 
			c.id,
			c.title,
			COUNT(l.id)::int as total_lessons,
			COALESCE(array_length(up.completed_lessons, 1), 0)::int as completed_lessons,
			CASE WHEN COUNT(l.id) > 0 
				THEN (COALESCE(array_length(up.completed_lessons, 1), 0) * 100 / COUNT(l.id))::int 
				ELSE 0 
			END as percentage,
			COALESCE(array_length(up.completed_lessons, 1), 0) >= COUNT(l.id) as is_complete,
			up.current_lesson_id
		FROM chains c
		INNER JOIN user_progress up ON up.chain_id = c.id AND up.user_id = $1
		LEFT JOIN lessons l ON l.chain_id = c.id AND l.is_published = true
		WHERE c.is_published = true
		GROUP BY c.id, up.completed_lessons, up.current_lesson_id
		ORDER BY up.started_at DESC
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var progresses []models.ChainProgress
	for rows.Next() {
		var p models.ChainProgress
		err := rows.Scan(
			&p.ChainID, &p.ChainTitle, &p.TotalLessons,
			&p.CompletedLessons, &p.Percentage, &p.IsComplete,
			&p.CurrentLessonID,
		)
		if err != nil {
			return nil, err
		}
		progresses = append(progresses, p)
	}
	return progresses, rows.Err()
}

func (s *ProgressService) UpdateProgress(ctx context.Context, userID int64, chainID int, lessonID int) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO user_progress (user_id, chain_id, current_lesson_id, completed_lessons)
		VALUES ($1, $2, $3, ARRAY[$3]::INTEGER[])
		ON CONFLICT (user_id, chain_id) DO UPDATE SET
			current_lesson_id = $3,
			completed_lessons = CASE 
				WHEN $3 = ANY(user_progress.completed_lessons) 
				THEN user_progress.completed_lessons
				ELSE array_append(user_progress.completed_lessons, $3)
			END
	`, userID, chainID, lessonID)
	return err
}

func (s *ProgressService) GetOverallStats(ctx context.Context, userID int64) (*models.UserStats, error) {
	var stats models.UserStats

	// Get chain stats
	err := s.db.QueryRow(ctx, `
		SELECT 
			(SELECT COUNT(*) FROM chains WHERE is_published = true)::int as total_chains,
			COUNT(DISTINCT CASE WHEN 
				COALESCE(array_length(up.completed_lessons, 1), 0) >= (
					SELECT COUNT(*) FROM lessons l WHERE l.chain_id = up.chain_id AND l.is_published = true
				)
				THEN up.chain_id END)::int as completed_chains
		FROM user_progress up
		WHERE up.user_id = $1
	`, userID).Scan(&stats.TotalChains, &stats.CompletedChains)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	// Get lesson stats
	err = s.db.QueryRow(ctx, `
		SELECT 
			(SELECT COUNT(*) FROM lessons WHERE is_published = true)::int as total_lessons,
			COALESCE(SUM(array_length(up.completed_lessons, 1)), 0)::int as completed_lessons
		FROM user_progress up
		WHERE up.user_id = $1
	`, userID).Scan(&stats.TotalLessons, &stats.CompletedLessons)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	// Get test stats
	err = s.db.QueryRow(ctx, `
		SELECT 
			(SELECT COUNT(DISTINCT t.id) FROM tests t 
			 JOIN lessons l ON l.id = t.lesson_id AND l.is_published = true)::int as total_tests,
			COUNT(DISTINCT CASE WHEN ta.passed THEN ta.test_id END)::int as passed_tests
		FROM test_attempts ta
		WHERE ta.user_id = $1
	`, userID).Scan(&stats.TotalTests, &stats.PassedTests)
	if err != nil && err != pgx.ErrNoRows {
		return nil, err
	}

	// Get last activity
	var lastActivity *time.Time
	err = s.db.QueryRow(ctx, `
		SELECT last_activity FROM users WHERE id = $1
	`, userID).Scan(&lastActivity)
	if err == nil {
		stats.LastActivityAt = lastActivity
	}

	return &stats, nil
}

func (s *ProgressService) StartChain(ctx context.Context, userID int64, chainID int) error {
	_, err := s.db.Exec(ctx, `
		INSERT INTO user_progress (user_id, chain_id, started_at)
		VALUES ($1, $2, CURRENT_TIMESTAMP)
		ON CONFLICT (user_id, chain_id) DO NOTHING
	`, userID, chainID)
	return err
}
