# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

git-witness is a Go CLI tool that attaches tamper-evident evidence trails to commits produced by AI coding agents. It records reasoning, decisions, tool calls, and line-level attribution alongside commits, answering three questions: "Why?" (decisions), "What?" (session timeline), and "Who?" (line-level attribution).

**Status:** Pre-release (v0.2.0), ~2,300 LOC, zero tests.

## Build & Development Commands

```bash
make build          # Compile to bin/git-witness (CGO_ENABLED=0, stripped)
make test           # go test ./... -v -race
make lint           # golangci-lint run ./...
make clean          # Remove bin/ and dist/
make install        # Copy binary to $GOPATH/bin or /usr/local/bin
make dev            # Quick dev build
```

Run a single test (when tests exist):
```bash
go test ./internal/protocol/ -run TestFunctionName -v
```

Build injects version metadata via ldflags: `-X main.version`, `-X main.commit`, `-X main.date`.

## Architecture

### Data Flow
```
Agent emits events → JSONL file (.git/agent-sessions/<id>/events.jsonl)
  → seal creates manifest with SHA-256 hash → stored as git blob at refs/agent-witnesses/<id>
  → query commands (explain, trace, replay, blame, stats) read from either location
```

### Package Structure

- **`cmd/git-witness/main.go`** — Entry point, registers all cobra commands
- **`pkg/events/events.go`** — Public event protocol v0.2.0: 7 event types (`reasoning`, `tool_call`, `decision`, `edit`, `test`, `error`, `checkpoint`), `Session`, `Manifest`, `Hunk` structs
- **`internal/protocol/`** — Session lifecycle (`session.go`: Create, AppendEvent, ReadSession, ReadEvents, Seal) and stats aggregation (`stats.go`: ComputeStats)
- **`internal/storage/refs.go`** — Git object persistence via `exec.Command("git", ...)` plumbing (hash-object, update-ref, cat-file, for-each-ref)
- **`internal/commands/`** — 14 cobra command implementations (~1,700 LOC total)
- **`adapters/`** — Provider adapter stubs (claude-code, cursor, codex) — not yet implemented

### Storage Model

- **Active sessions:** Filesystem at `.git/agent-sessions/<session-id>/` (session.json + events.jsonl)
- **Sealed sessions:** Git objects at `refs/agent-witnesses/<session-id>` (manifest blob)
- **No external database.** All state lives in the git repo.

### Key Design Decisions

- **Zero external deps for core logic** — only cobra/pflag for CLI. Events, protocol, storage, verification are stdlib-only.
- **Git plumbing via exec.Command** — uses `git hash-object`, `git update-ref`, etc. instead of go-git library. Migration to go-git planned for v0.6.0.
- **Content-addressed verification** — events file SHA-256 stored in manifest. Hash mismatch proves tampering.
- **Opt-in push** — witness refs don't push by default. `git witness push` or refspec config required.

### 14 CLI Commands

Lifecycle: `init` → `start` → `emit` (repeated) → `seal`
Query: `explain` (why), `trace` (what), `replay` (narrative), `blame` (who), `stats` (summary), `log` (decorated git log)
Infrastructure: `list`, `verify`, `adapter`, `push`

## Design Reference

Comprehensive spec lives at `docs/DESIGN.md` (430 lines) — consult for protocol details, event schemas, blame algorithm, and implementation phases.

## Release Pipeline

`.goreleaser.yaml` builds for Linux/macOS/Windows × amd64/arm64 with Homebrew tap publishing.

---

<!-- AIW-MANAGED: Do not modify between markers -->
<!-- Regenerate: aiw setup -->
# AIW Workflow Instructions

AIW (AI Workflow) is a control plane CLI that defines, constrains, and records AI workflow behavior. This section provides workflow conventions for autonomous AI agents.

## Command Execution Model

- **Human commands** (`/aiw-*` without `-agent-`): Single-step execution. Execute one command, produce artifact, STOP. Wait for user direction.
- **Agent commands** (`/aiw-agent-*` except execute): Single-step tools. Execute one phase, produce its artifact, STOP.
- **Execute command** (`/aiw-agent-execute`): Full pipeline orchestrator. Asks clarifying questions, builds design doc, creates bite-sized implementation plan, then executes in batches with review checkpoints. This is the only command that auto-chains.

## First Action on Any Task

**Run `aiw gate status plan` before doing anything else.** Before entering plan mode, before reading code, before any implementation. The gate checks whether a design doc exists for the current branch. If it fails, run `/aiw-agent-feature-plan` first.

## Lifecycle Pipeline

The full pipeline (triggered by `/aiw-agent-execute`):

```
clarify → design doc → [approve] → implementation plan → execute (batched) → pre-commit → evaluate → fix → commit → pre-pr → gate → STOP
```

| Phase               | Command                            | Artifact                                       | Verify With              |
|---------------------|------------------------------------|-------------------------------------------------|--------------------------|
| Clarify             | Ask questions (one at a time)      | User answers                                   | Questions resolved       |
| Design Doc          | `/aiw-agent-feature-plan`          | `.aiw/artifacts/feature_plans/<id>.md`         | `aiw gate status plan`   |
| Approve             | Present design to user             | User approval                                  | User says "yes"          |
| Impl Plan           | `/aiw-agent-implementation-plan`   | `.aiw/artifacts/implementation_plans/<id>.md`  | File exists              |
| Execute             | Code edits (batched, 3 tasks)      | Modified source files + test results           | Tests pass per batch     |
| Pre-commit          | `/aiw-agent-pre-commit`            | `.aiw/artifacts/receipts/pre_commit/<id>.md`   | File exists, no blockers |
| Evaluate            | Sub-agent reviews receipt          | Verdict: proceed/fix/stop                      | Sub-agent verdict        |
| Fix                 | Code edits + re-test               | Updated source files (max 3 retries)           | Tests pass               |
| Commit              | `/aiw-agent-commit`                | Git commit                                     | `git log -1`             |
| Pre-PR              | `/aiw-agent-pre-pr`                | `.aiw/artifacts/reviews/{SHA}.md`              | `aiw gate status pr`     |
| Gate                | `aiw gate status pr`               | Gate result                                    | Exit code 0              |
| STOP                | Report to human                    | Summary of work done                           | —                        |

> **PR creation is human-only.** Autonomous agents must NEVER create pull requests. After the gate passes, stop and report the summary to the human. The human decides when and how to create the PR.

## Iron Laws (Non-Negotiable)

Each phase has an iron law. These are hard gates — not guidelines, not suggestions.

| Phase          | Iron Law                                                |
| -------------- | ------------------------------------------------------- |
| **Plan**       | NO IMPLEMENTATION WITHOUT A DESIGN DOC ON DISK FIRST   |
| **Impl Plan**  | NO EXECUTION WITHOUT A BITE-SIZED IMPLEMENTATION PLAN  |
| **Pre-commit** | NO COMMIT WITHOUT A PRE-COMMIT RECEIPT                  |
| **Commit**     | NO COMMIT WITHOUT VERIFYING PRE-COMMIT RECEIPT EXISTS   |
| **Review**     | EVERY FINDING MUST CITE FILE PATH AND OBSERVED SIGNAL   |
| **Pre-PR**     | NO PR WITHOUT A REVIEW ARTIFACT FOR HEAD SHA            |
| **Refactor**   | NO REFACTOR WITHOUT PASSING TESTS BEFORE AND AFTER      |
| **Debug**      | NO FIX WITHOUT ROOT CAUSE INVESTIGATION FIRST           |

If you find yourself thinking "this is too small to need a plan" or "tests pass so I can skip the receipt" — that is a rationalization. The iron law applies regardless.

## Gate Points

Use `aiw gate status {gate-name}` to verify gates programmatically.

| Gate Checkpoint  | Required Artifact                            | Action if Missing             | Verify Command           |
| ---------------- | -------------------------------------------- | ----------------------------- | ------------------------ |
| Before implement | Design doc in `feature_plans/`               | Run `/aiw-agent-feature-plan` | `aiw gate status plan`   |
| Before commit    | Pre-commit receipt in `receipts/pre_commit/` | Run `/aiw-agent-pre-commit`   | `aiw gate status commit` |
| Before PR        | Pre-PR review in `reviews/{SHA}.md`          | Run `/aiw-agent-pre-pr`       | `aiw gate status pr`     |
| Before branch    | Gate: `branch-create` (default: proceed)     | Policy check via gitAgent     | `aiw gate status branch`   |
| Before merge     | Gate: `merge` (default: human-required)      | Policy check via gitAgent     | `aiw gate status merge`    |
| Before worktree  | Gate: `worktree-create` (default: proceed)   | Policy check via gitAgent     | `aiw gate status worktree` |

## Artifact Production is Mandatory

Every workflow step that specifies an artifact **must** produce that artifact. The artifact file on disk is the durable record — chat output is ephemeral and does not satisfy gate requirements. If an artifact was not written to disk, the step did not happen.

## Two-Artifact Planning

Feature work produces two artifacts:

1. **Design Doc** (`/aiw-feature-plan` or `/aiw-agent-feature-plan`): The "what and why" — goals, constraints, ACs, approach, alternatives, risks, file-by-file change list.
2. **Implementation Plan** (`/aiw-implementation-plan` or `/aiw-agent-implementation-plan`): The "how" — bite-sized tasks with exact file paths, exact commands, exact test expectations. Each step is 2-5 minutes.

The design doc is approved before the implementation plan is written.

## Pre-PR Review: Two-Stage Process

The `/aiw-agent-pre-pr` command runs a two-stage review:

1. **Stage 1 — Spec Compliance:** Verifies the implementation matches the design doc (ACs, checklist, scope). If Stage 1 fails, Stage 2 is skipped.
2. **Stage 2 — Code Quality:** Architecture, correctness, security, maintainability, and testing review.

## Pre-Commit Retry Logic

If pre-commit reports blockers/majors: fix, re-test, re-run pre-commit. **Maximum 3 retry cycles.** If blockers persist, stop and request human intervention.

## Evaluate Phase: Sub-Agent Receipt Review

After pre-commit, spawn a **sub-agent** to review the receipt independently. Do not self-evaluate.

## Batch Execution

During `/aiw-agent-execute`, implementation is done in batches of 3 tasks. After each batch, report what was implemented and test output, then wait for feedback before continuing. This catches drift early instead of discovering problems after all tasks are done.

## Agent Commands

| Command                          | Type         | Description                                                        |
| -------------------------------- | ------------ | ------------------------------------------------------------------ |
| `/aiw-agent-execute`             | Orchestrator | Full pipeline: clarify → design → plan → execute (batched) → STOP |
| `/aiw-agent-feature-plan`        | Single-step  | Produce a design doc (goals, approach, ACs, file changes)          |
| `/aiw-agent-implementation-plan` | Single-step  | Produce bite-sized implementation plan from design doc             |
| `/aiw-agent-pre-commit`          | Single-step  | Produce a pre-commit receipt artifact                              |
| `/aiw-agent-commit`              | Single-step  | Stage and commit (verifies receipt first)                          |
| `/aiw-agent-review`              | Single-step  | Ad-hoc code review with findings artifact                          |
| `/aiw-agent-pre-pr`              | Single-step  | Two-stage pre-PR review artifact                                   |
| `/aiw-agent-refactor`            | Single-step  | Refactor with before/after test verification                       |
| `/aiw-agent-debug`               | Single-step  | Hypothesis-driven debugging with artifact                          |
| `aiw gate status`                | Utility      | Check gate status programmatically                                 |

## Git-for-Agents Operations

Agents can use the following CLI commands for git operations with policy enforcement:

| Command                            | Purpose                                         |
| ---------------------------------- | ----------------------------------------------- |
| `aiw worktree create <n> --branch` | Create isolated worktree (policy-enforced)      |
| `aiw worktree list`                | List managed worktrees                          |
| `aiw worktree status <name>`       | Show worktree status (dirty, artifacts, branch) |
| `aiw worktree destroy <name>`      | Clean up worktree (`--force` for dirty)         |
| `aiw branch create <name>`         | Create branch (`--from <base>`)                 |
| `aiw branch list`                  | List branches                                   |
| `aiw branch delete <name>`         | Delete branch (`--force` for unmerged)          |
| `aiw merge execute <src>`          | Merge with policy (`--target`, `--strategy`)    |
| `aiw merge check <src>`            | Dry-run conflict check                          |
| `aiw merge abort`                  | Abort in-progress merge                         |
| `aiw lock list`                    | List active resource locks                      |
| `aiw lock release <id>`            | Release a lock                                  |
| `aiw lock sweep`                   | Remove expired locks                            |

All `--json` flag supported for structured output. Worktree create and merge execute are policy-wrapped (gate check → lock acquire → operation → lock release).

## Multi-Agent Coordination

- **File-based locking:** Locks at `.aiw/locks/` prevent concurrent access to shared resources (branches, files). TTL-based with automatic expiry.
- **Worktree registry:** Metadata at `.aiw/worktrees/{name}.json` tracks agent ownership, status, and branch.
- **Config:** `agent.locks.ttl` (default 300s), `agent.locks.maxConcurrentWorktrees` (default 4), `agent.locks.protectedFiles` (default []).
- **Artifact schema v1.4:** Extended with `Agent-Id`, `Agent-Role`, `Worktree-Name`, `Worktree-Branch`, `Operation-Phase`, `Operation-Status` metadata fields.

## Safety Constraints

- No interactive prompts — if a decision cannot be made, stop and report.
- No destructive git operations (force-push, reset --hard, branch delete) without explicit human authorization.
- No PR creation — agents must never run `gh pr create`, `aiw pr create`, or equivalent. PR creation is always human-initiated.
- Never bypass Husky or AIW git hooks (no `--no-verify` and no `[aiw-skip]` tags).
- Only modify files within current task scope.
- Fail loudly — produce a failure report rather than silently continuing.

<!-- END AIW-MANAGED -->