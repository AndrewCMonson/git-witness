# Lifecycle Commands

These commands manage the evidence session from creation to finalization.

## init

Initialize git-witness in the current repository.

```bash
git witness init [--with-push]
```

Sets up git-witness session tracking and installs git hooks. Creates `.git/agent-sessions/` for active session storage and installs a `prepare-commit-msg` hook to package evidence at commit time.

### Flags

| Flag | Description |
|---|---|
| `--with-push` | Configure push refspec so witness refs push with `git push` |

### Examples

```bash
# Basic setup
git witness init

# Setup with automatic push of witness refs
git witness init --with-push
```

---

## start

Start a new witness session.

```bash
git witness start --provider <name> --task <description> [--model <model>]
```

Creates a new witness session for the current branch. Events emitted during this session are recorded to `.git/agent-sessions/<id>/events.jsonl`. The session is sealed automatically at commit time, or manually with `git witness seal`.

### Flags

| Flag | Description | Required |
|---|---|---|
| `--provider` | AI provider name (e.g., `claude-code`, `cursor`, `codex`) | Yes |
| `--task` | Description of the task being performed | Yes |
| `--model` | Model identifier (e.g., `claude-opus-4-6`) | No |

### Examples

```bash
git witness start --provider claude-code --task "refactor auth module"
git witness start --provider claude-code --task "add rate limiting" --model claude-opus-4-6
```

---

## emit

Record an event to the active session.

```bash
git witness emit --session <id> -t <type> -s <summary> [flags]
```

Records a single evidence event to the active witness session. Events are appended to the session's `events.jsonl` file. Each event has a type and summary (required), with optional detail for verbose mode.

### Event Types

| Type | Purpose |
|---|---|
| `reasoning` | Agent thought process |
| `tool_call` | Tool invocation |
| `decision` | Choice between alternatives |
| `edit` | File modification |
| `test` | Test execution |
| `error` | Failure or unexpected condition |
| `checkpoint` | Significant milestone |

### Flags

| Flag | Description | Required |
|---|---|---|
| `--session` | Session ID to emit to | Yes |
| `-t`, `--type` | Event type (see table above) | Yes |
| `-s`, `--summary` | Event summary | Yes |
| `--detail` | Verbose detail text | No |
| `--tool` | Tool name (for `tool_call` events) | No |
| `--target` | Target file path (for `tool_call` and `edit` events) | No |
| `--alternatives` | Comma-separated alternatives (for `decision` events) | No |
| `--rationale` | Decision rationale (for `decision` events) | No |

### Examples

```bash
# Reasoning event
git witness emit --session ses_abc -t reasoning -s "Analyzing current auth flow"

# Decision with alternatives
git witness emit --session ses_abc -t decision \
  -s "Use JWT instead of sessions" \
  --alternatives "sessions,OAuth tokens" \
  --rationale "Stateless, scales horizontally"

# Tool call
git witness emit --session ses_abc -t tool_call \
  -s "Read endpoint implementation" \
  --tool read_file --target src/api/users.ts

# Checkpoint
git witness emit --session ses_abc -t checkpoint -s "Implementation complete"
```

---

## seal

Seal a session and store evidence in git.

```bash
git witness seal <session-id>
```

Finalizes a witness session, computes evidence hashes, and stores the manifest as a git object under `refs/agent-witnesses/<session-id>`. This is called automatically by the `prepare-commit-msg` hook, or can be run manually to seal a session without committing.

The manifest includes:

- Session metadata (provider, model, branch, task)
- Event count and SHA-256 hash of the events file
- Summary statistics (reasoning count, tool calls, decisions, edits, tests, files touched, lines changed, duration)
- Associated commit SHAs

### Examples

```bash
git witness seal ses_2026-02-17_abc123
```
