package handlers

import (
	"encoding/json"
	"errors"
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
	// Parse query parameters
	filters := services.ChainFilters{
		Difficulty: r.URL.Query().Get("difficulty"),
		Search:     r.URL.Query().Get("search"),
	}

	// Parse pagination
	if limit := r.URL.Query().Get("limit"); limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			filters.Limit = l
		}
	}
	if offset := r.URL.Query().Get("offset"); offset != "" {
		if o, err := strconv.Atoi(offset); err == nil {
			filters.Offset = o
		}
	}

	// Parse boolean filters
	if isPublished := r.URL.Query().Get("is_published"); isPublished != "" {
		val := isPublished == "true"
		filters.IsPublished = &val
	}
	if isPremium := r.URL.Query().Get("is_premium"); isPremium != "" {
		val := isPremium == "true"
		filters.IsPremium = &val
	}

	result, err := h.svc.Chains.List(r.Context(), filters)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to list chains", err)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *ChainHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid chain ID", err)
		return
	}

	chain, err := h.svc.Chains.Get(r.Context(), id)
	if err != nil {
		if errors.Is(err, services.ErrChainNotFound) {
			respondError(w, http.StatusNotFound, "Chain not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to get chain", err)
		return
	}

	respondJSON(w, http.StatusOK, chain)
}

func (h *ChainHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input services.CreateChainInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	chain, err := h.svc.Chains.Create(r.Context(), input)
	if err != nil {
		if errors.Is(err, services.ErrSlugExists) {
			respondError(w, http.StatusConflict, "Chain with this slug already exists", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusCreated, chain)
}

func (h *ChainHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid chain ID", err)
		return
	}

	var input services.UpdateChainInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	chain, err := h.svc.Chains.Update(r.Context(), id, input)
	if err != nil {
		if errors.Is(err, services.ErrChainNotFound) {
			respondError(w, http.StatusNotFound, "Chain not found", err)
			return
		}
		if errors.Is(err, services.ErrSlugExists) {
			respondError(w, http.StatusConflict, "Chain with this slug already exists", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusOK, chain)
}

func (h *ChainHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		respondError(w, http.StatusBadRequest, "Invalid chain ID", err)
		return
	}

	if err := h.svc.Chains.Delete(r.Context(), id); err != nil {
		if errors.Is(err, services.ErrChainNotFound) {
			respondError(w, http.StatusNotFound, "Chain not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to delete chain", err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
