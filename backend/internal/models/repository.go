package models

import "time"

// RepoResponse is the API representation of a repository.
type RepoResponse struct {
	ID            string    `json:"id"`
	OwnerID       string    `json:"owner_id"`
	Owner         string    `json:"owner"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	IsPrivate     bool      `json:"is_private"`
	DefaultBranch string    `json:"default_branch"`
	CloneURL      string    `json:"clone_url"`
	IsEmpty       bool      `json:"is_empty"`
	StarCount     int       `json:"star_count"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// CreateRepoRequest is the request body to create a repository.
type CreateRepoRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsPrivate   bool   `json:"is_private"`
}
