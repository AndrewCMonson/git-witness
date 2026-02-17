<!-- AIW-ARTIFACT -->
<!-- Schema: 1.4 -->
<!-- Type: feature-plan -->
<!-- Workflow: feature-plan -->
<!-- Origin-System: aiw -->
<!-- Origin-Kind: artifact -->
<!-- Origin-Subtype: feature-plan -->
<!-- SHA: 042424411ab84ca90e6b7c2dd41a66db2f734b7c -->
<!-- Branch: main -->
<!-- Prompt: aiw-agent-feature-plan -->
<!-- Policy: autonomous -->
<!-- Agent-Id: primary -->
<!-- Agent-Role: implementer -->
<!-- Operation-Phase: plan -->
<!-- Operation-Status: success -->
<!-- Generated: 2026-02-17T00:00:00Z -->

# Feature Plan: MkDocs Material Documentation Site

**Generated:** 2026-02-17
**Branch:** main
**Status:** Active
**Feature:** Add a MkDocs Material documentation site with GitHub Pages deployment

---

## 1. Summary

- **Feature:** Add a polished, searchable documentation site using MkDocs Material theme with GitHub Pages deployment workflow.

- **Goals:**
  - Provide structured, navigable documentation for git-witness users
  - Organize existing content (README.md, DESIGN.md) into a proper doc site
  - Seed a documentation structure that can grow incrementally (Getting Started, Commands, Concepts, Design)
  - Enable local preview via `mkdocs serve` and deployment via GitHub Actions
  - Add dark/light mode toggle, search, and Go/bash/JSON syntax highlighting

- **Non-goals:**
  - Exhaustive documentation of every edge case on day one (we're seeding structure)
  - Auto-generated API docs from Go source (manual migration of help text)
  - Custom MkDocs plugins or complex build pipelines
  - Deploying to any hosting other than GitHub Pages

- **Constraints:**
  - No external runtime dependencies beyond Python/pip for docs tooling
  - Content must be accurate to the current v0.2.0 codebase
  - Existing `docs/DESIGN.md` stays in place as canonical spec (linked from docs site, not moved)
  - GitHub Actions workflow is included but won't run until a GitHub remote exists

- **Acceptance criteria:**
  - AC1: `mkdocs.yml` exists with Material theme, nav, search, and code highlighting configured
  - AC2: `docs/index.md` landing page exists with project overview
  - AC3: Getting Started section has installation and quickstart pages
  - AC4: Commands section covers all 14 commands across lifecycle, query, inspection, infrastructure pages
  - AC5: Concepts section covers evidence protocol, verification, and attribution
  - AC6: `docs/design.md` links to the canonical `DESIGN.md` spec
  - AC7: `.github/workflows/docs.yml` deploys on push to main when docs change
  - AC8: `requirements-docs.txt` pins mkdocs-material
  - AC9: Makefile has `docs` and `docs-serve` targets
  - AC10: `.gitignore` includes `site/`
  - AC11: `mkdocs build --strict` passes with no warnings
  - AC12: `mkdocs serve` renders the site correctly at localhost:8000

## 2. Recommended Approach

- Use MkDocs with the Material theme (`mkdocs-material` pip package) — the de facto standard for open-source project documentation
- Content is manually authored Markdown, adapted from existing README.md, DESIGN.md, and Go command help text
- Navigation organized into 4 sections: Getting Started, Commands, Concepts, Design
- Material theme configured with dark/light toggle, search, code highlighting for Go/bash/JSON
- GitHub Actions workflow uses the official `squidfunk/mkdocs-material` Docker action for deployment
- Workflow triggers on push to `main` when `docs/**` or `mkdocs.yml` changes
- `requirements-docs.txt` pins versions for reproducible local builds
- Makefile targets for `docs` (build) and `docs-serve` (local preview)

**Key design choices:**
- Reorganize DESIGN.md content across concept pages (protocol, verification, attribution) rather than one monolithic page — but keep original DESIGN.md as canonical reference
- Command docs grouped by function (lifecycle, query, inspection, infrastructure) not alphabetical — matches the mental model of the tool
- Minimal custom CSS — rely on Material theme defaults

**Assumptions:**
- Users have Python 3 and pip available for local docs development
- The GitHub remote will eventually be at `github.com/andrewmonson/git-witness`

## 3. Alternatives Considered

1. **Docusaurus (React-based)** — Richer interactive features, MDX support. Not chosen because it requires Node.js, heavier build pipeline, and is overkill for a Go CLI tool's documentation. MkDocs Material is the Go ecosystem standard.

2. **Hugo** — Fast static site generator. Not chosen because it lacks the out-of-the-box search, dark mode, and navigation features that MkDocs Material provides. Would require more custom theming work.

## 4. File-by-File Change List

### New Files

- `mkdocs.yml`
    - Change: MkDocs configuration with Material theme, nav structure, search, code highlighting
    - Why: Root config for the docs site

- `docs/index.md`
    - Change: Landing page adapted from README.md overview
    - Why: Entry point for the docs site

- `docs/getting-started/installation.md`
    - Change: Install methods (go install, build from source, Homebrew)
    - Why: First thing users need

- `docs/getting-started/quickstart.md`
    - Change: First session walkthrough
    - Why: Hands-on introduction

- `docs/commands/index.md`
    - Change: Command reference overview with table of all 14 commands
    - Why: Entry point for command docs

- `docs/commands/lifecycle.md`
    - Change: Docs for init, start, emit, seal
    - Why: Core workflow commands

- `docs/commands/query.md`
    - Change: Docs for explain, trace, replay, blame
    - Why: The "three questions" commands

- `docs/commands/inspection.md`
    - Change: Docs for list, stats, log
    - Why: Inspection and aggregation commands

- `docs/commands/infrastructure.md`
    - Change: Docs for verify, adapter, push
    - Why: Infrastructure and integration commands

- `docs/concepts/evidence-protocol.md`
    - Change: Event types, JSONL format, session/manifest schema
    - Why: Core protocol documentation

- `docs/concepts/verification.md`
    - Change: Verification levels 1 & 2, tamper detection
    - Why: Security/integrity documentation

- `docs/concepts/attribution.md`
    - Change: Blame algorithm, hunk model, stats aggregation
    - Why: Attribution system documentation

- `docs/design.md`
    - Change: Page linking to canonical DESIGN.md with summary
    - Why: Bridge to detailed technical spec

- `docs/stylesheets/extra.css`
    - Change: Minimal custom styles (if needed)
    - Why: Theme customization hook

- `.github/workflows/docs.yml`
    - Change: GitHub Actions workflow for MkDocs deployment to GitHub Pages
    - Why: Automated deployment on push to main

- `requirements-docs.txt`
    - Change: Pin mkdocs-material and any plugins
    - Why: Reproducible local builds

### Modified Files

- `Makefile`
    - Change: Add `docs` and `docs-serve` targets
    - Why: Consistent developer workflow

- `.gitignore`
    - Change: Add `site/` (MkDocs build output)
    - Why: Don't track generated output

- `README.md`
    - Change: Add link to docs site near the top
    - Why: Direct users to full documentation

## 5. Data / API Changes

- **Data model / schema:** None — documentation only, no code changes
- **API / contracts:** None

## 6. UX / Behavior Notes

- Landing page should immediately communicate what git-witness does and link to quickstart
- Navigation should be clear: Getting Started for new users, Commands for reference, Concepts for understanding
- Dark/light mode toggle in header
- Search works across all pages
- Code blocks have copy buttons and proper syntax highlighting

## 7. Risks and Mitigations

- **Risk:** MkDocs Material version changes break the build
    - Impact: Low — docs won't build
    - Mitigation: Pin exact version in `requirements-docs.txt`

- **Risk:** Content drifts from actual CLI behavior as code evolves
    - Impact: Medium — misleading docs
    - Mitigation: Keep docs concise and linked to source; future: auto-generate command reference

- **Risk:** GitHub Actions workflow fails on first run
    - Impact: Low — only affects deployment, not content
    - Mitigation: Include `mkdocs build --strict` in workflow; test locally first

## 7.5. Cut Line (if time-constrained)

1. First to cut: `docs/stylesheets/extra.css` (can use defaults)
2. Second to cut: `.github/workflows/docs.yml` (can deploy manually)
3. Must ship: `mkdocs.yml`, all Markdown pages, `requirements-docs.txt`, Makefile targets

## 8. Test Plan

- **Build test:** `mkdocs build --strict` passes with no warnings (AC11)
- **Local preview:** `mkdocs serve` renders at localhost:8000 (AC12)
- **Manual QA checklist:**
    - [ ] Landing page renders with project overview (AC2)
    - [ ] Navigation shows all 4 sections (AC1)
    - [ ] Dark/light toggle works (AC1)
    - [ ] Search finds content across pages (AC1)
    - [ ] All 14 commands documented across command pages (AC4)
    - [ ] Code blocks have correct syntax highlighting (AC1)
    - [ ] `make docs` builds successfully (AC9)
    - [ ] `make docs-serve` starts local server (AC9)
    - [ ] Links to DESIGN.md work from design page (AC6)

## 9. Rollout Plan

- **Backward compatibility:** No code changes — purely additive docs infrastructure
- **Rollback plan:** Revert the commit; docs site disappears, no impact on CLI

## 10. Implementation Checklist

- [ ] Create `mkdocs.yml` with Material theme configuration
- [ ] Create `requirements-docs.txt` with pinned dependencies
- [ ] Create `docs/index.md` landing page
- [ ] Create `docs/getting-started/installation.md`
- [ ] Create `docs/getting-started/quickstart.md`
- [ ] Create `docs/commands/index.md` overview
- [ ] Create `docs/commands/lifecycle.md` (init, start, emit, seal)
- [ ] Create `docs/commands/query.md` (explain, trace, replay, blame)
- [ ] Create `docs/commands/inspection.md` (list, stats, log)
- [ ] Create `docs/commands/infrastructure.md` (verify, adapter, push)
- [ ] Create `docs/concepts/evidence-protocol.md`
- [ ] Create `docs/concepts/verification.md`
- [ ] Create `docs/concepts/attribution.md`
- [ ] Create `docs/design.md` linking to canonical DESIGN.md
- [ ] Create `docs/stylesheets/extra.css`
- [ ] Create `.github/workflows/docs.yml`
- [ ] Update `Makefile` with docs targets
- [ ] Update `.gitignore` with `site/`
- [ ] Update `README.md` with docs site link
- [ ] Verify `mkdocs build --strict` passes
- [ ] Verify `mkdocs serve` renders correctly
