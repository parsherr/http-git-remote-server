package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository represents a git repository record in the database.
type Repository struct {
	ID            string    `json:"id"`
	OwnerID       string    `json:"owner_id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	IsPrivate     bool      `json:"is_private"`
	DefaultBranch string    `json:"default_branch"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// RepoRepo handles database operations for repositories.
type RepoRepo struct {
	pool *pgxpool.Pool
}

// NewRepoRepo creates a new RepoRepo instance.
func NewRepoRepo(pool *pgxpool.Pool) *RepoRepo {
	return &RepoRepo{pool: pool}
}

// Create inserts a new repository record.
func (r *RepoRepo) Create(ctx context.Context, ownerID, name, description string, isPrivate bool) (*Repository, error) {
	repo := &Repository{}
	err := r.pool.QueryRow(ctx, `
		INSERT INTO repositories (owner_id, name, description, is_private)
		VALUES ($1, $2, $3, $4)
		RETURNING id, owner_id, name, description, is_private, default_branch, created_at, updated_at
	`, ownerID, name, description, isPrivate).Scan(
		&repo.ID, &repo.OwnerID, &repo.Name, &repo.Description,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create repository: %w", err)
	}
	return repo, nil
}

// GetByID retrieves a repository by ID.
func (r *RepoRepo) GetByID(ctx context.Context, id string) (*Repository, error) {
	repo := &Repository{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, owner_id, name, description, is_private, default_branch, created_at, updated_at
		FROM repositories WHERE id = $1
	`, id).Scan(
		&repo.ID, &repo.OwnerID, &repo.Name, &repo.Description,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get repository by id: %w", err)
	}
	return repo, nil
}

// GetByOwnerAndName retrieves a repository by owner ID and name.
func (r *RepoRepo) GetByOwnerAndName(ctx context.Context, ownerID, name string) (*Repository, error) {
	repo := &Repository{}
	err := r.pool.QueryRow(ctx, `
		SELECT id, owner_id, name, description, is_private, default_branch, created_at, updated_at
		FROM repositories WHERE owner_id = $1 AND name = $2
	`, ownerID, name).Scan(
		&repo.ID, &repo.OwnerID, &repo.Name, &repo.Description,
		&repo.IsPrivate, &repo.DefaultBranch, &repo.CreatedAt, &repo.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get repository: %w", err)
	}
	return repo, nil
}

// ListByOwner returns paginated repos for an owner.
// If includePrivate is false, only public repos are returned.
func (r *RepoRepo) ListByOwner(ctx context.Context, ownerID string, includePrivate bool, page, limit int) ([]*Repository, int, error) {
	offset := (page - 1) * limit

	// Count total
	var total int
	countQuery := "SELECT COUNT(*) FROM repositories WHERE owner_id = $1"
	if !includePrivate {
		countQuery += " AND is_private = FALSE"
	}
	if err := r.pool.QueryRow(ctx, countQuery, ownerID).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count repositories: %w", err)
	}

	// Fetch page
	query := `
		SELECT id, owner_id, name, description, is_private, default_branch, created_at, updated_at
		FROM repositories WHERE owner_id = $1
	`
	if !includePrivate {
		query += " AND is_private = FALSE"
	}
	query += " ORDER BY updated_at DESC LIMIT $2 OFFSET $3"

	rows, err := r.pool.Query(ctx, query, ownerID, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to list repositories: %w", err)
	}
	defer rows.Close()

	var repos []*Repository
	for rows.Next() {
		repo := &Repository{}
		if err := rows.Scan(
			&repo.ID, &repo.OwnerID, &repo.Name, &repo.Description,
			&repo.IsPrivate, &repo.DefaultBranch, &repo.CreatedAt, &repo.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("failed to scan repository: %w", err)
		}
		repos = append(repos, repo)
	}

	return repos, total, nil
}

// Delete removes a repository by ID.
func (r *RepoRepo) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, "DELETE FROM repositories WHERE id = $1", id)
	if err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}
	if result.RowsAffected() == 0 {
		return fmt.Errorf("repository not found")
	}
	return nil
}

// ExistsByOwnerAndName checks if a repo with the given name exists for the owner.
func (r *RepoRepo) ExistsByOwnerAndName(ctx context.Context, ownerID, name string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM repositories WHERE owner_id = $1 AND name = $2)",
		ownerID, name,
	).Scan(&exists)
	return exists, err
}
