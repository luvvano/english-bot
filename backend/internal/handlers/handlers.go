package handlers

import (
	"github.com/luvvano/english-bot/backend/internal/services"
)

// Handlers holds all handler instances
type Handlers struct {
	Auth      *AuthHandler
	Chains    *ChainHandler
	Lessons   *LessonHandler
	Tests     *TestHandler
	Questions *QuestionHandler
	Users     *UserHandler
	Analytics *AnalyticsHandler
	Upload    *UploadHandler
}

func NewHandlers(svc *services.Services) *Handlers {
	return &Handlers{
		Auth:      NewAuthHandler(svc),
		Chains:    NewChainHandler(svc),
		Lessons:   NewLessonHandler(svc),
		Tests:     NewTestHandler(svc),
		Questions: NewQuestionHandler(svc),
		Users:     NewUserHandler(svc),
		Analytics: NewAnalyticsHandler(svc),
		Upload:    NewUploadHandler(svc),
	}
}
