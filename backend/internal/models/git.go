package models

import "time"

// TreeEntry represents a single entry in a directory listing.
type TreeEntry struct {
	Name string `json:"name"`
	Type string `json:"type"` // "blob" or "tree"
	Size int64  `json:"size"`
}

// BlobContent represents file content for the blob view.
type BlobContent struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Size        int64  `json:"size"`
	Content     string `json:"content,omitempty"`
	IsBinary    bool   `json:"is_binary"`
	IsTruncated bool   `json:"is_truncated"`
	MimeType    string `json:"mime_type"`
}

// CommitInfo represents a single commit in the log.
type CommitInfo struct {
	SHA         string    `json:"sha"`
	ShortSHA    string    `json:"short_sha"`
	Message     string    `json:"message"`
	AuthorName  string    `json:"author_name"`
	AuthorEmail string    `json:"author_email"`
	AuthoredAt  time.Time `json:"authored_at"`
	Parents     []string  `json:"parents"`
}

// CommitDetail includes the commit info plus the diff.
type CommitDetail struct {
	CommitInfo
	Diff []DiffFile `json:"diff"`
}

// DiffFile represents a changed file in a commit.
type DiffFile struct {
	OldName string      `json:"old_name"`
	NewName string      `json:"new_name"`
	Status  string      `json:"status"` // "added", "deleted", "modified", "renamed"
	Hunks   []DiffHunk  `json:"hunks"`
}

// DiffHunk represents a single hunk in a diff.
type DiffHunk struct {
	Header string `json:"header"`
	Lines  string `json:"lines"`
}

// BranchInfo represents a branch.
type BranchInfo struct {
	Name      string `json:"name"`
	SHA       string `json:"sha"`
	IsDefault bool   `json:"is_default"`
}
