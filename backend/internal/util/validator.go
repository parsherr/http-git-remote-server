package util

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	repoNameRegex = regexp.MustCompile(`^[a-z0-9][a-z0-9\-]*[a-z0-9]$|^[a-z0-9]$`)
	emailRegex    = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9\-]*[a-zA-Z0-9]$|^[a-zA-Z0-9]$`)
)

// ValidateRepoName checks if a repository name is valid.
// Rules: lowercase, alphanumeric + hyphens, 1-100 chars, no leading/trailing hyphens.
func ValidateRepoName(name string) error {
	if len(name) == 0 {
		return fmt.Errorf("repository name is required")
	}
	if len(name) > 100 {
		return fmt.Errorf("repository name must be at most 100 characters")
	}
	if name != strings.ToLower(name) {
		return fmt.Errorf("repository name must be lowercase")
	}
	if !repoNameRegex.MatchString(name) {
		return fmt.Errorf("repository name must contain only lowercase letters, numbers, and hyphens")
	}
	return nil
}

// ValidateEmail checks if an email address is valid.
func ValidateEmail(email string) error {
	if len(email) == 0 {
		return fmt.Errorf("email is required")
	}
	if len(email) > 255 {
		return fmt.Errorf("email must be at most 255 characters")
	}
	if !emailRegex.MatchString(email) {
		return fmt.Errorf("invalid email format")
	}
	return nil
}

// ValidateUsername checks if a username is valid.
// Rules: alphanumeric + hyphens, 1-39 chars, no leading/trailing hyphens.
func ValidateUsername(username string) error {
	if len(username) == 0 {
		return fmt.Errorf("username is required")
	}
	if len(username) > 39 {
		return fmt.Errorf("username must be at most 39 characters")
	}
	if !usernameRegex.MatchString(username) {
		return fmt.Errorf("username must contain only alphanumeric characters and hyphens")
	}
	return nil
}

// ValidatePassword checks if a password meets minimum requirements.
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters")
	}
	if len(password) > 128 {
		return fmt.Errorf("password must be at most 128 characters")
	}
	return nil
}
