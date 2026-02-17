# git-witness

**Tamper-evident evidence trails for AI agent commits.**

```bash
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

## Three Questions

git-witness answers three questions about AI-generated code:

| Question | Command | What you learn |
|---|---|---|
| **Why?** | `git witness explain <commit>` | Decisions, reasoning, alternatives |
| **What?** | `git witness trace <session>` | Full session timeline |
| **Who?** | `git witness blame <file>` | Line-level agent vs human attribution |

## Next Steps

- [Install git-witness](getting-started/installation.md) and run your first session
- [Quick Start](getting-started/quickstart.md) — a hands-on walkthrough
- [Command Reference](commands/index.md) — all 14 commands
- [Concepts](concepts/evidence-protocol.md) — understand the evidence protocol
