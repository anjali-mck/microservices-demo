# Tooling Setup Guide — Roam MCP, CodeRabbit, Linear, Jira & SpecKit

This guide covers how to install, configure, and integrate the tooling pillars that power the SDD workflow in this project:

1. **Roam MCP** — Structural codebase intelligence for AI agents
2. **CodeRabbit CLI** — AI-powered automated code review
3. **SpecKit (`.specify/`)** — Spec-driven development scaffolding and commands
4. **Linear MCP** — Issue tracking integration (tickets as spec source)
5. **Jira (Atlassian) MCP** — Issue tracking integration (tickets as spec source)

Each tool is wired into the project's **constitution** as a mandatory principle and into Cursor via **rules** and **commands**. Linear and Jira serve as optional ticket sources for the `/sp.specify` and `/sp.feature-build` commands — only one is used per invocation.

---

## 1. Roam MCP Setup

### What Is Roam?

Roam is a structural intelligence engine for software. It pre-indexes your codebase into a semantic graph — symbols, dependencies, call graphs, architecture layers, git history — stored in a local SQLite DB (`.roam/index.db`). AI agents query it via MCP or CLI instead of repeatedly grepping files and guessing structure.

### Installation

```bash
# Install Roam (macOS / Linux)
curl -fsSL https://roam.sh/install.sh | sh

# Verify
roam --version
# Expected: roam, version 11.x.x
```

The binary installs to `~/.local/bin/roam`. Ensure `~/.local/bin` is on your `PATH`.

### Initial Indexing

Run once in the project root to build the codebase graph:

```bash
cd /path/to/your-project
roam index
```

This creates `.roam/index.db`. Add `.roam/` to `.gitignore` — the index is machine-local.

### Cursor MCP Configuration

Roam exposes its tools to Cursor via MCP (Model Context Protocol). Configure it in your **global** Cursor MCP settings:

**File**: `~/.cursor/mcp.json`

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

After saving, restart Cursor. The `user-roam-code` MCP server will appear in Cursor's MCP panel with ~24 tools available.

### Cursor Rule

The project includes an always-applied Cursor rule at `.cursor/rules/roam.mdc` that instructs the AI agent to prefer Roam over raw Glob/Grep/Read for all codebase navigation.

**Key directive from the rule**:

| Situation | MCP Tool (preferred) | CLI Fallback |
|---|---|---|
| First time in the repo | `roam_understand` | `roam understand` |
| Find a symbol | `roam_search_symbol` | `roam search <pattern>` |
| Before changing a symbol | `roam_prepare_change` | `roam preflight <name>` |
| Need files to read | `roam_context` | `roam context <name>` |
| Debugging a failure | `roam_diagnose` | `roam diagnose <name>` |
| After making changes | `roam_diff` | `roam diff` |
| Codebase health check | `roam_health` | `roam health` |
| What breaks if I change X? | `roam_impact` | `roam impact <symbol>` |
| Pre-PR check | `roam_review_change` | `roam pr-risk HEAD~3..HEAD` |

**Bundle tools** (combine multiple queries in one call):
- `roam_explore` = understand + optional context
- `roam_prepare_change` = preflight + context + effects
- `roam_review_change` = PR risk + breaking changes + structural diff

### Constitution Integration (Principle XVI)

Roam is codified as **Principle XVI: Roam-Based Codebase Navigation (MANDATORY)** in the constitution (`.specify/memory/constitution.md`). This principle enforces:

- AI agents MUST use `roam_context` to discover files (NOT Glob/Grep)
- AI agents MUST call `roam_prepare_change` before modifying any symbol
- AI agents MUST call `roam_diff` after changes to verify blast radius
- MCP is PREFERRED over CLI when the `user-roam-code` server is available

### SDD Command Integration

Every `/sp.*` command references Roam in its `## Roam MCP Navigation` section:

| SDD Phase | Roam Tool | Purpose |
|---|---|---|
| `/sp.specify` | `roam_understand`, `roam_search_symbol` | Avoid duplicating functionality |
| `/sp.plan` | `roam_explore`, `roam_prepare_change` | Pre-change impact analysis |
| `/sp.tasks` | `roam_context`, `roam_deps` | Dependency ordering |
| `/sp.analyze` | `roam_health`, `roam_complexity_report` | Health score, complexity hotspots |
| `/sp.implement` | `roam_prepare_change`, `roam_diff` | Blast radius, test identification |
| `/sp.review` | `roam_diff`, `roam_impact` | Fix impact verification |
| `/sp.git.commit_pr` | `roam_review_change` | Pre-PR structural risk check |

### Verification

```bash
# Confirm Roam is working
roam understand    # Should print a codebase briefing
roam health        # Should print a 0-100 health score
```

In Cursor, open a chat and ask the agent to run `roam_understand` — it should use the MCP tool and return a structured codebase overview.

---

## 2. CodeRabbit CLI Setup

### What Is CodeRabbit?

CodeRabbit is an AI-powered code review tool. The CLI version (`cr`) analyzes git diffs against your specifications and architectural rules, producing categorized findings (Critical / High / Medium / Low) that get injected as tasks into the SDD workflow.

### Installation

```bash
# Install CodeRabbit CLI
curl -fsSL https://cli.coderabbit.ai/install.sh | sh

# Verify
cr --version
# Expected: 0.3.x
```

The binary installs to `~/.local/bin/coderabbit` with a `cr` symlink. Ensure `~/.local/bin` is on your `PATH`.

### Authentication

CodeRabbit requires a one-time login:

```bash
cr auth login
```

This opens a browser for OAuth authentication and stores credentials locally.

### Project Configuration

The project includes a `.coderabbit.yaml` at the repo root that configures path-specific review instructions:

**File**: `.coderabbit.yaml`

```yaml
language: en-US

reviews:
  profile: chill
  high_level_summary: true
  auto_review:
    enabled: true
    drafts: false

  path_instructions:
    - path: "src/adapters/**"
      instructions: |
        Adapter code MUST implement port interfaces from src/notifications/ports/.
        Adapters MUST NOT contain entities or repositories.
        Adapters MUST NOT access the database directly.

    - path: "src/notifications/**"
      instructions: |
        Domain layer owns all entities, repositories, and port interfaces.
        Services MUST use custom repositories (not TypeORM Repository directly).
        Verify idempotency checks by (idempotencyKey, channel) before dispatch.

    - path: "src/common/guards/**"
      instructions: |
        JwtAuthGuard performs lightweight JWT introspection only (NO signature
        verification). Must NOT use jwt.verify().

    - path: "src/database/migrations/**"
      instructions: |
        GCP Cloud SQL Safe: NO CREATE SCHEMA, NO CREATE EXTENSION, NO SSL config.
        Schema name from DB_SCHEMA env var. Must be idempotent (IF NOT EXISTS).

    - path: "**/*.dto.ts"
      instructions: |
        Request DTOs must use class-validator decorators for all fields.
        Response DTOs must use class-transformer @Expose/@Exclude.
        Entities must NEVER be returned directly from controllers.

    - path: "**/*.spec.ts"
      instructions: |
        Tests must follow Arrange-Act-Assert pattern.
        Services mock repositories and ports. Controllers mock services.

knowledge_base:
  learnings:
    scope: auto
  issues:
    scope: auto
  pull_requests:
    scope: auto
```

### Cursor Rule

The project includes an always-applied Cursor rule at `.cursor/rules/coderabbit.mdc` that instructs the AI agent on CodeRabbit usage:

**Key flags**:
- `--prompt-only` — Token-efficient output for AI agent consumption
- `--plain` — Detailed human-readable output with fix suggestions
- `-t uncommitted` — Review only uncommitted changes (most common)
- `-t committed` — Review committed changes on current branch
- `-c <file>` — Pass spec/plan context files

### Usage

```bash
# Review uncommitted changes (agent-optimized)
cr review --prompt-only -t uncommitted

# Review with spec context
cr review --prompt-only -t uncommitted \
  -c specs/my-feature/spec.md \
  -c specs/my-feature/plan.md \
  -c .specify/memory/constitution.md

# Review committed changes (after git commit)
cr review --prompt-only -t committed

# Human-readable review with fix suggestions
cr review --plain -t uncommitted
```

### Constitution Integration (Principle XVII)

CodeRabbit is codified as **Principle XVII: CodeRabbit Automated Code Review (MANDATORY)** in the constitution. This principle enforces:

- ALL implementation work MUST undergo CodeRabbit review before commit
- Findings are categorized by severity and injected into `tasks.md`
- NEVER run CodeRabbit more than 3 times on the same set of changes
- ALWAYS use `--prompt-only` when running programmatically
- ALWAYS pass spec/plan context via `-c` flag when available
- CodeRabbit reviews complement (do NOT replace) TDD and manual review

### SDD Command Integration

CodeRabbit is invoked by the `/sp.review` command:

```
/sp.implement → git commit → /sp.review (-t committed) → fix findings → amend commit → /sp.sync-master-spec → ship
```

The `/sp.review` command:
1. Runs `cr review --prompt-only -t committed` (or `-t uncommitted`)
2. Parses findings into severity categories
3. Injects `CR-*` tasks into the feature's `tasks.md`
4. Developer runs `/sp.implement` again to fix all injected tasks
5. Max 3 review iterations per changeset (iteration guard)

### Verification

```bash
# Confirm CodeRabbit is working
cr --version                    # Should print 0.3.x
cr auth status                  # Should show authenticated

# Test a review (must have git changes)
echo "test" >> /tmp/test.txt
cr review --prompt-only -t uncommitted   # Should produce review output
```

---

## 3. SpecKit (`.specify/`) Setup

### What Is SpecKit?

SpecKit is the scaffolding layer that powers the SDD lifecycle. It consists of:

- **Memory** — Constitution and master spec (the project's source of truth)
- **Templates** — Standardized formats for specs, plans, tasks, ADRs
- **Scripts** — Bash utilities for feature creation, prerequisite checks, context gathering
- **Cursor Commands** — `/sp.*` slash commands that orchestrate the 9-phase workflow

### Directory Structure

```
.specify/
├── memory/
│   ├── constitution.md        # The project constitution (all 17 principles)
│   └── master-spec.md         # Aggregate of all shipped feature specs
├── templates/
│   ├── spec-template.md       # Template for /sp.specify output
│   ├── plan-template.md       # Template for /sp.plan output
│   ├── tasks-template.md      # Template for /sp.tasks output
│   ├── checklist-template.md  # Template for /sp.checklist output
│   ├── adr-template.md        # Architecture Decision Record template
│   ├── phr-template.prompt.md # Prompt History Record template
│   └── sdd-timeline-template.md
└── scripts/
    └── bash/
        ├── common.sh              # Shared functions (get_feature_paths, etc.)
        ├── check-prerequisites.sh # Validates feature dir, branch, required files
        ├── create-new-feature.sh  # Scaffolds specs/{feature}/ directory
        ├── setup-plan.sh          # Creates plan.md from template
        ├── create-adr.sh          # Creates an ADR
        ├── create-phr.sh          # Creates a Prompt History Record
        └── update-agent-context.sh
```

### Cursor Commands

The `/sp.*` commands live in `.cursor/commands/` and are available as slash commands in Cursor:

| Command | Phase | What It Does |
|---|---|---|
| `/sp.feature-build` | All 9 | End-to-end feature build: specify → plan → tasks → analyze → implement → commit → review → sync → ship |
| `/sp.clarify` | Clarify + 8 | Interactive spec refinement then autonomous build |
| `/sp.specify` | 1 | Generates `spec.md` with user stories, FRs, success criteria |
| `/sp.plan` | 2 | Generates `plan.md` with architecture plan, constitution check, research |
| `/sp.tasks` | 3 | Generates `tasks.md` with ordered TDD task breakdown |
| `/sp.analyze` | 4 | Cross-artifact consistency check, injects remediation tasks |
| `/sp.implement` | 5 | Executes tasks: writes code, unit tests, E2E tests |
| `/sp.review` | 6 | Runs CodeRabbit + Semgrep, injects findings into tasks |
| `/sp.git.commit_pr` | 7-8 | Commits changes and creates PR |
| `/sp.sync-master-spec` | 9 | Updates master-spec.md with new capability |
| `/sp.constitution` | — | Amends the constitution with version bump |
| `/sp.checklist` | — | Manual compliance checklist |
| `/sp.adr` | — | Creates Architecture Decision Records |
| `/sp.phr` | — | Creates Prompt History Records |
| `/sp.local-container` | — | Local Docker container management |

### Per-Feature Artifacts

Each feature gets its own directory under `specs/`:

```
specs/{feature-name}/
├── spec.md                  # User stories, functional requirements, success criteria
├── plan.md                  # Architecture plan with constitution compliance check
├── tasks.md                 # Ordered TDD task breakdown (+ CR-*/SG-* review tasks)
├── research.md              # Design decisions with rationale
├── data-model.md            # Entity definitions and relationships
├── checklists/
│   └── requirements.md      # Requirements checklist
└── contracts/
    └── openapi-diff.md      # OpenAPI specification changes
```

### The Constitution

The constitution (`.specify/memory/constitution.md`) is the single source of truth for all development patterns. It contains **17 mandatory principles**:

| # | Principle | What It Governs |
|---|---|---|
| I | Contract-First API Development | OpenAPI spec before code |
| II | Schema-First Database Design | Migrations before entities |
| III | Configuration-First Development | All config via env vars |
| IV | Hexagonal MVC Architecture | Ports & Adapters pattern |
| V | Exception Handling | Global filters, error DTOs |
| VI | Test-Driven Development | TDD with Jest |
| VII | DTO Pattern | Request/response DTOs, never expose entities |
| VIII | Performance Targets | Response time, throughput SLAs |
| IX | Active Rules | Cursor rules for coding patterns |
| X | Structured Logging | NestJS Logger, no console.log |
| XI | Adapter Security | Outbound auth, webhook signature validation |
| XII | JWT Bearer Token Authentication | Trust-boundary JWT introspection |
| XIII | Idempotency & Deduplication | Dedupe by (idempotencyKey, channel) |
| XIV | Async-Ready & Dead-Letter Queue | Transient retry, permanent DLQ |
| XV | Audit Trail & Provider Traceability | Immutable dispatch records |
| **XVI** | **Roam-Based Codebase Navigation** | **Roam MCP/CLI for all exploration** |
| **XVII** | **CodeRabbit Automated Code Review** | **AI review as mandatory quality gate** |

### The Master Spec

The master spec (`.specify/memory/master-spec.md`) is a living document that aggregates all shipped feature capabilities. After each feature ships, `/sp.sync-master-spec` appends the new capability. This prevents feature duplication and gives the AI agent a high-level view of what the service already does.

### Cursor Rules

Coding patterns are enforced via always-applied Cursor rules in `.cursor/rules/active-rules/`:

| Rule File | What It Enforces |
|---|---|
| `api-design.mdc` | REST API design patterns, contract-first |
| `dto-patterns.mdc` | DTO categories, transformation, mapping |
| `request-dto-patterns.mdc` | Input validation with class-validator |
| `response-dto-patterns.mdc` | Output serialization with class-transformer |
| `nestjs-controller.mdc` | Controller patterns, thin controllers |
| `nestjs-service.mdc` | Service layer patterns, business logic |
| `nestjs-repository.mdc` | Repository patterns, custom repos, TypeORM |
| `exception-handling.mdc` | Error handling, global filter, error DTOs |
| `validation-rules.mdc` | class-validator decorator patterns |
| `unit-testing-patterns.mdc` | Jest mocking, AAA pattern, test structure |
| `package-structure.mdc` | Feature-based module organization |

Plus the two tooling rules:
- `roam.mdc` — Roam MCP navigation (always applied)
- `coderabbit.mdc` — CodeRabbit CLI usage (always applied)

---

## 4. Linear MCP Setup

### What Is the Linear MCP?

The Linear MCP server lets Cursor's AI agent read and manage Linear issues directly from the IDE. In the SDD workflow it acts as a **ticket source** — when you run `/sp.specify --linear ANU-5` or `/sp.feature-build --linear ANU-5`, the agent fetches the issue title, description, and acceptance criteria via the Linear MCP and uses them as the primary input for `spec.md`.

### Installation (Cursor Built-in Plugin)

Linear provides an officially hosted MCP endpoint. Cursor can connect to it with zero local installation.

**Option A — One-click (recommended):**

1. Open **Cursor Settings** > **MCP** (or **Tools & MCP**).
2. Search for **Linear** in the built-in plugin list.
3. Click **Enable** — Cursor adds the server automatically.
4. An OAuth browser window opens; authorize your Linear workspace.

**Option B — Manual `mcp.json`:**

Add the following to `~/.cursor/mcp.json` (global) or `.cursor/mcp.json` (project-level):

```json
{
  "mcpServers": {
    "linear": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://mcp.linear.app/mcp"]
    }
  }
}
```

After saving, restart Cursor. The first call triggers OAuth authentication in your browser.

### Authentication

The Linear MCP uses OAuth. When Cursor first loads the server (or after token expiry), the `mcp_auth` tool must be called:

```
CallMcpTool → server: "plugin-linear-linear", toolName: "mcp_auth", arguments: {}
```

This opens a browser window where you authorize the connection. After approval, all Linear tools become available.

### Key MCP Tools

| Tool | Purpose |
|---|---|
| `get_issue` | Fetch a single issue by identifier (e.g. `ANU-5`, `TEAM-42`) |
| `search_issues` | Search issues with filters |
| `create_issue` | Create a new issue |
| `update_issue` | Update issue fields / status |
| `list_teams` | List available teams |

### SDD Integration

Linear is used as a ticket source in two commands:

**`/sp.specify --linear <issueid>`**
- Agent calls `get_issue` with `id` = `<issueid>`
- Issue title, description, and acceptance criteria become the primary spec input
- `spec.md` gets a traceability line: `**Linear**: [ANU-5](issue URL) — <title>`
- Free-form text after the flag supplements (does not replace) the ticket content

**`/sp.feature-build --linear <issueid>`**
- Passes `--linear` through to `/sp.specify` during Phase 1
- Branch slug auto-derived from the Linear issue title if `--name` is omitted

**Mutual exclusion**: `--jira` and `--linear` cannot be used together — choose one ticket source per invocation.

### Verification

```bash
# In Cursor, open a chat and type:
# "Fetch Linear issue ANU-5"
# The agent should call get_issue and return the issue details.
```

---

## 5. Jira (Atlassian) MCP Setup

### What Is the Jira MCP?

The Atlassian MCP server connects Cursor to Jira Cloud, enabling the AI agent to fetch issues, read project metadata, and transition issue status. Like Linear, it serves as a **ticket source** in the SDD workflow — `/sp.specify --jira TST-12` fetches the Jira issue and generates a spec from its content.

### Installation

**Option A — Atlassian Official MCP (recommended):**

Add to `~/.cursor/mcp.json`:

```json
{
  "mcpServers": {
    "atlassian": {
      "command": "npx",
      "args": ["-y", "@atlassian/mcp-atlassian"],
      "env": {
        "ATLASSIAN_SITE_URL": "https://yourcompany.atlassian.net",
        "ATLASSIAN_USER_EMAIL": "you@company.com",
        "ATLASSIAN_API_TOKEN": "<YOUR_API_TOKEN>"
      }
    }
  }
}
```

**Option B — Community package:**

```json
{
  "mcpServers": {
    "jira": {
      "command": "npx",
      "args": ["-y", "@aashari/mcp-server-atlassian-jira"],
      "env": {
        "ATLASSIAN_SITE_NAME": "yourcompany",
        "ATLASSIAN_USER_EMAIL": "you@company.com",
        "ATLASSIAN_API_TOKEN": "<YOUR_API_TOKEN>"
      }
    }
  }
}
```

After saving, restart Cursor.

### Creating an API Token

1. Go to [https://id.atlassian.com/manage-profile/security/api-tokens](https://id.atlassian.com/manage-profile/security/api-tokens)
2. Click **Create API token**
3. Copy the token immediately (you cannot view it again)
4. Paste it into your `mcp.json` as `ATLASSIAN_API_TOKEN`

> **Security note**: Never commit `mcp.json` containing tokens. The file lives in `~/.cursor/` (global) which is outside the repo. If using project-level `.cursor/mcp.json`, add it to `.gitignore`.

### Key MCP Tools

| Tool | Purpose |
|---|---|
| `getJiraIssue` | Fetch issue by key (e.g. `TST-12`). Requires `issueIdOrKey` and `cloudId`. |
| `getAccessibleAtlassianResources` | Discover available Atlassian sites / resolve `cloudId` |
| `getTransitionsForJiraIssue` | List available workflow transitions for an issue |
| `transitionJiraIssue` | Move issue to a new status (e.g. In Progress) |
| `searchJiraIssues` | Search issues using JQL |

### SDD Integration

Jira is used as a ticket source in two commands:

**`/sp.specify --jira <KEY>`** (aliases: `--ticket`, `-j`)
- Agent calls `getJiraIssue` with the issue key
- May first call `getAccessibleAtlassianResources` to resolve `cloudId`
- Issue summary, description, and acceptance criteria become the primary spec input
- `spec.md` gets a traceability line: `**Jira**: [TST-12](https://site.atlassian.net/browse/TST-12) — <summary>`
- Unless `--no-jira-status` is passed, the agent transitions the issue to **In Progress** via `transitionJiraIssue`
- Transition failure is a **WARNING** (non-blocking), not an error

**`/sp.feature-build --jira <KEY>`**
- Passes `--jira` through to `/sp.specify` during Phase 1
- Branch slug auto-derived from the Jira summary if `--name` is omitted
- Add `--no-jira-status` to skip the workflow transition

**Mutual exclusion**: `--jira` and `--linear` cannot be used together — choose one ticket source per invocation.

### Verification

```bash
# In Cursor, open a chat and type:
# "Fetch Jira issue TST-12"
# The agent should call getJiraIssue and return the issue details.
# If cloudId resolution is needed, it will call getAccessibleAtlassianResources first.
```

---

## 6. How It All Fits Together

### The SDD Lifecycle with Tooling

```
Ticket (Linear / Jira / free text)
  │
  ▼
/sp.feature-build --linear ANU-5  (or --jira TST-12, or free text)
  │
  ├─ Phase 1: /sp.specify ──── Linear get_issue / Jira getJiraIssue
  │    │                        + roam_understand (avoid duplicating features)
  │    └─ Produces: spec.md (with Linear/Jira traceability)
  │
  ├─ Phase 2: /sp.plan ─────── roam_explore, roam_prepare_change (impact analysis)
  │    └─ Produces: plan.md (with constitution 17/17 check)
  │
  ├─ Phase 3: /sp.tasks ────── roam_context, roam_deps (dependency ordering)
  │    └─ Produces: tasks.md
  │
  ├─ Phase 4: /sp.analyze ──── roam_health, roam_complexity_report (quality gate)
  │    └─ Injects remediation tasks into tasks.md
  │
  ├─ Phase 5: /sp.implement ── roam_prepare_change (before), roam_diff (after)
  │    └─ Produces: source code, unit tests, E2E tests
  │
  ├─ Phase 6: git commit
  │
  ├─ Phase 7: /sp.review ───── CodeRabbit + Semgrep on committed diff
  │    └─ Injects CR-*/SG-* tasks → /sp.implement again → amend commit
  │
  ├─ Phase 8: /sp.sync-master-spec
  │    └─ Updates master-spec.md
  │
  └─ Phase 9: Push + PR ────── roam_review_change (pre-PR structural risk)
```

### Setup Checklist

- [ ] **Roam installed**: `roam --version` returns 11.x
- [ ] **Roam indexed**: `roam index` run in project root, `.roam/` exists
- [ ] **Roam MCP configured**: `~/.cursor/mcp.json` has `roam-code` server entry
- [ ] **Roam rule exists**: `.cursor/rules/roam.mdc` is present (already in repo)
- [ ] **CodeRabbit installed**: `cr --version` returns 0.3.x
- [ ] **CodeRabbit authenticated**: `cr auth login` completed
- [ ] **CodeRabbit config exists**: `.coderabbit.yaml` at repo root (already in repo)
- [ ] **CodeRabbit rule exists**: `.cursor/rules/coderabbit.mdc` is present (already in repo)
- [ ] **Linear MCP enabled**: `plugin-linear-linear` appears in Cursor MCP settings and is authenticated
- [ ] **Jira MCP configured** (if using Jira): `~/.cursor/mcp.json` has Atlassian server with API token
- [ ] **SpecKit structure exists**: `.specify/memory/constitution.md` is present (already in repo)
- [ ] **Cursor commands exist**: `.cursor/commands/sp.*.md` files present (already in repo)
- [ ] **Cursor rules exist**: `.cursor/rules/active-rules/*.mdc` files present (already in repo)
- [ ] **Cursor restarted**: After MCP config changes, restart Cursor for MCP tools to load

### Quick Start (New Developer)

```bash
# 1. Clone the repo
git clone <repo-url> && cd service-notification

# 2. Install project dependencies
npm install

# 3. Install Roam
curl -fsSL https://roam.sh/install.sh | sh
roam index   # Build the codebase graph

# 4. Install CodeRabbit
curl -fsSL https://cli.coderabbit.ai/install.sh | sh
cr auth login   # One-time authentication

# 5. Configure Cursor MCP (create or merge into ~/.cursor/mcp.json)
cat > ~/.cursor/mcp.json << 'EOF'
{
  "mcpServers": {
    "roam-code": {
      "command": "roam",
      "args": ["mcp"]
    },
    "linear": {
      "command": "npx",
      "args": ["-y", "mcp-remote", "https://mcp.linear.app/mcp"]
    },
    "atlassian": {
      "command": "npx",
      "args": ["-y", "@atlassian/mcp-atlassian"],
      "env": {
        "ATLASSIAN_SITE_URL": "https://yourcompany.atlassian.net",
        "ATLASSIAN_USER_EMAIL": "you@company.com",
        "ATLASSIAN_API_TOKEN": "<YOUR_API_TOKEN>"
      }
    }
  }
}
EOF
# Note: Remove the "atlassian" block if not using Jira.
# Note: The "linear" entry can also be added via Cursor Settings > MCP.

# 6. Restart Cursor
# 7. Authenticate Linear MCP (on first use, an OAuth browser window opens)

# 8. Copy environment file
cp .env.example .env
# Edit .env with your database credentials

# 9. Start the database (Docker)
docker compose up -d

# 10. Run migrations
npm run typeorm:run-migrations

# 11. Verify everything works
npm test           # 95 unit tests
npm run test:e2e   # 23 E2E tests
npm run start:dev  # Start the server
bash scripts/curl-local-test.sh  # 18 functional tests

# 12. Build your first feature
# In Cursor, type one of:
#   /sp.feature-build --name "my-feature" description of what to build
#   /sp.feature-build --name "my-feature" --linear ANU-5
#   /sp.feature-build --name "my-feature" --jira TST-12
```

### Version History

| Version | Tool Added | Constitution Principle |
|---|---|---|
| v3.1.0 | Roam CLI | XVI (CLI-only) |
| v3.2.0 | Roam MCP | XVI (expanded: MCP preferred, CLI fallback) |
| v3.4.0 | CodeRabbit CLI | XVII (mandatory quality gate) |
| v3.5.0 | Linear MCP | Ticket-backed specs via `/sp.specify --linear` |
| v3.5.0 | Jira (Atlassian) MCP | Ticket-backed specs via `/sp.specify --jira` |
