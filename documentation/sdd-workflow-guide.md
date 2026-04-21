# Spec-Driven Development (SDD) with Cursor AI

A repeatable, ticket-to-code workflow powered by Cursor AI. One command — `/sp.feature-build` — drives the entire lifecycle:

**Ticket → `/sp.feature-build` → Specify → Plan → Tasks → Analyze → Implement → Commit → Review → Sync → Ship**

---

## What Is SDD?

SDD ensures every line of code traces back to a specification. The AI agent (Cursor) is the execution engine — it reads specifications, follows constitutional principles, generates plans, writes code, runs tests, and integrates review feedback. The developer's role shifts to **authoring specifications, reviewing plans, and validating outcomes**.

| Problem Without SDD | How SDD Solves It |
|---|---|
| AI-generated code drifts from requirements | Every step references spec.md and plan.md |
| No architectural consistency across features | Constitution enforces patterns on every feature |
| Review happens too late | CodeRabbit + Semgrep injects findings back into tasks for immediate fixing |
| Context is scattered | Each feature has a self-contained spec folder with all artifacts |
| Quality bar varies | Same 9-phase workflow runs identically for every ticket |

---

## The SDD Lifecycle (9 Phases)

**`/sp.feature-build`** is the single command that orchestrates all 9 phases end-to-end. You provide a ticket source (Linear, Jira, `.md` file, or inline text) and `feature-build` drives each phase in order, switching between Plan Mode and Agent Mode as needed.

```
/sp.feature-build --name "my-feature" --linear ANU-5
/sp.feature-build --name "my-feature" --jira TST-12
/sp.feature-build --name "my-feature" @documentation/tickets/NOTIF-002.ticket.md
/sp.feature-build --name "my-feature" Add a CRUD endpoint for user preferences
```

```mermaid
flowchart TD
    Ticket["Ticket Source\n(.md / Linear / Jira / text)"] -->|"Input"| FB["/sp.feature-build\n(orchestrator)"]
    FB -->|"Switches to Plan Mode\nDeveloper reviews plan\nThen Agent Mode executes:"| Specify

    subgraph "9 Phases (executed by /sp.feature-build)"
        Specify["/sp.specify\n(Phase 1)"] -->|"Produces"| SpecArtifacts["spec.md\nchecklists/requirements.md"]
        SpecArtifacts -->|"Input"| Plan["/sp.plan\n(Phase 2)"]
        Plan -->|"Produces"| PlanArtifacts["plan.md\nresearch.md\ndata-model.md\ncontracts/"]
        PlanArtifacts -->|"Input"| Tasks["/sp.tasks\n(Phase 3)"]
        Tasks -->|"Produces"| TaskFile["tasks.md"]
        TaskFile -->|"Input"| Analyze["/sp.analyze\n(Phase 4 — quality gate)"]
        Analyze -->|"Remediation tasks\ninjected"| TaskFile
        Analyze -->|"Clean"| Implement["/sp.implement\n(Phase 5)"]
        Implement -->|"Produces"| Code["Source Code\nUnit Tests\nE2E Tests"]
        Code -->|"Review"| Review["/sp.review\n(Phase 6 — -t uncommitted)"]
        Review -->|"Findings injected"| TaskFile
        TaskFile -->|"Fix cycle"| Implement
        Review -->|"Clean"| Commit["git commit\n(Phase 7)"]
        Commit -->|"Input"| SyncSpec["/sp.sync-master-spec\n(Phase 8)"]
        SyncSpec --> Ship["Push + Create PR\n(Phase 9)"]
    end

    Ship --> Done["Feature Complete"]
```

| Phase | Command | What It Produces |
|-------|---------|-----------------|
| **Orchestrator** | **`/sp.feature-build`** | **Drives all 9 phases below; accepts `--linear`, `--jira`, `--name`, `.md` tickets, or inline text** |
| 1. Specify | `/sp.specify` | `spec.md` (user stories, FRs, SCs), `checklists/requirements.md` |
| 2. Plan | `/sp.plan` | `plan.md`, `research.md`, `data-model.md`, `quickstart.md`, `contracts/` |
| 3. Tasks | `/sp.tasks` | `tasks.md` — ordered, dependency-aware TDD task breakdown |
| 4. Analyze | `/sp.analyze` | Cross-artifact consistency report; remediation tasks injected into `tasks.md` |
| 5. Implement | `/sp.implement` | Source code, unit tests, E2E tests, Postman collection, curl scripts |
| 6. Review | `/sp.review` | CodeRabbit + Semgrep on **uncommitted** changes → fix → re-review |
| 7. Commit | `git commit` | First commit after review is clean |
| 8. Sync | `/sp.sync-master-spec` | Updated `master-spec.md` with new business capability |
| 9. Ship | Push + `gh pr create` | PR on GitHub |

---

## Cursor Plan Mode = The Orchestrator

**Cursor Plan Mode is not just for reviewing architecture — it orchestrates the entire SDD lifecycle.**

```mermaid
flowchart LR
    PlanMode["Plan Mode\n(design + review)"] -->|"User: implement the plan"| AgentMode["Agent Mode\n(execute 9 phases)"]
    AgentMode -->|"Issue or new requirement"| PlanMode
    AgentMode -->|"All todos complete"| Done["Feature Complete"]
```

1. Developer runs `/sp.feature-build` → Cursor switches to **Plan Mode**
2. Plan Mode creates a **Cursor Plan** — design decisions, architecture diagrams, file structure, and 9 SDD-phase todos
3. Developer reviews, asks questions, requests changes
4. Developer says **"implement the plan"** → Cursor switches to **Agent Mode**
5. Agent executes each todo in order (specify → plan → tasks → analyze → implement → review → commit → sync → ship), marking them complete as it goes

The Cursor Plan is a **living document** — developers can add requirements mid-flight and the agent picks up the new todos.

---

## Worked Example: Notification History API

This is a real feature built end-to-end using SDD. The command, plan, and every phase output are from an actual Cursor session.

### The Command

```
/sp.feature-build --name "feature/notification-history-endpoint" @documentation/tickets/NOTIF-002-notification-status-history.ticket.md
```

| Input | What It Provided |
|-------|-----------------|
| `--name "feature/notification-history-endpoint"` | Branch name for the feature |
| `@documentation/tickets/NOTIF-002-...ticket.md` | Ticket file with endpoints, query params, response shapes, design decisions, constitution compliance mapping |

### The Plan (Auto-Generated)

Cursor switched to Plan Mode and created [the Cursor Plan](/.cursor/plans/notification_history_api_2fe8a4d6.plan.md):

```yaml
name: Notification History API
overview: "Build the Notification Status & History API (GET /private/notifications/:id
  and GET /private/notifications) using the full SDD lifecycle"
todos:
  - id: specify    # Phase 1 ✅
  - id: plan-phase # Phase 2 ✅
  - id: tasks      # Phase 3 ✅
  - id: implement  # Phase 4 ✅ (analyze was folded in)
  - id: review     # Phase 5 ✅
  - id: sync       # Phase 6 ✅
  - id: ship       # Phase 7 ✅
```

Key design decisions captured in the plan before any code was written:
- No JWT (under `/private/`) — constitution principle XI
- PII masking in response DTOs — constitution principle XIV
- No schema changes — reuse existing `notifications` + `dead_letter_entries` tables
- Generic `PaginatedResponseDto<T>` for reuse
- Dead-letter entries in detail view only (keeps list lightweight)

### What Each Phase Produced

```mermaid
flowchart TD
    subgraph "Phase 1 — Specify"
        S1["spec.md\n3 user stories, 12 FRs, 6 SCs"]
    end
    subgraph "Phase 2 — Plan"
        S2["plan.md (constitution 17/17 ✅)\nresearch.md (4 decisions)\ndata-model.md\ncontracts/openapi-diff.md"]
    end
    subgraph "Phase 3 — Tasks"
        S3["tasks.md\n~30 tasks in TDD order"]
    end
    subgraph "Phase 4 — Analyze"
        S4["Cross-artifact check\nNo critical findings"]
    end
    subgraph "Phase 5 — Implement"
        S5["4 new files + 7 modified\nUnit tests + E2E tests\nPostman + curl scripts"]
    end
    subgraph "Phase 6–7 — Review + Commit"
        S6["CodeRabbit: 0 findings ✅"]
    end
    subgraph "Phase 8–9 — Sync + Ship"
        S7["master-spec.md updated\nPR created"]
    end
    S1 --> S2 --> S3 --> S4 --> S5 --> S6 --> S7
```

#### Files Created / Modified

**New files** (4):
- `src/common/dto/paginated-response.dto.ts`
- `src/notifications/dto/request/notification-query.dto.ts`
- `src/notifications/dto/response/notification-detail.response.dto.ts`
- `src/notifications/dto/response/notification-list-item.response.dto.ts`

**Modified files** (7):
- `notifications.controller.ts` — added `GET /:id` and `GET /` handlers
- `notifications.service.ts` — added `findOne`, `findAll` with filtering
- `notification.repository.ts` — added `findByIdWithRelations`, `findAllPaginated`
- `notification-management.yaml` — OpenAPI spec updated to v1.1.0
- `app.e2e-spec.ts`, `curl-local-test.sh`, Postman collection — test coverage

#### Functional Test Results

```
[PASS] GET /private/notifications/:id — found
[PASS] GET /private/notifications/:id — not found (404)
[PASS] GET /private/notifications — default pagination
[PASS] GET /private/notifications?status=SENT — filter by status
[PASS] GET /private/notifications?page=1&limit=5 — custom pagination
[PASS] GET /private/notifications?phoneNumber=1234567890 — filter by phone
[PASS] GET /private/notifications?sortBy=createdAt&sortOrder=ASC — sorting
[PASS] GET /private/notifications?channel=SMS&smsType=otp — multi-filter
```

---

## Two Entry Points

### `/sp.feature-build` — New Feature from Scratch

```bash
# With ticket file
/sp.feature-build --name "feature/notification-history-endpoint" @documentation/tickets/NOTIF-002.ticket.md

# With Jira
/sp.feature-build --name "notification-status" --jira NOTIF-123

# With Linear
/sp.feature-build --name "notification-status" --linear ANU-5

# With inline description
/sp.feature-build --name "user-preferences" Add a CRUD endpoint for user preferences
```

**Flow**: `specify → plan → tasks → analyze → implement → commit → review → sync → ship` (9 phases, fully autonomous)

### `/sp.clarify` — Existing Spec Needs Refinement

```bash
/sp.clarify "focus on error handling and edge cases"
/sp.clarify
```

**Flow**: `clarify (interactive) → plan → tasks → analyze → implement → commit → review → sync → ship` (8 phases, interactive-first then autonomous)

```mermaid
flowchart TD
    subgraph "/sp.feature-build (9 phases)"
        FB1["Ticket"] --> FB2["/sp.specify"] --> FB3["/sp.plan"] --> FB4["/sp.tasks"] --> FB5["/sp.analyze"] --> FB6["/sp.implement"] --> FB7["commit"] --> FB8["/sp.review"] --> FB9["sync + ship"]
    end
    subgraph "/sp.clarify (8 phases)"
        CL1["Existing spec.md"] --> CL2["Clarify\n(up to 5 questions)"] --> CL3["/sp.plan"] --> CL4["/sp.tasks"] --> CL5["/sp.analyze"] --> CL6["/sp.implement"] --> CL7["commit"] --> CL8["/sp.review"] --> CL9["sync + ship"]
    end
```

| Situation | Command |
|-----------|---------|
| Starting a new feature from scratch | `/sp.feature-build` |
| Spec exists but has gaps or ambiguities | `/sp.clarify` |
| Spec exists and is complete | `/sp.feature-build` (detects existing spec) |

The key difference: `/sp.feature-build` is fully autonomous from the start. `/sp.clarify` is **interactive first** (asks targeted questions, waits for answers, refines the spec) **then autonomous** through the remaining phases.

---

## Tool Integration

### Roam Code (setup)

Roam Code indexes your codebase into a **local SQLite graph** (under **`.roam/`** in the project). Cursor agents can query it through **MCP** instead of only grepping files. In this repo, **`/sp.specify`**, **`/sp.plan`**, **`/sp.tasks`**, **`/sp.implement`**, and **`/sp.analyze`** each describe optional Roam usage; [`.cursor/rules/guidelines.md`](../.cursor/rules/guidelines.md) says Roam is **never mandatory**—if MCP is missing or a tool errors, the SDD flow continues.

### 1. Install Roam (Python 3.9+)

```bash
pip install roam-code
# or isolated CLI (recommended)
pipx install roam-code
# or
uv tool install roam-code
```

For MCP support, install the extra:

```bash
pip install "roam-code[mcp]"
# e.g. pipx: pipx inject roam-code 'roam-code[mcp]'
```

### 2. Initialize and index the repo

From the **repository root**:

```bash
cd /path/to/this-repo
roam init              # config + first index (may add CI snippets)
```

### 3. Wire Roam into Cursor (MCP)

**Option A — generated snippet (easiest):**

```bash
roam mcp-setup cursor    # prints / writes config for Cursor
```

**Option B — manual:** create or edit **`.cursor/mcp.json`** in the project (or use Cursor **Settings → MCP** UI equivalent):

```json
{
  "mcpServers": {
    "roam-code": {
      "command": "roam",
      "args": ["mcp"]
    }
  }
}
```

| Phase | Roam Tool | Purpose |
|-------|-----------|---------|
| Specify | `roam_understand`, `roam_search_symbol` | Avoid duplicating functionality |
| Plan | `roam_explore`, `roam_prepare_change` | Pre-change impact analysis |
| Tasks | `roam_context`, `roam_deps` | Dependency ordering |
| Analyze | `roam_health`, `roam_complexity_report` | Health score, complexity hotspots |
| Implement | `roam_prepare_change`, `roam_diff` | Blast radius, test identification |
| Review | `roam_diff`, `roam_impact` | Fix impact verification |

### CodeRabbit + Semgrep (Automated Code Review)

```
/sp.analyze → /sp.implement → /sp.review (-t uncommitted) → fix + re-review → git commit → sync → ship
```

**`/sp.review`** runs on **uncommitted** changes (`-t uncommitted` when the working tree has changes), same as standalone review — see **`.cursor/commands/sp.review.md`**. Commit **after** the review loop is clean, then sync master spec and ship.

### Ticket Sources

| Source | How to Use |
|--------|-----------|
| `.md` ticket file | `@documentation/tickets/NOTIF-002.ticket.md` referenced in the command |
| Jira | `--jira NOTIF-123` — fetches via Atlassian MCP |
| Linear | `--linear ANU-5` — fetches via Linear MCP |
| Inline text | Trailing description after `--name` |


## Entire (setup)

Entire is a **Git-native** layer that records AI **sessions** (prompts, responses, files touched) and ties them to **commits** via a separate ref (`entire/checkpoints/v1`). The open-source **[Entire CLI](https://github.com/entireio/cli)** installs **Cursor hooks** so those events fire while you use the IDE.

This repository already declares Cursor hooks in [`.cursor/hooks.json`](../.cursor/hooks.json). Each event runs a subprocess like:

`entire hooks cursor before-submit-prompt` · `pre-compact` · `session-end` · `session-start` · `stop` · `subagent-start` · `subagent-stop`

That only works if the **`entire`** binary is on **`PATH`** and you have **enabled** Entire for this repo (`entire enable --agent cursor`).

### 1. Install the Entire CLI

```bash
brew tap entireio/tap
brew install entireio/tap/entire
```

Alternative:

```bash
go install github.com/entireio/cli/cmd/entire@latest
```

Confirm: `entire version`.

### 2. Authenticate

```bash
entire login
```

(Device / browser flow per CLI prompts.)

### 3. Enable Entire in this repository

From the **repo root**:

```bash
cd /path/to/this-repo
entire enable --agent cursor
```

---

## Artifacts at a Glance

### Per Feature (`specs/{feature-name}/`)

| Artifact | Created By | Purpose |
|----------|-----------|---------|
| `spec.md` | `/sp.specify` | User stories, functional requirements, success criteria |
| `plan.md` | `/sp.plan` | Architecture plan with constitution check |
| `research.md` | `/sp.plan` | Research decisions with rationale |
| `data-model.md` | `/sp.plan` | Entity definitions, relationships |
| `tasks.md` | `/sp.tasks` | Ordered TDD task breakdown |
| `contracts/` | `/sp.plan` | OpenAPI diffs |

### Global

| Artifact | Location |
|----------|----------|
| Constitution | `.specify/memory/constitution.md` |
| Master Spec | `.specify/memory/master-spec.md` |
| Design Inputs | `design-inputs/` (OpenAPI contracts, DB schemas) |
| SDD Commands | `.cursor/commands/sp.*.md` |
| Coding Rules | `.cursor/rules/active-rules/*.mdc` |

---

## Checklist

- [ ] `/sp.feature-build` or `/sp.clarify` run — Cursor Plan created
- [ ] Developer reviewed and confirmed the plan
- [ ] `spec.md` produced with all sections filled
- [ ] `plan.md` produced — constitution check passing
- [ ] `tasks.md` produced — ordered TDD tasks
- [ ] `/sp.analyze` ran — no CRITICAL findings remaining
- [ ] `/sp.implement` completed — test coverage > 90%
- [ ] `/sp.review` ran — no critical CodeRabbit + Semgrep findings (on uncommitted changes before first commit)
- [ ] Changes committed after review is clean
- [ ] Functional tests pass (Postman or curl)
- [ ] `/sp.sync-master-spec` ran — master spec updated
- [ ] Branch pushed and PR created
