---

description: "Task list template for feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`
**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: The examples below include test tasks. Tests are OPTIONAL - only include them if explicitly requested in the feature specification.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

This is a **single NestJS package**. All source lives under `src/` at the repository root.
Test files are co-located with the source they test (NestJS convention: `*.spec.ts`).

- **Notification adapter code**: `src/adapters/{provider}/channels/{channel}/` or `src/adapters/{provider}/webhooks/{event-type}/`
  - ⚠️ **Adapters contain**: DTOs, enums, controllers, services ONLY
  - ⚠️ **Adapter services implement port interfaces** from `src/notifications/ports/`
  - ❌ **No entities or repositories inside `src/adapters/`** — adapter code MUST NOT interact with the database directly
- **Port interfaces**: `src/notifications/ports/` — provider-agnostic channel contracts (SmsSenderPort, etc.)
- **Notification domain code**: `src/notifications/` — owns all entities, repositories, and port interfaces
- **Shared infrastructure**: `src/config/`, `src/database/`, `src/common/`
- **Migrations**: `src/database/migrations/{NNN}-{Description}.ts`
- **Design inputs**:
  - Adapter channel contracts: `design-inputs/adapters/{provider}/channels/`
  - Adapter webhook contracts: `design-inputs/adapters/{provider}/webhooks/`
  - Notification domain contracts: `design-inputs/notifications/`
  - Database schema: `design-inputs/database-schema-design/`
- **Specs**: `specs/{###-feature-name}/`

**File naming conventions**:
- Port interfaces: `{channel}-sender.port.ts` → e.g., `sms-sender.port.ts` (lives in `src/notifications/ports/`)
- Adapter channel services: `{provider}-{channel}-sender.ts` → e.g., `twilio-sms-sender.ts` (implements port)
- API Clients: `{provider}-api.client.ts` → e.g., `twilio-api.client.ts`
- Channel modules: `{channel}-channel.module.ts` → e.g., `sms-channel.module.ts`
- Entities: `{entity}.entity.ts` → e.g., `notification.entity.ts` (lives in `src/notifications/entities/`)
- Repositories: `{entity}.repository.ts` → e.g., `notification.repository.ts` (lives in `src/notifications/repositories/`)
- Services: `{entity}.service.ts` → e.g., `notifications.service.ts`
- Controllers: `{entity}.controller.ts` → e.g., `notifications.controller.ts`
- Request DTOs: `send-{channel}.dto.ts`, `create-{entity}.dto.ts`
- Response DTOs: `{entity}.response.dto.ts`
- Enums: `{context}.enum.ts` → e.g., `notification-channel.enum.ts`, `notification-status.enum.ts`
- Specs: `{source-file}.spec.ts` (co-located with source)

<!-- 
  ============================================================================
  IMPORTANT: The tasks below are SAMPLE TASKS for illustration purposes only.
  
  The /sp.tasks command MUST replace these with actual tasks based on:
  - User stories from spec.md (with their priorities P1, P2, P3...)
  - Feature requirements from plan.md
  - Entities from data-model.md
  - Endpoints from contracts/
  
  Tasks MUST be organized by user story so each story can be:
  - Implemented independently
  - Tested independently
  - Delivered as an MVP increment
  
  DO NOT keep these sample tasks in the generated tasks.md file.
  ============================================================================
-->

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic structure for this feature

- [ ] T001 Create/verify folder structure per implementation plan (src/adapters/{provider}/ or src/notifications/)
- [ ] T002 [P] Add new environment variables to `.env.example` and `README.md` (if required by this feature)
- [ ] T003 [P] Update OpenAPI contract (Contract-First gate — MUST precede controller work):
  - Channel contracts → `design-inputs/adapters/{provider}/channels/{provider}-{channel}.yaml`
  - Webhook contracts → `design-inputs/adapters/{provider}/webhooks/{provider}-webhooks.yaml`
  - Notification domain → `design-inputs/notifications/notification-management.yaml`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**⚠️ CRITICAL**: No user story work can begin until this phase is complete

Examples of foundational tasks (adjust based on your feature):

- [ ] T004 Create TypeORM migration in `src/database/migrations/{NNN}-{Description}.ts` (Schema-First gate)
- [ ] T005 [P] Create TypeORM entity in `src/{feature}/entities/{entity}.entity.ts`
- [ ] T006 [P] Create enum(s) in `src/{feature}/enums/{context}.enum.ts`
- [ ] T007 Create custom repository in `src/{feature}/repositories/{entity}.repository.ts` (DataSource injection pattern)
- [ ] T008 [P] Create Request DTO(s) in `src/{feature}/dto/request/{dto}.dto.ts` with class-validator decorators
- [ ] T009 [P] Create Response DTO(s) in `src/{feature}/dto/response/{entity}.response.dto.ts` with @Expose

**Checkpoint**: Foundation ready — user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - [Title] (Priority: P1) 🎯 MVP

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 1 — TDD Red Phase ⚠️

> **NOTE: Write these tests FIRST and ensure they FAIL before writing any implementation code (TDD Red-Green-Refactor)**

- [ ] T010 [P] [US1] Write failing unit test for [Service] in `src/{feature}/services/{service}.service.spec.ts`
- [ ] T011 [P] [US1] Write failing unit test for [Controller] in `src/{feature}/controllers/{controller}.controller.spec.ts`

### Implementation for User Story 1 — TDD Green + Refactor

- [ ] T012 [US1] Implement [Service] business logic in `src/{feature}/services/{service}.service.ts` (make T010 pass)
- [ ] T013 [US1] Refactor [Service] — remove duplication, apply SOLID, keep tests green
- [ ] T014 [US1] Implement [Controller] endpoint in `src/{feature}/controllers/{controller}.controller.ts` (make T011 pass)
- [ ] T015 [US1] Add OpenAPI decorators (`@ApiOperation`, `@ApiResponse`) to controller
- [ ] T016 [US1] Register service and repository in `src/{feature}/{feature}.module.ts`
- [ ] T017 [US1] Add NestJS Logger to service (log all key operations and errors)

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - [Title] (Priority: P2)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 2 — TDD Red Phase ⚠️

- [ ] T018 [P] [US2] Write failing unit test for [Service] in `src/{feature}/services/{service}.service.spec.ts`
- [ ] T019 [P] [US2] Write failing unit test for [Controller] in `src/{feature}/controllers/{controller}.controller.spec.ts`

### Implementation for User Story 2 — TDD Green + Refactor

- [ ] T020 [US2] Implement [Service] in `src/{feature}/services/{service}.service.ts` (make T018 pass)
- [ ] T021 [US2] Refactor [Service] — keep tests green
- [ ] T022 [US2] Implement [Controller] endpoint in `src/{feature}/controllers/{controller}.controller.ts` (make T019 pass)
- [ ] T023 [US2] Integrate with User Story 1 components if needed (no breaking changes to existing tests)

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - [Title] (Priority: P3)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 3 — TDD Red Phase ⚠️

- [ ] T024 [P] [US3] Write failing unit test for [Service] in `src/{feature}/services/{service}.service.spec.ts`
- [ ] T025 [P] [US3] Write failing unit test for [Controller] in `src/{feature}/controllers/{controller}.controller.spec.ts`

### Implementation for User Story 3 — TDD Green + Refactor

- [ ] T026 [US3] Implement [Service] in `src/{feature}/services/{service}.service.ts` (make T024 pass)
- [ ] T027 [US3] Implement [Controller] in `src/{feature}/controllers/{controller}.controller.ts` (make T025 pass)
- [ ] T028 [US3] Integrate with previous user story components

**Checkpoint**: All user stories should now be independently functional

---

[Add more user story phases as needed, following the same pattern]

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] TXXX [P] Update `README.md` and `.env.example` with any new configuration
- [ ] TXXX [P] Update design-inputs contracts if any API shape changed during implementation:
  - Adapter channels → `design-inputs/adapters/{provider}/channels/`
  - Adapter webhooks → `design-inputs/adapters/{provider}/webhooks/`
  - Notification domain → `design-inputs/notifications/`
- [ ] TXXX Run `npm test -- --coverage` and verify ≥ 80% coverage gate passes
- [ ] TXXX Run `npm audit` — resolve any high/critical vulnerabilities before merge
- [ ] TXXX Add OpenAPI `@ApiOperation` + `@ApiResponse` decorators to all new controllers (if missing)
- [ ] TXXX Performance: verify new DB queries use indexes; no N+1 query patterns
- [ ] TXXX Run quickstart.md validation (smoke test via Swagger UI at `/api-docs`)

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
  - User stories can then proceed in parallel (if staffed)
  - Or sequentially in priority order (P1 → P2 → P3)
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2) - No dependencies on other stories
- **User Story 2 (P2)**: Can start after Foundational (Phase 2) - May integrate with US1 but should be independently testable
- **User Story 3 (P3)**: Can start after Foundational (Phase 2) - May integrate with US1/US2 but should be independently testable

### Within Each User Story

- **TDD**: Failing test MUST be written first (Red phase) — then implement (Green phase) — then refactor
- Entity/DTO before repository
- Repository before service
- Service before controller
- Core implementation before integration
- Story complete (all tests green, coverage ≥ 80%) before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel (within Phase 2)
- Once Foundational phase completes, all user stories can start in parallel (if team capacity allows)
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Parallel Example: User Story 1

```bash
# TDD Red Phase — write failing tests in parallel:
Task: "Write failing unit test for [Service] in src/{feature}/services/{service}.service.spec.ts"
Task: "Write failing unit test for [Controller] in src/{feature}/controllers/{controller}.controller.spec.ts"

# Foundational entities and DTOs in parallel:
Task: "Create [Entity1] in src/{feature}/entities/{entity1}.entity.ts"
Task: "Create [Entity2] in src/{feature}/entities/{entity2}.entity.ts"
Task: "Create Request DTO in src/{feature}/dto/request/{dto}.dto.ts"
Task: "Create Response DTO in src/{feature}/dto/response/{entity}.response.dto.ts"
```

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational (CRITICAL - blocks all stories)
3. Complete Phase 3: User Story 1
4. **STOP and VALIDATE**: Test User Story 1 independently
5. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational → Foundation ready
2. Add User Story 1 → Test independently → Deploy/Demo (MVP!)
3. Add User Story 2 → Test independently → Deploy/Demo
4. Add User Story 3 → Test independently → Deploy/Demo
5. Each story adds value without breaking previous stories

### Parallel Team Strategy

With multiple developers:

1. Team completes Setup + Foundational together
2. Once Foundational is done:
   - Developer A: User Story 1
   - Developer B: User Story 2
   - Developer C: User Story 3
3. Stories complete and integrate independently

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid: vague tasks, same file conflicts, cross-story dependencies that break independence
