package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Morgrace/notepad-backend-with-golang/internal/config"
	"github.com/Morgrace/notepad-backend-with-golang/internal/database"
	"github.com/Morgrace/notepad-backend-with-golang/internal/handlers"
	mw "github.com/Morgrace/notepad-backend-with-golang/internal/middleware"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {

	// Load configuration
	cfg := config.Load()

	if cfg.DatabaseURL == "" {
		log.Fatal("DATABASE_URL is required")
	}
	if cfg.JWTSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	// Connect to database
	if err := database.Connect(cfg.DatabaseURL); err != nil {
		log.Fatal("Database connection failed:", err)
	}
	defer database.Close()

	// Run migrations
	if err := database.Migrate(); err != nil {
		log.Fatal("Database migration failed:", err)
	}

	authHandler := &handlers.AuthHandler{JWTSecret: cfg.JWTSecret}

	// Initialize router
	r := chi.NewRouter()

	// Middleware
	r.Use(mw.RequestLogger)     // logs all requests
	r.Use(middleware.Recoverer) // recovers from panics
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(mw.RateLimit(cfg.RateLimitPerMin))

	// CORS configuration
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.AllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	// Health check endpoint
	r.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":ok", "message":"Server is running"}`))
	})
	// API routes will go here
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		//Protected routes
		r.Group(func(r chi.Router) {
			r.Use(mw.AuthMiddleware(cfg.JWTSecret))

			// Test protected endpoint
			r.Get("/me", func(w http.ResponseWriter, r *http.Request) {
				user := mw.GetUserFromContext(r)
				w.Header().Set("Content-Type", "application/json")
				w.Write([]byte(fmt.Sprintf(`{"user_id":%d, "email":"%s"}`, user.UserID, user.Email)))
			})

			r.Route("/notes", func(r chi.Router) {
				r.Post("/", handlers.CreateNote)
				r.Get("/", handlers.GetNotes)
				r.Get("/{id}", handlers.GetNote)
				r.Put("/{id}", handlers.UpdateNote)
				r.Delete("/{id}", handlers.DeleteNote)
			})
		})
	})

	addr := fmt.Sprintf(":%s", cfg.Port)
	// Create HTTP server with timeouts
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Server run context
	serverCtx, serverStopCtx := context.WithCancel(context.Background())

	// Listen for syscall signals for graceful shutdown
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		<-sig

		// Shutdown signal received
		log.Println("Shutdown signal received, starting graceful shutdown...")

		shutdownCtx, cancel := context.WithTimeout(serverCtx, time.Duration(cfg.ShutdownTimeout)*time.Second)
		defer cancel()

		go func() {
			<-shutdownCtx.Done()
			if shutdownCtx.Err() == context.DeadlineExceeded {
				log.Fatal("Graceful shutdown timed out... forcing exit.")
			}
		}()

		// Trigger graceful shutdown
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatal("Server shutdown failed:", err)
		}
		serverStopCtx()
	}()

	log.Printf("Server starting on port %s in %s mode\n", cfg.Port, cfg.Environment)

	// TODO SERVER TLS IN PROD
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatalln("Server failed to start:", err)
	}

	<-serverCtx.Done()
	log.Println("Server stopped gracefully")
}
