// Package protocol implements session lifecycle management.
//
// Sessions are created when an agent starts work, events are appended
// during the session, and the session is sealed when work completes.
// At seal time, events are packaged into git objects.
package protocol

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/andrewmonson/git-witness/pkg/events"
)

const (
	// SessionDir is the directory under .git where active sessions are stored.
	SessionDir = "agent-sessions"

	// EventsFile is the JSONL file where events are appended.
	EventsFile = "events.jsonl"

	// SessionFile is the session metadata file.
	SessionFile = "session.json"
)

// SessionPath returns the path to a session directory within the git dir.
func SessionPath(gitDir, sessionID string) string {
	return filepath.Join(gitDir, SessionDir, sessionID)
}

// Create initializes a new session directory and writes session metadata.
func Create(gitDir string, session events.Session) error {
	dir := SessionPath(gitDir, session.ID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create session dir: %w", err)
	}

	data, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal session: %w", err)
	}

	if err := os.WriteFile(filepath.Join(dir, SessionFile), data, 0o644); err != nil {
		return fmt.Errorf("write session file: %w", err)
	}

	// Create empty events file
	if err := os.WriteFile(filepath.Join(dir, EventsFile), nil, 0o644); err != nil {
		return fmt.Errorf("create events file: %w", err)
	}

	return nil
}

// AppendEvent adds an event to the session's JSONL file.
func AppendEvent(gitDir, sessionID string, event events.Event) error {
	dir := SessionPath(gitDir, sessionID)
	path := filepath.Join(dir, EventsFile)

	data, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	data = append(data, '\n')

	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644)
	if err != nil {
		return fmt.Errorf("open events file: %w", err)
	}
	defer f.Close()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("write event: %w", err)
	}

	return nil
}

// ReadSession reads session metadata from disk.
func ReadSession(gitDir, sessionID string) (*events.Session, error) {
	dir := SessionPath(gitDir, sessionID)
	data, err := os.ReadFile(filepath.Join(dir, SessionFile))
	if err != nil {
		return nil, fmt.Errorf("read session file: %w", err)
	}

	var session events.Session
	if err := json.Unmarshal(data, &session); err != nil {
		return nil, fmt.Errorf("unmarshal session: %w", err)
	}

	return &session, nil
}

// ReadEvents reads all events from a session's JSONL file.
func ReadEvents(gitDir, sessionID string) ([]events.Event, error) {
	dir := SessionPath(gitDir, sessionID)
	data, err := os.ReadFile(filepath.Join(dir, EventsFile))
	if err != nil {
		return nil, fmt.Errorf("read events file: %w", err)
	}

	if len(data) == 0 {
		return nil, nil
	}

	var result []events.Event
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var event events.Event
		if err := decoder.Decode(&event); err != nil {
			if err == io.EOF {
				break
			}
			return nil, fmt.Errorf("decode event: %w", err)
		}
		result = append(result, event)
	}

	return result, nil
}

// HashEvents computes the SHA-256 hash of the events file.
func HashEvents(gitDir, sessionID string) (string, error) {
	dir := SessionPath(gitDir, sessionID)
	data, err := os.ReadFile(filepath.Join(dir, EventsFile))
	if err != nil {
		return "", fmt.Errorf("read events file: %w", err)
	}

	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:]), nil
}

// Seal finalizes a session by setting the end time and generating a manifest.
func Seal(gitDir, sessionID string) (*events.Manifest, error) {
	session, err := ReadSession(gitDir, sessionID)
	if err != nil {
		return nil, fmt.Errorf("read session: %w", err)
	}

	evts, err := ReadEvents(gitDir, sessionID)
	if err != nil {
		return nil, fmt.Errorf("read events: %w", err)
	}

	hash, err := HashEvents(gitDir, sessionID)
	if err != nil {
		return nil, fmt.Errorf("hash events: %w", err)
	}

	// Update session end time
	session.EndedAt = time.Now().UTC()
	sessionData, err := json.MarshalIndent(session, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal session: %w", err)
	}
	dir := SessionPath(gitDir, sessionID)
	if err := os.WriteFile(filepath.Join(dir, SessionFile), sessionData, 0o644); err != nil {
		return nil, fmt.Errorf("write session: %w", err)
	}

	// Collect files touched from Edit events
	filesMap := make(map[string]bool)
	for _, evt := range evts {
		if evt.Type == events.Edit && evt.Target != "" {
			filesMap[evt.Target] = true
		}
	}
	var files []string
	for f := range filesMap {
		files = append(files, f)
	}

	manifest := &events.Manifest{
		Session:      *session,
		EventCount:   len(evts),
		EventsHash:   hash,
		FilesTouched: files,
	}

	// Write manifest
	manifestData, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal manifest: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), manifestData, 0o644); err != nil {
		return nil, fmt.Errorf("write manifest: %w", err)
	}

	return manifest, nil
}

// ListSessions returns all session IDs in the git dir.
func ListSessions(gitDir string) ([]string, error) {
	dir := filepath.Join(gitDir, SessionDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read sessions dir: %w", err)
	}

	var sessions []string
	for _, entry := range entries {
		if entry.IsDir() {
			sessions = append(sessions, entry.Name())
		}
	}
	return sessions, nil
}

