package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/setscript/setscript-v3/internal/config"
	"github.com/setscript/setscript-v3/internal/database"
	"github.com/setscript/setscript-v3/internal/gitops"
	"github.com/setscript/setscript-v3/internal/handler"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/router"
	"github.com/setscript/setscript-v3/internal/service"
)

func main() {
	migrateOnly := flag.Bool("migrate", false, "Run migrations and exit")
	flag.Parse()

	// Load .env file
	godotenv.Load()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	ctx := context.Background()

	// Connect to database
	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer pool.Close()

	// Run migrations
	migrationsDir := filepath.Join(".", "migrations")
	if err := database.Migrate(ctx, pool, migrationsDir); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	if *migrateOnly {
		log.Println("Migrations completed successfully")
		return
	}

	// Ensure storage directory exists
	if err := os.MkdirAll(cfg.StoragePath, 0755); err != nil {
		log.Fatalf("Failed to create storage directory: %v", err)
	}

	// Initialize repositories (DB layer)
	userRepo := repository.NewUserRepo(pool)
	repoRepo := repository.NewRepoRepo(pool)
	starRepo := repository.NewStarRepo(pool)

	// Determine base URL for clone URLs
	baseURL := fmt.Sprintf("http://localhost:%s", cfg.Port)

	// Initialize git server (smart HTTP protocol)
	gitServer := gitops.NewGitServer(cfg.StoragePath)

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	repoService := service.NewRepoService(repoRepo, userRepo, starRepo, cfg.StoragePath, baseURL)
	gitService := service.NewGitService(cfg.StoragePath)

	// Initialize handlers
	handlers := &router.Handlers{
		Auth:    handler.NewAuthHandler(authService),
		User:    handler.NewUserHandler(userRepo),
		Repo:    handler.NewRepoHandler(repoService),
		GitHTTP: handler.NewGitHTTPHandler(gitServer, userRepo, repoRepo, cfg.JWTSecret, cfg.StoragePath),
		File:    handler.NewFileHandler(gitService),
		Commit:  handler.NewCommitHandler(gitService),
		Branch:  handler.NewBranchHandler(gitService, repoRepo, userRepo),
		Star:    handler.NewStarHandler(starRepo, userRepo, repoRepo),
	}

	// Setup router
	r := router.New(cfg, handlers)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      r,
		ReadTimeout:  5 * time.Minute,  // Long timeout for git pack operations
		WriteTimeout: 10 * time.Minute, // Long timeout for git pack responses
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh

		log.Println("Shutting down server...")
		shutdownCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Fatalf("Server shutdown failed: %v", err)
		}
	}()

	log.Printf("SetScript server starting on %s", addr)
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatalf("Server failed: %v", err)
	}
	log.Println("Server stopped")
}
