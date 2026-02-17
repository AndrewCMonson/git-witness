# Attribution

git-witness provides line-level attribution to answer "which lines did AI write?" by cross-referencing git blame with witness edit events.

## How Blame Works

`git witness blame <file>` cross-references two data sources:

1. **Standard git blame** — which commit last touched each line
2. **Witness edit events** — which hunks in those commits were agent-produced

For each line:

- If the commit that last touched it has a witness session **AND** the line falls within an agent-attributed hunk → **agent**
- Otherwise → **human**

## Blame Output

```
$ git witness blame src/api/users.ts
 15 │ abc1234 │ agent/claude-opus-4-6 │ const limiter = rateLimit({
 16 │ abc1234 │ agent/claude-opus-4-6 │   windowMs: 15 * 60 * 1000,
 17 │ abc1234 │ agent/claude-opus-4-6 │   max: 100,
 18 │ abc1234 │ agent/claude-opus-4-6 │ });
 19 │ def5678 │ human                 │ // Reduced from 100 to 50
 20 │ def5678 │ human                 │   max: 50,
```

### Blame Flags

```bash
git witness blame <file>             # full file
git witness blame <file> -L 15,20    # line range
git witness blame <file> --json      # machine-readable
git witness blame <file> --stats     # summary only (X% agent, Y% human)
```

## Hunk Model

Attribution precision depends on how edit events capture hunks:

**Agent-emitted (precise):** Provider adapters capture the exact diff the agent produced. Claude Code hooks know which lines were edited. This is the preferred path and gives exact line-level attribution.

**Diff-inferred (fallback):** At seal/commit time, `git diff --cached` attributes all hunks in the diff to the active session's agent. Less precise — it attributes the entire commit's diff to the agent — but works without adapter cooperation.

## Stats Aggregation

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
```

### Stats by Author

```
$ git witness stats --author
  agent/claude-opus-4-6     892 lines    8 sessions    31 decisions
  agent/gpt-5.2             355 lines    4 sessions    16 decisions
  human                   2,453 lines    —
```
