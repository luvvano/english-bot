package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/luvvano/english-bot/backend/internal/services"
)

type LessonHandler struct {
	svc *services.Services
}

func NewLessonHandler(svc *services.Services) *LessonHandler {
	return &LessonHandler{svc: svc}
}

func (h *LessonHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]interface{}{})
}

func (h *LessonHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

func (h *LessonHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

func (h *LessonHandler) Update(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func (h *LessonHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}
