# Evidence Protocol

git-witness uses a structured event protocol (v0.2.0) to capture evidence from AI coding sessions. Events are stored as JSONL (one JSON object per line) and sealed into content-addressed git objects.

## Data Model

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

## Event Types

| Type | Purpose | Key Fields |
|---|---|---|
| `reasoning` | Agent thought process | summary, detail |
| `tool_call` | Tool invocation | tool, target, summary, detail, duration_ms |
| `decision` | Choice between alternatives | summary, alternatives, rationale |
| `edit` | File modification | target, hunks, lines_changed, summary |
| `test` | Test execution | passed, summary, detail |
| `error` | Failure or unexpected condition | summary, detail |
| `checkpoint` | Significant milestone | summary |

Every event has a **timestamp** (`ts`), **type**, and **summary** (always present). The optional **detail** field provides verbose information for deep inspection.

## JSONL Format

Events are stored one per line in JSONL format:

```json
{"ts":"2026-03-10T14:23:01Z","type":"reasoning","summary":"Checking for existing rate limiting"}
{"ts":"2026-03-10T14:23:02Z","type":"tool_call","tool":"read_file","target":"src/api/users.ts","summary":"Read endpoint implementation"}
{"ts":"2026-03-10T14:23:03Z","type":"decision","summary":"Use express-rate-limit middleware","alternatives":["Custom token bucket","nginx-level limiting"],"rationale":"Simplest for per-route config"}
```

## Edit Events and Hunk Attribution

Edit events carry hunk-level attribution data, enabling line-level blame:

```json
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

1. **Agent-emitted (precise):** Provider adapters capture the exact diff the agent produced. This is the preferred path.
2. **Diff-inferred (fallback):** At seal/commit time, `git diff --cached` attributes all hunks in the diff to the active session's agent. Less precise but works without adapter cooperation.

## Session Manifest

Generated at seal time, the manifest summarizes the session and provides the cryptographic anchor:

```json
{
  "session": {
    "id": "...",
    "provider": "...",
    "model": "...",
    "branch": "...",
    "task": "..."
  },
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

The `events_hash` is the SHA-256 hash of the `events.jsonl` file. If anyone modifies the events after sealing, the hash won't match — proving tampering. See [Verification](verification.md) for details.

## Storage

```
.git/
├── agent-sessions/           # active sessions (working state)
│   └── <session-id>/
│       ├── session.json
│       └── events.jsonl
└── refs/
    └── agent-witnesses/      # sealed sessions (git objects, pushable)
        └── <session-id>      # ref → blob containing manifest JSON
```

Active sessions live on the filesystem for fast event appends. Sealed sessions are stored as git objects — content-addressed, pushable, and verifiable.
