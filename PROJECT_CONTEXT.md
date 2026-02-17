Last Updated: 2026-02-17T20:00:00Z

# PROJECT_CONTEXT

> **This is the authoritative project context.** This file is tracked in git and updated as part of PRs.
>
> For local operational context, see `.aiw/context/repo_context/REPO_CONTEXT.md`.

---

## 1. Repo overview

**What it is:** git-witness — Tamper-evident evidence trails for AI agent commits.

A Go CLI tool installed as a git porcelain extension (`git witness <command>`) that attaches cryptographically verifiable reasoning and evidence trails to commits produced by AI coding agents. It answers three questions about AI-generated code: "Why did the agent make this decision?", "What happened during this session?", and "Which lines did AI write?"

**Primary use cases:**

- Capturing agent decision provenance (alternatives, rationale) alongside commits
- Session replay with full event timelines and checkpoints
- Line-level blame attribution (agent vs human) via hunk-level edit tracking
- Cryptographic verification (SHA-256 content-addressed, optional GPG/SSH signing)
- Team sharing via opt-in push of evidence refs

**Key users/stakeholders:**

- Developers using AI coding agents (Claude Code, Cursor, Codex, etc.)
- Teams needing auditability and compliance for AI-generated code
- Organizations adopting AI coding workflows that need "why" visibility in code review

**Evidence:** `README.md`, `docs/DESIGN.md`, `go.mod`, `cmd/git-witness/main.go`, `.aiw/planning/ROADMAP.md`

---

## 2. Quickstart (local dev)

### Prerequisites

- Go 1.25.0+
- Make
- Git (the tool operates on git repos)
- golangci-lint (optional, for linting)

### Setup steps

```bash
# Clone the repo
git clone https://github.com/andrewmonson/git-witness.git
cd git-witness

# Build
make build

# Put the binary on your PATH
export PATH="$(pwd)/bin:$PATH"

# Verify installation
git witness --version

# Run tests (none yet — see Roadmap)
make test

# Lint (requires golangci-lint)
make lint
```

### Smoke check

It works when:

- `make build` produces `bin/git-witness` without errors
- `git witness --version` prints version info (e.g., `dev (commit: abc1234, built: ...)`)
- `git witness --help` shows all 14 subcommands
- In a git repo: `git witness init && git witness start --provider test --task "smoke"` creates a session in `.git/agent-sessions/`

---

## 3. Commands cheat sheet

### Development

| Command         | Description                                             |
| --------------- | ------------------------------------------------------- |
| `make build`    | Build the binary to `bin/git-witness` (CGO_ENABLED=0)   |
| `make dev`      | Build and print PATH instructions                       |
| `make install`  | Build and copy binary to `$GOPATH/bin` or `/usr/local/bin` |
| `make test`     | Run all tests with race detection (`go test ./... -v -race`) |
| `make lint`     | Run golangci-lint                                       |
| `make clean`    | Remove `bin/` and `dist/` directories                   |

### CLI Commands (git witness)

| Command                        | Purpose                                              |
| ------------------------------ | ---------------------------------------------------- |
| `git witness init`             | Set up git-witness in the current repo                |
| `git witness start`            | Start a new evidence session                          |
| `git witness emit`             | Record an event to the active session                 |
| `git witness seal`             | Finalize session, compute hashes, store in git refs   |
| `git witness explain <commit>` | Show reasoning/decisions behind a commit              |
| `git witness trace <session>`  | Show full session event timeline                      |
| `git witness replay <session>` | Step-by-step playback with timing                     |
| `git witness blame <file>`     | Line-level agent vs human attribution                 |
| `git witness stats`            | Attribution summary (lines by agent/human, sessions)  |
| `git witness log`              | Git log with witness metadata inline                  |
| `git witness list`             | List all sessions (active + sealed)                   |
| `git witness verify <session>` | Cryptographic verification of evidence integrity      |
| `git witness push`             | Push witness refs to remote                           |
| `git witness adapter`          | Manage provider adapters                              |

---

## 4. Key directories & ownership

| Directory            | Purpose                                           | Notes                                    |
| -------------------- | ------------------------------------------------- | ---------------------------------------- |
| `cmd/git-witness/`   | CLI entry point (main.go)                         | Cobra root command, registers 14 subcmds |
| `internal/commands/` | CLI command implementations (14 files)            | One file per command                     |
| `internal/protocol/` | Session lifecycle (create, emit, seal, list)      | Core business logic                      |
| `internal/storage/`  | Git object/ref operations (store, read manifests) | Shells out to `git` commands             |
| `internal/adapters/` | Provider adapter implementations                  | **Empty — not yet implemented**          |
| `internal/verify/`   | Verification logic                                | **Empty — not yet implemented**          |
| `pkg/events/`        | Event protocol types (public API)                 | v0.2.0 protocol, 7 event types           |
| `adapters/`          | Provider adapter configs (claude-code, cursor, codex) | **Stub directories only**           |
| `docs/`              | Design documentation                              | `DESIGN.md` — comprehensive design doc   |
| `scripts/`           | Build/deployment scripts                          | **Empty**                                |
| `test/`              | Integration/e2e test fixtures                     | **Empty**                                |
| `.aiw/`              | AIW workflow artifacts and planning                | `ROADMAP.md`, gate artifacts             |

---

## 5. Architecture

### High-Level

```
User/Agent
    │
    ▼
┌──────────────────┐
│  git witness CLI  │  ← Cobra commands (cmd/git-witness/main.go)
│  (14 commands)    │
└────────┬─────────┘
         │
    ┌────┴─────┬──────────────┐
    ▼          ▼              ▼
┌────────┐ ┌──────────┐ ┌──────────┐
│Commands│ │ Protocol │ │ Storage  │
│(UI/IO) │ │(Lifecycle│ │(Git Refs)│
│        │ │ +Stats)  │ │          │
└────┬───┘ └────┬─────┘ └────┬─────┘
     │          │             │
     └──────────┼─────────────┘
                ▼
         ┌───────────┐
         │ pkg/events│  ← Public types: Event, Session, Manifest
         │ (Protocol)│     7 event types, hunk attribution
         └───────────┘
```

### Data Flow

1. **Start:** `git witness start` creates session directory under `.git/agent-sessions/<id>/` with `session.json` + empty `events.jsonl`
2. **Emit:** Events are appended as JSONL lines to `events.jsonl` (fast file append)
3. **Seal:** Session is finalized — events are hashed (SHA-256), stats computed, manifest written as git blob, ref created at `refs/agent-witnesses/<session-id>`
4. **Query:** Commands like `explain`, `trace`, `blame` read sealed manifests from git refs or active sessions from filesystem

### Storage Model

- **Active sessions:** Filesystem files under `.git/agent-sessions/` (fast append for events)
- **Sealed sessions:** Git objects referenced by `refs/agent-witnesses/<session-id>` (content-addressed, pushable, verifiable)
- **Evidence does NOT push by default** — teams opt in via `git witness init --with-push` or `git witness push`

### Event Protocol (v0.2.0)

Seven event types: `reasoning`, `tool_call`, `decision`, `edit`, `test`, `error`, `checkpoint`. Edit events carry hunk-level attribution data for line-level blame. Events are stored as JSONL with summary (always) + detail (optional verbose).

### Dependencies

- **github.com/spf13/cobra** — CLI framework
- **github.com/spf13/pflag** — POSIX flag parsing (cobra dependency)
- **Git CLI** — Shelled out to for plumbing operations (hash-object, update-ref, cat-file, for-each-ref)

---

## 6. Configuration

**Config files:**

- `go.mod` — Go module definition (module `github.com/andrewmonson/git-witness`, Go 1.25.0)
- `Makefile` — Build targets with ldflags for version injection
- `.goreleaser.yaml` — Cross-platform release builds (linux/darwin/windows, amd64/arm64), Homebrew tap
- `.aiw.json` — AIW workflow configuration (IDE: both Cursor and Claude Code)
- `.gitignore` — Standard Go + IDE + AIW ignores

**Environment variables:**

- `VERSION` — Override build version (default: `dev`)
- `COMMIT` — Override build commit hash (default: auto-detected from `git rev-parse`)
- `DATE` — Override build date (default: auto-detected)
- `GOPATH` — Used by `make install` for binary destination
- `CGO_ENABLED` — Set to `0` in build (static binary)

---

## 7. Current Status & Gaps

**Version:** 0.2.0-dev (pre-release, 2 prior commits on main)

**What works:**
- All 14 commands are functional and smoke-tested
- Core protocol: session lifecycle (start → emit → seal)
- SHA-256 content-addressed verification (Level 1)
- Single binary (4.6MB), works as `git witness <cmd>`

**What's missing:**
- Zero test coverage (no unit, integration, or e2e tests)
- No real provider adapters (only directory stubs)
- No CI/CD pipeline
- No Git AI compatibility layer
- No `audit` command
- No Level 2 verification (GPG/SSH signing)
- No diff-inferred attribution fallback
- `internal/adapters/` and `internal/verify/` are empty
- `scripts/` and `test/` directories are empty

**Next milestone:** v0.3.0 — Tests + CI + first installable release (see `.aiw/planning/ROADMAP.md`)

---

_Generated by `/aiw-init` — Review and refine before committing._
