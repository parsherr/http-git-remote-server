package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/middleware"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/util"
)

// StarHandler handles star endpoints.
type StarHandler struct {
	starRepo *repository.StarRepo
	userRepo *repository.UserRepo
	repoRepo *repository.RepoRepo
}

// NewStarHandler creates a new StarHandler.
func NewStarHandler(starRepo *repository.StarRepo, userRepo *repository.UserRepo, repoRepo *repository.RepoRepo) *StarHandler {
	return &StarHandler{
		starRepo: starRepo,
		userRepo: userRepo,
		repoRepo: repoRepo,
	}
}

// Star handles PUT /api/repos/{owner}/{repo}/star
func (h *StarHandler) Star(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		util.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	repoID, err := h.resolveRepoID(r)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	if err := h.starRepo.Star(r.Context(), userID, repoID); err != nil {
		util.Error(w, http.StatusInternalServerError, "failed to star")
		return
	}

	util.NoContent(w)
}

// Unstar handles DELETE /api/repos/{owner}/{repo}/star
func (h *StarHandler) Unstar(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		util.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	repoID, err := h.resolveRepoID(r)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	if err := h.starRepo.Unstar(r.Context(), userID, repoID); err != nil {
		util.Error(w, http.StatusInternalServerError, "failed to unstar")
		return
	}

	util.NoContent(w)
}

// IsStarred handles GET /api/repos/{owner}/{repo}/star
func (h *StarHandler) IsStarred(w http.ResponseWriter, r *http.Request) {
	userID := middleware.GetUserID(r.Context())
	if userID == "" {
		util.Success(w, map[string]bool{"starred": false})
		return
	}

	repoID, err := h.resolveRepoID(r)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	starred, err := h.starRepo.IsStarred(r.Context(), userID, repoID)
	if err != nil {
		util.Error(w, http.StatusInternalServerError, "failed to check star")
		return
	}

	util.Success(w, map[string]bool{"starred": starred})
}

// GetStarCount handles GET /api/repos/{owner}/{repo}/stargazers
func (h *StarHandler) GetStarCount(w http.ResponseWriter, r *http.Request) {
	repoID, err := h.resolveRepoID(r)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	count, err := h.starRepo.Count(r.Context(), repoID)
	if err != nil {
		util.Error(w, http.StatusInternalServerError, "failed to count stars")
		return
	}

	util.Success(w, map[string]int{"count": count})
}

func (h *StarHandler) resolveRepoID(r *http.Request) (string, error) {
	owner := chi.URLParam(r, "owner")
	repoName := chi.URLParam(r, "repo")

	user, err := h.userRepo.GetByUsername(r.Context(), owner)
	if err != nil {
		return "", err
	}

	repo, err := h.repoRepo.GetByOwnerAndName(r.Context(), user.ID, repoName)
	if err != nil {
		return "", err
	}

	return repo.ID, nil
}
