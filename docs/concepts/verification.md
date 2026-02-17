# Verification

git-witness provides cryptographic verification of evidence trails to prove that session data has not been tampered with after sealing.

## Verification Levels

### Level 1: Content-Addressed (Implemented)

Every evidence file is a git blob (content-addressed by SHA). The manifest records the SHA-256 hash of the events file. If anyone changes the events file after sealing, the hash won't match.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Hash: sha256:a1b2c3d4...
```

This is free — git's content-addressing gives you this property automatically.

### Level 2: Signed (Planned)

The manifest is GPG/SSH signed by the agent's identity key. This proves the evidence was produced by the agent that claims it — not just that it hasn't been modified.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Level 2 (signed): signature valid (key: agent@claude-code)
```

## How It Works

When a session is sealed (`git witness seal`):

1. The SHA-256 hash of `events.jsonl` is computed
2. The hash is recorded in the session manifest
3. The manifest is stored as a git blob under `refs/agent-witnesses/<session-id>`

When verification runs (`git witness verify`):

1. The manifest is read from the git ref
2. The events hash is recomputed from the stored events
3. The recomputed hash is compared to the manifest's recorded hash
4. A match proves the events haven't been modified since sealing

## Tamper Detection

If evidence has been tampered with, verification fails:

```
$ git witness verify ses_xyz
FAIL  ses_xyz
  Level 1 (content-addressed): HASH MISMATCH
  Expected: sha256:a1b2c3d4...
  Actual:   sha256:e5f6g7h8...
```

## Push Semantics

Evidence refs do **not** push by default. Teams opt in to sharing:

```bash
# At init time
git witness init --with-push

# Manual configuration
git config --local --add remote.origin.push "+refs/agent-witnesses/*:refs/agent-witnesses/*"

# Explicit push
git witness push
```

### Why Opt-In?

- Teams choose their transparency level
- Avoids surprise storage costs on remotes
- Allows local-only use for personal projects
- Gradual adoption within organizations
