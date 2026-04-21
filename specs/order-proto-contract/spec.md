---
feature: order-proto-contract
jira: FP-36
epic: FP-27
prd: PRD-02-01
brd: BRD-02
status: approved
---

# Order Proto Contract

**Input**: `/sp.pdlc --jira FP-36`
**Jira**: FP-36 — Add OrderService to pb/demo.proto with CreateOrder, ListOrders, GetOrder RPCs
**PRD**: PRD-02-01: Order History
**BRD**: BRD-02: Order Management

## Summary

Define the gRPC `OrderService` contract in `pb/demo.proto` with `CreateOrder`, `ListOrders`, `GetOrder`, and `UpdateOrderStatus` RPCs. This is the foundational proto contract for the Order Management epic. No service implementation — only the contract and generated stubs.

## User Stories

1. As the **orderservice developer**, I need a gRPC OrderService definition so I can implement order CRUD handlers (FP-37).
2. As the **checkoutservice developer**, I need generated OrderService client stubs so I can call CreateOrder after successful checkout (FP-38).
3. As the **frontend developer**, I need generated OrderService client stubs so I can call ListOrders/GetOrder for order history pages (FP-39, FP-40).
4. As a **platform architect**, I need Order, OrderItem, OrderStatus, and StatusChange message types with clear field semantics to ensure consistent order representation across services.

## Functional Requirements

| ID | Requirement |
|----|------------|
| FR-1 | `OrderService` defined in `pb/demo.proto` with `CreateOrder`, `ListOrders`, `GetOrder`, `UpdateOrderStatus` RPCs |
| FR-2 | `Order` message includes: order_id, user_id, email, status, items, shipping_tracking_id, tracking_url, shipping_cost, shipping_address, payment_method, transaction_id, subtotal, total, currency_code, created_at, updated_at, status_history |
| FR-3 | `OrderItem` message (order-specific): product_id, quantity, cost (Money) |
| FR-4 | `OrderStatus` enum: CONFIRMED, PROCESSING, SHIPPED, OUT_FOR_DELIVERY, DELIVERED, CANCELLED, RETURNED |
| FR-5 | `StatusChange` message: status, timestamp, reason |
| FR-6 | `CreateOrderRequest` accepts user_id, order (OrderResult from checkout), email |
| FR-7 | `ListOrdersRequest` supports cursor-based pagination: user_id, page_size, page_token |
| FR-8 | `ListOrdersResponse` returns repeated Order + next_page_token |
| FR-9 | `GetOrderRequest` accepts order_id + user_id (for ownership validation) |
| FR-10 | `UpdateOrderStatusRequest` accepts order_id, status, tracking_url |
| FR-11 | Generated Go stubs created for `src/orderservice/genproto/` (NEW) |
| FR-12 | Existing Go service stubs regenerated: frontend, checkoutservice, productcatalogservice, shippingservice |
| FR-13 | Proto changes are backward-compatible (additive only — new service, no existing message changes) |

## Success Criteria

| SC | Criterion |
|----|-----------|
| SC-1 | `protoc` compiles `pb/demo.proto` without errors |
| SC-2 | Generated `demo.pb.go` contains `OrderServiceClient` and `OrderServiceServer` interfaces |
| SC-3 | Generated code includes `CreateOrder`, `ListOrders`, `GetOrder`, `UpdateOrderStatus` method signatures |
| SC-4 | Existing services compile without changes after regeneration |
| SC-5 | No existing proto messages are modified |

## Scope

**In scope**: Proto definition, message types, enum types, Go stub generation.
**Out of scope**: orderservice implementation (FP-37), checkoutservice integration (FP-38), frontend order pages (FP-39/40), K8s manifests, Dockerfile, database schema.

## Dependencies

| Dependency | Direction |
|-----------|-----------|
| PRD-02-01 (Order History) | Upstream — defines the RPC contract requirements |
| BRD-02 (Order Management) | Upstream — defines domain scope |
| FP-37 (orderservice implementation) | Downstream — depends on this proto contract |
| FP-38 (checkout integration) | Downstream — depends on OrderService client stubs |
| FP-39/40 (frontend order pages) | Downstream — depends on generated client stubs |
