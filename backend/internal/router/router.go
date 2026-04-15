package router

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/setscript/setscript-v3/internal/config"
	"github.com/setscript/setscript-v3/internal/handler"
	"github.com/setscript/setscript-v3/internal/middleware"
)

// Handlers holds all handler instances for route registration.
type Handlers struct {
	Auth    *handler.AuthHandler
	User    *handler.UserHandler
	Repo    *handler.RepoHandler
	GitHTTP *handler.GitHTTPHandler
	File    *handler.FileHandler
	Commit  *handler.CommitHandler
	Branch  *handler.BranchHandler
	Star    *handler.StarHandler
}

// New creates and configures the chi router with all routes.
func New(cfg *config.Config, h *Handlers) chi.Router {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.CORS(cfg.CORSOrigin))
	r.Use(chiMiddleware.Recoverer)

	// Health check
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API routes
	r.Route("/api", func(r chi.Router) {
		// Auth routes (public)
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", h.Auth.Register)
			r.Post("/login", h.Auth.Login)
		})

		// User routes
		r.Route("/users", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(middleware.OptionalAuth(cfg.JWTSecret))
				r.Get("/{username}", h.User.GetProfile)
				r.Get("/{username}/repos", h.Repo.ListByUser)
			})
		})

		// Repo routes
		r.Route("/repos", func(r chi.Router) {
			// Create repo (auth required)
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired(cfg.JWTSecret))
				r.Post("/", h.Repo.Create)
			})

			// Repo detail + sub-resources (optional auth)
			r.Group(func(r chi.Router) {
				r.Use(middleware.OptionalAuth(cfg.JWTSecret))
				r.Get("/{owner}/{repo}", h.Repo.Get)

				// File browser
				r.Get("/{owner}/{repo}/tree/{ref}/*", h.File.GetTree)
				r.Get("/{owner}/{repo}/blob/{ref}/*", h.File.GetBlob)
				r.Get("/{owner}/{repo}/raw/{ref}/*", h.File.GetRaw)

				// Commits
				r.Get("/{owner}/{repo}/commits/{ref}", h.Commit.GetLog)
				r.Get("/{owner}/{repo}/commits/{ref}/sha/{sha}", h.Commit.GetDetail)

				// Branches
				r.Get("/{owner}/{repo}/branches", h.Branch.List)

				// Stars (check + count)
				r.Get("/{owner}/{repo}/star", h.Star.IsStarred)
				r.Get("/{owner}/{repo}/stargazers", h.Star.GetStarCount)
			})

			// Delete repo + star actions (auth required)
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired(cfg.JWTSecret))
				r.Delete("/{owner}/{repo}", h.Repo.Delete)
				r.Put("/{owner}/{repo}/star", h.Star.Star)
				r.Delete("/{owner}/{repo}/star", h.Star.Unstar)
			})
		})
	})

	// Git HTTP Smart Protocol routes (mounted at root, NOT under /api)
	if h.GitHTTP != nil {
		r.Get("/{owner}/{repo}.git/info/refs", h.GitHTTP.InfoRefs)
		r.Post("/{owner}/{repo}.git/git-upload-pack", h.GitHTTP.UploadPack)
		r.Post("/{owner}/{repo}.git/git-receive-pack", h.GitHTTP.ReceivePack)
	}

	return r
}
