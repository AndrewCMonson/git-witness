# git-witness

Tamper-evident evidence trails for AI agent commits.

> **[Read the docs](https://andrewmonson.github.io/git-witness/)** for full documentation, command reference, and concepts.

```
git witness start --provider claude-code --task "add rate limiting"
# ... agent works, emits events ...
git witness seal <session-id>
git witness explain <commit>
git witness verify <session-id>
```

## The Problem

AI coding agents produce commits, but the reasoning behind those commits is ephemeral — lost in chat windows, IDE sessions, and terminal scrollback. You can see *what* changed (`git diff`), but not *why* it changed or *what evidence* the agent considered.

## The Solution

git-witness attaches cryptographically verifiable evidence trails to agent commits:

1. **Normal Git** — agents work in branches and produce standard commits
2. **Evidence trails** — reasoning, tool calls, decisions, and alternatives are recorded alongside commits
3. **Tamper-evident** — evidence is content-addressed (SHA-256) and stored as git objects
4. **Git-shaped UX** — installed as a git porcelain extension (`git witness <command>`)

## How It Works

```
Agent works          git-witness captures          Commits carry evidence
─────────────       ──────────────────────       ──────────────────────
Read files    ──►   tool_call event               Agent-Session: ses_xyz
Analyze code  ──►   reasoning event               Agent-Trace: refs/agent-witnesses/ses_xyz
Make decision ──►   decision event                Agent-Evidence-Hash: sha256:a1b2c3...
Edit files    ──►   edit event
Run tests     ──►   test event
```

Evidence is stored in `refs/agent-witnesses/` — separate from your commit graph, pushable on opt-in.

## Install

```bash
go install github.com/andrewmonson/git-witness/cmd/git-witness@latest
```

Or build from source:

```bash
make build
export PATH="$(pwd)/bin:$PATH"
```

## Quick Start

```bash
# Initialize in your repo
git witness init

# Start a session
git witness start --provider claude-code --task "refactor auth module"

# Events are emitted by provider adapters (or manually)
git witness emit --session <id> -t reasoning -s "Analyzing current auth flow"
git witness emit --session <id> -t decision -s "Use JWT instead of sessions" \
  --alternatives "sessions,OAuth tokens" --rationale "Stateless, scales horizontally"

# Seal the session (also happens automatically at commit time)
git witness seal <session-id>

# Later: understand why a commit was made
git witness explain abc1234
git witness explain abc1234 --verbose

# Full session timeline
git witness trace <session-id>
git witness trace <session-id> --filter decision

# Verify evidence integrity
git witness verify <session-id>

# List all sessions
git witness list
```

## Commands

| Command | Purpose |
|---|---|
| `git witness init` | Set up git-witness in the current repo |
| `git witness start` | Start a new evidence session |
| `git witness emit` | Record an event to the active session |
| `git witness seal` | Finalize session and store in git |
| `git witness explain` | Show reasoning behind a commit |
| `git witness trace` | Show full session event timeline |
| `git witness list` | List all sessions (active + sealed) |
| `git witness verify` | Cryptographic verification of evidence |
| `git witness adapter` | Manage provider adapters |

## Provider Adapters

git-witness captures evidence from any AI coding agent via provider adapters:

| Provider | Status | Mechanism |
|---|---|---|
| Claude Code | Planned | Post-tool-use hooks |
| Cursor | Planned | hooks.json integration |
| Codex | Planned | Filesystem conventions |
| Generic | Available | JSONL event file + commit hook |

## Evidence Protocol

Events are JSONL (one JSON object per line):

```jsonl
{"ts":"2026-03-10T14:23:01Z","type":"reasoning","summary":"Checking for existing rate limiting"}
{"ts":"2026-03-10T14:23:02Z","type":"tool_call","tool":"read_file","target":"src/api/users.ts","summary":"Read endpoint implementation"}
{"ts":"2026-03-10T14:23:03Z","type":"decision","summary":"Use express-rate-limit middleware","alternatives":["Custom token bucket","nginx-level limiting"],"rationale":"Simplest for per-route config"}
```

Each event has a **summary** (always present, default view) and optional **detail** (verbose view). This keeps storage minimal while allowing deep inspection when needed.

## Push Semantics

Evidence refs do **not** push by default. Teams opt in:

```bash
# During init
git witness init --with-push

# Or manually
git config --local --add remote.origin.push "+refs/agent-witnesses/*:refs/agent-witnesses/*"
```

## Verification Levels

- **Level 1 (content-addressed):** Events file hash matches manifest hash. Free — git gives you this.
- **Level 2 (signed):** Manifest is GPG/SSH signed. Proves evidence was produced by the claimed agent. *(Planned)*

## License

MIT
