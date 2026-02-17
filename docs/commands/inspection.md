# Inspection Commands

Commands for browsing sessions and summarizing attribution data.

## list

List all witness sessions.

```bash
git witness list
```

Shows all witness sessions — both active (in `.git/agent-sessions/`) and sealed (in `refs/agent-witnesses/`). Displays session ID, status, provider, task, and timestamp.

### Examples

```bash
git witness list
```

---

## stats

Show attribution summary across sessions.

```bash
git witness stats [--author]
```

Aggregates attribution data across all witness sessions, showing lines authored by agents vs humans, broken down by model.

### Flags

| Flag | Description |
|---|---|
| `--author` | Break down by individual agent/model |

### Example Output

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

## log

Git log with witness metadata inline.

```bash
git witness log
```

Shows recent commits with witness attribution inline. For witnessed commits, shows the session ID, provider, and model. For non-witnessed commits, shows standard git log output.

### Examples

```bash
git witness log
```
