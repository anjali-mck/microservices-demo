# Plan: Order Proto Contract

## Architecture

This story adds the `OrderService` gRPC contract to the shared proto file. No runtime service is created — only the contract definition and generated client/server stubs.

```
pb/demo.proto (source of truth)
    │
    ├── protoc ──> src/orderservice/genproto/demo.pb.go         (NEW — server stubs)
    ├── protoc ──> src/frontend/genproto/demo.pb.go             (REGEN — client stubs)
    ├── protoc ──> src/checkoutservice/genproto/demo.pb.go      (REGEN — client stubs)
    ├── protoc ──> src/productcatalogservice/genproto/demo.pb.go (REGEN)
    └── protoc ──> src/shippingservice/genproto/demo.pb.go      (REGEN)
```

## Design Decisions

1. **Dedicated `OrderItem` for orders** — The existing `OrderItem` message (line 203) bundles a `CartItem` + `cost`. For the order domain, we need a richer item representation. We'll define order-domain messages separately (prefixed as needed) to avoid modifying the existing `OrderItem` used by `EmailService` / `OrderResult`. We'll name the new one `OrderItemDetail` to avoid collision with the existing `OrderItem`.
2. **Reuse existing `Money` and `Address` types** — These are already well-defined in the proto; no need to duplicate.
3. **`int64` for timestamps** — Consistent with the `AuthService` pattern (GetUserResponse.created_at). Avoids adding `google.protobuf.Timestamp` import.
4. **`OrderStatus` enum** — Provides type-safe status values; matches the 7 statuses defined in PRD-02-01 section 4.
5. **Cursor-based pagination** — `page_token` / `next_page_token` string fields for forward-only pagination, as specified in PRD-02-01.
6. **Reuse `OrderResult` in `CreateOrderRequest`** — The checkoutservice already constructs an `OrderResult` during PlaceOrder. The `CreateOrderRequest` wraps this to avoid duplicating all fields.
7. **Port 5250** for orderservice — No conflict with existing services (authservice: 5150, frontend: 8080, etc.).

## Proto Contract

```protobuf
service OrderService {
    rpc CreateOrder(CreateOrderRequest) returns (Order) {}
    rpc ListOrders(ListOrdersRequest) returns (ListOrdersResponse) {}
    rpc GetOrder(GetOrderRequest) returns (Order) {}
    rpc UpdateOrderStatus(UpdateOrderStatusRequest) returns (Order) {}
}
```

New message types: `Order`, `OrderItemDetail`, `OrderStatus` (enum), `StatusChange`, `CreateOrderRequest`, `CreateOrderResponse` (not needed — returns `Order`), `ListOrdersRequest`, `ListOrdersResponse`, `GetOrderRequest`, `UpdateOrderStatusRequest`.

## Risks

- **protoc version drift**: Generated code depends on the installed protoc version. Existing genproto.sh scripts use the legacy `plugins=grpc` mode. We follow the same approach for consistency.
- **Existing OrderItem naming**: The proto already has an `OrderItem` message (for email/checkout). Our order-domain item type uses `OrderItemDetail` to avoid collision.
- **No compilation test in CI**: The repo has no proto lint or compile step in CI. Manual verification required.
