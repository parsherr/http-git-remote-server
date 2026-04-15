package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/middleware"
	"github.com/setscript/setscript-v3/internal/models"
	"github.com/setscript/setscript-v3/internal/service"
	"github.com/setscript/setscript-v3/internal/util"
)

// RepoHandler handles repository endpoints.
type RepoHandler struct {
	repoService *service.RepoService
}

// NewRepoHandler creates a new RepoHandler.
func NewRepoHandler(repoService *service.RepoService) *RepoHandler {
	return &RepoHandler{repoService: repoService}
}

// Create handles POST /api/repos.
func (h *RepoHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		util.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req models.CreateRepoRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Name = strings.ToLower(strings.TrimSpace(req.Name))
	req.Description = strings.TrimSpace(req.Description)

	resp, err := h.repoService.Create(r.Context(), userID, req)
	if err != nil {
		msg := err.Error()
		status := http.StatusInternalServerError
		if strings.Contains(msg, "already taken") {
			status = http.StatusConflict
		} else if strings.Contains(msg, "invalid") {
			status = http.StatusBadRequest
		}
		util.Error(w, status, msg)
		return
	}

	util.Created(w, resp)
}

// Get handles GET /api/repos/{owner}/{repo}.
func (h *RepoHandler) Get(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")

	result, err := h.repoService.GetByOwnerAndName(r.Context(), owner, repo)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	// Check access for private repos
	if result.IsPrivate {
		currentUser := middleware.GetUserID(r.Context())
		if currentUser != result.OwnerID {
			util.Error(w, http.StatusNotFound, "repository not found")
			return
		}
	}

	util.Success(w, result)
}

// Delete handles DELETE /api/repos/{owner}/{repo}.
func (h *RepoHandler) Delete(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	username := middleware.GetUsername(r.Context())
	if userID == "" {
		util.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")

	// Only the owner can delete
	if owner != username {
		util.Error(w, http.StatusForbidden, "permission denied")
		return
	}

	if err := h.repoService.Delete(r.Context(), userID, username, repo); err != nil {
		msg := err.Error()
		status := http.StatusInternalServerError
		if strings.Contains(msg, "not found") {
			status = http.StatusNotFound
		} else if strings.Contains(msg, "permission") {
			status = http.StatusForbidden
		}
		util.Error(w, status, msg)
		return
	}

	util.NoContent(w)
}

// ListByUser handles GET /api/users/{username}/repos.
func (h *RepoHandler) ListByUser(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	// Show private repos only if the authenticated user is the owner
	currentUser := middleware.GetUsername(r.Context())
	includePrivate := currentUser == username

	repos, total, err := h.repoService.ListByOwner(r.Context(), username, includePrivate, page, limit)
	if err != nil {
		util.Error(w, http.StatusNotFound, "user not found")
		return
	}

	util.Paginated(w, repos, total, page, limit)
}
