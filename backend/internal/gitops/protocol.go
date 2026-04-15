package gitops

import (
	"bytes"
	"context"
	"fmt"
	"io"

	"github.com/go-git/go-billy/v5/osfs"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/pktline"
	"github.com/go-git/go-git/v5/plumbing/protocol/packp"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/go-git/go-git/v5/plumbing/transport/server"
)

// GitServer wraps go-git's server transport for handling smart HTTP protocol.
type GitServer struct {
	transport transport.Transport
}

// NewGitServer creates a new GitServer for the given storage base path.
func NewGitServer(storagePath string) *GitServer {
	loader := server.NewFilesystemLoader(osfs.New(storagePath))
	srv := server.NewServer(loader)
	return &GitServer{transport: srv}
}

// AdvertiseUploadPack generates the ref advertisement for git-upload-pack.
func (g *GitServer) AdvertiseUploadPack(ctx context.Context, repoPath string) ([]byte, error) {
	ep, err := transport.NewEndpoint(repoPath)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	session, err := g.transport.NewUploadPackSession(ep, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create upload-pack session: %w", err)
	}
	defer session.Close()

	info, err := session.AdvertisedReferencesContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get refs: %w", err)
	}

	// Ensure capabilities include necessary items
	info.Capabilities.Set("no-thin")

	var buf bytes.Buffer

	// Write service header as pkt-line
	enc := pktline.NewEncoder(&buf)
	if err := enc.Encodef("# service=git-upload-pack\n"); err != nil {
		return nil, fmt.Errorf("failed to encode service line: %w", err)
	}
	if err := enc.Flush(); err != nil {
		return nil, fmt.Errorf("failed to flush: %w", err)
	}

	// Encode the advertisement
	if err := info.Encode(&buf); err != nil {
		return nil, fmt.Errorf("failed to encode refs: %w", err)
	}

	return buf.Bytes(), nil
}

// AdvertiseReceivePack generates the ref advertisement for git-receive-pack.
func (g *GitServer) AdvertiseReceivePack(ctx context.Context, repoPath string) ([]byte, error) {
	ep, err := transport.NewEndpoint(repoPath)
	if err != nil {
		return nil, fmt.Errorf("invalid endpoint: %w", err)
	}

	session, err := g.transport.NewReceivePackSession(ep, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create receive-pack session: %w", err)
	}
	defer session.Close()

	info, err := session.AdvertisedReferencesContext(ctx)
	if err != nil {
		// For empty repos, create a minimal advertisement
		if err == plumbing.ErrReferenceNotFound || err.Error() == "reference not found" {
			info = packp.NewAdvRefs()
			info.Capabilities.Set("report-status")
			info.Capabilities.Set("report-status-v2")
			info.Capabilities.Set("delete-refs")
			info.Capabilities.Set("ofs-delta")
			info.Capabilities.Set("side-band-64k")
		} else {
			return nil, fmt.Errorf("failed to get refs: %w", err)
		}
	}

	var buf bytes.Buffer

	// Write service header
	enc := pktline.NewEncoder(&buf)
	if err := enc.Encodef("# service=git-receive-pack\n"); err != nil {
		return nil, fmt.Errorf("failed to encode service line: %w", err)
	}
	if err := enc.Flush(); err != nil {
		return nil, fmt.Errorf("failed to flush: %w", err)
	}

	// Encode the advertisement
	if err := info.Encode(&buf); err != nil {
		return nil, fmt.Errorf("failed to encode refs: %w", err)
	}

	return buf.Bytes(), nil
}

// HandleUploadPack processes a git-upload-pack request (clone/fetch).
func (g *GitServer) HandleUploadPack(ctx context.Context, repoPath string, reqBody io.Reader, w io.Writer) error {
	ep, err := transport.NewEndpoint(repoPath)
	if err != nil {
		return fmt.Errorf("invalid endpoint: %w", err)
	}

	session, err := g.transport.NewUploadPackSession(ep, nil)
	if err != nil {
		return fmt.Errorf("failed to create upload-pack session: %w", err)
	}
	defer session.Close()

	// Decode client request
	req := packp.NewUploadPackRequest()
	if err := req.Decode(reqBody); err != nil {
		return fmt.Errorf("failed to decode request: %w", err)
	}

	// Process the request
	resp, err := session.UploadPack(ctx, req)
	if err != nil {
		return fmt.Errorf("upload-pack failed: %w", err)
	}
	defer resp.Close()

	// Encode response
	if err := resp.Encode(w); err != nil {
		return fmt.Errorf("failed to encode response: %w", err)
	}

	return nil
}

// HandleReceivePack processes a git-receive-pack request (push).
func (g *GitServer) HandleReceivePack(ctx context.Context, repoPath string, reqBody io.Reader, w io.Writer) error {
	ep, err := transport.NewEndpoint(repoPath)
	if err != nil {
		return fmt.Errorf("invalid endpoint: %w", err)
	}

	session, err := g.transport.NewReceivePackSession(ep, nil)
	if err != nil {
		return fmt.Errorf("failed to create receive-pack session: %w", err)
	}
	defer session.Close()

	// Decode client request
	req := packp.NewReferenceUpdateRequest()
	if err := req.Decode(reqBody); err != nil {
		return fmt.Errorf("failed to decode request: %w", err)
	}

	// Process the push
	resp, err := session.ReceivePack(ctx, req)
	if err != nil {
		return fmt.Errorf("receive-pack failed: %w", err)
	}

	// Encode response
	if resp != nil {
		if err := resp.Encode(w); err != nil {
			return fmt.Errorf("failed to encode response: %w", err)
		}
	}

	return nil
}
