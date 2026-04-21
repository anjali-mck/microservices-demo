---
description: PRD → Jira stories + subtasks under domain epic (reuse epic by BRD). Prefer `--confluence`. Legacy `--prd` for local files only.
---

## Usage

```
/sp.backlog --confluence <pageId>
/sp.backlog --confluence <id> --project FP --dry-run
/sp.backlog --prd docs/prds/legacy-prd.md
```

| Flag | Meaning |
|------|---------|
| `--confluence` | **Preferred** — repeatable for batch |
| `--prd` | Legacy local file; repeatable |
| `--project` / `-p` | Jira project (else auto-detect) |
| `--new-epic` | New epic; default = **reuse** domain epic |
| `--dry-run` | Plan only |
| `--labels` | Extra labels (comma) |

At least one of `--confluence` or `--prd`. Both → **Confluence wins** unless user says otherwise.

## User Input

```text
$ARGUMENTS
```

Honor non-empty input.

## Persona

Technical PO: independent testable stories; explicit **Blocks** deps; microservice boundaries; **As a… I can…** or imperative infra titles; PRD/BRD links in description — **not** in Epic/Story **summary** (use labels).

- **Epic:** One epic per **business domain** (BRD); not per PRD unless `--new-epic`.
- **Points:** Fibonacci for **full** `/sp.feature-build`; `## Estimation (SDD)` + same gist in **`addCommentToJiraIssue`** (1–2 sentences).
- **Subtasks:** Required per story (3–8 typical); **no points** on subtasks; parent = Story.
- **Token economy:** Link Confluence; Jira body = AC + deps + files + estimation; chat/dry-run = compact tree (titles, SP, keys).

## Story points

| P | Scope (full SDD) |
|---|------------------|
| 1 | One package/service, few ACs |
| 2 | One service or UI flow |
| 3 | Cross-cutting / UI+backend |
| 5 | Heavy unknowns — **split** if possible |
| 8 | **Split** before create |

New-to-SDD teams: +1 SP or next Fibonacci until velocity known. Resolve customfield for Story Points via `getJiraIssueTypeMetaWithFields`; omit if no field.

## Pipeline

`BRD → /sp.prd → /sp.backlog → /sp.design? → /sp.pdlc`

## Steps

### 1. Parse

Validate paths; flags as above.

### 2. Load PRD

**Local:** Read header + §1,3–7,9–12 for stories/AC/files.

**Confluence:** `getConfluencePage(pageId, markdown)`; record URL. **BRD:** CQL `title ~ "BRD-XX" … space = "FKPOC"`.

**Repo:** `master-spec.md`, `constitution.md` for boundaries.

### 3. Project

`--project` or JQL/`getVisibleJiraProjects`. `getJiraProjectIssueTypesMetadata` — exact names for Epic, Story, Sub-task.

### 4. Epic (domain-first)

Default: **TARGET_EPIC_KEY** = existing epic for BRD/domain (JQL on summary/description + BRD refs). **`--new-epic`:** new epic, summary = feature name only (no PRD/BRD in title). **Greenfield:** new domain epic, summary = domain name. **Ambiguous** → Ask or `--new-epic`. Prefer order/cart epics for order work even if PRD cites another BRD number.

Do **not** overwrite epic description; **comment** with new PRD + story keys after create.

### 5. Stories

Derive from PRD §3–5,7,10,12:

- **Order:** proto contract first (no deps) → service impl/extension → integration → frontend (group routes) → K8s+Skaffold after Dockerfile exists.
- **Split** if >5 files or >8 ACs; **8 SP** → split.
- **Plan YAML** per story: `summary, type, priority, story_points, story_points_rationale, labels, depends_on, acceptance_criteria, files, prd_sections, subtasks[{summary, notes?, depends_on?}], description`

**Subtasks:** Imperative titles; map to files/AC; order list; no BRD/PRD in title. If no Sub-task type → `## Subtasks` in Story body only + **WARN**.

### 6. Present plan

Target epic, N stories, deps, SP, subtask counts. **`--dry-run` → stop.**

### 7. Create epic

If no TARGET_EPIC_KEY: `createJiraIssue` Epic; description = BRD/PRD links, abbreviated §1/§12, story overview; labels include prd-id, brd-id.

### 8. Create stories

For each in dep order:

- **Description:** `## Context` (PRD/BRD links, Epic), `## What`, `## Acceptance Criteria`, `## Technical Notes`, `## Estimation (SDD)`, `## Files`, `## Subtasks`, `## Dependencies`, `## PRD References`.
- `createJiraIssue` Story; `parent` = epic; `additional_fields`: priority, labels, story points field if known.
- **`addCommentToJiraIssue`**: `Story points (N):` + rationale.
- **Subtasks:** `createJiraIssue` child of Story when type exists.
- Optional: Story comment listing subtask keys.

### 9. Links

`createIssueLink` **Blocks**: blocker → blocked. Optional subtask Blocks if `depends_on` strict.

**Delivery:** For dependent stories, implementers **branch from the blocker’s feature branch** and open a **stacked PR** (base = blocker branch). Do **not** require merging the blocker PR to `main` before starting the dependent story — see [`sp.pdlc.md`](sp.pdlc.md) §F and [`sp.specify.md`](sp.specify.md) §3.5.

### 10. Cross-ref

Comment on epic: PRD/BRD URLs + story + subtask keys.

### 11. Report

Epic URL; stories with keys, SP, deps, subtasks; **Next:** `/sp.design` if UI; `/sp.pdlc --jira <EPIC>` (filter by label if mixed PRDs).

## Patterns (microservices-demo)

Align to PRD §10 and constitution: **proto** (`pb/demo.proto` + regen) → **service** (handler, tests, Dockerfile) → **frontend** (routes, templates) → **kubernetes-manifests** + **skaffold**. **Integration** = wiring between services after both exist.

## Errors

| Case | Action |
|------|--------|
| No PRD / file missing | **ERROR** |
| No Jira MCP | **ERROR** |
| No Confluence | **WARN**, degraded links |
| Ambiguous project/epic | **ASK** |
| No Epic/Story type | **ERROR** |
| No Sub-task type | **WARN**, description checklist only |
| Partial subtask failure | **STOP** that story; report |

## Ambiguity

Default: one story per service boundary; proto always separate; frontend one flow per persona; infra with new service. Prefer **fewer larger** stories **with** subtasks. Order UX → Order Management epic unless `--new-epic`.

## Related

`/sp.prd` · `/sp.pdlc` · `/sp.feature-build` · `/sp.design`
