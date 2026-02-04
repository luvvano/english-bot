package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/luvvano/english-bot/backend/internal/services"
)

type AuthHandler struct {
	svc *services.Services
}

func NewAuthHandler(svc *services.Services) *AuthHandler {
	return &AuthHandler{svc: svc}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token string               `json:"token"`
	Admin *services.AdminClaims `json:"admin"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	token, admin, err := h.svc.Admins.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if errors.Is(err, services.ErrInvalidCredentials) {
			respondError(w, http.StatusUnauthorized, "Invalid email or password", err)
			return
		}
		if errors.Is(err, services.ErrAdminInactive) {
			respondError(w, http.StatusForbidden, "Account is inactive", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Login failed", err)
		return
	}

	respondJSON(w, http.StatusOK, LoginResponse{
		Token: token,
		Admin: &services.AdminClaims{
			AdminID: admin.ID,
			Email:   admin.Email,
			Role:    admin.Role,
		},
	})
}

type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request body", err)
		return
	}

	admin, err := h.svc.Admins.Register(r.Context(), req.Email, req.Password, req.Name)
	if err != nil {
		if errors.Is(err, services.ErrEmailExists) {
			respondError(w, http.StatusConflict, "Email already registered", err)
			return
		}
		respondError(w, http.StatusBadRequest, err.Error(), err)
		return
	}

	respondJSON(w, http.StatusCreated, admin)
}

// Admin context key
type contextKey string

const AdminContextKey contextKey = "admin"

func (h *AuthHandler) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Get token from Authorization header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			respondError(w, http.StatusUnauthorized, "Missing authorization header", nil)
			return
		}

		// Extract Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			respondError(w, http.StatusUnauthorized, "Invalid authorization header format", nil)
			return
		}
		tokenString := parts[1]

		// Validate token
		claims, err := h.svc.Admins.ValidateToken(tokenString)
		if err != nil {
			respondError(w, http.StatusUnauthorized, "Invalid or expired token", err)
			return
		}

		// Add claims to context
		ctx := context.WithValue(r.Context(), AdminContextKey, claims)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// GetAdminFromContext retrieves admin claims from context
func GetAdminFromContext(ctx context.Context) (*services.AdminClaims, bool) {
	claims, ok := ctx.Value(AdminContextKey).(*services.AdminClaims)
	return claims, ok
}

// Me returns the current authenticated admin info
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := GetAdminFromContext(r.Context())
	if !ok {
		respondError(w, http.StatusUnauthorized, "Not authenticated", nil)
		return
	}

	admin, err := h.svc.Admins.GetByID(r.Context(), claims.AdminID)
	if err != nil {
		if errors.Is(err, services.ErrAdminNotFound) {
			respondError(w, http.StatusNotFound, "Admin not found", err)
			return
		}
		respondError(w, http.StatusInternalServerError, "Failed to get admin", err)
		return
	}

	respondJSON(w, http.StatusOK, admin)
}
