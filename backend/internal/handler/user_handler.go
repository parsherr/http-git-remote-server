package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/setscript/setscript-v3/internal/middleware"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/util"
)

// UserHandler handles user endpoints.
type UserHandler struct {
	userRepo *repository.UserRepo
}

// NewUserHandler creates a new UserHandler.
func NewUserHandler(userRepo *repository.UserRepo) *UserHandler {
	return &UserHandler{userRepo: userRepo}
}

// GetProfile handles GET /api/users/{username}.
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")

	user, err := h.userRepo.GetByUsername(r.Context(), username)
	if err != nil {
		util.Error(w, http.StatusNotFound, "user not found")
		return
	}

	// Don't return email to non-owners
	currentUser := middleware.GetUsername(r.Context())
	email := ""
	if currentUser == username {
		email = user.Email
	}

	util.Success(w, map[string]interface{}{
		"id":         user.ID,
		"username":   user.Username,
		"email":      email,
		"full_name":  user.FullName,
		"bio":        user.Bio,
		"avatar_url": user.AvatarURL,
		"location":   user.Location,
		"website":    user.Website,
		"created_at": user.CreatedAt,
	})
}
