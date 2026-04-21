# Implementation Plan: [FEATURE]

**Branch**: `[###-feature-name]` | **Date**: [DATE] | **Spec**: [link]
**Input**: Feature specification from `/specs/[###-feature-name]/spec.md`

**Note**: This template is filled in by the `/sp.plan` command. See `.specify/templates/commands/plan.md` for the execution workflow.

## Summary

[Extract from feature spec: primary requirement + technical approach from research]

## Technical Context

**Language/Version**: TypeScript 5.x — Node.js 24.x  
**Framework**: NestJS 10.x  
**Primary Dependencies**: TypeORM 0.3.x, class-validator, class-transformer, @nestjs/swagger, @nestjs/axios  
**Storage**: PostgreSQL 17 — schema: `notification`  
**Testing**: Jest + @nestjs/testing (80% minimum coverage enforced)  
**Target Platform**: Linux server (containerized via Docker)  
**Project Type**: Single NestJS package — `src/` at repository root  
**Performance Goals**: p95 < 200ms for GET endpoints; p95 < 500ms for notification dispatch POST endpoints; > 200 SMS dispatches/second  
**Constraints**: < 512MB memory per instance; DB connection pool utilization < 80%  
**Scale/Scope**: [feature-specific — e.g., expected SMS volume, concurrent notification count]

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

**Before implementation — verify ALL of the following:**

- [ ] **I. Contract-First**: OpenAPI specification exists in `design-inputs/` BEFORE any controller code is written — adapter channel contracts at `design-inputs/adapters/{provider}/channels/`, webhook contracts at `design-inputs/adapters/{provider}/webhooks/`, notification domain contracts at `design-inputs/notifications/`
- [ ] **II. Schema-First**: Any DB schema changes are documented in `design-inputs/database-schema-design/notification-schema.sql` BEFORE entity implementation; new tables require a TypeORM migration file; migrations MUST be GCP Cloud SQL safe (no `CREATE SCHEMA`, no `CREATE EXTENSION`, no SSL in `datasource.ts`, schema name from `DB_SCHEMA` env var)
- [ ] **III. Configuration-First**: All new environment variables are added to `.env.example` and `README.md`; secrets are NEVER hardcoded; provider-specific config (API keys, sender IDs) via env vars
- [ ] **IV. Hexagonal MVC Architecture**: Controller → Service → Port → Adapter → Repository → Entity layer boundaries are respected; services call port interfaces, NEVER provider-specific services directly; provider selection via mandatory `X-Provider` header
- [ ] **V. Exception Handling**: Global Exception Filter used; no try-catch blocks in controllers; services throw appropriate NestJS HTTP exceptions
- [ ] **VI. TDD**: Tests are written BEFORE production code — Red (failing test) → Green (minimal code) → Refactor cycle is followed for every method
- [ ] **VII. DTO Pattern**: Request DTOs validated with class-validator; Response DTOs use class-transformer `@Expose`; entities are NEVER returned directly from controllers
- [ ] **VIII. Performance**: Database indexes added for all new queryable columns (recipient_id, channel, status, idempotency_key); notification dispatch endpoints respond in < 500ms p95
- [ ] **IX. Active Rules**: `.cursor/rules/active-rules/*.mdc` consulted for applicable NestJS patterns before implementation
- [ ] **X. Logging**: NestJS Logger (`new Logger(ClassName.name)`) injected in all services; no `console.log()`; phone numbers, API keys, SMS content, and provider secrets are NEVER logged
- [ ] **XI. Adapter Security** *(if feature includes provider integration)*: Outbound API calls use proper authentication; webhook signature validation implemented (if provider sends callbacks)
- [ ] **XII. JWT Authentication** *(if feature exposes notification API endpoints)*: `@UseGuards(JwtAuthGuard)` applied at controller class level; `@AuthUserId()` used to extract caller identity; health/info endpoints remain unprotected; webhook endpoints use provider signature validation (NOT JWT); no `jwt.verify()` — only `jwt.decode()`
- [ ] **XIII. Idempotency** *(if feature includes dispatch)*: Dispatch deduplicates by `(idempotencyKey, channel)`; first request → 201, duplicate → 200 with original result; unique composite index on `(idempotency_key, channel)`
- [ ] **XIV. Async-Ready & DLQ**: Transient failures retry with exponential backoff; permanent failures go to DLQ with failure reason; designed for future async migration
- [ ] **XV. Audit Trail**: Every dispatch creates an immutable audit record; `externalMessageId` mapping table links provider receipts to internal notifications; PII sanitized before persistence
- [ ] **XVI. Roam Navigation**: `roam_prepare_change` (MCP) or `roam preflight` (CLI) run before modifying any symbol; `roam_context` (MCP) or `roam context` (CLI) used to discover files; `roam_diff` (MCP) or `roam diff` (CLI) run after changes; `roam_review_change` (MCP) or `roam pr-risk` (CLI) run before PR; `roam_health` (MCP) or `roam health` (CLI) score ≥ 70/100; MCP preferred over CLI; both preferred over Glob/Grep/Read
- [ ] **XVII. CodeRabbit Review**: `/sp.review` run after `/sp.implement` and before `/sp.git.commit_pr`; CodeRabbit CLI (`cr review --prompt-only -t uncommitted`) used for AI code review; Critical/High findings resolved before commit; findings injected into tasks.md; max 3 review iterations per changeset; `.coderabbit.yaml` exists with path-specific instructions

**Adapter Pattern** *(if feature involves a notification provider)*:

- [ ] All provider-specific DTOs, controllers, and services live inside `src/adapters/{provider}/`
- [ ] Adapter services implement port interfaces defined in `src/notifications/ports/`
- [ ] No `entities/` or `repositories/` inside `src/adapters/` — adapter code MUST NOT interact with the database directly
- [ ] Entities for adapter-originated data live in `src/notifications/entities/`; adapter services call domain services for persistence
- [ ] No provider-specific types are imported directly from the notification domain layer (`src/notifications/`)
- [ ] OpenAPI channel contract exists at `design-inputs/adapters/{provider}/channels/{provider}-{channel}.yaml` for outbound API calls
- [ ] OpenAPI webhook contract exists at `design-inputs/adapters/{provider}/webhooks/{provider}-webhooks.yaml` when inbound callbacks are supported
- [ ] Adapter module registered with port binding in `notifications.module.ts`
- [ ] Delivery receipts: adapter parses/normalizes, domain handles status update

## Project Structure

### Documentation (this feature)

```text
specs/[###-feature]/
├── plan.md              # This file (/sp.plan command output)
├── research.md          # Phase 0 output (/sp.plan command)
├── data-model.md        # Phase 1 output (/sp.plan command)
├── quickstart.md        # Phase 1 output (/sp.plan command)
├── contracts/           # Phase 1 output (/sp.plan command)
└── tasks.md             # Phase 2 output (/sp.tasks command - NOT created by /sp.plan)
```

### Source Code (repository root)

<!--
  ACTION REQUIRED: Replace the placeholder tree below with the CONCRETE paths
  for this feature. Show only the files/folders this feature will create or modify.
  Delete sections that are not relevant to this feature.
-->

```text
# service-notification — single NestJS package
# All source under src/. No monorepo, no secondary packages.

src/
├── adapters/
│   └── {provider}/                      # Notification provider adapter
│       ├── channels/
│       │   └── sms/                     # SMS channel (implements SmsSenderPort)
│       │       ├── dto/
│       │       │   ├── request/
│       │       │   └── response/
│       │       ├── services/            # {Provider}SmsSender + {Provider}ApiClient
│       │       └── sms-channel.module.ts
│       │       # NO entities/ or repositories/ — adapter code does NOT touch the DB
│       ├── webhooks/
│       │   └── delivery-receipts/       # Parse + normalize raw webhook only
│       │       ├── dto/
│       │       │   ├── request/
│       │       │   └── response/
│       │       ├── controllers/
│       │       ├── services/
│       │       └── delivery-receipts-webhook.module.ts
│       └── {provider}.module.ts
│
├── notifications/                        # Core notification domain (provider-agnostic)
│   ├── dto/
│   │   ├── request/
│   │   └── response/
│   ├── entities/                        # Notification, ExternalMessageMap, DeadLetterEntry,
│   │                                    #   AuditRecord
│   ├── enums/
│   ├── ports/                           # SmsSenderPort, WhatsAppSenderPort, EmailSenderPort
│   ├── repositories/
│   ├── notifications.controller.ts
│   ├── notifications.service.ts
│   └── notifications.module.ts
│
├── config/
│   ├── configuration.ts
│   └── database.config.ts
│
├── database/
│   ├── database.module.ts
│   ├── data-source.ts
│   └── migrations/                      # e.g., 001-CreateNotificationTables.ts
│
└── common/
    ├── guards/                          # JwtAuthGuard (JWT introspection)
    ├── decorators/                      # @AuthUserId() parameter decorator
    ├── filters/                          # Global exception filter
    ├── interceptors/
    ├── health/
    └── utils/                            # JwtExtractorUtil (token decode + claims)

# Test files co-located with source (NestJS convention)
# e.g., src/adapters/{provider}/channels/sms/services/{provider}-sms-sender.spec.ts
#       src/notifications/notifications.service.spec.ts
```

**Structure Decision**: Single NestJS package — all feature code lives under `src/`. Features
using a notification provider go under `src/adapters/{provider}/`; notification domain code goes
under `src/notifications/`. Update the tree above to show only the files this feature will introduce.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

| Violation | Why Needed | Simpler Alternative Rejected Because |
|-----------|------------|-------------------------------------|
| [e.g., 4th project] | [current need] | [why 3 projects insufficient] |
| [e.g., Repository pattern] | [specific problem] | [why direct DB access insufficient] |
