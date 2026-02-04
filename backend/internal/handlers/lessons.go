package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/luvvano/english-bot/backend/internal/services"
)

type LessonHandler struct {
	svc *services.Services
}

func NewLessonHandler(svc *services.Services) *LessonHandler {
	return &LessonHandler{svc: svc}
}

func (h *LessonHandler) List(w http.ResponseWriter, r *http.Request) {
	chainID, err := strconv.Atoi(chi.URLParam(r, "chainId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid chain ID", err)
		return
	}

	lessons, err := h.svc.Lessons.ListByChain(r.Context(), chainID)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list lessons", err)
		return
	}

	respondJSON(w, http.StatusOK, lessons)
}

func (h *LessonHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lesson ID", err)
		return
	}

	lesson, err := h.svc.Lessons.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrLessonNotFound) {
			respondError(w, http.StatusNotFound, "Lesson not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to get lesson", err)
		return
	}

	respondJSON(w, http.StatusOK, lesson)
}

func (h *LessonHandler) Create(w http.ResponseWriter, r *http.Request) {
	chainID, err := strconv.Atoi(chi.URLParam(r, "chainId"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid chain ID", err)
		return
	}

	var input services.CreateLessonInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	// Override chain_id from URL
	input.ChainID = chainID

	lesson, err := h.svc.Lessons.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, services.ErrChainNotFound) {
			respondError(w, http.StatusNotFound, "Chain not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusCreated, lesson)
}

func (h *LessonHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lesson ID", err)
		return
	}

	var input services.UpdateLessonInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	lesson, err := h.svc.Lessons.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, services.ErrLessonNotFound) {
			respondError(w, http.StatusNotFound, "Lesson not found", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusOK, lesson)
}

func (h *LessonHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid lesson ID", err)
		return
	}

	if err := h.svc.Lessons.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrLessonNotFound) {
			respondError(w, http.StatusNotFound, "Lesson not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to delete lesson", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
