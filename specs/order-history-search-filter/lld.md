# Low-Level Design (LLD): PRD-09-01 Order history search & status filter

> **Purpose**: Implementation-facing design — modules, interfaces, key types, and behavior.  
> **Audience**: Engineers implementing and reviewing the change.  
> **Pairing:** Align with `hld.md` and trace to the [Confluence PRD](https://mck-playground.atlassian.net/wiki/spaces/FKPOC/pages/531595266).

- **Status:** Draft
- **Date:** 2026-04-21
- **Related PRD (Confluence):** [PRD-09-01](https://mck-playground.atlassian.net/wiki/spaces/FKPOC/pages/531595266)
- **HLD:** [hld.md](./hld.md)

## 1. Component and module map

| HLD component / boundary | Repo location | Notes |
|--------------------------|---------------|-------|
| gRPC contract | `pb/demo.proto` | Add fields to `ListOrdersRequest` (e.g. `query`, `repeated OrderStatus statuses`) or new RPC — see open decision. |
| Generated stubs | `src/orderservice/genproto/`, `src/frontend/genproto/`, `src/checkoutservice/genproto/` | Regenerate after proto change. |
| ListOrders implementation | `src/orderservice/handler.go` (`ListOrders`) | Today: `user_id` + cursor on `created_at`; extend WHERE clause + COUNT for filters. |
| Persistence | `orders` table (PostgreSQL) | Ensure indexes on `(user_id, created_at DESC)`; add partial/composite indexes for `status` + search as needed. |
| HTTP UI | `src/frontend/handlers.go` (`orderHistoryHandler`), `src/frontend/templates/orders.html`, `src/frontend/static/css/orders.css` | Add search input, status multi-select or chips; pass query params to gRPC. |
| Routing | `src/frontend/main.go` | `/orders` already registered — extend handler only. |

## 2. Interfaces

### APIs (sync)

| Endpoint / RPC | Purpose | Contract |
|----------------|---------|----------|
| `OrderService/ListOrders` | Filtered + paged order list | `pb/demo.proto` — extend `ListOrdersRequest`; response unchanged shape (`orders`, `next_page_token`, `total_count`). |
| `GET /orders` | Buyer order history page | Query params e.g. `cursor`, `q` (search), `status` (repeated or bitmask — align with proto). |

### Events / async

- None required for V1 (PR-5 analytics optional, separate instrumentation).

## 3. Key types and responsibilities

- **`ListOrdersRequest`**: carries **`user_id`**, **`page_size`**, **`page_token`**, plus new optional **query** and **statuses**.
- **`orderService.ListOrders`**: validates tokens; builds parameterized SQL; returns same **`ListOrdersResponse`** shape.
- **`frontendServer.orderHistoryHandler`**: reads session **`user_id`**; maps HTTP query → RPC; renders template with rows + filter state.

## 4. Data

- **Entities:** `orders` rows include **`user_id`**, **`order_id`**, **`status`**, **`created_at`** (see existing `CreateOrder` / `loadOrder` patterns in `handler.go`).
- **Persistence:** Extend `SELECT COUNT(*)` and list `SELECT order_id ...` with **`AND`** predicates: optional **`order_id ILIKE`** or **`=`** per decision; optional **`status = ANY($n)`** for multi-status OR.
- **Paging:** Cursor today is **base64(created_at)** of last row; with filters, cursor must be **stable** for the **filtered** ordered set (same `ORDER BY created_at DESC` on filtered rows).

## 5. Critical sequences

**List with search + filter**

1. Preconditions: `user_id` from auth; `ORDER_SERVICE_ADDR` set.
2. FE: `GET /orders?q=...&status=...&cursor=...` → `ListOrders` with same fields.
3. OS: COUNT + page query with binds; return orders + optional next token.
4. Failure: `InvalidArgument` bad token → redirect `/orders` (existing pattern); `Unavailable` → 503.

```mermaid
sequenceDiagram
  participant U as Browser
  participant FE as frontend
  participant OS as orderservice
  participant DB as Postgres
  U->>FE: GET /orders?q&status
  FE->>OS: ListOrders(user_id, page_token, query, statuses)
  OS->>DB: COUNT + SELECT (filtered)
  DB-->>OS: rows
  OS-->>FE: ListOrdersResponse
  FE-->>U: HTML orders.html
```

## 6. Errors, validation, and observability

- **gRPC:** `INVALID_ARGUMENT` for bad `page_token` / empty `user_id`; align with existing `ListOrders`.
- **Logging:** log `user_id` (internal), filter presence, latency — avoid raw search strings if policy requires redaction.
- **Metrics:** optional counters for filter usage (PR-5).

## 7. Testing focus

- **Unit:** SQL predicate builder / token encode-decode with filters (orderservice).
- **Integration:** ListOrders with DB fixture — user A cannot see user B’s orders; filtered count matches rows; cursor does not skip/repeat.
- **E2E:** Login → /orders → apply search + status → results and clear reset (Playwright/manual per project).

## 8. Deviations and follow-ups

- **Proto decision** pending (extend request vs new RPC) — may adjust package layout.
- **tasks.md** — create when `/sp.tasks` run.

## 9. References

- `src/orderservice/handler.go` — `ListOrders` implementation (lines ~150–229 area).
- `src/frontend/handlers.go` — `orderHistoryHandler`.
- `specs/order-history-list/spec.md` — baseline list behavior.
