package handler

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/gitops"
	"github.com/setscript/setscript-v3/internal/middleware"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/util"
	"golang.org/x/crypto/bcrypt"
)

// GitHTTPHandler handles Git HTTP smart protocol endpoints.
type GitHTTPHandler struct {
	gitServer   *gitops.GitServer
	userRepo    *repository.UserRepo
	repoRepo    *repository.RepoRepo
	jwtSecret   string
	storagePath string
}

// NewGitHTTPHandler creates a new GitHTTPHandler.
func NewGitHTTPHandler(gitServer *gitops.GitServer, userRepo *repository.UserRepo, repoRepo *repository.RepoRepo, jwtSecret, storagePath string) *GitHTTPHandler {
	return &GitHTTPHandler{
		gitServer:   gitServer,
		userRepo:    userRepo,
		repoRepo:    repoRepo,
		jwtSecret:   jwtSecret,
		storagePath: storagePath,
	}
}

// InfoRefs handles GET /{owner}/{repo}.git/info/refs?service=...
func (h *GitHTTPHandler) InfoRefs(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	serviceName := r.URL.Query().Get("service")

	if serviceName != "git-upload-pack" && serviceName != "git-receive-pack" {
		http.Error(w, "Invalid service", http.StatusBadRequest)
		return
	}

	// Validate repo exists
	if err := h.validateAccess(r, owner, repo, serviceName); err != nil {
		if strings.Contains(err.Error(), "auth") {
			w.Header().Set("WWW-Authenticate", `Basic realm="SetScript"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		} else {
			http.Error(w, "Not Found", http.StatusNotFound)
		}
		return
	}

	repoPath := fmt.Sprintf("/%s/%s.git", owner, repo)

	var data []byte
	var err error

	switch serviceName {
	case "git-upload-pack":
		data, err = h.gitServer.AdvertiseUploadPack(r.Context(), repoPath)
	case "git-receive-pack":
		data, err = h.gitServer.AdvertiseReceivePack(r.Context(), repoPath)
	}

	if err != nil {
		log.Printf("Error advertising refs for %s/%s: %v", owner, repo, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", fmt.Sprintf("application/x-%s-advertisement", serviceName))
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Pragma", "no-cache")
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}

// UploadPack handles POST /{owner}/{repo}.git/git-upload-pack
func (h *GitHTTPHandler) UploadPack(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")

	if err := h.validateAccess(r, owner, repo, "git-upload-pack"); err != nil {
		if strings.Contains(err.Error(), "auth") {
			w.Header().Set("WWW-Authenticate", `Basic realm="SetScript"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
		} else {
			http.Error(w, "Not Found", http.StatusNotFound)
		}
		return
	}

	repoPath := fmt.Sprintf("/%s/%s.git", owner, repo)

	w.Header().Set("Content-Type", "application/x-git-upload-pack-result")
	w.Header().Set("Cache-Control", "no-cache")

	if err := h.gitServer.HandleUploadPack(r.Context(), repoPath, r.Body, w); err != nil {
		log.Printf("Error in upload-pack for %s/%s: %v", owner, repo, err)
		return
	}
}

// ReceivePack handles POST /{owner}/{repo}.git/git-receive-pack
func (h *GitHTTPHandler) ReceivePack(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")

	// receive-pack always requires auth
	if err := h.validateAccess(r, owner, repo, "git-receive-pack"); err != nil {
		w.Header().Set("WWW-Authenticate", `Basic realm="SetScript"`)
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	repoPath := fmt.Sprintf("/%s/%s.git", owner, repo)

	w.Header().Set("Content-Type", "application/x-git-receive-pack-result")
	w.Header().Set("Cache-Control", "no-cache")

	if err := h.gitServer.HandleReceivePack(r.Context(), repoPath, r.Body, w); err != nil {
		log.Printf("Error in receive-pack for %s/%s: %v", owner, repo, err)
		return
	}
}

// validateAccess checks if the request has proper access to the repository.
func (h *GitHTTPHandler) validateAccess(r *http.Request, owner, repoName, serviceName string) error {
	// Find the repo owner
	user, err := h.userRepo.GetByUsername(r.Context(), owner)
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Find the repository
	repo, err := h.repoRepo.GetByOwnerAndName(r.Context(), user.ID, repoName)
	if err != nil {
		return fmt.Errorf("repo not found")
	}

	// receive-pack (push) always requires auth
	if serviceName == "git-receive-pack" {
		authUserID, err := h.authenticateBasicAuth(r)
		if err != nil {
			return fmt.Errorf("auth required: %w", err)
		}
		// Only the owner can push
		if authUserID != repo.OwnerID {
			return fmt.Errorf("auth: permission denied")
		}
		return nil
	}

	// upload-pack (clone/fetch) — public repos: no auth; private repos: auth required
	if repo.IsPrivate {
		authUserID, err := h.authenticateBasicAuth(r)
		if err != nil {
			return fmt.Errorf("auth required: %w", err)
		}
		if authUserID != repo.OwnerID {
			return fmt.Errorf("auth: permission denied")
		}
	}

	return nil
}

// authenticateBasicAuth extracts and validates HTTP Basic Auth credentials.
// Supports both JWT token and raw user password.
func (h *GitHTTPHandler) authenticateBasicAuth(r *http.Request) (string, error) {
	username, password, ok := r.BasicAuth()
	if !ok || username == "" || password == "" {
		return "", fmt.Errorf("basic auth required")
	}

	// Look up user to get ID and hashed password
	user, err := h.userRepo.GetByUsername(r.Context(), username)
	if err != nil {
		return "", fmt.Errorf("user not found")
	}

	// First try to parse the password as a JWT token
	claims, err := util.ParseToken(password, h.jwtSecret)
	if err == nil {
		if claims.Username == username && claims.UserID == user.ID {
			return user.ID, nil
		}
	}

	// If JWT parsing fails, verify as a raw user password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", fmt.Errorf("invalid credentials")
	}

	return user.ID, nil
}

// GetOwnerFromContext is a helper used by other parts to extract owner from JWT context.
func GetOwnerFromContext(r *http.Request) string {
	return middleware.GetUsername(r.Context())
}
