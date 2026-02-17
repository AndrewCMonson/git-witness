// Package events defines the git-witness event protocol.
//
// Events are the atomic unit of evidence in a witness session. Agents emit
// events as JSONL to a session file, and git-witness packages them into
// git objects at commit time.
//
// The protocol is intentionally simple: each event has a timestamp, type,
// and summary (always present), with optional detail (verbose mode).
package events

import "time"

// Version is the current protocol version.
const Version = "0.1.0"

// Type identifies the kind of event in a session.
type Type string

const (
	// Reasoning captures an agent's thought process or analysis.
	Reasoning Type = "reasoning"

	// ToolCall records a tool invocation (file read, grep, web search, etc.).
	ToolCall Type = "tool_call"

	// Decision records a choice made between alternatives.
	Decision Type = "decision"

	// Edit records a file modification.
	Edit Type = "edit"

	// Test records test execution and results.
	Test Type = "test"

	// Error records a failure or unexpected condition.
	Error Type = "error"

	// Checkpoint records a significant milestone in the session.
	Checkpoint Type = "checkpoint"
)

// Event is a single evidence entry in a witness session.
// The Summary field is always present and provides the default (non-verbose) view.
// The Detail field is optional and provides the verbose view.
type Event struct {
	// Timestamp of the event.
	Timestamp time.Time `json:"ts"`

	// Type categorizes the event.
	Type Type `json:"type"`

	// Summary is a concise human-readable description (always present).
	// This is what `git witness explain` shows by default.
	Summary string `json:"summary"`

	// Detail provides verbose information (tool output, full reasoning, etc.).
	// Only shown with --verbose flag. Optional to keep storage minimal.
	Detail string `json:"detail,omitempty"`

	// Tool is the name of the tool invoked (only for ToolCall events).
	Tool string `json:"tool,omitempty"`

	// Target is the file or resource acted upon.
	Target string `json:"target,omitempty"`

	// Alternatives lists options that were considered (only for Decision events).
	Alternatives []string `json:"alternatives,omitempty"`

	// Rationale explains why this path was chosen (only for Decision events).
	Rationale string `json:"rationale,omitempty"`

	// LinesChanged is the number of lines modified (only for Edit events).
	LinesChanged int `json:"lines_changed,omitempty"`

	// Passed indicates test pass/fail (only for Test events).
	Passed *bool `json:"passed,omitempty"`

	// Duration of the operation in milliseconds.
	DurationMs int64 `json:"duration_ms,omitempty"`
}

// Session holds metadata about an agent session.
type Session struct {
	// ID is the unique session identifier.
	ID string `json:"id"`

	// ProtocolVersion is the event protocol version.
	ProtocolVersion string `json:"protocol_version"`

	// Provider is the agent provider (claude-code, cursor, codex, generic).
	Provider string `json:"provider"`

	// Model is the AI model used (e.g., claude-opus-4-6).
	Model string `json:"model,omitempty"`

	// Agent is a human-readable agent identifier.
	Agent string `json:"agent,omitempty"`

	// Branch is the git branch the session is operating on.
	Branch string `json:"branch"`

	// Worktree is the worktree path (if using worktree isolation).
	Worktree string `json:"worktree,omitempty"`

	// StartedAt is when the session began.
	StartedAt time.Time `json:"started_at"`

	// EndedAt is when the session was sealed. Zero if still active.
	EndedAt time.Time `json:"ended_at,omitempty"`

	// TaskDescription is a brief description of what the agent was asked to do.
	TaskDescription string `json:"task,omitempty"`
}

// Manifest is the top-level structure stored in refs/agent-witnesses/<session-id>.
// It ties together the session metadata, event hashes, and optional signature.
type Manifest struct {
	// Session metadata.
	Session Session `json:"session"`

	// EventCount is the total number of events in the session.
	EventCount int `json:"event_count"`

	// EventsHash is the SHA-256 hash of the concatenated events file.
	EventsHash string `json:"events_hash"`

	// Summary is an auto-generated or agent-provided summary of the session.
	Summary string `json:"summary,omitempty"`

	// Commits lists the commit SHAs produced during this session.
	Commits []string `json:"commits,omitempty"`

	// FilesTouched lists all files modified during the session.
	FilesTouched []string `json:"files_touched,omitempty"`

	// Signature is an optional cryptographic signature over the manifest.
	// Level 1 (content-addressed) uses git blob hashes.
	// Level 2 (signed) uses GPG/SSH signature.
	Signature string `json:"signature,omitempty"`
}
