package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/luvvano/english-bot/backend/internal/services"
)

type UserHandler struct {
	svc *services.Services
}

func NewUserHandler(svc *services.Services) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]interface{}{})
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{})
}

type AnalyticsHandler struct {
	svc *services.Services
}

func NewAnalyticsHandler(svc *services.Services) *AnalyticsHandler {
	return &AnalyticsHandler{svc: svc}
}

func (h *AnalyticsHandler) Overview(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"total_users":        0,
		"premium_users":      0,
		"total_chains":       0,
		"total_lessons":      0,
		"active_users_today": 0,
	})
}

func (h *AnalyticsHandler) Users(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]interface{}{})
}

type UploadHandler struct {
	svc *services.Services
}

func NewUploadHandler(svc *services.Services) *UploadHandler {
	return &UploadHandler{svc: svc}
}

func (h *UploadHandler) VideoNote(w http.ResponseWriter, r *http.Request) {
	// TODO: Handle video note upload
	// 1. Parse multipart form
	// 2. Validate file (must be video, max size)
	// 3. Upload to S3 or local storage
	// 4. Return URL
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": "TODO"})
}
