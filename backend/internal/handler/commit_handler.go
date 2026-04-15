package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/service"
	"github.com/setscript/setscript-v3/internal/util"
)

// CommitHandler handles commit endpoints.
type CommitHandler struct {
	gitService *service.GitService
}

// NewCommitHandler creates a new CommitHandler.
func NewCommitHandler(gitService *service.GitService) *CommitHandler {
	return &CommitHandler{gitService: gitService}
}

// GetLog handles GET /api/repos/{owner}/{repo}/commits/{ref}
func (h *CommitHandler) GetLog(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	ref := chi.URLParam(r, "ref")

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 30
	}

	commits, total, err := h.gitService.CommitLog(owner, repo, ref, page, limit)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") {
			util.Error(w, http.StatusNotFound, msg)
		} else {
			util.Error(w, http.StatusInternalServerError, msg)
		}
		return
	}

	util.Paginated(w, commits, total, page, limit)
}

// GetDetail handles GET /api/repos/{owner}/{repo}/commits/{ref}/sha/{sha}
func (h *CommitHandler) GetDetail(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	sha := chi.URLParam(r, "sha")

	detail, err := h.gitService.CommitDetail(owner, repo, sha)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") {
			util.Error(w, http.StatusNotFound, msg)
		} else {
			util.Error(w, http.StatusInternalServerError, msg)
		}
		return
	}

	util.Success(w, detail)
}
