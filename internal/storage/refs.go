// Package storage handles persisting witness data as git objects.
//
// Sealed sessions are stored under refs/agent-witnesses/<session-id>.
// This keeps evidence data in the git object store but separate from
// the commit graph. Teams opt in to pushing these refs.
package storage

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/andrewmonson/git-witness/pkg/events"
)

const (
	// RefPrefix is the git ref namespace for witness data.
	RefPrefix = "refs/agent-witnesses"
)

// RefName returns the full ref name for a session.
func RefName(sessionID string) string {
	return fmt.Sprintf("%s/%s", RefPrefix, sessionID)
}

// StoreManifest writes a sealed manifest into the git object store
// and creates a ref pointing to it.
func StoreManifest(gitDir string, manifest *events.Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal manifest: %w", err)
	}

	// Write blob via git hash-object
	blobHash, err := hashObject(gitDir, data)
	if err != nil {
		return fmt.Errorf("hash manifest blob: %w", err)
	}

	// Create ref
	ref := RefName(manifest.Session.ID)
	if err := updateRef(gitDir, ref, blobHash); err != nil {
		return fmt.Errorf("update ref %s: %w", ref, err)
	}

	return nil
}

// ReadManifestFromRef reads a manifest from a git ref.
func ReadManifestFromRef(gitDir, sessionID string) (*events.Manifest, error) {
	ref := RefName(sessionID)
	data, err := catRef(gitDir, ref)
	if err != nil {
		return nil, fmt.Errorf("read ref %s: %w", ref, err)
	}

	var manifest events.Manifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("unmarshal manifest: %w", err)
	}

	return &manifest, nil
}

// ListRefs returns all session IDs that have stored refs.
func ListRefs(gitDir string) ([]string, error) {
	cmd := exec.Command("git", "for-each-ref", "--format=%(refname:short)", RefPrefix+"/")
	cmd.Dir = workingDir(gitDir)
	out, err := cmd.Output()
	if err != nil {
		// No refs yet is not an error
		return nil, nil
	}

	var refs []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		// Strip the prefix to get session ID
		id := strings.TrimPrefix(line, "agent-witnesses/")
		refs = append(refs, id)
	}

	return refs, nil
}

// hashObject writes data to the git object store and returns the blob hash.
func hashObject(gitDir string, data []byte) (string, error) {
	cmd := exec.Command("git", "hash-object", "-w", "--stdin")
	cmd.Dir = workingDir(gitDir)
	cmd.Stdin = strings.NewReader(string(data))
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("git hash-object: %w", err)
	}
	return strings.TrimSpace(string(out)), nil
}

// updateRef creates or updates a git ref to point to an object.
func updateRef(gitDir, ref, hash string) error {
	cmd := exec.Command("git", "update-ref", ref, hash)
	cmd.Dir = workingDir(gitDir)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("git update-ref: %w", err)
	}
	return nil
}

// catRef reads the content of a git object pointed to by a ref.
func catRef(gitDir, ref string) ([]byte, error) {
	cmd := exec.Command("git", "cat-file", "-p", ref)
	cmd.Dir = workingDir(gitDir)
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git cat-file: %w", err)
	}
	return out, nil
}

// workingDir returns the working directory from a git dir path.
func workingDir(gitDir string) string {
	// .git dir is typically at <repo>/.git
	parent := filepath.Dir(gitDir)
	if _, err := os.Stat(parent); err == nil {
		return parent
	}
	return "."
}
