<!-- AIW-ARTIFACT -->
<!-- Schema: 1.4 -->
<!-- Type: implementation-plan -->
<!-- Workflow: implementation-plan -->
<!-- Origin-System: aiw -->
<!-- Origin-Kind: artifact -->
<!-- Origin-Subtype: implementation-plan -->
<!-- SHA: 042424411ab84ca90e6b7c2dd41a66db2f734b7c -->
<!-- Branch: main -->
<!-- Prompt: aiw-agent-implementation-plan -->
<!-- Policy: autonomous -->
<!-- Agent-Id: primary -->
<!-- Agent-Role: planner -->
<!-- Operation-Phase: plan -->
<!-- Operation-Status: success -->
<!-- Generated: 2026-02-17T00:00:00Z -->

<!-- AIW-RELATIONS -->
<!-- implements: feature-plan:2026-02-17_mkdocs-material-docs-site.md -->

# Implementation Plan: MkDocs Material Documentation Site

**Generated:** 2026-02-17
**Branch:** main
**Design Doc:** `.aiw/artifacts/feature_plans/2026-02-17_mkdocs-material-docs-site.md`
**Status:** Active
**Tasks:** 8 tasks, 24 total steps

---

## Notes

This is a documentation-only feature — no Go code changes. The standard TDD cycle (failing test → implementation → passing test) does not apply. Instead, the verification gate is `mkdocs build --strict` which validates all pages, links, and config. Tasks are ordered by dependency: infrastructure → content → modifications → verification.

---

### Task 1: Foundation — requirements, mkdocs.yml, directory structure

**AC Coverage:** AC1, AC8

**Files:**

- Create: `requirements-docs.txt`
- Create: `mkdocs.yml`
- Create: `docs/stylesheets/extra.css`

**Step 1: Create `requirements-docs.txt`**

```
mkdocs-material==9.6.7
```

**Step 2: Create `docs/stylesheets/extra.css`**

Minimal placeholder:

```css
/* git-witness docs — custom overrides */
```

**Step 3: Create `mkdocs.yml`**

Full MkDocs configuration with Material theme, navigation, search, code highlighting, dark/light toggle. Navigation structure:

```yaml
nav:
  - Home: index.md
  - Getting Started:
    - Installation: getting-started/installation.md
    - Quick Start: getting-started/quickstart.md
  - Commands:
    - Overview: commands/index.md
    - Lifecycle: commands/lifecycle.md
    - Query: commands/query.md
    - Inspection: commands/inspection.md
    - Infrastructure: commands/infrastructure.md
  - Concepts:
    - Evidence Protocol: concepts/evidence-protocol.md
    - Verification: concepts/verification.md
    - Attribution: concepts/attribution.md
  - Design: design.md
```

Theme features: dark/light toggle (`palette` with toggle), `content.code.copy`, `navigation.sections`, `navigation.expand`, `search.suggest`, `search.highlight`.

Markdown extensions: `pymdownx.highlight`, `pymdownx.superfences`, `pymdownx.tabbed`, `admonition`, `toc` with permalink.

---

### Task 2: Landing page and Getting Started section

**AC Coverage:** AC2, AC3

**Files:**

- Create: `docs/index.md`
- Create: `docs/getting-started/installation.md`
- Create: `docs/getting-started/quickstart.md`

**Step 1: Create `docs/index.md`**

Adapted from `README.md` (lines 1-38). Include:
- Hero section: project tagline, 4-line code example
- "The Problem" section (from README lines 14-15)
- "The Solution" section with 4 bullets (from README lines 19-24)
- "How It Works" diagram (from README lines 28-36)
- Links to Getting Started, Commands, Concepts sections

**Step 2: Create `docs/getting-started/installation.md`**

Content from `README.md` lines 42-51, expanded:
- `go install` method
- Build from source (`make build` + PATH export)
- Homebrew (planned — note that tap is configured in `.goreleaser.yaml`)
- Verify with `git witness --version`

**Step 3: Create `docs/getting-started/quickstart.md`**

Content from `README.md` lines 55-83, adapted into a walkthrough:
- Prerequisites (git repo)
- `git witness init`
- `git witness start` with flags explained
- `git witness emit` examples (reasoning, decision with alternatives)
- `git witness seal`
- Query examples: `explain`, `trace`, `verify`, `list`

---

### Task 3: Command reference pages

**AC Coverage:** AC4

**Files:**

- Create: `docs/commands/index.md`
- Create: `docs/commands/lifecycle.md`
- Create: `docs/commands/query.md`
- Create: `docs/commands/inspection.md`
- Create: `docs/commands/infrastructure.md`

**Step 1: Create `docs/commands/index.md`**

Overview page with table of all 14 commands (from `DESIGN.md` lines 162-204), grouped by category with links to detail pages.

**Step 2: Create `docs/commands/lifecycle.md`**

Document `init`, `start`, `emit`, `seal`. For each command:
- Synopsis (`git witness <cmd> [flags]`)
- Description (from Go command Long text)
- Flags/options
- Examples
- Source: command Long descriptions from `internal/commands/` files

**Step 3: Create `docs/commands/query.md`**

Document `explain`, `trace`, `replay`, `blame`. For each:
- Synopsis, description, flags, examples
- `explain`: from `DESIGN.md` lines 174-175, show `--verbose` flag
- `trace`: from `DESIGN.md` line 176, show `--filter` flag
- `replay`: from `DESIGN.md` lines 248-278, include sample output
- `blame`: from `DESIGN.md` lines 210-240, include sample output and flags

**Step 4: Create `docs/commands/inspection.md`**

Document `list`, `stats`, `log`. For each:
- Synopsis, description, flags, examples
- `stats`: include sample output from `DESIGN.md` lines 288-306

**Step 5: Create `docs/commands/infrastructure.md`**

Document `verify`, `adapter`, `push`. For each:
- Synopsis, description, flags, examples
- `verify`: include verification level output from `DESIGN.md` lines 342-358
- `adapter`: document subcommands `list` and `install`
- `push`: include opt-in semantics from `DESIGN.md` lines 362-385

---

### Task 4: Concepts section

**AC Coverage:** AC5

**Files:**

- Create: `docs/concepts/evidence-protocol.md`
- Create: `docs/concepts/verification.md`
- Create: `docs/concepts/attribution.md`

**Step 1: Create `docs/concepts/evidence-protocol.md`**

Content from `DESIGN.md` lines 96-157:
- Event Protocol v0.2.0 overview
- Event types table (7 types with purpose and key fields)
- Edit events with hunk attribution (JSONL example)
- Hunk capture strategies (agent-emitted vs diff-inferred)
- Session manifest schema (JSON example)
- Data model diagram (session structure)

**Step 2: Create `docs/concepts/verification.md`**

Content from `DESIGN.md` lines 336-358:
- Level 1: Content-addressed (SHA-256 hash verification)
- Level 2: Signed (GPG/SSH — planned)
- Example `verify` output for each level
- Push semantics and opt-in (from `DESIGN.md` lines 362-385)

**Step 3: Create `docs/concepts/attribution.md`**

Content from `DESIGN.md` lines 208-306:
- How blame works (cross-referencing git blame + witness edit events)
- Attribution algorithm (agent vs human per line)
- Output format with example
- Blame flags (`-L`, `--json`, `--stats`)
- Stats aggregation (lines by agent/human, by model)
- Stats example output

---

### Task 5: Design reference page

**AC Coverage:** AC6

**Files:**

- Create: `docs/design.md`

**Step 1: Create `docs/design.md`**

Bridge page that:
- Summarizes the design document's purpose and scope
- Links to the canonical `DESIGN.md` in the repo root (`docs/DESIGN.md` relative to repo)
- Lists the major sections of the design doc
- Notes this is the v0.2.0 unified model
- Includes the architecture diagram (from `DESIGN.md` lines 72-92)
- Points readers to concept pages for extracted topics

---

### Task 6: GitHub Actions workflow

**AC Coverage:** AC7

**Files:**

- Create: `.github/workflows/docs.yml`

**Step 1: Create `.github/workflows/docs.yml`**

Workflow that:
- Triggers on push to `main` with path filter: `docs/**`, `mkdocs.yml`, `requirements-docs.txt`
- Uses `actions/setup-python@v5` and `pip install -r requirements-docs.txt`
- Runs `mkdocs build --strict` as validation
- Deploys using `mkdocs gh-deploy --force`
- Sets permissions: `contents: write` for gh-pages push

---

### Task 7: Modify existing files

**AC Coverage:** AC9, AC10

**Files:**

- Modify: `Makefile` (append after line 28)
- Modify: `.gitignore` (append after line 4)
- Modify: `README.md` (insert after line 2)

**Step 1: Update `Makefile`**

Add to `.PHONY` declaration: `docs docs-serve`

Add after `dev` target:

```makefile
# Documentation
docs:
	mkdocs build --strict

docs-serve:
	mkdocs serve
```

**Step 2: Update `.gitignore`**

Add after `dist/` line (line 3):

```
site/
```

**Step 3: Update `README.md`**

Insert after line 2 (`Tamper-evident evidence trails for AI agent commits.`):

```markdown

> **[Read the docs](https://andrewmonson.github.io/git-witness/)** for full documentation, command reference, and concepts.
```

---

### Task 8: Verification

**AC Coverage:** AC11, AC12

**Step 1: Install dependencies**

```bash
pip install -r requirements-docs.txt
```

**Step 2: Run strict build**

```bash
mkdocs build --strict
```

Expected: Exit code 0, no warnings.

**Step 3: Verify Makefile targets**

```bash
make docs
```

Expected: Exit code 0, `site/` directory created.

---

## Execution Batches

**Batch 1 (Tasks 1-3):** Foundation + landing page + commands — 10 steps
These are the core of the docs site. After this batch, the site structure is complete and navigable.

**Batch 2 (Tasks 4-6):** Concepts + design + GitHub Actions — 5 steps
Fills in the remaining content pages and adds deployment automation.

**Batch 3 (Tasks 7-8):** Modifications + verification — 6 steps
Updates existing files and validates the complete site builds cleanly.
