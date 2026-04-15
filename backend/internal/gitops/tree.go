package gitops

import (
	"fmt"
	"sort"
	"strings"

	"github.com/go-git/go-git/v5/plumbing/object"
	"github.com/setscript/setscript-v3/internal/models"
)

// ListTree returns directory entries at the given ref and path.
func ListTree(storagePath, username, repoName, ref, path string) ([]models.TreeEntry, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, err
	}

	hash, err := ResolveRef(repo, ref)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve ref %q: %w", ref, err)
	}

	commit, err := repo.CommitObject(*hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit: %w", err)
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("failed to get tree: %w", err)
	}

	// Navigate to subdirectory if path is specified
	if path != "" && path != "/" {
		path = strings.TrimPrefix(path, "/")
		path = strings.TrimSuffix(path, "/")
		tree, err = tree.Tree(path)
		if err != nil {
			return nil, fmt.Errorf("path not found: %w", err)
		}
	}

	var entries []models.TreeEntry
	for _, entry := range tree.Entries {
		entryType := "blob"
		var size int64

		if entry.Mode.IsFile() {
			f, err := tree.TreeEntryFile(&entry)
			if err == nil {
				size = f.Size
			}
		} else {
			entryType = "tree"
		}

		entries = append(entries, models.TreeEntry{
			Name: entry.Name,
			Type: entryType,
			Size: size,
		})
	}

	// Sort: directories first, then files, alphabetically
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Type != entries[j].Type {
			return entries[i].Type == "tree"
		}
		return strings.ToLower(entries[i].Name) < strings.ToLower(entries[j].Name)
	})

	return entries, nil
}

// resolveTreeEntry resolves a file object at the given path within a commit tree.
func resolveTreeEntry(tree *object.Tree, path string) (*object.File, error) {
	path = strings.TrimPrefix(path, "/")
	f, err := tree.File(path)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}
	return f, nil
}
