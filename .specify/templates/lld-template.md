# Low-Level Design (LLD): {{FEATURE_NAME}}

> **Purpose**: Implementation-facing design — modules, interfaces, key types, and behavior.  
> **Audience**: Engineers implementing and reviewing the change.  
> **Pairing**: Must align with `hld.md` and trace to `spec.md` / `plan.md`.

- **Status:** Draft | Review | Approved
- **Date:** {{DATE_ISO}}
- **Spec:** [spec.md](./spec.md)
- **Plan:** [plan.md](./plan.md)
- **HLD:** [hld.md](./hld.md)

## 1. Component and module map

| HLD component / boundary | Repo location (packages, services, dirs) | Notes |
|--------------------------|--------------------------------------------|-------|
|                          |                                            |       |

## 2. Interfaces

### APIs (sync)

- **Endpoint / RPC** | **Purpose** | **Contract** (link to OpenAPI/proto/file)

### Events / async

- **Topic / queue / channel** | **Producer** | **Consumer** | **Payload summary**

## 3. Key types and responsibilities

- **Core types / services** (language-appropriate names): responsibility in one sentence each.
- **Dependencies** between them (direction only).

## 4. Data

- **Entities** (link `data-model.md` if present).
- **Persistence** (tables, indexes, migrations — references only).
- **Caching / idempotency** where applicable.

## 5. Critical sequences

Pick **1–3** flows that must be correct. For each:

1. Preconditions
2. Steps (caller → callee → store)
3. Failure modes and expected behavior

```mermaid
sequenceDiagram
  participant A as Client
  participant B as Service
  A->>B: Example
```

<!-- Optional; use only when it clarifies ordering. -->

## 6. Errors, validation, and observability

- **Error model** (codes, mapping to HTTP/gRPC where relevant).
- **Logging / metrics / traces** (what to emit at boundaries).

## 7. Testing focus

- **Unit**: critical pure logic.
- **Integration**: contracts, DB, external mocks.
- **E2E / smoke**: user-visible paths (if any).

## 8. Deviations and follow-ups

- **Deviations from HLD** (with rationale).
- **Tech debt / follow-up tasks** (link `tasks.md` IDs if applicable).

## 9. References

- `plan.md`, `data-model.md`, `contracts/`, code paths cited above.
