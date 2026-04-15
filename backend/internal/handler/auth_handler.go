package handler

import (
	"net/http"
	"strings"

	"github.com/setscript/setscript-v3/internal/models"
	"github.com/setscript/setscript-v3/internal/service"
	"github.com/setscript/setscript-v3/internal/util"
)

// AuthHandler handles authentication endpoints.
type AuthHandler struct {
	authService *service.AuthService
}

// NewAuthHandler creates a new AuthHandler.
func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

// Register handles POST /api/auth/register.
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Username = strings.ToLower(strings.TrimSpace(req.Username))
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.FullName = strings.TrimSpace(req.FullName)

	resp, err := h.authService.Register(r.Context(), req)
	if err != nil {
		status := http.StatusInternalServerError
		msg := err.Error()

		if strings.Contains(msg, "already taken") || strings.Contains(msg, "already registered") {
			status = http.StatusConflict
		} else if strings.Contains(msg, "invalid") {
			status = http.StatusBadRequest
		}

		util.Error(w, status, msg)
		return
	}

	util.Created(w, resp)
}

// Login handles POST /api/auth/login.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := util.DecodeJSON(r, &req); err != nil {
		util.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	req.Login = strings.TrimSpace(req.Login)

	resp, err := h.authService.Login(r.Context(), req)
	if err != nil {
		util.Error(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	util.Success(w, resp)
}
