# High-Level Design (HLD): {{FEATURE_NAME}}

> **Purpose**: System-wide view — boundaries, major components, integrations, and cross-cutting concerns.  
> **Audience**: Tech leads, reviewers, adjacent teams.  
> **Pairing**: See `lld.md` in this folder for module-level detail.

- **Status:** Draft | Review | Approved
- **Date:** {{DATE_ISO}}
- **Spec:** [spec.md](./spec.md)
- **Plan:** [plan.md](./plan.md)

## 1. Context and goals

- **Problem statement** (1–3 sentences; link spec).
- **In scope / out of scope** (bullets; align with spec).

## 2. System context

- **Actors** (users, systems, schedulers).
- **External dependencies** (APIs, queues, identity, data stores owned elsewhere).

```mermaid
flowchart LR
  subgraph External
    A[Actor or system]
  end
  subgraph This feature
    B[Major boundary]
  end
  A --> B
```

<!-- Replace nodes/edges with real names; omit diagram if not useful. -->

## 3. Logical architecture

- **Major subsystems or services** and **responsibility** of each (one line each).
- **Trust / network zones** if relevant (public, internal, DMZ).

## 4. Data and control flows

- **Primary flows** (e.g. request path, event pipeline): name + short description.
- **Critical paths** for reliability or security (highlight only).

## 5. Cross-cutting concerns (summary)

| Area        | Approach (high level) |
|------------|------------------------|
| Security   |                        |
| Observability |                     |
| Resilience |                        |
| Compliance / privacy |              |

## 6. Non-functional requirements mapping

- Map **NFRs from spec/plan** to **architectural mechanisms** (not implementation detail).

## 7. Open questions and assumptions

- **Assumptions** (explicit).
- **Open questions** (owner, if known).

## 8. References

- plan.md, research.md, contracts/, ADRs, related ADRs in `docs/adr/` (if any).
