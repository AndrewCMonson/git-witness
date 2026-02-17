# Infrastructure Commands

Commands for verification, provider integration, and sharing.

## verify

Verify the integrity of a witness session.

```bash
git witness verify <session-id>
```

Checks that the evidence trail for a session has not been tampered with.

### Verification Levels

**Level 1 — Content-Addressed (implemented):**
Recomputes the SHA-256 hash of the events file and compares it to the hash recorded in the manifest. If anyone changes the events file after sealing, the hash won't match.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Hash: sha256:a1b2c3d4...
```

**Level 2 — Signed (planned):**
Additionally verifies the cryptographic signature on the manifest. Proves the evidence was produced by the agent that claims it.

```
$ git witness verify ses_xyz
PASS  ses_xyz
  Level 1 (content-addressed): evidence hash matches
  Level 2 (signed): signature valid (key: agent@claude-code)
```

See [Verification Concepts](../concepts/verification.md) for details.

---

## adapter

Manage provider adapters.

```bash
git witness adapter <subcommand>
```

Install, list, and manage adapters for different AI coding providers. Adapters translate provider-specific hook events into the git-witness event protocol.

### Subcommands

#### adapter list

```bash
git witness adapter list
```

List available and installed adapters.

#### adapter install

```bash
git witness adapter install <adapter>
```

Install a provider adapter. Available adapters:

| Provider | Status | Mechanism |
|---|---|---|
| Claude Code | Planned | Post-tool-use hooks |
| Cursor | Planned | hooks.json integration |
| Codex | Planned | Filesystem conventions |
| Generic | Available | JSONL event file + commit hook |

---

## push

Push witness refs to remote.

```bash
git witness push
```

Pushes all witness refs (`refs/agent-witnesses/*`) to the remote. This is an explicit opt-in action — by default, witness refs are NOT pushed with regular `git push`.

### Push Semantics

Evidence refs do not push by default. Teams opt in via:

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
