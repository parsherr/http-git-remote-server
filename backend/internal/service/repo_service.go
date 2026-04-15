package service

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/setscript/setscript-v3/internal/gitops"
	"github.com/setscript/setscript-v3/internal/models"
	"github.com/setscript/setscript-v3/internal/repository"
	"github.com/setscript/setscript-v3/internal/util"
)

// RepoService handles repository business logic.
type RepoService struct {
	repoRepo    *repository.RepoRepo
	userRepo    *repository.UserRepo
	starRepo    *repository.StarRepo
	storagePath string
	baseURL     string
}

// NewRepoService creates a new RepoService.
func NewRepoService(repoRepo *repository.RepoRepo, userRepo *repository.UserRepo, starRepo *repository.StarRepo, storagePath string, baseURL string) *RepoService {
	return &RepoService{
		repoRepo:    repoRepo,
		userRepo:    userRepo,
		starRepo:    starRepo,
		storagePath: storagePath,
		baseURL:     baseURL,
	}
}

// Create creates a new repository (DB + bare git repo on disk).
func (s *RepoService) Create(ctx context.Context, ownerID string, req models.CreateRepoRequest) (*models.RepoResponse, error) {
	// Validate repo name
	if err := util.ValidateRepoName(req.Name); err != nil {
		return nil, fmt.Errorf("invalid repo name: %w", err)
	}

	// Check if name is taken
	exists, err := s.repoRepo.ExistsByOwnerAndName(ctx, ownerID, req.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to check repo name: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("repository name already taken")
	}

	// Get owner username
	owner, err := s.userRepo.GetByID(ctx, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to get owner: %w", err)
	}

	// Create DB record
	repo, err := s.repoRepo.Create(ctx, ownerID, req.Name, req.Description, req.IsPrivate)
	if err != nil {
		return nil, fmt.Errorf("failed to create repository: %w", err)
	}

	// Initialize bare git repo on disk
	if _, err := gitops.InitBareRepo(s.storagePath, owner.Username, req.Name); err != nil {
		// Rollback DB insert
		s.repoRepo.Delete(ctx, repo.ID)
		return nil, fmt.Errorf("failed to init bare repo: %w", err)
	}

	return s.toRepoResponse(repo, owner.Username), nil
}

// GetByOwnerAndName retrieves a repository by owner username and repo name.
func (s *RepoService) GetByOwnerAndName(ctx context.Context, ownerUsername, repoName string) (*models.RepoResponse, error) {
	owner, err := s.userRepo.GetByUsername(ctx, ownerUsername)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	repo, err := s.repoRepo.GetByOwnerAndName(ctx, owner.ID, repoName)
	if err != nil {
		return nil, fmt.Errorf("repository not found")
	}

	return s.toRepoResponse(repo, ownerUsername), nil
}

// ListByOwner returns paginated repos for a user.
func (s *RepoService) ListByOwner(ctx context.Context, ownerUsername string, includePrivate bool, page, limit int) ([]*models.RepoResponse, int, error) {
	owner, err := s.userRepo.GetByUsername(ctx, ownerUsername)
	if err != nil {
		return nil, 0, fmt.Errorf("user not found")
	}

	repos, total, err := s.repoRepo.ListByOwner(ctx, owner.ID, includePrivate, page, limit)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list repositories: %w", err)
	}

	var result []*models.RepoResponse
	for _, repo := range repos {
		result = append(result, s.toRepoResponse(repo, ownerUsername))
	}

	return result, total, nil
}

// Delete removes a repository (DB + disk).
func (s *RepoService) Delete(ctx context.Context, ownerID, ownerUsername, repoName string) error {
	repo, err := s.repoRepo.GetByOwnerAndName(ctx, ownerID, repoName)
	if err != nil {
		return fmt.Errorf("repository not found")
	}

	if repo.OwnerID != ownerID {
		return fmt.Errorf("permission denied")
	}

	if err := s.repoRepo.Delete(ctx, repo.ID); err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}

	if err := gitops.DeleteRepo(s.storagePath, ownerUsername, repoName); err != nil {
		// Log but don't fail — DB record is already deleted
		fmt.Printf("Warning: failed to delete repo from disk: %v\n", err)
	}

	return nil
}

func (s *RepoService) toRepoResponse(repo *repository.Repository, ownerUsername string) *models.RepoResponse {
	cloneURL := fmt.Sprintf("%s/%s/%s.git", strings.TrimRight(s.baseURL, "/"), ownerUsername, repo.Name)
	isEmpty := gitops.IsEmpty(s.storagePath, ownerUsername, repo.Name)

	// Get star count (best effort)
	starCount := 0
	if count, err := s.starRepo.Count(context.Background(), repo.ID); err == nil {
		starCount = count
	}

	return &models.RepoResponse{
		ID:            repo.ID,
		OwnerID:       repo.OwnerID,
		Owner:         ownerUsername,
		Name:          repo.Name,
		Description:   repo.Description,
		IsPrivate:     repo.IsPrivate,
		DefaultBranch: repo.DefaultBranch,
		CloneURL:      cloneURL,
		IsEmpty:       isEmpty,
		StarCount:     starCount,
		CreatedAt:     repo.CreatedAt,
		UpdatedAt:     repo.UpdatedAt,
	}
}

// GetBaseURL constructs the base URL for clone URLs from the request.
func GetBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}
