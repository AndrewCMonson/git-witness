# git-witness Design Document

**Date:** 2026-02-17
**Status:** Active
**Version:** 0.2.0 (unified model)

---

## Vision

git-witness is the unified answer to three questions about AI-generated code:

1. **"Why did the agent make this decision?"** — Decision provenance with alternatives and rationale
2. **"What happened during this session?"** — Session replay with timeline and checkpoints
3. **"Which lines did AI write?"** — Line-level attribution with blame integration

One tool, one event protocol, three views of the same evidence.

---

## North Star UX

```
# Normal git — the code change
git show abc1234

# git-witness — the evidence behind it
git witness explain abc1234     # why: decisions, reasoning, alternatives
git witness trace ses_xyz       # what: full session timeline
git witness blame src/api.ts    # who: line-level agent vs human attribution
```

Agents work in branches and produce normal commits. Humans review via normal diffs and PRs. git-witness adds a tamper-evident "why + evidence + attribution" layer on top — without forking git.

---

## Architecture

### Data Model

```
Session (container)
├── session.json              # metadata: provider, model, branch, task, timing
├── events.jsonl              # ordered event stream (the evidence)
│   ├── reasoning events      # agent thought process
│   ├── tool_call events      # tool invocations + results
│   ├── decision events       # choices with alternatives + rationale
│   ├── edit events           # file modifications with hunk attribution
│   ├── test events           # test execution results
│   ├── error events          # failures and unexpected conditions
│   └── checkpoint events     # significant milestones
└── manifest.json             # sealed summary: hashes, stats, files touched
```

### Storage

```
.git/
├── agent-sessions/           # active sessions (working state, not in object store)
│   └── <session-id>/
│       ├── session.json
│       └── events.jsonl
└── refs/
    └── agent-witnesses/      # sealed sessions (git objects, pushable)
        └── <session-id>      # ref → blob containing manifest JSON
```

Active sessions are filesystem files (fast append for events). Sealed sessions are git objects (content-addressed, pushable, verifiable).

### Three Views

```
                    ┌──────────────────────────────────┐
                    │         Witness Session           │
                    │  (events.jsonl + session.json)    │
                    └──────────┬───────────────────────┘
                               │
              ┌────────────────┼────────────────┐
              │                │                │
              ▼                ▼                ▼
     ┌────────────┐   ┌──────────────┐   ┌─────────────┐
     │   TRACE    │   │   EXPLAIN    │   │    BLAME    │
     │  "what"    │   │    "why"     │   │   "who"     │
     │            │   │              │   │             │
     │ Timeline   │   │ Decisions +  │   │ Line-level  │
     │ of all     │   │ reasoning +  │   │ attribution │
     │ actions    │   │ alternatives │   │ per file    │
     └────────────┘   └──────────────┘   └─────────────┘

              git witness trace    git witness explain    git witness blame
              git witness replay   git witness explain -v git witness stats
```

---

## Event Protocol v0.2.0

### Event Types

| Type | Purpose | Key Fields |
|---|---|---|
| `reasoning` | Agent thought process | summary, detail |
| `tool_call` | Tool invocation | tool, target, summary, detail, duration_ms |
| `decision` | Choice between alternatives | summary, alternatives, rationale |
| `edit` | File modification | target, hunks, lines_changed, summary |
| `test` | Test execution | passed, summary, detail |
| `error` | Failure or unexpected condition | summary, detail |
| `checkpoint` | Significant milestone | summary |

### Edit Events with Hunk Attribution

Edit events carry hunk-level attribution data, enabling line-level blame:

```jsonl
{
  "ts": "2026-03-10T14:23:05Z",
  "type": "edit",
  "target": "src/api/users.ts",
  "summary": "Added rate limiting middleware",
  "lines_changed": 12,
  "hunks": [
    {"start": 15, "count": 12, "type": "add"},
    {"start": 45, "count": 3, "type": "modify"}
  ]
}
```

Hunk data is captured via two strategies:

1. **Agent-emitted (precise):** Provider adapters capture the exact diff the agent produced. Claude Code hooks know which lines were edited. This is the preferred path.

2. **Diff-inferred (fallback):** At seal/commit time, `git diff --cached` attributes all hunks in the diff to the active session's agent. Less precise but works without adapter cooperation.

### Session Manifest

Generated at seal time. Contains:

```json
{
  "session": { "id": "...", "provider": "...", "model": "...", "branch": "...", "task": "..." },
  "event_count": 24,
  "events_hash": "sha256:...",
  "summary": {
    "reasoning_count": 8,
    "tool_calls": 10,
    "decisions": 3,
    "edits": 2,
    "tests": 1,
    "files_touched": ["src/api/users.ts", "src/middleware/rateLimit.ts"],
    "lines_added": 46,
    "lines_removed": 3,
    "duration_seconds": 82
  },
  "commits": ["abc1234"],
  "signature": ""
}
```

---

## Commands

### Session Lifecycle

| Command | Purpose |
|---|---|
| `git witness init` | Set up repo (session dir, hooks, optional push refspec) |
| `git witness start` | Begin a new session |
| `git witness emit` | Record an event (used by adapters and scripts) |
| `git witness seal` | Finalize session, compute hashes, store in git refs |

### The Three Questions

| Command | Question | Description |
|---|---|---|
| `git witness explain <commit>` | Why? | Show decisions, reasoning, alternatives for a commit |
| `git witness trace <session>` | What? | Full event timeline with filtering |
| `git witness replay <session>` | What? (narrative) | Step-by-step playback with timing |
| `git witness blame <file>` | Who? | Line-level agent vs human attribution |

### Inspection & Aggregation

| Command | Description |
|---|---|
| `git witness list` | List sessions (active + sealed) |
| `git witness stats` | Attribution summary (lines by agent/human, sessions, models) |
| `git witness log` | git log with witness metadata inline |

### Integrity & Compliance

| Command | Description |
|---|---|
| `git witness verify <session>` | Cryptographic verification (Level 1: hash, Level 2: signature) |
| `git witness audit [--branch]` | Compliance report across sessions |

### Integration

| Command | Description |
|---|---|
| `git witness adapter install <name>` | Install provider adapter |
| `git witness adapter list` | List available/installed adapters |
| `git witness compat git-ai export` | Export attribution in Git AI note format |
| `git witness compat git-ai import` | Import Git AI notes into witness sessions |
| `git witness push` | Push witness refs to remote |

---

## Blame Design

### How blame works

`git witness blame <file>` cross-references two data sources:

1. **Standard git blame** — which commit last touched each line
2. **Witness edit events** — which hunks in those commits were agent-produced

For each line:
- If the commit that last touched it has a witness session AND the line falls within an agent-attributed hunk → **agent**
- Otherwise → **human**

### Output format

```
$ git witness blame src/api/users.ts
 15 │ abc1234 │ agent/claude-opus-4-6 │ const limiter = rateLimit({
 16 │ abc1234 │ agent/claude-opus-4-6 │   windowMs: 15 * 60 * 1000,
 17 │ abc1234 │ agent/claude-opus-4-6 │   max: 100,
 18 │ abc1234 │ agent/claude-opus-4-6 │ });
 19 │ def5678 │ human                 │ // Reduced from 100 to 50
 20 │ def5678 │ human                 │   max: 50,
```

### Flags

```
git witness blame <file>             # full file
git witness blame <file> -L 15,20    # line range
git witness blame <file> --json      # machine-readable
git witness blame <file> --stats     # summary only (X% agent, Y% human)
```

---

## Replay Design

### How replay works

`git witness replay <session>` reads the event stream and presents it as a narrative with relative timing:

```
$ git witness replay ses_2026-03-10
Session: ses_2026-03-10 (claude-code / claude-opus-4-6)
Task: "add rate limiting to /api/users"
Duration: 1m 22s | Events: 24 | Files: 2 | Lines: +46 -3

[+0:00] Started session
[+0:03] Read src/api/users.ts (247 lines)
[+0:05] Read src/middleware/auth.ts (89 lines)
[+0:08] Searched for "rate limit" across codebase (0 results)
[+0:12] DECISION: Use express-rate-limit middleware
        Rejected: custom token bucket (complex), nginx-level (no per-route control)
        Rationale: Simplest approach for per-route configuration
[+0:45] Edit src/api/users.ts (+12 lines at L15)
[+1:02] Edit src/middleware/rateLimit.ts (new file, +34 lines)
[+1:15] Tests: 42/42 passing
[+1:20] CHECKPOINT: Implementation complete
[+1:22] Session sealed

Evidence: sha256:a1b2c3d4... (verified)
```

### Flags

```
git witness replay <session>            # full narrative
git witness replay <session> --brief    # decisions + edits only
git witness replay <session> --json     # machine-readable timeline
```

---

## Stats Design

### How stats works

`git witness stats` aggregates attribution data across all witnessed commits:

```
$ git witness stats
Lines of code attribution (current branch):
  Agent-authored:  1,247 lines (34%)
  Human-authored:  2,453 lines (66%)

By model:
  claude-opus-4-6:   892 lines (72% of agent lines)
  gpt-5.2:           355 lines (28% of agent lines)

Sessions: 12 total (8 sealed, 4 active)
Decisions recorded: 47
Files touched by agents: 23

$ git witness stats --author
  agent/claude-opus-4-6     892 lines    8 sessions    31 decisions
  agent/gpt-5.2             355 lines    4 sessions    16 decisions
  human                   2,453 lines    —
```

---

## Git AI Compatibility

### Why

Git AI (v3.0.0) is an emerging open standard for AI code attribution. Supporting it gives git-witness users interop with Git AI dashboards and tools, and gives Git AI users a migration path to richer evidence trails.

### Export

`git witness compat git-ai export` writes git notes in Git AI format:

```
# For each witnessed commit, create a note at refs/notes/git-ai
git notes --ref=git-ai add -m "git-ai-version: 3.0.0
thread-hash: <session-id-hash>
lines-added: 46
lines-removed: 3
agent: claude-code
model: claude-opus-4-6" <commit-sha>
```

### Import

`git witness compat git-ai import` reads existing Git AI notes and creates minimal witness sessions from them (attribution only, no reasoning — since Git AI doesn't capture that).

---

## Verification Levels

### Level 1: Content-Addressed (v0.1.0 — implemented)

Every evidence file is a git blob (content-addressed by SHA). The manifest lists the events hash. If anyone changes the events file, the hash won't match.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Hash: sha256:a1b2c3d4...
```

### Level 2: Signed (planned)

The manifest is GPG/SSH signed by the agent's identity key. Proves the evidence was produced by the agent that claims it.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Level 2 (signed): signature valid (key: agent@claude-code)
```

---

## Push Semantics

Evidence refs do NOT push by default. Teams opt in.

### Opt-in methods

```bash
# At init time
git witness init --with-push

# Manual configuration
git config --local --add remote.origin.push "+refs/agent-witnesses/*:refs/agent-witnesses/*"

# Explicit push
git witness push
```

### Why opt-in

- Teams choose their transparency level
- Avoids surprise storage costs on remotes
- Allows local-only use for personal projects
- Gradual adoption within organizations

---

## Competitive Positioning

| | Entire CLI | Git AI | git-witness |
|---|---|---|---|
| "What happened?" | Session checkpoints | No | Trace + Replay |
| "Which lines?" | No | Git notes (commit-level) | Hunk-level blame |
| "Why this decision?" | No | No | Decision events + alternatives |
| Storage cost | ~1MB/turn | <1% repo | <1% (summarized) |
| Verification | None | None | SHA-256 + optional signing |
| Policy integration | None | None | AIW-compatible |
| Git AI compat | No | Native | Import/export |
| Binary size | 15MB | ~5MB | 3.1MB |

---

## Implementation Priority

| # | Item | Effort | Answers |
|---|---|---|---|
| 1 | Hunk attribution in edit events | Medium | Blame foundation |
| 2 | `blame` command | Medium | "Who wrote this line?" |
| 3 | Session summary at seal time | Small | "What happened?" (quick) |
| 4 | `replay` command | Medium | "What happened?" (detailed) |
| 5 | `stats` command | Small | All three (aggregate) |
| 6 | `log` command | Small | All three (inline) |
| 7 | Diff-inferred attribution fallback | Medium | Blame without adapters |
| 8 | Git AI compat layer | Medium | Adoption bridge |
| 9 | `audit` command | Small | Compliance |
| 10 | `push` command | Small | Team sharing |

---

## Change Log

### 2026-02-17

- Initial design document
- Unified three-question model (why + what + who)
- Event protocol v0.2.0 with hunk attribution
- Blame, replay, stats, log command designs
- Git AI compatibility layer design
- Competitive positioning vs Entire CLI and Git AI
