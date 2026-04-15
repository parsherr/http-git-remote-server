package gitops

import (
	"fmt"
	"io"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/setscript/setscript-v3/internal/models"
)

const maxBlobSize = 1 * 1024 * 1024 // 1MB max for blob view

// GetBlob returns file content at the given ref and path.
func GetBlob(storagePath, username, repoName, ref, path string) (*models.BlobContent, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, err
	}

	hash, err := ResolveRef(repo, ref)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve ref: %w", err)
	}

	commit, err := repo.CommitObject(*hash)
	if err != nil {
		return nil, fmt.Errorf("failed to get commit: %w", err)
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, fmt.Errorf("failed to get tree: %w", err)
	}

	cleanPath := strings.TrimPrefix(path, "/")
	file, err := tree.File(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("file not found: %w", err)
	}

	size := file.Size

	// Detect MIME type
	mimeType := detectMimeType(cleanPath)

	// Check if binary
	isBinary, err := file.IsBinary()
	if err != nil {
		isBinary = false
	}

	blob := &models.BlobContent{
		Name:     filepath.Base(cleanPath),
		Path:     cleanPath,
		Size:     size,
		IsBinary: isBinary,
		MimeType: mimeType,
	}

	if isBinary {
		return blob, nil
	}

	// Read content
	reader, err := file.Reader()
	if err != nil {
		return nil, fmt.Errorf("failed to read file: %w", err)
	}
	defer reader.Close()

	if size > maxBlobSize {
		// Read only the first maxBlobSize bytes
		limited := io.LimitReader(reader, maxBlobSize)
		data, err := io.ReadAll(limited)
		if err != nil {
			return nil, fmt.Errorf("failed to read file content: %w", err)
		}
		blob.Content = string(data)
		blob.IsTruncated = true
	} else {
		data, err := io.ReadAll(reader)
		if err != nil {
			return nil, fmt.Errorf("failed to read file content: %w", err)
		}
		if !utf8.Valid(data) {
			blob.IsBinary = true
			return blob, nil
		}
		blob.Content = string(data)
	}

	return blob, nil
}

// GetRawBlob returns the raw bytes and mime type for a file.
func GetRawBlob(storagePath, username, repoName, ref, path string) (io.ReadCloser, string, int64, error) {
	repo, err := OpenRepo(storagePath, username, repoName)
	if err != nil {
		return nil, "", 0, err
	}

	hash, err := ResolveRef(repo, ref)
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to resolve ref: %w", err)
	}

	commit, err := repo.CommitObject(*hash)
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to get commit: %w", err)
	}

	tree, err := commit.Tree()
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to get tree: %w", err)
	}

	cleanPath := strings.TrimPrefix(path, "/")
	file, err := tree.File(cleanPath)
	if err != nil {
		return nil, "", 0, fmt.Errorf("file not found: %w", err)
	}

	reader, err := file.Reader()
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to read file: %w", err)
	}

	mimeType := detectMimeType(cleanPath)
	return reader, mimeType, file.Size, nil
}

func detectMimeType(path string) string {
	ext := filepath.Ext(path)
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		mimeType = http.DetectContentType([]byte{})
		if mimeType == "" {
			mimeType = "application/octet-stream"
		}
	}
	return mimeType
}
