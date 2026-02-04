package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/luvvano/english-bot/backend/internal/services"
)

type TestHandler struct {
	svc *services.Services
}

func NewTestHandler(svc *services.Services) *TestHandler {
	return &TestHandler{svc: svc}
}

func (h *TestHandler) List(w http.ResponseWriter, r *http.Request) {
	lessonID, err := strconv.Atoi(chi.URLParam(r, "lessonId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lesson ID", err)
		return
	}

	tests, err := h.svc.Tests.ListByLesson(r.Context(), lessonID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list tests", err)
		return
	}

	respondJSON(w, http.StatusOK, tests)
}

func (h *TestHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	test, err := h.svc.Tests.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrTestNotFound) {
			respondError(w, http.StatusNotFound, "Test not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to get test", err)
		return
	}

	respondJSON(w, http.StatusOK, test)
}

func (h *TestHandler) Create(w http.ResponseWriter, r *http.Request) {
	lessonID, err := strconv.Atoi(chi.URLParam(r, "lessonId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lesson ID", err)
		return
	}

	var input services.CreateTestInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Override lesson_id from URL
	input.LessonID = lessonID

	test, err := h.svc.Tests.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, services.ErrLessonNotFound) {
			respondError(w, http.StatusNotFound, "Lesson not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusCreated, test)
}

func (h *TestHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	var input services.UpdateTestInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	test, err := h.svc.Tests.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, services.ErrTestNotFound) {
			respondError(w, http.StatusNotFound, "Test not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusOK, test)
}

func (h *TestHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	if err := h.svc.Tests.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrTestNotFound) {
			respondError(w, http.StatusNotFound, "Test not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to delete test", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// QuestionHandler handles question-related requests
type QuestionHandler struct {
	svc *services.Services
}

func NewQuestionHandler(svc *services.Services) *QuestionHandler {
	return &QuestionHandler{svc: svc}
}

func (h *QuestionHandler) List(w http.ResponseWriter, r *http.Request) {
	testID, err := strconv.Atoi(chi.URLParam(r, "testId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	questions, err := h.svc.Questions.ListByTest(r.Context(), testID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list questions", err)
		return
	}

	respondJSON(w, http.StatusOK, questions)
}

func (h *QuestionHandler) Create(w http.ResponseWriter, r *http.Request) {
	testID, err := strconv.Atoi(chi.URLParam(r, "testId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	var input services.CreateQuestionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Override test_id from URL
	input.TestID = testID

	question, err := h.svc.Questions.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, services.ErrTestNotFound) {
			respondError(w, http.StatusNotFound, "Test not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusCreated, question)
}

func (h *QuestionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid question ID", err)
		return
	}

	var input services.UpdateQuestionInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	question, err := h.svc.Questions.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, services.ErrQuestionNotFound) {
			respondError(w, http.StatusNotFound, "Question not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusOK, question)
}

func (h *QuestionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid question ID", err)
		return
	}

	if err := h.svc.Questions.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrQuestionNotFound) {
			respondError(w, http.StatusNotFound, "Question not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to delete question", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ReorderQuestionsRequest for reordering questions
type ReorderQuestionsRequest struct {
	QuestionIDs []int `json:"question_ids"`
}

func (h *QuestionHandler) Reorder(w http.ResponseWriter, r *http.Request) {
	testID, err := strconv.Atoi(chi.URLParam(r, "testId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid test ID", err)
		return
	}

	var req ReorderQuestionsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	if len(req.QuestionIDs) == 0 {
		respondError(w, http.StatusBadRequest, "question_ids is required", nil)
		return
	}

	if err := h.svc.Questions.ReorderQuestions(r.Context(), testID, req.QuestionIDs); err != nil {
		if errors.Is(err, services.ErrTestNotFound) {
			respondError(w, http.StatusNotFound, "Test not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
