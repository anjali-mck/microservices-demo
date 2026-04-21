---
description: End-to-end feature build starting from spec clarification. Refines an existing spec through targeted questions, then orchestrates the full SDD lifecycle (clarify → plan → tasks → analyze → implement → commit → review → sync → ship) via Plan Mode.
---

## Usage

```
/sp.clarify <context or focus area>
/sp.clarify
```

**Quick Start**:
- Call when a spec already exists (from a prior `/sp.specify`) but needs refinement before planning
- Optionally provide focus areas to guide clarification (e.g., "focus on error handling and edge cases")

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Purpose

This command is the **alternative entry point** to `/sp.feature-build` for cases where a spec already exists but needs refinement. It combines spec clarification with full SDD lifecycle orchestration:

1. **Clarify** — ask up to 5 targeted questions to resolve ambiguities in the spec
2. **Then continue** — plan → tasks → analyze → implement → commit → review → sync → ship

The developer answers clarification questions, reviews the plan, says "implement" — the AI handles the rest.

## Roam MCP Navigation

Use the `user-roam-code` MCP server to ground clarification questions in actual codebase context.

| When | MCP Tool (`user-roam-code`) | Purpose |
|------|----------------------------|---------|
| Understand current codebase | `roam_explore` | Codebase overview to identify what already exists |
| Check existing implementations | `roam_search_symbol` (query) | Find existing symbols to avoid asking about already-solved patterns |
| Understand dependencies | `roam_deps` (path) | File-level imports to understand integration points |

## Outline

### Step 1: Locate Existing Spec

Run `.specify/scripts/bash/check-prerequisites.sh --json --paths-only` from repo root to detect the existing spec folder.

- Parse JSON for `FEATURE_DIR` and `FEATURE_SPEC`
- **CRITICAL**: A spec folder with `spec.md` MUST already exist. This command does NOT create new specs — only `/sp.specify` can do that.
- If no spec folder exists, abort: "No spec folder found. Please run `/sp.specify` first, or use `/sp.feature-build` to start from scratch."
- For single quotes in args like "I'm Groot", use escape syntax: e.g 'I'\''m Groot' (or double-quote if possible: "I'm Groot").

### Step 2: Switch to Plan Mode

**You MUST switch to Plan Mode immediately** using the `SwitchMode` tool with `target_mode_id: "plan"`.

Explain to the user:
> "Switching to Plan Mode. I'll first clarify any ambiguities in your spec by asking up to 5 targeted questions, then create a full SDD plan. Review the plan, ask questions, request changes — then say **'implement the plan'** to kick off execution through all remaining phases."

### Step 3: Run Clarification (in Plan Mode)

Perform the clarification process on the existing spec:

#### 3a. Ambiguity & Coverage Scan

Load the spec file and perform a structured scan using this taxonomy. For each category, mark status: Clear / Partial / Missing:

- **Functional Scope & Behavior**: Core user goals, success criteria, out-of-scope declarations
- **Domain & Data Model**: Entities, attributes, relationships, lifecycle/state transitions
- **Non-Functional Quality Attributes**: Performance, scalability, reliability, observability, security
- **Integration & External Dependencies**: External services, failure modes, protocol assumptions
- **Edge Cases & Failure Handling**: Negative scenarios, rate limiting, conflict resolution
- **Constraints & Tradeoffs**: Technical constraints, rejected alternatives
- **Terminology & Consistency**: Canonical terms, avoided synonyms

#### 3b. Sequential Questioning Loop (Interactive)

Generate a prioritized queue of up to 5 clarification questions. Apply these constraints:

- Each question must be answerable with **multiple-choice** (2-5 options) or **short answer** (<=5 words)
- Only include questions whose answers materially impact architecture, data modeling, task decomposition, test design, or compliance
- Prioritize by (Impact × Uncertainty) heuristic

Present **one question at a time**:

- For multiple-choice: provide a **Recommended** option with reasoning, then a table of all options
- For short-answer: provide a **Suggested** answer with reasoning
- After user answers, validate and record; move to next question
- Stop when: all critical ambiguities resolved, user signals "done", or 5 questions asked

#### 3c. Integrate Answers into Spec

After each accepted answer:
- Append to `## Clarifications > ### Session YYYY-MM-DD` in spec
- Update the relevant spec section (functional requirements, edge cases, data model, etc.)
- Save spec file after each integration (atomic overwrite)

If no valid questions exist, report: "No critical ambiguities detected — proceeding to plan."

### Step 4: Create the Cursor Plan (Still in Plan Mode)

After clarification is complete, create a comprehensive plan (same as `/sp.feature-build` Step 3):

#### 4a. Context Gathering

- Read `.specify/memory/constitution.md` (project principles)
- Read `.specify/memory/master-spec.md` (existing capabilities)
- Read `design-inputs/` for relevant contracts and schemas
- Use Roam MCP (`user-roam-code`) if available:
  - `roam_understand` — full codebase briefing
  - `roam_search_symbol` — check for existing related symbols
  - `roam_explore` — deep-dive into relevant modules

#### 4b. Plan Content

The plan MUST include:

1. **Overview**: What's being built and why
2. **Clarification Summary**: Questions asked, answers received, how they shaped the design
3. **Current State**: What exists in the codebase relevant to this feature
4. **Design Decisions**: Key architectural choices with rationale
5. **Architecture Diagram**: Mermaid flowchart showing component interactions
6. **File Structure**: List of files to create/modify
7. **Testing Strategy**: Unit, E2E, functional test approach
8. **Constitution Check**: Which of the 17 principles apply and how they'll be satisfied

#### 4c. SDD Phase Todos

The plan MUST include these todos:

```yaml
todos:
  - id: plan
    content: "Phase 1: Run /sp.plan — create architecture plan, research.md, data-model.md, quickstart.md, contracts/"
    status: pending
  - id: tasks
    content: "Phase 2: Run /sp.tasks — break down into granular implementation tasks (TDD red-green-refactor order)"
    status: pending
  - id: analyze
    content: "Phase 3: Run /sp.analyze — cross-artifact consistency check; inject remediation tasks into tasks.md before implementation"
    status: pending
  - id: implement
    content: "Phase 4: Run /sp.implement — build all layers, write unit tests (>90% coverage), e2e tests, Postman collection, curl scripts"
    status: pending
  - id: review
    content: "Phase 5: Run /sp.review — CodeRabbit + Semgrep on uncommitted changes; inject findings; fix via /sp.implement and re-review until clean (max 3 passes)"
    status: pending
  - id: commit
    content: "Phase 6: Commit all changes (git add -A && git commit) after review is clean"
    status: pending
  - id: sync
    content: "Phase 7: Run /sp.sync-master-spec — sync business logic into master-spec.md"
    status: pending
  - id: ship
    content: "Phase 8: Push branch and create PR with summary and test plan"
    status: pending
```

Note: Clarification itself is NOT a todo — it runs interactively before the plan is created. The `/sp.specify` phase is also skipped because the spec already exists.

### Step 5: Developer Reviews the Plan (Still in Plan Mode)

Wait for the developer to:
- Ask questions about design decisions
- Request changes
- Confirm the approach

Update the plan based on feedback. Do NOT proceed to implementation until the developer explicitly says to implement.

### Step 6: Execute the Plan (Agent Mode)

When the developer says **"implement the plan"** (or similar), switch to Agent Mode and execute each todo in order:

1. **Phase 1 — Plan**: Run `/sp.plan`
   - Creates `plan.md`, `research.md`, `data-model.md`, `quickstart.md`, `contracts/`
   - Runs constitution check (17/17 must pass)

2. **Phase 2 — Tasks**: Run `/sp.tasks`
   - Creates `tasks.md` with ordered, dependency-aware tasks
   - TDD phases: Red (write failing tests) → Green (implement) → Refactor

3. **Phase 3 — Analyze**: Run `/sp.analyze`
   - Cross-artifact consistency check across spec.md, plan.md, and tasks.md
   - If CRITICAL or HIGH findings: inject remediation tasks into `tasks.md`
   - If only LOW/MEDIUM: log them and proceed

4. **Phase 4 — Implement**: Run `/sp.implement`
   - Executes all tasks from `tasks.md` in order (including remediation tasks from analyze)
   - Follows TDD Red-Green-Refactor cycle
   - Achieves >90% test coverage
   - Creates Postman collection and curl scripts

5. **Phase 5 — Review**: Run `/sp.review`
   - CodeRabbit reviews uncommitted changes (`-t uncommitted` when the working tree has changes)
   - Findings injected into `tasks.md`
   - Fix critical/high findings via `/sp.implement`, then re-run `/sp.review` until clean
   - Max 3 review iterations

6. **Phase 6 — Commit**: Stage and commit all changes after review is clean
   - `git add -A && git commit -m "feat: {feature description}"`

7. **Phase 7 — Sync**: Run `/sp.sync-master-spec`
   - Maps feature to master-spec.md capability sections
   - Amend commit if master-spec changes were made

8. **Phase 8 — Ship**: Push branch and create PR
   - `git push -u origin HEAD`
   - `gh pr create` with summary and test plan
   - Return PR URL to the developer

Mark each todo `in_progress` → `completed` as you go. If a phase fails, stop and report.

## Key Rules

- **Plan Mode first, always**: Never skip straight to implementation
- **Spec must exist**: This command requires a prior `/sp.specify` run; use `/sp.feature-build` to start from scratch
- **Developer approval required**: Don't implement until the developer confirms the plan
- **All 8 phases**: Every phase must run — no skipping (analyze before implement, review before commit)
- **Max 5 questions**: Never exceed 5 clarification questions per session
- **Constitution compliance**: Every implementation decision must trace to a constitution principle
- **TDD mandatory**: Tests before implementation (Red-Green-Refactor)
- **>90% coverage**: Non-negotiable coverage target

## Error Handling

If any phase fails:
1. Stop execution
2. Report which phase failed and why
3. Suggest corrective action
4. Wait for developer input before retrying

## Success Output

```text
✅ Clarify + Build Complete!

❓ Clarification: X questions asked, Y answers integrated into spec
📝 Spec: specs/{feature-name}/spec.md (refined)
🏗️ Plan: specs/{feature-name}/plan.md
📊 Tasks: specs/{feature-name}/tasks.md (X tasks completed)
🔎 Analyze: X findings (Y critical, Z remediation tasks added)
🧪 Coverage: XX.X% (target: >90%)
🔍 Review: CodeRabbit — 0 critical findings
📖 Master Spec: Synced (Section X.Y added)
🔗 PR: {PR URL}
```

## Related Commands

| Command | When to Use Instead |
|---------|-------------------|
| `/sp.feature-build` | Starting from scratch — no spec exists yet |
| `/sp.specify` | Only need to create a spec (no clarification or build) |
| `/sp.analyze` | Only need a cross-artifact consistency check |
| `/sp.implement` | Already have tasks.md, just need to code |
| `/sp.review` | Already have code, just need review |

---

## SDD execution timing (Option A — `SDD-TIMELINE.md`)

1. Resolve **`FEATURE_DIR`**. Ensure **`SDD-TIMELINE.md`** exists (create from **`.specify/templates/sdd-timeline-template.md`** if missing). If legacy two-column only, add **Started** and use `—` on existing rows.
2. **Start timestamp:** Before substantive `/sp.clarify` work, `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `start_ts`.
3. Perform the main **`/sp.clarify`** work.
4. **Completed timestamp:** When that work finishes, `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `completed_ts`.
5. **Append** `| clarify | <start_ts> | <completed_ts> |` (re-runs append another row).
6. **Final reply:** paste the **full table** under **### SDD execution time**.

---


As the main request completes, you MUST create and complete a PHR (Prompt History Record) using agent‑native tools when possible.

1) Determine Stage
   - Stage: constitution | spec | plan | tasks | red | green | refactor | explainer | misc | general

2) Generate Title and Determine Routing:
   - Generate Title: 3–7 words (slug for filename)
   - Route is automatically determined by stage:
     - `constitution` → `history/prompts/constitution/`
     - Feature stages → `history/prompts/<feature-name>/` (spec, plan, tasks, red, green, refactor, explainer, misc)
     - `general` → `history/prompts/general/`

3) Create and Fill PHR (Shell first; fallback agent‑native)
   - Run: `.specify/scripts/bash/create-phr.sh --title "<title>" --stage <stage> [--feature <name>] --json`
   - Open the file and fill remaining placeholders (YAML + body), embedding full PROMPT_TEXT (verbatim) and concise RESPONSE_TEXT.
   - If the script fails:
     - Read `.specify/templates/phr-template.prompt.md` (or `templates/…`)
     - Allocate an ID; compute the output path based on stage from step 2; write the file
     - Fill placeholders and embed full PROMPT_TEXT and concise RESPONSE_TEXT

4) Validate + report
   - No unresolved placeholders; path under `history/prompts/` and matches stage; stage/title/date coherent; print ID + path + stage + title.
   - On failure: warn, don't block. Skip only for `/sp.phr`.
