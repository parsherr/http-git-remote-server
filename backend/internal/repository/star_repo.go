package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// StarRepo handles database operations for stars.
type StarRepo struct {
	pool *pgxpool.Pool
}

// NewStarRepo creates a new StarRepo instance.
func NewStarRepo(pool *pgxpool.Pool) *StarRepo {
	return &StarRepo{pool: pool}
}

// Star adds a star from a user to a repository.
func (r *StarRepo) Star(ctx context.Context, userID, repoID string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO stars (user_id, repo_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, repo_id) DO NOTHING
	`, userID, repoID)
	if err != nil {
		return fmt.Errorf("failed to star repository: %w", err)
	}
	return nil
}

// Unstar removes a star from a user to a repository.
func (r *StarRepo) Unstar(ctx context.Context, userID, repoID string) error {
	_, err := r.pool.Exec(ctx,
		"DELETE FROM stars WHERE user_id = $1 AND repo_id = $2",
		userID, repoID,
	)
	if err != nil {
		return fmt.Errorf("failed to unstar repository: %w", err)
	}
	return nil
}

// IsStarred checks if a user has starred a repository.
func (r *StarRepo) IsStarred(ctx context.Context, userID, repoID string) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		"SELECT EXISTS(SELECT 1 FROM stars WHERE user_id = $1 AND repo_id = $2)",
		userID, repoID,
	).Scan(&exists)
	return exists, err
}

// Count returns the number of stars for a repository.
func (r *StarRepo) Count(ctx context.Context, repoID string) (int, error) {
	var count int
	err := r.pool.QueryRow(ctx,
		"SELECT COUNT(*) FROM stars WHERE repo_id = $1",
		repoID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count stars: %w", err)
	}
	return count, nil
}
