# Query Commands

These commands answer the three questions about AI-generated code: Why? What? Who?

## explain

Show the reasoning behind an agent commit.

```bash
git witness explain <commit> [--verbose]
```

Reads the witness trailers from a commit and displays the agent's reasoning, decisions, and evidence trail in a human-readable format. By default shows summarized output. Use `--verbose` for full detail.

### Flags

| Flag | Description |
|---|---|
| `--verbose` | Show full detail including reasoning chains and tool outputs |

### Examples

```bash
# Summarized view
git witness explain abc1234

# Full detail
git witness explain abc1234 --verbose
```

---

## trace

Show the full event timeline for a session.

```bash
git witness trace <session-id> [--filter <type>] [--verbose]
```

Displays every event in a witness session chronologically. By default shows summarized output (event type + summary). Use `--verbose` for full detail including tool output and reasoning.

### Flags

| Flag | Description |
|---|---|
| `--filter` | Filter events by type (e.g., `decision`, `edit`, `tool_call`) |
| `--verbose` | Show full detail for each event |

### Examples

```bash
# Full timeline
git witness trace ses_abc123

# Only decisions
git witness trace ses_abc123 --filter decision

# Detailed timeline
git witness trace ses_abc123 --verbose
```

---

## replay

Step-by-step narrative playback of a session.

```bash
git witness replay <session-id> [--brief] [--json]
```

Presents the session as a human-readable narrative with relative timing, highlighting decisions, edits, and checkpoints. More narrative than `trace` — designed for understanding the flow of an agent's work rather than inspecting individual events.

### Flags

| Flag | Description |
|---|---|
| `--brief` | Show decisions and edits only |
| `--json` | Machine-readable timeline |

### Example Output

```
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

---

## blame

Show line-level agent vs human attribution.

```bash
git witness blame <file> [-L <start>,<end>] [--json] [--stats]
```

Cross-references git blame with witness edit events to show which lines were written by AI agents and which by humans. For each line, shows the commit, author attribution (agent model or "human"), and the line content.

### How It Works

For each line in the file:

1. Standard `git blame` identifies which commit last touched the line
2. Witness edit events identify which hunks in those commits were agent-produced
3. If the commit has a witness session AND the line falls within an agent-attributed hunk, it's marked as **agent**
4. Otherwise, it's marked as **human**

### Flags

| Flag | Description |
|---|---|
| `-L <start>,<end>` | Show attribution for a line range only |
| `--json` | Machine-readable output |
| `--stats` | Summary only (X% agent, Y% human) |

### Example Output

```
$ git witness blame src/api/users.ts
 15 │ abc1234 │ agent/claude-opus-4-6 │ const limiter = rateLimit({
 16 │ abc1234 │ agent/claude-opus-4-6 │   windowMs: 15 * 60 * 1000,
 17 │ abc1234 │ agent/claude-opus-4-6 │   max: 100,
 18 │ abc1234 │ agent/claude-opus-4-6 │ });
 19 │ def5678 │ human                 │ // Reduced from 100 to 50
 20 │ def5678 │ human                 │   max: 50,
```
