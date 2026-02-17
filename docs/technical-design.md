# Design

The git-witness design document is the canonical technical specification for the project. It covers the full architecture, event protocol, command designs, and implementation roadmap.

## Overview

git-witness is the unified answer to three questions about AI-generated code:

1. **"Why did the agent make this decision?"** — Decision provenance with alternatives and rationale
2. **"What happened during this session?"** — Session replay with timeline and checkpoints
3. **"Which lines did AI write?"** — Line-level attribution with blame integration

One tool, one event protocol, three views of the same evidence.

## Architecture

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

## Design Document Sections

The full design document covers:

- **Event Protocol v0.2.0** — 7 event types, JSONL format, hunk attribution
- **Commands** — Session lifecycle, three-question queries, inspection, and integration
- **Blame Design** — Cross-referencing git blame with witness edit events
- **Replay Design** — Narrative playback with relative timing
- **Stats Design** — Attribution aggregation across sessions
- **Verification Levels** — Content-addressed (Level 1) and signed (Level 2)
- **Push Semantics** — Opt-in evidence sharing
- **Git AI Compatibility** — Import/export with the Git AI standard
- **Implementation Priority** — Ordered roadmap of remaining work

## Full Specification

The complete design document is maintained at [`docs/DESIGN.md`](https://github.com/andrewmonson/git-witness/blob/main/docs/DESIGN.md) in the repository.

Key concepts from the design are also documented in the Concepts section:

- [Evidence Protocol](concepts/evidence-protocol.md) — Event types, JSONL format, session manifest
- [Verification](concepts/verification.md) — Tamper detection and verification levels
- [Attribution](concepts/attribution.md) — Blame algorithm and stats aggregation
