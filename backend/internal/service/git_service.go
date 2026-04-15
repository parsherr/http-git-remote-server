package service

import (
	"github.com/setscript/setscript-v3/internal/gitops"
	"github.com/setscript/setscript-v3/internal/models"
	"io"
)

// GitService handles git-related operations (files, commits, branches).
type GitService struct {
	storagePath string
}

// NewGitService creates a new GitService.
func NewGitService(storagePath string) *GitService {
	return &GitService{storagePath: storagePath}
}

// ListTree returns directory entries at the given ref and path.
func (s *GitService) ListTree(username, repoName, ref, path string) ([]models.TreeEntry, error) {
	return gitops.ListTree(s.storagePath, username, repoName, ref, path)
}

// GetBlob returns file content at the given ref and path.
func (s *GitService) GetBlob(username, repoName, ref, path string) (*models.BlobContent, error) {
	return gitops.GetBlob(s.storagePath, username, repoName, ref, path)
}

// GetRawBlob returns raw file bytes.
func (s *GitService) GetRawBlob(username, repoName, ref, path string) (io.ReadCloser, string, int64, error) {
	return gitops.GetRawBlob(s.storagePath, username, repoName, ref, path)
}

// CommitLog returns paginated commit history.
func (s *GitService) CommitLog(username, repoName, ref string, page, limit int) ([]models.CommitInfo, int, error) {
	return gitops.CommitLog(s.storagePath, username, repoName, ref, page, limit)
}

// CommitDetail returns a single commit with diff.
func (s *GitService) CommitDetail(username, repoName, sha string) (*models.CommitDetail, error) {
	return gitops.CommitDetail(s.storagePath, username, repoName, sha)
}

// ListBranches returns all branches.
func (s *GitService) ListBranches(username, repoName, defaultBranch string) ([]models.BranchInfo, error) {
	return gitops.ListBranches(s.storagePath, username, repoName, defaultBranch)
}
