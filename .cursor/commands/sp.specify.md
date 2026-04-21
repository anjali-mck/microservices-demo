---
description: Create or update feature spec from description and/or Jira (--jira) or Linear (--linear) MCP; branch naming via --name, --short-name, or auto.
---

## Usage

```
/sp.specify --name "<kebab-slug>" --jira PROJ-123
/sp.specify --name "<kebab-slug>" --linear TEAM-42
/sp.specify --short-name "<slug>" --jira PROJ-123 "optional extra context"
/sp.specify --name "<kebab-slug>" --jira PROJ-123 --no-jira-status
/sp.specify --name "<exact-name>" [feature description]
/sp.specify --short-name "<name>" [feature description]
/sp.specify [feature description]
```

**Quick Start (naming)**:
- **`--name "<kebab-slug>"`**: short name for `create-new-feature.sh` (numbered folder/branch, e.g. `003-my-feature`). Prefer this with **`/sp.feature-build`**.
- **`--short-name`**: auto-numbered naming (legacy; same script, explicit short name only).
- Omit flags for full auto-generated short name + number.

**Quick Start (tickets)** — same contract as [`sp.feature-build.md`](sp.feature-build.md):
- **`--jira <KEY>`** or **`--ticket <KEY>`** or **`-j <KEY>`**: load issue via **Atlassian MCP** (`getJiraIssue`); ticket is **primary** source for spec content. Unless **`--no-jira-status`**: set **assignee** to the **current Atlassian (MCP) user** and transition to **In Progress**.
- **`--linear <issueid>`**: load issue via **Linear MCP** (`get_issue` with `id` = issue id, e.g. `ANU-5` or UUID if required).
- Do **not** pass **both** `--jira` and **`--linear`** — **ERROR**; choose one source.
- Trailing free text (after flags) **supplements** the ticket; do not ignore it.

**See**: `PROMPT_LIBRARY.md` for detailed examples and patterns

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

**Cross-command contract**: **`/sp.feature-build`** parses **`--jira` / `--linear`** and then runs **`/sp.specify`** with the **same** flags and rules below. Keep this section and **`sp.feature-build`** in sync when changing ticket behavior.

## Ticket sources: Jira & Linear

Use this section whenever **`--jira`**, **`--ticket`**, **`-j`**, **`--linear`**, or **`--no-jira-status`** appears in `$ARGUMENTS`.

### Flags

| Flag | Meaning |
|------|--------|
| `--jira <KEY>` | Jira issue key (e.g. `TST-12`, `TM-1`). |
| `--ticket <KEY>` | Alias of `--jira`. |
| `-j <KEY>` | Alias of `--jira`. |
| `--linear <issueid>` | Linear issue identifier for **`get_issue`** (`id` parameter). |
| `--no-jira-status` | With Jira only: fetch issue for spec content but **do not** transition workflow **or** set assignee. |

### Rules

1. **Mutual exclusion**: If **both** `--jira` (or alias) **and** `--linear` are present → **ERROR**; ask the user to pick one.
2. **Fetch** (before writing the spec):
   - **Jira**: Atlassian MCP **`getJiraIssue`** (`issueIdOrKey`, **`cloudId`** per MCP docs — e.g. resolve via **`getAccessibleAtlassianResources`** or site hostname if supported).
   - **Linear**: Linear MCP **`get_issue`** with `id` = `<issueid>`.
3. **Failure**: If the ticket cannot be fetched and there is **no** usable free-form description → **ERROR** (cannot invent ticket content).
4. **Content priority**: Use ticket **summary**, **description**, and **acceptance criteria** (and URLs from the API) as the **primary** source of truth for user stories, requirements, and traceability. Map AC into acceptance scenarios where possible.
5. **`spec.md` traceability** (mandatory when ticket-backed):
   - **Jira**: e.g. `**Jira**: [KEY](https://<site>/browse/KEY) — <summary snippet>` in the header block.
   - **Linear**: e.g. `**Linear**: [id](issue URL if available) — <title>` similarly.
   - Set **`Input`:** line to the full user command (e.g. `/sp.specify --name foo --jira KEY`).
6. **Jira workflow (optional)**: Unless **`--no-jira-status`**:
   - **Assignee**: Resolve the current user’s **`accountId`** via **`atlassianUserInfo`** (fallback: **`lookupJiraAccountId`** with email/display name from that response). Call **`editJiraIssue`** with `fields: { "assignee": { "accountId": "<id>" } }` (Jira Cloud shape). **Assignee failure → WARNING** (non-blocking).
   - **Status**: Transition to **In Progress** (or team default) via **`getTransitionsForJiraIssue`** → **`transitionJiraIssue`**. **Transition failure → WARNING** (non-blocking).  
   Spec work continues either way.
7. **Roam / other MCP**: Ticket fetch does not replace optional **Roam** preflight below; run both when configured.

### Branch naming with tickets

- If **`--name`** or **`--short-name`** is present: use it with **`create-new-feature.sh`** as in the Outline (kebab-case slug).
- If **only** a ticket is provided: derive a **kebab-slug** from the Jira summary or Linear title, then run **`create-new-feature.sh`** with that short name and the next available number (same rules as auto mode).

## Roam MCP Navigation

Before writing the specification, use the `user-roam-code` MCP server to understand the
codebase context. This produces better specifications grounded in actual code structure.

| When | MCP Tool (`user-roam-code`) | Purpose |
|------|----------------------------|---------|
| Before writing spec | `roam_understand` | Full codebase briefing: stack, architecture, health, hotspots |
| Understand a domain symbol | `roam_explore` (symbol) | Codebase overview + symbol deep-dive in one call |
| Check what exists | `roam_search_symbol` (query) | Find symbols by name to avoid duplicating existing functionality |

## Outline

The text the user typed after `/sp.specify` in the triggering message **is** the feature description. Assume you always have it available in this conversation even if `$ARGUMENTS` appears literally below. Do not ask the user to repeat it unless they provided an empty command.

Given that feature description, do this:

1. **Parse command-line arguments** (flags are order-agnostic; resolve **ticket flags** per **Ticket sources: Jira & Linear** above first):

   **Ticket pass-through**: Record `JIRA_KEY` / `LINEAR_ISSUEID`, `NO_JIRA_STATUS`, fetch ticket content, then treat **ticket + optional trailing text** as the effective **feature description** for spec content (step 6).

   **Naming mode**:
   
   a. Check if `--name` flag is present in `$ARGUMENTS`:
      - If `--name "<exact-name>"` is present: **EXACT NAMING MODE**
        - Extract the exact name from the flag
        - Skip auto-numbering (no number prefix)
        - Use this exact name for branch and folder
        - Example: `--name "scrum-5-pagination"` → branch: `scrum-5-pagination`, folder: `specs/scrum-5-pagination/`
      
      - If `--short-name` flag is present: **AUTO-NUMBERED MODE** (legacy)
        - Generate/extract short name from flag or description
        - Add auto-numbering prefix (e.g., `003-short-name`)
        - Proceed to step 2 for number calculation
      
      - If neither flag is present: **AUTO MODE** (default, legacy)
        - Generate short name from description
        - Add auto-numbering prefix
        - Proceed to step 2 for number calculation

2. **Generate or extract branch name**:

   **For EXACT NAMING MODE (--name flag)**:
   - Extract exact name from `--name "<name>"` parameter
   - Clean the name (lowercase, replace special chars with hyphens, remove consecutive hyphens)
   - No numbering prefix needed
   - Skip to step 3 (script invocation)
   
   **For AUTO-NUMBERED MODE (--short-name or no flag)**:
   - If `--short-name` provided: use that name
   - If no flag: Generate a concise short name (2-4 words) from the feature description:
     - Analyze the feature description and extract the most meaningful keywords
     - Create a 2-4 word short name that captures the essence of the feature
     - Use action-noun format when possible (e.g., "add-user-auth", "fix-payment-bug")
     - Preserve technical terms and acronyms (OAuth2, API, JWT, etc.)
     - Keep it concise but descriptive enough to understand the feature at a glance
     - Examples:
       - "I want to add user authentication" → "user-auth"
       - "Implement OAuth2 integration for the API" → "oauth2-api-integration"
       - "Create a dashboard for analytics" → "analytics-dashboard"
       - "Fix payment processing timeout bug" → "fix-payment-timeout"
   - Proceed to number calculation below

   **Number Calculation (AUTO-NUMBERED MODE only)**:
   
   a. First, fetch all remote branches to ensure we have the latest information:
      ```bash
      git fetch --all --prune
      ```
   
   b. Find the highest feature number across all sources for the short-name:
      - Remote branches: `git ls-remote --heads origin | grep -E 'refs/heads/[0-9]+-<short-name>$'`
      - Local branches: `git branch | grep -E '^[* ]*[0-9]+-<short-name>$'`
      - Specs directories: Check for directories matching `specs/[0-9]+-<short-name>`
   
   c. Determine the next available number:
      - Extract all numbers from all three sources
      - Find the highest number N
      - Use N+1 for the new branch number
   
   **IMPORTANT**:
   - Check all three sources (remote branches, local branches, specs directories) to find the highest number
   - Only match branches/directories with the exact short-name pattern
   - If no existing branches/directories found with this short-name, start with number 1

3. **ENFORCEMENT: Check for existing spec folder (1 Branch = 1 Spec Folder Rule)**:
   
   **Before running create-new-feature.sh**, check if a spec folder already exists:
   - Run `.specify/scripts/bash/check-prerequisites.sh --json --paths-only` to detect existing spec folder.
   - Parse JSON for `FEATURE_DIR` and `FEATURE_SPEC`.
   - **If spec folder exists**:
     - **WARN user**: "Spec folder already exists: `FEATURE_DIR`. Creating a new spec will overwrite existing specification."
     - **Ask for confirmation**: "Do you want to proceed? (yes/no)"
     - If user confirms, proceed with script execution.
     - If user declines, abort with message: "Spec creation cancelled. Use existing spec folder or merge features into existing spec."
   - **If no spec folder exists**, proceed directly to script execution.
   
   **ENFORCEMENT RULE**: This is the ONLY command that can create new spec folders. `/sp.clarify` and other commands MUST use existing spec folders.

3.5. **Jira dependency — git base before `create-new-feature.sh` (stacked branches)**

   When the Jira issue (or backlog text) says a story **depends on** another (e.g. `Depends on: FP-80`, Blocks link, or linked issue):

   - **Do not** require the blocker’s PR to be **merged to `main`** before starting this spec. Work from the blocker’s **feature branch** once it exists on **`origin`**.
   - Before step 4, set the correct base so `create-new-feature.sh`’s `git checkout -b <new-branch>` is created from the blocker’s tip:
     1. `git fetch origin`
     2. Resolve **`origin/<blocker-feature-branch>`** (blocker’s Jira PR comment, `git branch -r`, `specs/<folder>/` naming — **AskQuestion** if unclear).
     3. `git checkout "origin/<blocker-feature-branch>"` (detached HEAD is OK).
   - If the blocker is already merged to `main` and the branch is gone, use `git checkout origin/main` (or the team’s default branch).
   - **PDLC / `sp.feature-build`**: same rule — see [`sp.pdlc.md`](sp.pdlc.md) §F and [`sp.feature-build.md`](sp.feature-build.md) Step 1.

4. **Run the create-new-feature.sh script**:
   
   **For EXACT NAMING MODE (--name flag)**:
   ```bash
   .specify/scripts/bash/create-new-feature.sh --json "$ARGUMENTS" --name "<exact-name>" "Feature description"
   ```
   - Pass `--name "exact-name"` to the script
   - Example: `.specify/scripts/bash/create-new-feature.sh --json --name "scrum-5-pagination" "Add pagination to restaurants API"`
   
   **For AUTO-NUMBERED MODE (--short-name or no flag)**:
   ```bash
   .specify/scripts/bash/create-new-feature.sh --json "$ARGUMENTS" --number N+1 --short-name "your-short-name" "Feature description"
   ```
   - Pass `--number N+1` and `--short-name "your-short-name"` along with the feature description
   - Bash example: `.specify/scripts/bash/create-new-feature.sh --json --number 5 --short-name "user-auth" "Add user authentication"`
   - PowerShell example: `.specify/scripts/bash/create-new-feature.sh -Json -Number 5 -ShortName "user-auth" "Add user authentication"`
   
   **IMPORTANT**:
   - You must only ever run this script once per feature
   - The JSON is provided in the terminal as output - always refer to it to get the actual content you're looking for
   - The JSON output will contain BRANCH_NAME and SPEC_FILE paths
   - For single quotes in args like "I'm Groot", use escape syntax: e.g 'I'\''m Groot' (or double-quote if possible: "I'm Groot")
   - The script will handle name cleaning (lowercase, hyphenation, special char removal)

5. Load `.specify/templates/spec-template.md` to understand required sections.

6. Follow this execution flow:

    1. Parse user description from Input (after ticket fetch: use ticket text + trailing free text as input)
       If empty **and** no successful **Jira/Linear** fetch: ERROR "No feature description or ticket provided"
    2. Extract key concepts from description
       Identify: actors, actions, data, constraints
    3. For unclear aspects:
       - Make informed guesses based on context and industry standards
       - Only mark with [NEEDS CLARIFICATION: specific question] if:
         - The choice significantly impacts feature scope or user experience
         - Multiple reasonable interpretations exist with different implications
         - No reasonable default exists
       - **LIMIT: Maximum 3 [NEEDS CLARIFICATION] markers total**
       - Prioritize clarifications by impact: scope > security/privacy > user experience > technical details
    4. Fill User Scenarios & Testing section
       If no clear user flow: ERROR "Cannot determine user scenarios"
    5. Generate Functional Requirements
       Each requirement must be testable
       Use reasonable defaults for unspecified details (document assumptions in Assumptions section)
    6. Define Success Criteria
       Create measurable, technology-agnostic outcomes
       Include both quantitative metrics (time, performance, volume) and qualitative measures (user satisfaction, task completion)
       Each criterion must be verifiable without implementation details
    7. Identify Key Entities (if data involved)
    8. Return: SUCCESS (spec ready for planning)

7. Write the specification to SPEC_FILE using the template structure, replacing placeholders with concrete details derived from the feature description (arguments) while preserving section order and headings.

8. **Specification Quality Validation**: After writing the initial spec, validate it against quality criteria:

   a. **Create Spec Quality Checklist**: Generate a checklist file at `FEATURE_DIR/checklists/requirements.md` using the checklist template structure with these validation items:

      ```markdown
      # Specification Quality Checklist: [FEATURE NAME]
      
      **Purpose**: Validate specification completeness and quality before proceeding to planning
      **Created**: [DATE]
      **Feature**: [Link to spec.md]
      
      ## Content Quality
      
      - [ ] No implementation details (languages, frameworks, APIs)
      - [ ] Focused on user value and business needs
      - [ ] Written for non-technical stakeholders
      - [ ] All mandatory sections completed
      
      ## Requirement Completeness
      
      - [ ] No [NEEDS CLARIFICATION] markers remain
      - [ ] Requirements are testable and unambiguous
      - [ ] Success criteria are measurable
      - [ ] Success criteria are technology-agnostic (no implementation details)
      - [ ] All acceptance scenarios are defined
      - [ ] Edge cases are identified
      - [ ] Scope is clearly bounded
      - [ ] Dependencies and assumptions identified
      
      ## Feature Readiness
      
      - [ ] All functional requirements have clear acceptance criteria
      - [ ] User scenarios cover primary flows
      - [ ] Feature meets measurable outcomes defined in Success Criteria
      - [ ] No implementation details leak into specification
      
      ## Notes
      
      - Items marked incomplete require spec updates before `/sp.clarify` or `/sp.plan`
      ```

   b. **Run Validation Check**: Review the spec against each checklist item:
      - For each item, determine if it passes or fails
      - Document specific issues found (quote relevant spec sections)

   c. **Handle Validation Results**:

      - **If all items pass**: Mark checklist complete and proceed to step 6

      - **If items fail (excluding [NEEDS CLARIFICATION])**:
        1. List the failing items and specific issues
        2. Update the spec to address each issue
        3. Re-run validation until all items pass (max 3 iterations)
        4. If still failing after 3 iterations, document remaining issues in checklist notes and warn user

      - **If [NEEDS CLARIFICATION] markers remain**:
        1. Extract all [NEEDS CLARIFICATION: ...] markers from the spec
        2. **LIMIT CHECK**: If more than 3 markers exist, keep only the 3 most critical (by scope/security/UX impact) and make informed guesses for the rest
        3. For each clarification needed (max 3), present options to user in this format:

           ```markdown
           ## Question [N]: [Topic]
           
           **Context**: [Quote relevant spec section]
           
           **What we need to know**: [Specific question from NEEDS CLARIFICATION marker]
           
           **Suggested Answers**:
           
           | Option | Answer | Implications |
           |--------|--------|--------------|
           | A      | [First suggested answer] | [What this means for the feature] |
           | B      | [Second suggested answer] | [What this means for the feature] |
           | C      | [Third suggested answer] | [What this means for the feature] |
           | Custom | Provide your own answer | [Explain how to provide custom input] |
           
           **Your choice**: _[Wait for user response]_
           ```

        4. **CRITICAL - Table Formatting**: Ensure markdown tables are properly formatted:
           - Use consistent spacing with pipes aligned
           - Each cell should have spaces around content: `| Content |` not `|Content|`
           - Header separator must have at least 3 dashes: `|--------|`
           - Test that the table renders correctly in markdown preview
        5. Number questions sequentially (Q1, Q2, Q3 - max 3 total)
        6. Present all questions together before waiting for responses
        7. Wait for user to respond with their choices for all questions (e.g., "Q1: A, Q2: Custom - [details], Q3: B")
        8. Update the spec by replacing each [NEEDS CLARIFICATION] marker with the user's selected or provided answer
        9. Re-run validation after all clarifications are resolved

   d. **Update Checklist**: After each validation iteration, update the checklist file with current pass/fail status

7. Report completion with branch name, spec file path, checklist results, and readiness for the next phase (`/sp.clarify` or `/sp.plan`).

**NOTE:** The script creates and checks out the new branch and initializes the spec file before writing.

## General Guidelines

### Naming Modes

The command supports three naming modes:

1. **EXACT NAMING MODE** (Recommended): `--name "exact-name"`
   - Uses the exact name you provide
   - No auto-numbering prefix
   - Best for JIRA ticket IDs or specific naming conventions
   - Example: `--name "scrum-5-pagination"` → branch: `scrum-5-pagination`

2. **AUTO-NUMBERED MODE** (Legacy): `--short-name "name"`
   - Adds sequential numbering prefix (e.g., `003-name`)
   - Custom name with auto-calculated number
   - Example: `--short-name "user-auth"` → branch: `003-user-auth`

3. **FULL AUTO MODE** (Legacy): No flag
   - Auto-generates name from description
   - Adds sequential numbering prefix
   - Example: "Add user authentication" → branch: `005-user-auth`

**Recommendation**: Use `--name` for exact control over branch and folder names.

## Quick Guidelines

- Focus on **WHAT** users need and **WHY**.
- Avoid HOW to implement (no tech stack, APIs, code structure).
- Written for business stakeholders, not developers.
- DO NOT create any checklists that are embedded in the spec. That will be a separate command.

### Section Requirements

- **Mandatory sections**: Must be completed for every feature
- **Optional sections**: Include only when relevant to the feature
- When a section doesn't apply, remove it entirely (don't leave as "N/A")

### For AI Generation

When creating this spec from a user prompt:

1. **Make informed guesses**: Use context, industry standards, and common patterns to fill gaps
2. **Document assumptions**: Record reasonable defaults in the Assumptions section
3. **Limit clarifications**: Maximum 3 [NEEDS CLARIFICATION] markers - use only for critical decisions that:
   - Significantly impact feature scope or user experience
   - Have multiple reasonable interpretations with different implications
   - Lack any reasonable default
4. **Prioritize clarifications**: scope > security/privacy > user experience > technical details
5. **Think like a tester**: Every vague requirement should fail the "testable and unambiguous" checklist item
6. **Common areas needing clarification** (only if no reasonable default exists):
   - Feature scope and boundaries (include/exclude specific use cases)
   - User types and permissions (if multiple conflicting interpretations possible)
   - Security/compliance requirements (when legally/financially significant)

**Examples of reasonable defaults** (don't ask about these):

- Data retention: Industry-standard practices for the domain
- Performance targets: Standard web/mobile app expectations unless specified
- Error handling: User-friendly messages with appropriate fallbacks
- Authentication method: Standard session-based or OAuth2 for web apps
- Integration patterns: RESTful APIs unless specified otherwise

### Success Criteria Guidelines

Success criteria must be:

1. **Measurable**: Include specific metrics (time, percentage, count, rate)
2. **Technology-agnostic**: No mention of frameworks, languages, databases, or tools
3. **User-focused**: Describe outcomes from user/business perspective, not system internals
4. **Verifiable**: Can be tested/validated without knowing implementation details

**Good examples**:

- "Users can complete checkout in under 3 minutes"
- "System supports 10,000 concurrent users"
- "95% of searches return results in under 1 second"
- "Task completion rate improves by 40%"

**Bad examples** (implementation-focused):

- "API response time is under 200ms" (too technical, use "Users see results instantly")
- "Database can handle 1000 TPS" (implementation detail, use user-facing metric)
- "React components render efficiently" (framework-specific)
- "Redis cache hit rate above 80%" (technology-specific)

---

## SDD execution timing (Option A — `SDD-TIMELINE.md`)

Track wall-clock progress **without scripts**: maintain **`FEATURE_DIR/SDD-TIMELINE.md`** (columns: **Phase \| Started \| Completed**).

1. Resolve **`FEATURE_DIR`** (absolute `specs/NNN-feature` for this feature).
2. If **`SDD-TIMELINE.md`** does not exist there, create it from **`.specify/templates/sdd-timeline-template.md`** (preserve the header + table header row). If the file is legacy (**Phase \| Completed** only), add a **Started** column and use `—` for **Started** on existing rows.
3. **Start timestamp:** Right after steps 1–2, before substantive `/sp.specify` work, run `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `start_ts`.
4. Perform the main `/sp.specify` work.
5. **Completed timestamp:** When that work finishes, run `date -u +"%Y-%m-%dT%H:%M:%SZ"` → `completed_ts`.
6. **Append** one row: `| specify | <start_ts> | <completed_ts> |` (each `/sp.specify` run adds a row; re-runs are allowed).
7. In your **final reply**, paste the **full table** under **### SDD execution time**.

Non-blocking if the file step is skipped.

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
