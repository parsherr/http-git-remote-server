package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/service"
	"github.com/setscript/setscript-v3/internal/util"
)

// BranchHandler handles branch endpoints.
type BranchHandler struct {
	gitService *service.GitService
	repoRepo   *repository.RepoRepo
	userRepo   *repository.UserRepo
}

// NewBranchHandler creates a new BranchHandler.
func NewBranchHandler(gitService *service.GitService, repoRepo *repository.RepoRepo, userRepo *repository.UserRepo) *BranchHandler {
	return &BranchHandler{
		gitService: gitService,
		repoRepo:   repoRepo,
		userRepo:   userRepo,
	}
}

// List handles GET /api/repos/{owner}/{repo}/branches
func (h *BranchHandler) List(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repoName := chi.URLParam(r, "repo")

	// Get default branch from DB
	user, err := h.userRepo.GetByUsername(r.Context(), owner)
	if err != nil {
		util.Error(w, http.StatusNotFound, "user not found")
		return
	}

	repo, err := h.repoRepo.GetByOwnerAndName(r.Context(), user.ID, repoName)
	if err != nil {
		util.Error(w, http.StatusNotFound, "repository not found")
		return
	}

	branches, err := h.gitService.ListBranches(owner, repoName, repo.DefaultBranch)
	if err != nil {
		util.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	util.Success(w, map[string]interface{}{
		"branches": branches,
	})
}
