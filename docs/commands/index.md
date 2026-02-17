# Command Reference

git-witness provides 14 commands organized into four categories.

## Session Lifecycle

Commands that manage the evidence session from start to finish.

| Command | Purpose |
|---|---|
| [`git witness init`](lifecycle.md#init) | Set up git-witness in the current repo |
| [`git witness start`](lifecycle.md#start) | Start a new evidence session |
| [`git witness emit`](lifecycle.md#emit) | Record an event to the active session |
| [`git witness seal`](lifecycle.md#seal) | Finalize session and store in git |

## Query — The Three Questions

Commands that answer the three questions about AI-generated code.

| Command | Question | Description |
|---|---|---|
| [`git witness explain`](query.md#explain) | Why? | Show decisions, reasoning, alternatives for a commit |
| [`git witness trace`](query.md#trace) | What? | Full event timeline with filtering |
| [`git witness replay`](query.md#replay) | What? (narrative) | Step-by-step playback with timing |
| [`git witness blame`](query.md#blame) | Who? | Line-level agent vs human attribution |

## Inspection and Aggregation

Commands for browsing and summarizing sessions.

| Command | Description |
|---|---|
| [`git witness list`](inspection.md#list) | List sessions (active + sealed) |
| [`git witness stats`](inspection.md#stats) | Attribution summary (lines by agent/human, sessions, models) |
| [`git witness log`](inspection.md#log) | Git log with witness metadata inline |

## Infrastructure

Commands for verification, integration, and sharing.

| Command | Description |
|---|---|
| [`git witness verify`](infrastructure.md#verify) | Cryptographic verification of evidence integrity |
| [`git witness adapter`](infrastructure.md#adapter) | Manage provider adapters |
| [`git witness push`](infrastructure.md#push) | Push witness refs to remote |
