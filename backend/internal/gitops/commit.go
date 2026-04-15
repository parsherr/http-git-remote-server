package gitops

import (
	"fmt"
	"strings"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/setscript/setscript-v3/internal/models"
)

// CommitLog returns paginated commit history for a ref.
func CommitLog(storagePath, username, repoName, ref string, page, limit int) ([]models.CommitInfo, int, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, 0, err
	}

	hash, err := ResolveRef(repo, ref)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to resolve ref: %w", err)
	}

	iter, err := repo.Log(&git.LogOptions{
		From:  *hash,
		Order: git.LogOrderCommitterTime,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get log: %w", err)
	}
	defer iter.Close()

	skip := (page - 1) * limit
	var commits []models.CommitInfo
	total := 0

	err = iter.ForEach(func(c *object.Commit) error {
		total++

		if total <= skip || len(commits) >= limit {
			return nil
		}

		parents := make([]string, len(c.ParentHashes))
		for i, p := range c.ParentHashes {
			parents[i] = p.String()
		}

		commits = append(commits, models.CommitInfo{
			SHA:         c.Hash.String(),
			ShortSHA:    c.Hash.String()[:7],
			Message:     strings.TrimSpace(c.Message),
			AuthorName:  c.Author.Name,
			AuthorEmail: c.Author.Email,
			AuthoredAt:  c.Author.When,
			Parents:     parents,
		})
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to iterate commits: %w", err)
	}

	return commits, total, nil
}

// CommitDetail returns a single commit with its diff.
func CommitDetail(storagePath, username, repoName, sha string) (*models.CommitDetail, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, err
	}

	hash := plumbing.NewHash(sha)
	commit, err := repo.CommitObject(hash)
	if err != nil {
		return nil, fmt.Errorf("commit not found: %w", err)
	}

	parents := make([]string, len(commit.ParentHashes))
	for i, p := range commit.ParentHashes {
		parents[i] = p.String()
	}

	detail := &models.CommitDetail{
		CommitInfo: models.CommitInfo{
			SHA:         commit.Hash.String(),
			ShortSHA:    commit.Hash.String()[:7],
			Message:     strings.TrimSpace(commit.Message),
			AuthorName:  commit.Author.Name,
			AuthorEmail: commit.Author.Email,
			AuthoredAt:  commit.Author.When,
			Parents:     parents,
		},
	}

	// Compute diff
	commitTree, err := commit.Tree()
	if err != nil {
		return detail, nil
	}

	var parentTree *object.Tree
	if len(commit.ParentHashes) > 0 {
		parentCommit, err := repo.CommitObject(commit.ParentHashes[0])
		if err == nil {
			parentTree, _ = parentCommit.Tree()
		}
	}

	// Get changes between parent and current
	var changes object.Changes
	if parentTree != nil {
		changes, err = parentTree.Diff(commitTree)
	} else {
		// First commit — diff against empty tree
		changes, err = object.DiffTree(nil, commitTree)
	}
	if err != nil {
		return detail, nil
	}

	for _, change := range changes {
		patch, err := change.Patch()
		if err != nil {
			continue
		}

		for _, filePatch := range patch.FilePatches() {
			from, to := filePatch.Files()

			df := models.DiffFile{}

			if from != nil {
				df.OldName = from.Path()
			}
			if to != nil {
				df.NewName = to.Path()
			}

			// Determine status
			switch {
			case from == nil && to != nil:
				df.Status = "added"
			case from != nil && to == nil:
				df.Status = "deleted"
			case from != nil && to != nil && from.Path() != to.Path():
				df.Status = "renamed"
			default:
				df.Status = "modified"
			}

			// Get hunks
			for _, chunk := range filePatch.Chunks() {
				df.Hunks = append(df.Hunks, models.DiffHunk{
					Lines: chunk.Content(),
				})
			}

			detail.Diff = append(detail.Diff, df)
		}
	}

	return detail, nil
}
