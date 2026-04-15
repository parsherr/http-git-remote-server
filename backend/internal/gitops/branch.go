package gitops

import (
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/setscript/setscript-v3/internal/models"
)

// ListBranches returns all branches with their HEAD SHA.
func ListBranches(storagePath, username, repoName, defaultBranch string) ([]models.BranchInfo, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, err
	}

	refs, err := repo.References()
	if err != nil {
		return nil, fmt.Errorf("failed to list references: %w", err)
	}
	defer refs.Close()

	var branches []models.BranchInfo
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		name := ref.Name().String()
		if !strings.HasPrefix(name, "refs/heads/") {
			return nil
		}

		branchName := strings.TrimPrefix(name, "refs/heads/")
		branches = append(branches, models.BranchInfo{
			Name:      branchName,
			SHA:       ref.Hash().String(),
			IsDefault: branchName == defaultBranch,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to iterate refs: %w", err)
	}

	return branches, nil
}

// ResolveRef resolves a ref name (branch name or SHA) to a commit hash.
func ResolveRef(repo *git.Repository, ref string) (*plumbing.Hash, error) {
	// Try as a branch reference first
	refName := plumbing.NewBranchReferenceName(ref)
	resolved, err := repo.Reference(refName, true)
	if err == nil {
		h := resolved.Hash()
		return &h, nil
	}

	// Try as a tag reference
	tagRef := plumbing.NewTagReferenceName(ref)
	resolved, err = repo.Reference(tagRef, true)
	if err == nil {
		h := resolved.Hash()
		return &h, nil
	}

	// Try as a full hash
	if len(ref) == 40 {
		h := plumbing.NewHash(ref)
		// Verify the commit exists
		if _, err := repo.CommitObject(h); err == nil {
			return &h, nil
		}
	}

	return nil, fmt.Errorf("ref %q not found", ref)
}
