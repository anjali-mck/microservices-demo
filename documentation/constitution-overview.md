# The SDD Constitution — What, Why, and How

## What Is a Constitution?

In Spec-Driven Development, the **constitution** (`.specify/memory/constitution.md`) is the **single authoritative governance document** for a project. It defines the architectural principles, coding standards, technology constraints, and development workflow rules that every line of code must comply with. Think of it as the project's law — enforceable, versioned, and non-negotiable.

Every project that uses SDD has its own constitution. The principles inside are **project-specific** — they reflect the architecture, tech stack, domain, and quality bar of that particular codebase. Two projects using SDD will share the same workflow (`/sp.specify`, `/sp.plan`, etc.) but may have completely different constitutions.

## Why Does It Exist?

Without a constitution, AI agents generate code that drifts over time — each conversation produces slightly different patterns, naming conventions, and architectural decisions. The constitution solves this by giving every SDD command a **stable, machine-readable rulebook** to follow:

| Problem | How the Constitution Solves It |
|---------|-------------------------------|
| AI uses inconsistent patterns across features | Constitution defines mandatory patterns (architecture, DTOs, error handling, etc.) |
| Security and compliance rules are forgotten | Principles like logging, PII masking, and auth are enforced on every feature |
| New team members or AI sessions lack context | Constitution is self-contained — read it once, understand all project rules |
| Architectural drift after many features | Every plan runs a "Constitution Check" that verifies compliance before implementation |
| Code review misses structural issues | CodeRabbit and `/sp.analyze` evaluate against constitution principles automatically |

## How It's Used in the SDD Workflow

The constitution is not just documentation — it is **actively consumed** by SDD commands at every phase:

| SDD Phase | Constitution Role |
|-----------|------------------|
| **Specify** (`/sp.specify`) | Agent reads the constitution to understand what constraints apply to the new feature |
| **Plan** (`/sp.plan`) | Plan includes a "Constitution Check" — every principle is mapped to the design. All must pass. |
| **Analyze** (`/sp.analyze`) | Cross-artifact analysis flags any constitution violations as CRITICAL findings |
| **Implement** (`/sp.implement`) | Agent follows principles as hard constraints during code generation |
| **Review** (`/sp.review`) | CodeRabbit evaluates the change (typically **uncommitted** work before the first commit) against constitution principles |

If a proposed design violates a constitution principle, the plan fails the constitution check. If code violates a principle, `/sp.analyze` or `/sp.review` flags it as CRITICAL. The constitution is the quality gate that runs at every stage.

## What Goes Into a Constitution?

A constitution is structured into well-defined sections. The exact principles vary per project, but the structure is consistent:

| Section | What It Contains | Example |
|---------|-----------------|---------|
| **Overview** | Service description, technology stack, package layout | "NestJS 10.x, PostgreSQL 17, TypeORM 0.3.x" |
| **Service Capabilities** | What the service does — its primary responsibilities and data ownership | "SMS dispatch, idempotency, dead-letter queue, audit trail" |
| **Core Principles** | Numbered, enforceable rules (the heart of the constitution) | "Principle VI: TDD Red-Green-Refactor is mandatory" |
| **Architecture** | Architectural patterns, layer responsibilities, folder structure | "Hexagonal MVC with Ports & Adapters" |
| **Design Inputs Integration** | How API contracts and database schemas feed into development | "OpenAPI specs in `design-inputs/` are authoritative" |
| **Development Workflow** | Feature development process aligned with SDD phases | "Specification → Planning → TDD Implementation → Testing" |
| **Code Review Checklist** | Comprehensive PR checklist derived from the principles | Architecture, security, testing, database, logging checks |
| **Technical Constraints** | Fixed technology stack, naming conventions, config requirements | "Node.js 24.x, strict TypeScript, Jest coverage >= 80%" |
| **Governance** | Amendment process, versioning policy (SemVer), compliance review | "MAJOR for breaking changes, MINOR for new principles" |
| **Amendment History** | Versioned changelog tracking every constitution update | "v2.0.0: Added Hexagonal Architecture principle" |

## Anatomy of a Principle

Each principle in the constitution follows a consistent format:

```markdown
### N. Principle Name (SEVERITY)

**Rule**: One-sentence statement of the law.

**Requirements**: Bullet list of specific, testable requirements.

**Rationale**: Why this principle exists — what problem it solves.

**Enforcement**: How violations are detected and prevented.
```

**Severity levels**:
- **NON-NEGOTIABLE**: Cannot be overridden under any circumstances (e.g., TDD, contract-first)
- **MANDATORY**: Must be followed; exceptions require an ADR (Architecture Decision Record) with team approval

Many principles also include **code examples** showing the correct pattern, and some include **checklists** for review.

## Common Principle Categories

While every project's principles are unique, most SDD constitutions include principles covering these areas:

| Category | What It Governs | Examples |
|----------|----------------|---------|
| **API Design** | How APIs are defined and implemented | Contract-first (OpenAPI before code), DTO patterns, error response format |
| **Data Layer** | How the database is designed and accessed | Schema-first design, migration strategy, repository patterns |
| **Architecture** | Structural patterns and layer responsibilities | MVC, hexagonal, microservice boundaries, dependency rules |
| **Testing** | Quality assurance strategy | TDD Red-Green-Refactor, coverage targets, test structure |
| **Security** | Authentication, authorization, and data protection | JWT strategy, PII masking, secrets management, webhook validation |
| **Observability** | Logging, monitoring, and debugging | Structured logging rules, what to log, what never to log |
| **Configuration** | How the app is configured | Environment variables, validation at startup, no hardcoded values |
| **Error Handling** | How errors are surfaced and managed | Exception filters, HTTP status mapping, retry/DLQ strategy |
| **Tooling** | Developer tools integrated into the workflow | Roam (codebase navigation), CodeRabbit (automated review) |
| **Coding Rules** | Active rules that enforce specific patterns | `.cursor/rules/active-rules/` files for controllers, services, DTOs, etc. |

## Rule Hierarchy

When conflicts arise between project documents, the constitution defines the precedence:

```
1. Constitution (.specify/memory/constitution.md)          ← Highest authority
   ↓
2. Coding Rules (.cursor/rules/active-rules/*.mdc)         ← Detailed implementation patterns
   ↓
3. Design Inputs (design-inputs/)                          ← Project-specific contracts (OpenAPI, DB schema)
```

The constitution sets the principles. Coding rules provide the detailed patterns for implementing those principles. Design inputs define the specific contracts for the project's APIs and database.

## How to Create a Constitution for a New Project

1. **Start with `/sp.constitution`** — the SDD command for creating and amending the constitution
2. **Define your tech stack** — framework, language, database, runtime versions
3. **Describe your service** — what it does, what data it owns, who consumes it
4. **Add principles incrementally** — start with the fundamentals (API design, architecture, testing, error handling) and add domain-specific principles as the project evolves
5. **Version it** — use SemVer (MAJOR for breaking changes, MINOR for new principles, PATCH for clarifications)
6. **Amend it** — the constitution is a living document. Use `/sp.constitution` to add new principles as patterns emerge or requirements change

## How to Amend an Existing Constitution

The constitution supports a formal amendment process:

1. **Proposal**: Document the proposed change with rationale
2. **Review**: Assess impact on existing code and patterns
3. **Approval**: Requires consensus from technical leadership
4. **Migration**: Create a migration plan for existing code if needed
5. **Documentation**: Update the constitution with a version bump and amendment history entry

Use `/sp.constitution` to make amendments. The command ensures proper versioning and updates all cross-references.

## Key Files

| File | Purpose |
|------|---------|
| `.specify/memory/constitution.md` | The full constitution (authoritative) |
| `.specify/memory/master-spec.md` | Business capabilities catalog — updated via `/sp.sync-master-spec` |
| `.cursor/rules/active-rules/*.mdc` | Detailed coding rules that implement constitution principles |
| `.coderabbit.yaml` | CodeRabbit configuration with path-specific review instructions |
| `.cursor/rules/roam.mdc` | Roam codebase navigation rule |
| `design-inputs/` | OpenAPI contracts and database schemas referenced by the constitution |
| `.specify/templates/` | Templates for SDD artifacts (spec, plan, tasks, etc.) |
