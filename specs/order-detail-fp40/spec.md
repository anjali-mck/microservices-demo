---
feature: order-detail-fp40
jira: FP-40
prd: PRD-02-01
brd: BRD-02
status: implemented
---

# Order detail — status timeline & enrichment (FP-40)

## Summary

Authenticated buyers open **`GET /orders/{id}`**. The frontend calls **`OrderService/GetOrder`** with **`order_id`** and **`user_id`**. The detail page shows a **status timeline**, **tracking** (clickable when URL or fallback search link exists), **shipping address**, **payment** (masked method + transaction id), **line items** enriched via **`GetProduct`** (name, image; **NOT_FOUND** → “Product no longer available” + placeholder), **subtotal / shipping / total** with **currencyservice** conversion and optional **order currency** note when display currency differs.

## Verification

- From **My Orders**, open an order → timeline, items with images, summary, payment when present.
- Invalid or other user’s id → **order_not_found** template (404).
- Product removed from catalog → grey placeholder row, unavailable copy.
- **Print order** opens browser print; nav/footer hidden in print CSS.
