package models

import "time"

// UserResponse is the public representation of a user (no password).
type UserResponse struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	FullName  string    `json:"full_name"`
	Bio       string    `json:"bio"`
	AvatarURL string    `json:"avatar_url"`
	Location  string    `json:"location"`
	Website   string    `json:"website"`
	CreatedAt time.Time `json:"created_at"`
}

// RegisterRequest is the request body for user registration.
type RegisterRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
	FullName string `json:"full_name"`
}

// LoginRequest is the request body for user login.
type LoginRequest struct {
	Login    string `json:"login"`    // username or email
	Password string `json:"password"`
}

// AuthResponse is the response for login/register.
type AuthResponse struct {
	User  UserResponse `json:"user"`
	Token string       `json:"token"`
}
