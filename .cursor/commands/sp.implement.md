---
description: Execute the implementation plan by processing and executing all tasks defined in tasks.md
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Roam MCP Navigation

**MANDATORY**: Use the `user-roam-code` MCP server before, during, and after implementation.
This is the most critical command for Roam integration.

| When | MCP Tool (`user-roam-code`) | Purpose |
|------|----------------------------|---------|
| **BEFORE modifying code** | `roam_prepare_change` (target) | Pre-change bundle: preflight + context + effects in one call. MUST call before each symbol modification. |
| Finding files to read | `roam_context` (symbol) | Minimal files + line ranges needed to work with a symbol |
| Finding symbols | `roam_search_symbol` (query) | Find symbols by name substring; returns kind, file, line, PageRank importance |
| Understanding impact | `roam_impact` (symbol) | Blast radius: all symbols and files affected by changing a symbol |
| Identifying tests to update | `roam_affected_tests` (target) | Test files that exercise changed code, with hop distance |
| **AFTER making changes** | `roam_diff` | Blast radius of uncommitted changes: affected symbols, files, tests |
| Pre-commit review | `roam_review_change` | Change review bundle: pr-risk + breaking changes + structural diff in one call |
| Debugging a failure | `roam_diagnose` (symbol) | Root cause analysis: upstream/downstream suspects ranked by composite risk |
| Syntax validation | `roam_syntax_check` | Verify code parses correctly after edits |

## Outline

1. Run `.specify/scripts/bash/check-prerequisites.sh --json --require-tasks --include-tasks` from repo root and parse FEATURE_DIR and AVAILABLE_DOCS list. All paths must be absolute. For single quotes in args like "I'm Groot", use escape syntax: e.g 'I'\''m Groot' (or double-quote if possible: "I'm Groot").

2. **Check checklists status** (if FEATURE_DIR/checklists/ exists):
   - Scan all checklist files in the checklists/ directory
   - For each checklist, count:
     - Total items: All lines matching `- [ ]` or `- [X]` or `- [x]`
     - Completed items: Lines matching `- [X]` or `- [x]`
     - Incomplete items: Lines matching `- [ ]`
   - Create a status table:

     ```text
     | Checklist | Total | Completed | Incomplete | Status |
     |-----------|-------|-----------|------------|--------|
     | ux.md     | 12    | 12        | 0          | ✓ PASS |
     | test.md   | 8     | 5         | 3          | ✗ FAIL |
     | security.md | 6   | 6         | 0          | ✓ PASS |
     ```

   - Calculate overall status:
     - **PASS**: All checklists have 0 incomplete items
     - **FAIL**: One or more checklists have incomplete items

   - **If any checklist is incomplete**:
     - Display the table with incomplete item counts
     - **STOP** and ask: "Some checklists are incomplete. Do you want to proceed with implementation anyway? (yes/no)"
     - Wait for user response before continuing
     - If user says "no" or "wait" or "stop", halt execution
     - If user says "yes" or "proceed" or "continue", proceed to step 3

   - **If all checklists are complete**:
     - Display the table showing all checklists passed
     - Automatically proceed to step 3

3. Load and analyze the implementation context:
   - **REQUIRED**: Read tasks.md for the complete task list and execution plan
   - **REQUIRED**: Read plan.md for tech stack, architecture, and file structure
   - **IF EXISTS**: Read design.md for Figma screen references (use `get_design_context` on frame URLs for layout/styling during UI implementation)
   - **IF UI / templates / frontend static styles change**: Read **`.cursor/rules/active-rules/design-patterns.mdc`** — **Token-accurate implementation** and **Implementation Checklist** are mandatory so shipped HTML/CSS matches `design.md` (not generic Bootstrap where tokens define branded colors, badges, and copy)
   - **IF EXISTS**: Read data-model.md for entities and relationships
   - **IF EXISTS**: Read contracts/ for API specifications and test requirements
   - **IF EXISTS**: Read research.md for technical decisions and constraints
   - **IF EXISTS**: Read quickstart.md for integration scenarios

4. **Project Setup Verification**:
   - **REQUIRED**: Create/verify ignore files based on actual project setup:

   **Detection & Creation Logic**:
   - Check if the following command succeeds to determine if the repository is a git repo (create/verify .gitignore if so):

     ```sh
     git rev-parse --git-dir 2>/dev/null
     ```

   - Check if Dockerfile* exists or Docker in plan.md → create/verify .dockerignore
   - Check if .eslintrc*or eslint.config.* exists → create/verify .eslintignore
   - Check if .prettierrc* exists → create/verify .prettierignore
   - Check if .npmrc or package.json exists → create/verify .npmignore (if publishing)
   - Check if terraform files (*.tf) exist → create/verify .terraformignore
   - Check if .helmignore needed (helm charts present) → create/verify .helmignore

   **If ignore file already exists**: Verify it contains essential patterns, append missing critical patterns only
   **If ignore file missing**: Create with full pattern set for detected technology

   **Common Patterns by Technology** (from plan.md tech stack):
   - **Node.js/JavaScript/TypeScript**: `node_modules/`, `dist/`, `build/`, `*.log`, `.env*`
   - **Python**: `__pycache__/`, `*.pyc`, `.venv/`, `venv/`, `dist/`, `*.egg-info/`
   - **Java**: `target/`, `*.class`, `*.jar`, `.gradle/`, `build/`
   - **C#/.NET**: `bin/`, `obj/`, `*.user`, `*.suo`, `packages/`
   - **Go**: `*.exe`, `*.test`, `vendor/`, `*.out`
   - **Ruby**: `.bundle/`, `log/`, `tmp/`, `*.gem`, `vendor/bundle/`
   - **PHP**: `vendor/`, `*.log`, `*.cache`, `*.env`
   - **Rust**: `target/`, `debug/`, `release/`, `*.rs.bk`, `*.rlib`, `*.prof*`, `.idea/`, `*.log`, `.env*`
   - **Kotlin**: `build/`, `out/`, `.gradle/`, `.idea/`, `*.class`, `*.jar`, `*.iml`, `*.log`, `.env*`
   - **C++**: `build/`, `bin/`, `obj/`, `out/`, `*.o`, `*.so`, `*.a`, `*.exe`, `*.dll`, `.idea/`, `*.log`, `.env*`
   - **C**: `build/`, `bin/`, `obj/`, `out/`, `*.o`, `*.a`, `*.so`, `*.exe`, `Makefile`, `config.log`, `.idea/`, `*.log`, `.env*`
   - **Swift**: `.build/`, `DerivedData/`, `*.swiftpm/`, `Packages/`
   - **R**: `.Rproj.user/`, `.Rhistory`, `.RData`, `.Ruserdata`, `*.Rproj`, `packrat/`, `renv/`
   - **Universal**: `.DS_Store`, `Thumbs.db`, `*.tmp`, `*.swp`, `.vscode/`, `.idea/`

   **Tool-Specific Patterns**:
   - **Docker**: `node_modules/`, `.git/`, `Dockerfile*`, `.dockerignore`, `*.log*`, `.env*`, `coverage/`
   - **ESLint**: `node_modules/`, `dist/`, `build/`, `coverage/`, `*.min.js`
   - **Prettier**: `node_modules/`, `dist/`, `build/`, `coverage/`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`
   - **Terraform**: `.terraform/`, `*.tfstate*`, `*.tfvars`, `.terraform.lock.hcl`
   - **Kubernetes/k8s**: `*.secret.yaml`, `secrets/`, `.kube/`, `kubeconfig*`, `*.key`, `*.crt`

5. Parse tasks.md structure and extract:
   - **Task phases**: Setup, Tests, Core, Integration, Polish
   - **Task dependencies**: Sequential vs parallel execution rules
   - **Task details**: ID, description, file paths, parallel markers [P]
   - **Execution flow**: Order and dependency requirements

6. Execute implementation following the task plan:
   - **Phase-by-phase execution**: Complete each phase before moving to the next
   - **Respect dependencies**: Run sequential tasks in order, parallel tasks [P] can run together  
   - **Follow TDD approach**: Execute test tasks before their corresponding implementation tasks
   - **File-based coordination**: Tasks affecting the same files must run sequentially
   - **Validation checkpoints**: Verify each phase completion before proceeding

7. Implementation execution rules:
   - **Setup first**: Initialize project structure, dependencies, configuration
   - **Tests before code**: If you need to write tests for contracts, entities, and integration scenarios
   - **Core development**: Implement models, services, CLI commands, endpoints
   - **Integration work**: Database connections, middleware, logging, external services
   - **Polish and validation**: Unit tests, performance optimization, documentation

8. Progress tracking and error handling:
   - Report progress after each completed task
   - Halt execution if any non-parallel task fails
   - For parallel tasks [P], continue with successful tasks, report failed ones
   - Provide clear error messages with context for debugging
   - Suggest next steps if implementation cannot proceed
   - **IMPORTANT** For completed tasks, make sure to mark the task off as [X] in the tasks file.

9. **Post-implementation verification** (before marking complete):

   - **Go services**: from repo root, `./scripts/go-workspace-verify.sh` (single workspace pass for all modules in `go.work` — replaces per-service `cd src/<svc> && go build|vet|test ./...`)
   - **Proto changes**: Verify `genproto.sh` was run and `genproto/` is up to date
   - **Go version alignment**: `go.mod` `go` directive must match `Dockerfile` `FROM golang:X.Y`
   - **Template safety**: Every `ExecuteTemplate` call must buffer into `bytes.Buffer`; verify `{{ define "..." }}` names match handler calls
   - **Docker build**: `cd src/<svc> && docker build -t <svc>:verify .` for any service with Dockerfile changes
   - Fix any failures before proceeding

10. Completion validation:
   - Verify all required tasks are completed
   - Check that implemented features match the original specification
   - Validate that tests pass and coverage meets requirements
   - Confirm the implementation follows the technical plan
   - Report final status with summary of completed work

Note: This command assumes a complete task breakdown exists in tasks.md. If tasks are incomplete or missing, suggest running `/sp.tasks` first to regenerate the task list.

## Jira Sub-tasks → Done (when work is committed)

When the feature is **Jira-backed** and **`tasks.md`** maps rows to **Sub-task keys**, use Atlassian MCP after the **commit** that completes that slice (same rules as **`/sp.feature-build`** Phase 5–6 — skip all transitions if the parent run used **`--no-jira-status`**):

1. **Convention**: Each task line should carry the key, e.g. `- [ ] Implement X (Jira: FP-80)` or `- [x] … — **FP-80**`. Keys match **`PROJECT-123`** from `/sp.backlog` or **`getJiraIssue`** subtasks on the parent Story.
2. When you mark a task **`[x]`** and the implementing changes are **committed** (or you are about to commit that slice in **`/sp.feature-build`** Phase 7), call **`getTransitionsForJiraIssue`** → **`transitionJiraIssue`** to **Done** / **Closed** for **each** Sub-task key tied to that task.
3. If **`tasks.md`** has no keys but **`spec.md`** lists subtasks in prose, **`getJiraIssue`** on the **Story** to read children and best-effort match by title — if ambiguous, **WARN** and skip.
4. **No Sub-task issues** (team uses description-only checklist): skip API transitions for children; optionally **`editJiraIssue`** on the Story description only if the user asks.

**Next Step**: After implementation completes, run `/sp.review` to execute CodeRabbit + Semgrep review. CodeRabbit uses **`-t uncommitted`** when the working tree has changes (standalone **`/sp.review`** and **`/sp.feature-build`** Phase 6 — **before** the first `git commit`). Findings are injected as `CR-*` / `SG-*` tasks into `tasks.md` for a subsequent `/sp.implement` pass.

---

## SDD execution timing (Option A — `SDD-TIMELINE.md`)

1. Resolve **`FEATURE_DIR`**. Ensure **`SDD-TIMELINE.md`** exists (create from **`.specify/templates/sdd-timeline-template.md`** if missing). If legacy two-column only, add **Started** and use `—` on existing rows.
2. **Start timestamp:** Before executing tasks / code edits for this run, `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `start_ts`.
3. Perform the main `/sp.implement` work (including tests at the end of the flow).
4. **Completed timestamp:** After implementation + required test reporting for this command completes, `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `completed_ts`.
5. **Append** `| implement | <start_ts> | <completed_ts> |` (each `/sp.implement` run adds a row; re-runs are allowed).
6. **Final reply:** include **`### Test summary`** and **`### Coverage`** (per **Test verification and coverage reporting** above), then paste the **full table** under **### SDD execution time**.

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
