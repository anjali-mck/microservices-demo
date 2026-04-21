# Tasks: Order Proto Contract

## Implementation Order

- [x] T1: Add OrderService definition to pb/demo.proto
- [x] T2: Create src/orderservice/ directory and genproto.sh
- [x] T3: Generate Go stubs for orderservice
- [x] T4: Regenerate Go stubs for frontend, checkoutservice, productcatalogservice, shippingservice, authservice
- [x] T5: Fix authservice UnimplementedAuthServiceServer embedding (required by new grpc codegen)
- [x] T6: Verify proto compiles and all Go services build

## Task Details

### T1: Add OrderService to pb/demo.proto
- Append after AuthService block
- Add `OrderStatus` enum with 7 values
- Add `StatusChange` message (status + timestamp + reason)
- Add `OrderItemDetail` message (product_id, quantity, cost)
- Add `Order` message with all PRD-required fields
- Add request/response messages for 4 RPCs
- Add `OrderService` service definition with 4 RPCs
- No changes to existing messages

### T2: Create src/orderservice/ scaffold
- Create `src/orderservice/` directory
- Create `src/orderservice/genproto.sh` matching existing Go service pattern
- Create `src/orderservice/genproto/` directory

### T3: Generate orderservice stubs
- Run genproto.sh in src/orderservice/
- Verify demo.pb.go contains OrderServiceServer and OrderServiceClient

### T4: Regenerate existing service stubs
- Run genproto.sh in: frontend, checkoutservice, productcatalogservice, shippingservice, authservice
- Verify no compilation errors in existing code

### T5: Create orderservice go.mod
- Initialize go.mod for src/orderservice/ with the genproto package
- Ensure the module can be imported

### T6: Verification
- grep for OrderServiceClient in generated code
- grep for CreateOrder, ListOrders, GetOrder, UpdateOrderStatus methods
- Ensure no existing service interfaces changed
- Run `go build ./...` in all affected Go services
