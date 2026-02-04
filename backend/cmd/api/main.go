package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	"github.com/luvvano/english-bot/backend/internal/handlers"
	"github.com/luvvano/english-bot/backend/internal/services"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	db, err := services.NewDB(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Initialize services
	svc := services.NewServices(db)

	// Initialize handlers
	h := handlers.NewHandlers(svc)

	// Setup router
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))

	// CORS
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		// Public routes
		r.Post("/auth/login", h.Auth.Login)
		r.Post("/auth/register", h.Auth.Register)

		// Protected admin routes
		r.Group(func(r chi.Router) {
			r.Use(h.Auth.Middleware)

			// Auth
			r.Get("/auth/me", h.Auth.Me)

			// Chains
			r.Get("/chains", h.Chains.List)
			r.Post("/chains", h.Chains.Create)
			r.Get("/chains/{id}", h.Chains.Get)
			r.Put("/chains/{id}", h.Chains.Update)
			r.Delete("/chains/{id}", h.Chains.Delete)

			// Lessons
			r.Get("/chains/{chainId}/lessons", h.Lessons.List)
			r.Post("/chains/{chainId}/lessons", h.Lessons.Create)
			r.Get("/lessons/{id}", h.Lessons.Get)
			r.Put("/lessons/{id}", h.Lessons.Update)
			r.Delete("/lessons/{id}", h.Lessons.Delete)

			// Tests
			r.Get("/lessons/{lessonId}/tests", h.Tests.List)
			r.Post("/lessons/{lessonId}/tests", h.Tests.Create)
			r.Get("/tests/{id}", h.Tests.Get)
			r.Put("/tests/{id}", h.Tests.Update)
			r.Delete("/tests/{id}", h.Tests.Delete)

			// Questions
			r.Get("/tests/{testId}/questions", h.Questions.List)
			r.Post("/tests/{testId}/questions", h.Questions.Create)
			r.Put("/tests/{testId}/questions/reorder", h.Questions.Reorder)
			r.Put("/questions/{id}", h.Questions.Update)
			r.Delete("/questions/{id}", h.Questions.Delete)

			// Users
			r.Get("/users", h.Users.List)
			r.Get("/users/{id}", h.Users.Get)

			// Analytics
			r.Get("/analytics/overview", h.Analytics.Overview)
			r.Get("/analytics/users", h.Analytics.Users)

			// File upload
			r.Post("/upload/video-note", h.Upload.VideoNote)
		})
	})

	// Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}
