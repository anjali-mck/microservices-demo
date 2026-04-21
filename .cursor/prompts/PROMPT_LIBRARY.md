# Cursor AI Prompt Library

**Purpose**: Reusable prompt templates for common development tasks  
**Last Updated**: 2025-11-20  
**Version**: 4.1

---

## Table of Contents

0. [Spec+ Command Quick Reference](#0-spec-command-quick-reference)
1. [Feature Specification with Custom Name](#1-feature-specification-with-custom-name)
2. [Get All To Do Issues from JIRA](#2-get-all-to-do-issues-from-jira)
3. [Update Master Spec After Implementation](#3-update-master-spec-after-implementation)
4. [Change JIRA Issue Status](#4-change-jira-issue-status)
5. [Future Prompts](#5-future-prompts)

---

## 0. Spec+ Command Quick Reference

### Spec+ Command Reference
| Command | Purpose | Output |
|---------|---------|--------|
| `/sp.constitution` | Define project guardrails | Constitutional principles |
| `/sp.specify` | Build specification (supports `--name` custom naming) | `spec.md` |
| `/sp.clarify` | Ask clarification questions | Requirements clarity |
| `/sp.plan` | Create technical plan | `plan.md` |
| `/sp.tasks` | Break down into tasks | `tasks.md` |
| `/sp.analyze` | Check for inconsistencies | Analysis report |
| `/sp.checklist` | Create spec validation tests | `checklist.md` |
| `/sp.implement` | Implement the project | Code generation |
| `/sp.sync-master-spec` | Sync master-spec.md with current implementation | Documentation in master-spec |
| `/sp.adr` | Create Architecture Decision Record | ADR document |
| `/sp.phr` | Create Prompt History Record | PHR document |
| `/sp.git.commit_pr` | Git commit and create PR | Commit + PR |

### Related Resources

- **Complete Guide**: See [Section 1: Feature Specification with Custom Name](#1-feature-specification-with-custom-name) below
- **Development Rules**: `../.cursor/rules/DEVELOPMENT_RULES_GUIDE.md`
- **Constitution**: `../.specify/memory/constitution.md`
- **Master Spec**: `../.specify/memory/master-spec.md`
- **SDD Process Guide**: `../../SDD_PROCESS_GUIDE.md`

---

## 1. Feature Specification with Custom Name

### When to Use
When creating a new feature specification from a JIRA ticket or custom requirement, and you want to use an exact name for both the Git branch and spec folder (e.g., matching JIRA ticket ID).

### Prompt Template

```
/sp.specify --name "<exact-name>" [optional: feature description or use JIRA MCP]
```

### Important Notes

⚠️ **CRITICAL**: Use `--name` for exact naming (not `--short-name`)

- `--name`: Uses the **exact name** you provide for both branch and folder
- `--short-name`: Adds auto-numbering prefix (e.g., `003-your-name`) - legacy mode
- No flag: Auto-generates name with numbering prefix - full auto mode (legacy)

### Naming Modes Comparison

| Mode | Flag | Example Command | Result |
|------|------|-----------------|--------|
| **EXACT NAMING** (Recommended) | `--name` | `/sp.specify --name "scrum-5-api"` | `scrum-5-api` |
| **AUTO-NUMBERED** (Legacy) | `--short-name` | `/sp.specify --short-name "user-auth"` | `003-user-auth` |
| **FULL AUTO** (Legacy) | None | `/sp.specify "Add pagination"` | `005-generated-name` |

### Variables to Customize
- `<exact-name>`: The exact name for branch and folder (e.g., `scrum-5-get-restaurants-paginated`, `jira-123-user-auth`)
- Feature description: Can be provided inline or fetched from JIRA MCP

### Usage Patterns

#### Pattern 1: JIRA Ticket with Custom Name
```
/sp.specify --name "scrum-5-get-restaurants-paginated" use the jira MCP to get SCRUM-5 JIRA issue description as a prompt
```

**Result**:
- Branch: `scrum-5-get-restaurants-paginated`
- Folder: `specs/scrum-5-get-restaurants-paginated/`
- Spec file: `specs/scrum-5-get-restaurants-paginated/spec.md`

#### Pattern 2: Direct Description with Custom Name
```
/sp.specify --name "user-authentication-feature" "Implement user authentication with OAuth2 and JWT tokens for secure API access"
```

**Result**:
- Branch: `user-authentication-feature`
- Folder: `specs/user-authentication-feature/`
- Spec file: `specs/user-authentication-feature/spec.md`

#### Pattern 3: Kebab-Case Naming Convention
```
/sp.specify --name "kan-94-menu-categorization" "Add category grouping to menu items API endpoint for better organization"
```

**Result**:
- Branch: `kan-94-menu-categorization` (automatically lowercased and cleaned)
- Folder: `specs/kan-94-menu-categorization/`
- Spec file: `specs/kan-94-menu-categorization/spec.md`

#### Pattern 4: Auto-Numbered (Legacy)
```
/sp.specify --short-name "user-auth" "Implement user authentication"
```

**Result**:
- Branch: `003-user-auth` (number calculated automatically)
- Folder: `specs/003-user-auth/`
- Spec file: `specs/003-user-auth/spec.md`

### Expected Output

The command will:

1. **Create Git Branch**: New branch with the exact name provided (or auto-numbered)
2. **Create Spec Folder**: `specs/<exact-name>/`
3. **Initialize Files**:
   - `spec.md` - Feature specification
   - `checklists/requirements.md` - Quality checklist
4. **Generate Specification**: Complete spec with:
   - User stories and acceptance criteria
   - Functional requirements
   - Success criteria (measurable, technology-agnostic)
   - Data models (if applicable)
   - Edge cases and assumptions
5. **Run Validation**: Check specification quality and completeness

### Naming Decision Tree

```
Do you need exact control over branch name?
├─ YES: Use --name "exact-name"
│   ├─ JIRA ticket: --name "scrum-5-feature"
│   └─ Custom: --name "my-feature-name"
│
└─ NO: Want auto-numbering?
    ├─ YES: Use --short-name "name" OR no flag
    │   ├─ Custom suffix: --short-name "my-feature"  → 003-my-feature
    │   └─ Full auto: Just description → 003-generated-name
    │
    └─ Confused? Use --name for exact naming (recommended)
```

### Example Usage

**Scenario**: Create spec from JIRA ticket SCRUM-5

**User Prompt**:
```
/sp.specify --name "scrum-5-get-restaurants-paginated" use the jira MCP to get SCRUM-5 JIRA issue description as a prompt
```

**AI Actions**:
1. Fetches SCRUM-5 details from JIRA
2. Creates branch: `scrum-5-get-restaurants-paginated`
3. Creates folder: `specs/scrum-5-get-restaurants-paginated/`
4. Generates comprehensive specification
5. Creates quality checklist
6. Validates specification completeness

**Result**:
- ✅ Branch and folder use exact name (no auto-numbering)
- ✅ Traceability to JIRA ticket via naming
- ✅ Spec ready for planning phase (`/sp.plan`)

### Benefits

✅ **Exact Naming**: Branch and folder match your naming convention exactly  
✅ **JIRA Traceability**: Include ticket ID in the name for easy reference  
✅ **No Auto-Numbering**: Avoids numbered prefixes (001-, 002-) when not needed  
✅ **Consistency**: Same name used for branch, folder, and all artifacts  
✅ **Flexibility**: Works with any naming pattern (JIRA IDs, descriptive names, etc.)

### Common Mistakes to Avoid

#### Mistake 1: Using `--short-name` for Exact Naming

❌ **Wrong**: 
```
/sp.specify --short-name "scrum-5-pagination"
```
**Result**: `003-scrum-5-pagination` (unwanted numbering)

✅ **Correct**: 
```
/sp.specify --name "scrum-5-pagination"
```
**Result**: `scrum-5-pagination` (exact as requested)

---

#### Mistake 2: Using Spaces in Names

❌ **Wrong**: 
```
/sp.specify --name "scrum 5 pagination"
```
**Result**: `scrum-5-pagination` (spaces converted to hyphens)

✅ **Correct**: Use hyphens explicitly
```
/sp.specify --name "scrum-5-pagination"
```

---

#### Mistake 3: Uppercase Characters

❌ **Wrong**: Assuming case is preserved
```
/sp.specify --name "SCRUM-5-Pagination"
```
**Result**: `scrum-5-pagination` (lowercased automatically)

✅ **Correct**: Know that names will be lowercased
```
/sp.specify --name "scrum-5-pagination"  # Already lowercase
```

---

#### Mistake 4: Special Characters

❌ **Wrong**: 
```
/sp.specify --name "scrum#5: pagination (v2)"
```
**Result**: `scrum-5-pagination-v2` (special chars removed)

✅ **Correct**: Use only alphanumeric and hyphens
```
/sp.specify --name "scrum-5-pagination-v2"
```

---

#### Mistake 5: Forgetting JIRA MCP Syntax

❌ **Wrong**: 
```
/sp.specify --name "scrum-5" get SCRUM-5 from jira
```
**Result**: Creates spec with literal description "get SCRUM-5 from jira"

✅ **Correct**: 
```
/sp.specify --name "scrum-5-pagination" use the jira MCP to get SCRUM-5 JIRA issue description as a prompt
```

### Naming Conventions

**Recommended patterns**:

1. **JIRA Ticket Pattern**: `<ticket-id>-<short-description>`
   - Example: `scrum-5-get-restaurants-paginated`
   - Example: `kan-94-menu-categorization`

2. **Feature Pattern**: `<feature-name>-<component>`
   - Example: `user-authentication-jwt`
   - Example: `payment-processing-stripe`

3. **Descriptive Pattern**: `<action>-<resource>`
   - Example: `add-restaurant-pagination`
   - Example: `fix-menu-item-sorting`

### Name Cleaning Rules

The script automatically cleans names:
- Converts to lowercase
- Replaces special characters with hyphens
- Removes multiple consecutive hyphens
- Removes leading/trailing hyphens

**Example**:
- Input: `"SCRUM-5: Get Restaurants (Paginated)"`
- Output: `scrum-5-get-restaurants-paginated`

### Related Commands

- `/sp.plan` - Next step after specification is created
- `/sp.clarify` - If specification needs clarification
- `/sp.sync-master-spec` - Update master-spec.md after implementation
- `/sp.implement` - Implement the planned feature
- JIRA MCP integration for fetching ticket details

### Script Reference

The underlying script (`.specify/scripts/bash/create-new-feature.sh`) supports three modes:

1. **`--name` mode** (recommended): Exact naming, no auto-numbering
2. **`--short-name` mode** (legacy): Auto-numbered with custom suffix  
3. **Auto mode** (legacy): Auto-numbered with generated name from description

For exact control over branch and folder names, **always use `--name`**.

### Advanced Usage

**Combining JIRA with Custom Context**:
```
/sp.specify --name "scrum-5-pagination" use the jira MCP to get SCRUM-5 JIRA issue description as a prompt. Additionally, ensure the endpoint follows REST conventions with proper HTTP status codes and implements cursor-based pagination for optimal performance.
```

**Constitution-Aligned Specifications**:
```
/sp.specify --name "user-authentication" "Implement JWT-based authentication following Constitution Principle X with role-based access control for CUSTOMER, RESTAURANT_OWNER, and ADMIN roles"
```

---

## 2. Get All To Do Issues from JIRA

### When to Use
When you want to view all JIRA issues assigned to you that are in "To Do" status to plan your work or check your backlog.

### Prompt Template

```
get all To do issues assigned to me using Jira MCP
```

### Variations

**All To Do Issues**:
```
get all To do issues assigned to me using Jira MCP
```

**To Do Issues for Specific Project**:
```
get all To do issues assigned to me in project <PROJECT-KEY> using Jira MCP
```

**All In Progress Issues**:
```
get all In Progress issues assigned to me using Jira MCP
```

**All Issues by Status**:
```
get all <STATUS-NAME> issues assigned to me using Jira MCP
```

### Variables to Customize
- `<PROJECT-KEY>`: Optional project filter (e.g., SCRUM, KAN, PROJ)
- `<STATUS-NAME>`: Status to filter by (e.g., "To Do", "In Progress", "Testing", "Done")

### Expected Output
A formatted list of JIRA issues containing:

1. **Issue Key & Summary**: Ticket identifier and title
2. **Status**: Current status with category indicator
3. **Priority**: Issue priority level (High, Medium, Low)
4. **Created Date**: When the issue was created
5. **Last Updated**: Most recent update timestamp

**Example Output**:
```
📋 To Do Issues Assigned to You

Found 2 issues in "To Do" status:

1. SCRUM-8 - Implement REST endpoint for menu updates
   Status: To Do (In Progress category)
   Priority: Medium
   Created: 2025-11-10
   Last Updated: 2025-11-12 13:25:32

2. SCRUM-7 - Create a unified endpoint in Restaurant Service
   Status: To Do (In Progress category)
   Priority: Medium
   Created: 2025-11-10
   Last Updated: 2025-11-10 19:20:02

Summary: 2 issues total
```

### Use Cases

1. **Daily Standup Preparation**
   - Check what's in your backlog
   - Prioritize tasks for the day
   - Report on task status

2. **Sprint Planning**
   - View available work items
   - Estimate effort for To Do items
   - Plan sprint capacity

3. **Work Queue Management**
   - See what needs to be started
   - Identify blocked items
   - Reorder priorities

4. **Status Updates**
   - Quick overview of pending work
   - Share backlog with team
   - Track workload

### Advanced Usage

**Filter by Multiple Criteria**:
```
get all To Do issues assigned to me in project SCRUM with priority High using Jira MCP
```

**Check All Your Active Work**:
```
get all issues assigned to me in status "To Do" OR status "In Progress" using Jira MCP
```

**View Team Backlog**:
```
get all To Do issues in project SCRUM using Jira MCP
```

### Integration with Workflow

This prompt fits into your daily workflow:

1. **Morning**: Check To Do issues to plan the day
2. **Planning**: Use `/sp.specify` to create specs for selected issues
3. **Development**: Implement features from To Do list
4. **Completion**: Update issue status using Jira MCP
5. **Review**: Check remaining To Do items

### Example Workflow

**User**: 
```
get all To do issues assigned to me using Jira MCP
```

**AI Response**:
- Fetches issues via Jira MCP
- Displays formatted list
- Shows 2 To Do issues

**User**: 
```
/sp.specify --name "scrum-7-unified-endpoint" use Jira MCP to get SCRUM-7 details
```

**Result**: Start work on SCRUM-7 from To Do list

### Benefits

✅ **Quick Overview**: See all pending work in one command  
✅ **No Context Switch**: Stay in IDE, no need to open JIRA browser  
✅ **Filtered View**: Only see your assigned To Do items  
✅ **Up-to-Date**: Real-time data from JIRA API  
✅ **Planning Tool**: Plan sprint work without leaving editor  
✅ **Status Tracking**: Monitor backlog size and priorities

### Common Variations

| Scenario | Prompt |
|----------|--------|
| Check backlog | `get all To do issues assigned to me` |
| Check active work | `get all In Progress issues assigned to me` |
| Check testing items | `get all Testing issues assigned to me` |
| Check project backlog | `get all To do issues in project SCRUM` |
| High priority only | `get all To do issues assigned to me with priority High` |

### Related Commands
- Prompt #1: Feature Specification with Custom Name
- `/sp.specify` - Create spec from selected To Do issue
- Prompt #3: Update Master Spec After Implementation
- Prompt #4: Change JIRA Issue Status
- Get issue details using Jira MCP for specific ticket

### Technical Details

**Behind the Scenes**:
The AI uses Jira MCP to execute:
```
JQL: assignee = currentUser() AND status = "To Do"
```

**Customization**:
You can modify the JQL query for:
- Different statuses
- Project filters
- Priority filters
- Date ranges
- Custom fields

### Tips

💡 **Tip 1**: Run this command at the start of each workday  
💡 **Tip 2**: Combine with calendar for sprint planning  
💡 **Tip 3**: Use project filter for focused work  
💡 **Tip 4**: Check priority to tackle High items first  
💡 **Tip 5**: Track backlog growth over time

---

## 3. Update Master Spec After Implementation

### When to Use
After completing a feature implementation, use this to analyze the spec, identify impacted sections, and generate complete documentation for master-spec.md.

### Quick Command (Recommended)

**Using Sync Master Spec Command** (Auto-detects branch and spec):
```
/sp.sync-master-spec
```

This command automatically:
- ✅ Detects current branch and finds corresponding spec folder
- ✅ Analyzes spec.md to identify impacted sections (APIs, Database, Events, etc.)
- ✅ Generates complete documentation (User Story + Business Requirements + Implementation Details)
- ✅ Updates Quick Reference table and Version History
- ✅ Extracts JIRA ticket ID from branch name

**Use this when**: On a feature branch with existing spec.md

### Manual Prompt Template

**Option 1: Using spec.md**
```
Update @master-spec.md based on @spec.md for <JIRA-TICKET-ID>.

Analyze what was implemented and update the appropriate sections (APIs, Database, Events, etc.) with:
- User Story + Business Requirements + Implementation Details + JIRA | Version

Follow the master-spec structure and templates in each section.
```

**Option 2: Using JIRA MCP**
```
Update @master-spec.md based on <JIRA-TICKET-ID> using JIRA MCP.

Pull issue details and analyze @src to document what was implemented in the appropriate master-spec sections.
```

**Option 3: Quick Update (When section is obvious)**
```
Add PUT /api/v1/restaurants/{id}/menu to @master-spec.md Section 1 (APIs) based on @spec.md for SCRUM-8.
```

### Variables to Customize
- `<JIRA-TICKET-ID>`: Replace with actual JIRA ticket ID (e.g., SCRUM-8, KAN-94)

### How It Works

The AI will automatically:
1. **Analyze** spec.md or implementation
2. **Identify** which master-spec sections are impacted:
   - **Section 1 (APIs)**: REST endpoints (GET, POST, PUT, PATCH, DELETE)
   - **Section 2 (Async Messaging)**: Events (Kafka, RabbitMQ, SQS)
   - **Section 3 (Real-Time)**: WebSockets or Server-Sent Events
   - **Section 4 (Batch Operations)**: Scheduled jobs, exports, imports
   - **Section 5 (Database)**: Tables, indexes, migrations, constraints
   - **Section 6 (Observability)**: Health checks, metrics, logging
   - **Section 7 (Webhooks)**: Outbound HTTP notifications
3. **Generate** complete documentation for each impacted section
4. **Update** Quick Reference table and Version History

### Expected Output Format

For each impacted section, generates:

```markdown
### X.Y [Feature Name]
**User Story**: As a [user type], I want to [action] so that [benefit].

**Business Requirements**:
- System [requirement 1] for [business reason in parentheses]
- System [requirement 2] for [business reason in parentheses]
- [5-12 total covering: core functionality, validation, edge cases, audit/compliance, user feedback, performance, scale limits]

**Implementation Details**:
- [Technical specifics relevant to capability type]
- [See inline templates in master-spec.md Sections 1-7]

**JIRA**: [TICKET] | **Version**: vX.Y.Z
```

### Example Usage

**Example 1: Using Sync Master Spec Command** (Recommended):
```
/sp.sync-master-spec
```

**AI Output**:
```
✅ Master Spec Updated Successfully!

📋 Summary:
- Branch: scrum-8-menu-updates
- JIRA: SCRUM-8
- Spec: specs/scrum-8-menu-updates/spec.md

📝 Sections Updated:
✅ Section 1.5 (APIs) - NEW ENTRY
   - Added: PUT /api/v1/restaurants/{id}/menu

✅ Section 5.1 (Database) - UPDATED
   - Updated: Menu table versioning details

📊 Also Updated:
- Quick Reference table (added 1 endpoint)
- Version History (added v3.0.0)
- Implemented Features Index
```

**Example 2: Using Manual Prompt**:
```
Update @master-spec.md based on @spec.md for SCRUM-8.

Analyze what was implemented and update the appropriate sections with:
- User Story + Business Requirements + Implementation Details + JIRA | Version
```

**AI Analysis + Output**:
```
📋 Analyzing SCRUM-8 implementation...

✅ Section 1 (APIs) - NEW ENTRY
   - PUT /api/v1/restaurants/{id}/menu
   - Idempotent menu update with versioning

✅ Section 5 (Database) - OPTIONAL UPDATE
   - Menu table versioning clarification

---

📝 Updating master-spec.md...

### Section 1.5 PUT /api/v1/restaurants/{id}/menu (ADDED)
**User Story**: As a restaurant owner, I want to update my menu...

**Business Requirements**:
- System creates a new menu version every time owner updates for version control (audit trail)
- Previous menu versions are automatically archived but never deleted (compliance)
- Only one menu version is active at any time (customers see latest)
- [9 more requirements...]

**Implementation Details**:
- **Endpoint**: `PUT /api/v1/restaurants/{id}/menu`
- **Method**: PUT (idempotent - replaces entire menu)
- **Request Body**: MenuUpdateRequest with items[] and categories[]
- **Response**: MenuUpdateResponse with version, counts, timestamp
- **Validation**: Bean (@NotNull, @PositiveOrZero), Custom (MenuStructureValidator), Database (unique constraint)
- **Transaction**: @Transactional ensures atomicity
- **Performance SLO**: P95 < 500ms for 50-100 items
- **Error Codes**: 400 (validation), 404 (not found), 409 (conflict), 500 (error)

**JIRA**: SCRUM-8 | **Version**: v3.0.0

✅ Quick Reference table updated
✅ Version History updated (v3.0.0)
```

### Common Scenarios

**Scenario 1: Simple GET Endpoint**
```
Update @master-spec.md based on @spec.md for SCRUM-15.
```
**Updates**: Section 1 (APIs) only

**Scenario 2: API with Event Publishing**
```
Update @master-spec.md based on @spec.md for SCRUM-20.
```
**Updates**: Section 1 (APIs) + Section 2 (Async Messaging)

**Scenario 3: Database Migration**
```
Update @master-spec.md based on @spec.md for INFRA-10.
```
**Updates**: Section 5 (Database) only

**Scenario 4: Complete Feature (API + DB + Events)**
```
Update @master-spec.md based on @spec.md for PROJ-30.
```
**Updates**: Sections 1, 2, and 5

### Integration with Workflow

```
1. Get Issues      → Prompt #2 (Get All To Do Issues)
2. Create Spec     → /sp.specify
3. Implement       → /sp.implement
4. Update Master   → /sp.sync-master-spec (or Prompt #3 manual)
5. Close Ticket    → Prompt #4 (Change Status to Done)
```

**Recommended**: Use `/sp.sync-master-spec` command for automatic detection, or use manual prompts if you need more control.

### Benefits

✅ **Sync Master Spec Command Available**: `/sp.sync-master-spec` auto-detects branch and spec folder
✅ **Single Operation**: One command does analysis + documentation generation  
✅ **Intelligent Mapping**: AI determines which sections are impacted  
✅ **Comprehensive**: Catches all impacted sections (API + Database + Events + ...)
✅ **Consistent Format**: Always follows master-spec structure
✅ **Quick Updates**: ~2-3 minutes vs 10-15 minutes manual  
✅ **Cross-Cutting**: Handles features spanning multiple sections
✅ **Complete Documentation**: Both business (WHY) and technical (HOW) details
✅ **Auto JIRA Detection**: Extracts ticket ID from branch name automatically

### What Gets Updated

- ✅ **Impacted Sections**: New entries or updates in Sections 1-7
- ✅ **Quick Reference**: Table at top (for APIs)
- ✅ **Version History**: Section 8 (if new version)
- ✅ **Implemented Features Index**: Table of Contents

---

## 4. Change JIRA Issue Status

### When to Use
When you need to update the status of a JIRA issue during your development workflow (starting work, moving to testing, or marking as complete).

### Prompt Templates

#### Template 1: Change to "To Do"
```
change <JIRA-TICKET-ID> ticket status to To Do using Jira MCP
```

**Use Case**: Move a ticket back to the backlog or reset status after being incorrectly moved.

#### Template 2: Change to "In Progress"
```
change <JIRA-TICKET-ID> ticket status to In Progress using Jira MCP
```

**Use Case**: Start working on a ticket, mark it as actively being developed.

#### Template 3: Change to "Testing"
```
change <JIRA-TICKET-ID> ticket status to Testing using Jira MCP
```

**Use Case**: Implementation complete, move to QA/testing phase.

#### Template 4: Change to "Done"
```
change <JIRA-TICKET-ID> ticket status to Done using Jira MCP
```

**Use Case**: Ticket is fully complete, tested, and ready to close.

### Variables to Customize
- `<JIRA-TICKET-ID>`: Replace with actual JIRA ticket ID (e.g., SCRUM-8, KAN-94, PROJ-123)

### Expected Output

The AI will:
1. Fetch available transitions for the ticket
2. Execute the status transition
3. Add a comment noting the status change
4. Display confirmation with updated ticket details

**Example Output**:
```
✅ Issue SCRUM-8 transitioned successfully

Issue: SCRUM-8 - Implement REST endpoint for menu updates
Previous Status: To Do
New Status: In Progress (yellow)
Updated: 2025-11-13 11:24:58
Assignee: Rel test
Comment: "Starting work on implementing REST endpoint for menu updates"
```

### Example Usage

**Scenario 1: Starting Work**
```
change SCRUM-8 ticket status to In Progress using Jira MCP
```

**Result**: 
- Status changed from "To Do" → "In Progress"
- Comment added: "Starting work on implementing REST endpoint for menu updates"

**Scenario 2: Moving to Testing**
```
change SCRUM-15 ticket status to Testing using Jira MCP
```

**Result**:
- Status changed from "In Progress" → "Testing"
- Comment added: "Implementation complete, moving to testing phase"

**Scenario 3: Completing Ticket**
```
change KAN-94 ticket status to Done using Jira MCP
```

**Result**:
- Status changed from "Testing" → "Done"
- Comment added: "Testing complete, marking as done"

### Integration with Workflow

This prompt fits into the complete development lifecycle:

```
1. Planning          → Prompt #2 (Get To Do Issues)
2. Start Work        → **Prompt #4: To Do → In Progress**
3. Create Spec       → Prompt #1 (Feature Specification)
4. Implement         → /sp.implement
5. Update Master     → Prompt #3 (Update Master Spec)
6. Submit for QA     → **Prompt #4: In Progress → Testing**
7. Complete          → **Prompt #4: Testing → Done**
```

### Available Status Transitions

Most JIRA workflows support these transitions:

| From Status | To Status | When to Use |
|-------------|-----------|-------------|
| Idea | To Do | Planning complete, ready to work |
| To Do | In Progress | Starting development |
| In Progress | Testing | Implementation complete, needs QA |
| Testing | Done | QA passed, ready to close |
| Testing | In Progress | Issues found, back to development |
| Done | To Do | Need to reopen ticket |

**Note**: Available transitions depend on your JIRA workflow configuration.

### Tips for Status Changes

💡 **Tip 1: Start of Day**
```
change SCRUM-8 ticket status to In Progress using Jira MCP
```
Mark what you're actively working on.

💡 **Tip 2: Before PR Review**
```
change SCRUM-8 ticket status to Testing using Jira MCP
```
Signal that implementation is complete.

💡 **Tip 3: After Successful Testing**
```
change SCRUM-8 ticket status to Done using Jira MCP
```
Close completed work.

💡 **Tip 4: Batch Status Updates**
If you have multiple tickets to update:
```
change SCRUM-8 ticket status to In Progress using Jira MCP
change SCRUM-9 ticket status to Testing using Jira MCP
change SCRUM-7 ticket status to Done using Jira MCP
```

### Common Status Names by Project

Different JIRA projects may use different status names:

**Standard Workflow**:
- To Do
- In Progress
- Testing
- Done

**Kanban Workflow**:
- Backlog
- Selected for Development
- In Progress
- In Review
- Done

**Custom Workflow** (check your project):
- Use the exact status name from your JIRA board
- Case-sensitive in most JIRA configurations

### Automatic Comments

The AI automatically adds helpful comments when transitioning:

| Status Transition | Auto Comment |
|-------------------|--------------|
| → To Do | "Moving to backlog" |
| → In Progress | "Starting work on [feature]" |
| → Testing | "Implementation complete, moving to testing phase" |
| → Done | "Testing complete, marking as done" |

### Troubleshooting

**Issue**: "Transition not available"
- **Cause**: Current status doesn't allow direct transition
- **Solution**: Check available transitions for your ticket, may need intermediate step

**Issue**: "Invalid status name"
- **Cause**: Status name doesn't match JIRA workflow
- **Solution**: Use exact status name from your JIRA board (case-sensitive)

**Issue**: "Permission denied"
- **Cause**: User lacks permission to transition
- **Solution**: Request JIRA admin to grant transition permissions

### Benefits

✅ **No Context Switch**: Update status from IDE, no need to open JIRA browser  
✅ **Automatic Comments**: AI adds descriptive comments for each transition  
✅ **Team Visibility**: Status changes notify team members watching the ticket  
✅ **Workflow Tracking**: Keep JIRA board up-to-date with actual progress  
✅ **Quick Updates**: Takes ~10 seconds vs manual browser navigation  
✅ **Batch Friendly**: Update multiple tickets in sequence

### Related Commands
- Prompt #2: Get All To Do Issues from JIRA
- Prompt #3: Update Master Spec After Implementation
- Jira MCP: Get issue details
- Jira MCP: Add comments to issues

### Time Investment
- **Single status update**: ~10-15 seconds
- **Batch updates (3-5 tickets)**: ~1 minute
- **Manual via browser**: ~30-45 seconds per ticket

### Advanced Usage

**With Custom Comment**:
The AI can add custom comments during transition. If needed, you can specify:
```
change SCRUM-8 ticket status to Done using Jira MCP and add comment "Implemented with 95% test coverage, all integration tests passing"
```

**Check Current Status First**:
```
get details of SCRUM-8 using Jira MCP
```
Then transition:
```
change SCRUM-8 ticket status to Testing using Jira MCP
```

---

## 5. Future Prompts

*Add more reusable prompts here as you develop patterns*

### Template Structure

```markdown
## [Prompt Number]. [Prompt Name]

### When to Use
[Description of when this prompt is applicable]

### Prompt Template
[The actual prompt text with variables marked]

### Variables to Customize
- `<variable-name>`: [Description]

### Expected Output
[What the AI should produce]

### Example Usage
[Real example with results]

### Benefits
[Why this prompt is useful]
```

---

## Contributing

To add a new prompt to this library:

1. Use the template structure above
2. Include a real example from your work
3. Document expected outputs clearly
4. Add cross-references to related prompts
5. Update the Table of Contents

---

## Best Practices

### Writing Effective Prompts

1. **Be Specific**: Clearly state file locations, naming conventions, formats
2. **Set Boundaries**: Specify what to include and what to exclude
3. **Provide Context**: Reference related files or folders
4. **Use Variables**: Mark customizable parts with `<angle-brackets>`
5. **Include Examples**: Show expected output format

### When to Create a Prompt Template

Create a template when:
- You've used a similar prompt 2+ times
- The pattern is likely useful for team members
- The output structure is consistent
- The task is complex enough to benefit from documentation

### Prompt Categories

Organize prompts by:
- **Development Phase**: spec, plan, implement, test, document
- **File Type**: code, tests, docs, configs
- **Complexity**: simple, moderate, complex
- **Frequency**: common, occasional, rare

---

## Revision History

| Date | Version | Changes | Author |
|------|---------|---------|--------|
| 2025-11-20 | 4.1 | UPDATED: Standardized all command references to use `/sp.*` prefix only (removed `/speckit.*` references) to match actual command files in `.cursor/commands/`. Renamed "SpecKit" to "Spec+" in section headers. Added 3 new commands to quick reference table (`/sp.adr`, `/sp.phr`, `/sp.git.commit_pr`). | AI Assistant |
| 2025-11-20 | 4.0 | MAJOR: Updated Section 1 with comprehensive `/sp.specify` custom naming documentation. Added naming modes comparison table, decision tree, 5 common mistakes, and advanced usage patterns. Added `/sp.*` command prefix support throughout. Merged duplicate PROMPT_LIBRARY.md from `.cursor/commands/`. | AI Assistant |
| 2025-11-17 | 3.5 | UPDATED: Renamed `/sync-master` to `/speckit.sync-master-spec`. Updated all command references. Removed Epic Key and Version references from templates. | AI Assistant |
| 2025-11-17 | 3.4 | UPDATED: Renamed `/speckit.master` to `/sync-master`. Updated command to reference `documentation/master-spec-template.md` for all integration pattern templates. Improved command description and cross-references. | AI Assistant |
| 2025-11-13 | 3.3 | ADDED: `/speckit.master` command for automatic master-spec updates. Auto-detects branch, finds spec folder, extracts JIRA ticket, and generates documentation. Updated Prompt #3 with command reference. | AI Assistant |
| 2025-11-13 | 3.2 | CONSOLIDATED: Merged Prompts #3 and #4 into single "Update Master Spec After Implementation" prompt. Simplified workflow - one prompt analyzes + generates documentation. Removed redundant "Direct Update" prompt. | AI Assistant |
| 2025-11-13 | 3.1 | Added Section 4: "Change JIRA Issue Status" with templates for To Do, In Progress, Testing, and Done transitions. Includes workflow integration, troubleshooting, and batch update examples. | AI Assistant |
| 2025-11-13 | 3.0 | MAJOR: Removed developer documentation prompts (Sections 2 & 3). Shifted focus to master-spec updates. Renumbered sections accordingly. Updated workflow integration. | AI Assistant |
| 2025-11-13 | 2.3 | Added Section 0: SpecKit Command Quick Reference (merged from SPECKIT_QUICK_REFERENCE.md) | AI Assistant |
| 2025-11-12 | 2.2 | Added "Update Master Spec with Business Requirements" prompt with Jira MCP integration and exact output format | AI Assistant |
| 2025-11-12 | 2.1 | Added "Get All To Do Issues from JIRA" prompt with variations and workflow integration | AI Assistant |
| 2025-11-07 | 2.0 | Added "Feature Specification with Custom Name" prompt with --name parameter documentation | AI Assistant |

---

**Location**: `.cursor/prompts/PROMPT_LIBRARY.md`  
**Status**: Active  
**Maintained By**: Development Team

