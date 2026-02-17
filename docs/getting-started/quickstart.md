# Quick Start

This walkthrough takes you through a complete git-witness session: initializing, recording events, sealing, and querying.

## Initialize

In any git repository:

```bash
git witness init
```

This creates the session storage directory (`.git/agent-sessions/`) and installs a `prepare-commit-msg` hook to package evidence at commit time.

## Start a Session

```bash
git witness start --provider claude-code --task "refactor auth module"
```

This creates a new session and prints the session ID. The session tracks all events emitted until it is sealed.

## Emit Events

Events are emitted by provider adapters automatically, or manually via the CLI:

```bash
# Record reasoning
git witness emit --session <id> -t reasoning -s "Analyzing current auth flow"

# Record a decision with alternatives
git witness emit --session <id> -t decision \
  -s "Use JWT instead of sessions" \
  --alternatives "sessions,OAuth tokens" \
  --rationale "Stateless, scales horizontally"

# Record a tool call
git witness emit --session <id> -t tool_call \
  -s "Read endpoint implementation" \
  --tool read_file --target src/api/users.ts

# Record an edit
git witness emit --session <id> -t edit \
  -s "Added rate limiting middleware" \
  --target src/api/users.ts

# Record test results
git witness emit --session <id> -t test -s "All tests passing (42/42)"
```

## Seal the Session

```bash
git witness seal <session-id>
```

Sealing finalizes the session: computes the SHA-256 hash of all events, generates a manifest, and stores it as a git object under `refs/agent-witnesses/<session-id>`.

!!! tip
    Sealing also happens automatically at commit time via the `prepare-commit-msg` hook installed by `git witness init`.

## Query the Evidence

Once sealed, you can query the evidence trail:

```bash
# Why was this commit made?
git witness explain <commit>
git witness explain <commit> --verbose

# What happened during the session?
git witness trace <session-id>
git witness trace <session-id> --filter decision

# Verify evidence integrity
git witness verify <session-id>

# List all sessions
git witness list
```

## What's Next

- [Command Reference](../commands/index.md) — detailed docs for all 14 commands
- [Evidence Protocol](../concepts/evidence-protocol.md) — understand event types and the JSONL format
- [Verification](../concepts/verification.md) — how tamper detection works
