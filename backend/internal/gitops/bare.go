package gitops

import (
	"fmt"
	"os"
	"path/filepath"

	git "github.com/go-git/go-git/v5"
	gitconfig "github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
)

// InitBareRepo creates a new bare git repository at the given path.
func InitBareRepo(storagePath, username, repoName string) (string, error) {
	repoPath := RepoPath(storagePath, username, repoName)

	// Ensure parent directory exists
	if err := os.MkdirAll(filepath.Dir(repoPath), 0755); err != nil {
		return "", fmt.Errorf("failed to create repo directory: %w", err)
	}

	// Initialize bare repo
	repo, err := git.PlainInit(repoPath, true)
	if err != nil {
		return "", fmt.Errorf("failed to init bare repo: %w", err)
	}

	// Set default branch to main
	ref := plumbing.NewSymbolicReference(plumbing.HEAD, plumbing.NewBranchReferenceName("main"))
	if err := repo.Storer.SetReference(ref); err != nil {
		return "", fmt.Errorf("failed to set default branch: %w", err)
	}

	// Set receive.denyDeleteCurrent to false so pushes work
	cfg, err := repo.Config()
	if err != nil {
		return "", fmt.Errorf("failed to get repo config: %w", err)
	}
	cfg.Raw.SetOption("receive", "", "denyDeleteCurrent", "ignore")
	if err := repo.SetConfig(cfg); err != nil {
		return "", fmt.Errorf("failed to set repo config: %w", err)
	}

	// Create the config to accept pushes
	_ = cfg
	_ = gitconfig.RemoteConfig{}

	return repoPath, nil
}

// DeleteRepo removes a bare git repository from disk.
func DeleteRepo(storagePath, username, repoName string) error {
	repoPath := RepoPath(storagePath, username, repoName)
	if err := os.RemoveAll(repoPath); err != nil {
		return fmt.Errorf("failed to delete repo: %w", err)
	}
	return nil
}

// OpenRepo opens an existing bare git repository.
func OpenRepo(storagePath, username, repoName string) (*git.Repository, error) {
	repoPath := RepoPath(storagePath, username, repoName)
	repo, err := git.PlainOpen(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open repo: %w", err)
	}
	return repo, nil
}

// IsEmpty checks if a repository has any commits.
func IsEmpty(storagePath, username, repoName string) bool {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return true
	}

	_, err = repo.Head()
	return err != nil
}

// RepoPath returns the filesystem path for a bare repository.
func RepoPath(storagePath, username, repoName string) string {
	return filepath.Join(storagePath, username, repoName+".git")
}

// RepoExists checks if a bare repo exists on disk.
func RepoExists(storagePath, username, repoName string) bool {
	repoPath := RepoPath(storagePath, username, repoName)
	info, err := os.Stat(repoPath)
	return err == nil && info.IsDir()
}
