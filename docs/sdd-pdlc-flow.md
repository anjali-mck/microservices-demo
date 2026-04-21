# SDD and PDLC command flow

This repository uses **Spec-Driven Development (SDD)** for engineering delivery and a **Product Development Lifecycle (PDLC)** layer that connects Confluence PRDs/BRDs and Jira to that pipeline.

- **PDLC (product → backlog → orchestration)**: turns business intent into Jira work items and runs builds with full product context (especially Confluence).
- **SDD (specify → implement → ship)**: turns a single feature/story into `specs/…` artifacts, code, verification, review, and a PR.

Cursor commands live under [`.cursor/commands/`](../.cursor/commands/). This page is the map; each `sp.*.md` file is the authoritative procedure.

---

## End-to-end flow (what runs in what order)

```mermaid
flowchart TB subgraph pdlc [PDLC — product and backlog]
    A[BRD / brief / Confluence / Jira] --> B["/sp.prd"]
    B --> C["/sp.backlog"]
    C --> D{"UI in PRD Section 6?"}
    D -->|optional early| E["/sp.design-capture then /sp.design --confluence …"]
    D --> F["/sp.pdlc — Step 1–4: Jira + Confluence + batch log"]
    E --> F
  end

  subgraph sdd [SDD — per story via /sp.feature-build]
    F --> G["sp.pdlc §E: sp.feature-build Steps 2–4 (skip if --unattended)"]
    G --> H["sp.pdlc §F: /sp.feature-build per story → /sp.specify"]
    H --> I["/sp.plan"]
    I --> J{"UI feature?"}
    J -->|yes| K["/sp.design --spec …"]
    J -->|no| L["skip design"]
    K --> M["/sp.tasks"]
    L --> M
    M --> N["/sp.analyze"]
    N --> O["/sp.implement"]
    O --> P["Verify e.g. go-workspace-verify"]
    P --> Q["Commit"]
    Q --> R["/sp.review"]
    R --> S["/sp.sync-master-spec"]
    S --> T["Push + PR"]
  end```

**Typical happy path:** `/sp.prd` → `/sp.backlog` → *(optional design from PRD)* → `/sp.pdlc` (§A–D: Jira + Confluence + batch log) → **[`sp.feature-build.md` Steps 2–4](../.cursor/commands/sp.feature-build.md)** once for the ordered queue → user says *implement the plan* → **§F:** **`/sp.feature-build`** per story with enriched context. SDD steps after that are **only** in `sp.feature-build.md`. Use **`/sp.pdlc … --unattended`** to skip the batch Plan gate.

---

## PDLC-stage commands (product → Jira → orchestration)

| Command | Stage | What it signifies |
|--------|--------|-------------------|
| **`/sp.prd`** | Discovery / product definition | Produces detailed PRDs (and BRDs where needed) and publishes to Confluence as the **canonical** copy; ephemeral repo drafts under `docs/.specify-staging/` are removed after successful publish. Input can be a brief, `--confluence`, or `--jira`. |
| **`/sp.backlog`** | Backlog shaping | Splits a PRD into a **domain epic and Jira stories** with dependencies, acceptance criteria, and Confluence links. Closes the gap between static PRDs and executable tickets. |
| **`/sp.design`** *(optional here)* | UX / UI before build | When PRD **Section 6 UI Requirements** is non-empty, run design **early** from Confluence (`--confluence <pageId>`) so Figma and `design.md` exist before `/sp.pdlc`. Local `--prd` is legacy. The same command also runs **inside** SDD from `spec.md` (phase 2.5). |
| **`/sp.design-capture`** | Baseline / resync | Captures the **running frontend** into Figma (HTML-to-design). Use **before** `/sp.design` when there is no visual baseline, or **after** implementation to align Figma with code. |
| **`/sp.pdlc`** | PDLC orchestration | **Bridge from product docs to engineering**: Jira/Confluence discovery and batch plan (see `sp.pdlc.md`); SDD execution is **`/sp.feature-build` per story** through **push + open PR** (Phase 9). **Merge and Story → Done** are **not** part of `/sp.pdlc` for the PR author—handled by the **senior engineer** / merge owner (`sp.pdlc.md` §G.1). **Jira:** **`addCommentToJiraIssue`** with **PR URL**; **In Review** when PR is open. **Sub-tasks:** **Done** when their **`tasks.md`** work is **committed** (`sp.implement.md`). |

---

## SDD core chain (single feature or story)

These commands are the **engineering pipeline**. They appear in [`.cursor/rules/specify-rules.mdc`](../.cursor/rules/specify-rules.mdc) and are orchestrated by **`/sp.feature-build`** (and thus by **`/sp.pdlc`**).

| Command | Phase role | What it signifies |
|--------|------------|-------------------|
| **`/sp.specify`** | Specify | Creates the feature branch and **`specs/{feature}/spec.md`**: user stories, functional requirements, success criteria; Jira/Linear traceability; PHR as needed. With **`--jira`** (and without **`--no-jira-status`**), sets Jira **assignee** to the current user and moves the issue to **In Progress**. |
| **`/sp.clarify`** | *(alternative entry)* | When a spec already exists but needs refinement, **`/sp.clarify`** can drive **clarify → plan → tasks → … → ship** (similar end state to feature-build, different starting point). |
| **`/sp.plan`** | Plan | Produces **`plan.md`**, research, data model, quickstart, contracts; constitution check. |
| **`/sp.design`** | Design *(conditional)* | For **user-facing** work: Figma screens, feature **`design.md`**, Jira attachments. **Skipped** for backend-only features. |
| **`/sp.tasks`** | Break down | **`tasks.md`** with granular, TDD-friendly work items (including UI tasks when `design.md` exists). |
| **`/sp.analyze`** | Analyze | Cross-artifact consistency; injects remediation items into **`tasks.md`** before coding. |
| **`/sp.implement`** | Implement | Executes **`tasks.md`** (code, tests). After review findings, re-run to close **CR-*** / **SG-*** items. |
| **`/sp.review`** | Review | **CodeRabbit** + **Semgrep** on the change scope; findings become tasks for another **`/sp.implement`** pass. |
| **`/sp.sync-master-spec`** | Sync | Updates **`.specify/memory/master-spec.md`** so the global capability narrative matches the shipped feature. |

**Supporting quality / governance (not a strict linear gate for every story):**

| Command | Use |
|--------|-----|
| **`/sp.checklist`** | Validates **requirements quality** in the spec (clarity, completeness)—“unit tests for English,” not runtime QA. |
| **`/sp.adr`** | Records **architecture decisions** from planning artifacts into ADRs. |
| **`/sp.constitution`** | Maintains **`.specify/memory/constitution.md`** and dependent templates. |
| **`/sp.phr`** | Records a **Prompt History Record** for traceability and learning. |

---

## `/sp.feature-build` phase map (what `/sp.pdlc` runs per story)

`/sp.feature-build` is the **single entry** for “one feature from input to PR-ready,” using **Plan Mode** first, then executing todos. **`/sp.pdlc`** calls it per story with Confluence-enriched context.

| Phase | Command / action | Significance |
|-------|------------------|--------------|
| 1 | **`/sp.specify`** | Lock scope in `spec.md` and branch. |
| 2 | **`/sp.plan`** | Architecture and contracts. |
| 2.5 | **`/sp.design`** *(or skip)* | UI/UX artifacts for frontend work. |
| 3 | **`/sp.tasks`** | Executable task list. |
| 4 | **`/sp.analyze`** | Fix gaps before code. |
| 5 | **`/sp.implement`** | Build and test. |
| 5.5 | **Verify** (e.g. `./scripts/go-workspace-verify.sh`) | Mandatory build health before commit. |
| 6 | **Commit** | Committed tree for review diffs. |
| 7 | **`/sp.review`** | Automated review + static analysis → task list updates. |
| 8 | **`/sp.sync-master-spec`** | Global spec stays true. |
| 9 | **Push + PR** | Deliverable to reviewers. |

Feature folders should maintain **`SDD-TIMELINE.md`** across these phases (see `sp.feature-build.md`).

---

## Other useful commands (delivery adjacent)

| Command | Role |
|--------|------|
| **`/sp.git.commit_pr`** | Agentic **commit + PR** workflow when you want Git steps as a dedicated command (feature-build may use raw git for some steps; see `sp.feature-build.md`). |
| **`/sp.local-container`** | Local **container/dev** setup to run services for implementation or design capture. |

---

## Quick reference: which command when?

- **Starting from a business idea or BRD:** `/sp.prd` → `/sp.backlog` → `/sp.pdlc`.
- **Already have Jira stories linked to Confluence PRDs:** `/sp.pdlc --jira …` (epic or story).
- **One ticket, no PDLC wrapper:** `/sp.feature-build --name … --jira …` (or `--linear …`).
- **Spec exists but is fuzzy:** `/sp.clarify`.
- **Only coding remains** (spec, plan, tasks already good): `/sp.implement` (and `/sp.review` after commits per workflow).
- **Significant architecture choice:** `/sp.adr` after planning.

For flag details and error cases, open the matching file in [`.cursor/commands/`](../.cursor/commands/).
