package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/luvvano/english-bot/backend/internal/services"
)

type ChainHandler struct {
	svc *services.Services
}

func NewChainHandler(svc *services.Services) *ChainHandler {
	return &ChainHandler{svc: svc}
}

func (h *ChainHandler) List(w http.ResponseWriter, r *http.Request) {
	// TODO: Get chains from DB
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode([]interface{}{})
}

func (h *ChainHandler) Create(w http.ResponseWriter, r *http.Request) {
	// TODO: Create chain
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"status": "created"})
}

func (h *ChainHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	// TODO: Get chain by ID
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"id": id})
}

func (h *ChainHandler) Update(w http.ResponseWriter, r *http.Request) {
	// TODO: Update chain
	json.NewEncoder(w).Encode(map[string]string{"status": "updated"})
}

func (h *ChainHandler) Delete(w http.ResponseWriter, r *http.Request) {
	// TODO: Delete chain
	w.WriteHeader(http.StatusNoContent)
}
