package handler

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/service"
	"github.com/setscript/setscript-v3/internal/util"
)

// FileHandler handles file browser endpoints.
type FileHandler struct {
	gitService *service.GitService
}

// NewFileHandler creates a new FileHandler.
func NewFileHandler(gitService *service.GitService) *FileHandler {
	return &FileHandler{gitService: gitService}
}

// GetTree handles GET /api/repos/{owner}/{repo}/tree/{ref}/*
func (h *FileHandler) GetTree(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	ref := chi.URLParam(r, "ref")
	path := chi.URLParam(r, "*")

	entries, err := h.gitService.ListTree(owner, repo, ref, path)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") {
			util.Error(w, http.StatusNotFound, msg)
		} else {
			util.Error(w, http.StatusInternalServerError, msg)
		}
		return
	}

	util.Success(w, map[string]interface{}{
		"entries": entries,
	})
}

// GetBlob handles GET /api/repos/{owner}/{repo}/blob/{ref}/*
func (h *FileHandler) GetBlob(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	ref := chi.URLParam(r, "ref")
	path := chi.URLParam(r, "*")

	blob, err := h.gitService.GetBlob(owner, repo, ref, path)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") {
			util.Error(w, http.StatusNotFound, msg)
		} else {
			util.Error(w, http.StatusInternalServerError, msg)
		}
		return
	}

	util.Success(w, blob)
}

// GetRaw handles GET /api/repos/{owner}/{repo}/raw/{ref}/*
func (h *FileHandler) GetRaw(w http.ResponseWriter, r *http.Request) {
	owner := chi.URLParam(r, "owner")
	repo := chi.URLParam(r, "repo")
	ref := chi.URLParam(r, "ref")
	path := chi.URLParam(r, "*")

	reader, mimeType, size, err := h.gitService.GetRawBlob(owner, repo, ref, path)
	if err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", fmt.Sprintf("%d", size))
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)

	// Stream the file
	buf := make([]byte, 32*1024)
	for {
		n, err := reader.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
		}
		if err != nil {
			break
		}
	}
}
