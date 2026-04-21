---
feature: order-history-list
jira: FP-39
prd: PRD-02-01
brd: BRD-02
status: implemented
---

# Order history list (frontend)

**Jira:** FP-39

## Summary

Authenticated buyers open **`GET /orders`**. The frontend calls **`OrderService/ListOrders`** with **`user_id`**, **`page_size: 20`**, and optional **`page_token`** from **`?cursor=`**. The response includes **`total_count`** for copy such as **“Showing X–Y of Z orders”**. Totals are converted to the buyer’s display currency via currencyservice. UI follows **`specs/order-history/design.md`** (Figma tokens): **`orders.css`** (`.ob-status-badge--*`, teal links/CTAs), **`orders.html`**, **`header.html`** (**My Orders** + **`nav_orders_active`**). Order detail (**`GET /orders/{id}`**, timeline, enrichment) is specified in **`specs/order-detail-fp40/spec.md`** (FP-40).

## Verification

- Log in → **My Orders** → expect list or empty state.
- **`Load more`** when **`next_page_token`** is returned (URL **`/orders?cursor=...`**).
- Log out → **`/orders`** redirects to login with return URL.
