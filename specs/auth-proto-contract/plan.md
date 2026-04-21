# Plan: Auth Proto Contract

## Architecture

This story adds the `AuthService` gRPC contract to the shared proto file. No runtime service is created — only the contract definition and generated client/server stubs.

```
pb/demo.proto (source of truth)
    │
    ├── protoc ──> src/authservice/genproto/demo.pb.go      (NEW — server stubs)
    ├── protoc ──> src/frontend/genproto/demo.pb.go          (REGEN — client stubs)
    ├── protoc ──> src/checkoutservice/genproto/demo.pb.go   (REGEN)
    ├── protoc ──> src/productcatalogservice/genproto/demo.pb.go (REGEN)
    └── protoc ──> src/shippingservice/genproto/demo.pb.go   (REGEN)
```

## Design Decisions

1. **Flat request/response messages** — consistent with existing proto patterns (no shared User type).
2. **Comment-based field gaps** — skip field numbers for V2 extensibility (matches PlaceOrderRequest pattern).
3. **`int64` for timestamps** — avoids adding `google.protobuf.Timestamp` import; stays consistent with codebase.
4. **Port 5150** for authservice — no conflict with existing services.

## Proto Contract

```protobuf
service AuthService {
    rpc Register(RegisterRequest) returns (RegisterResponse) {}
    rpc Login(LoginRequest) returns (LoginResponse) {}
    rpc GetUser(GetUserRequest) returns (GetUserResponse) {}
}
```

Six messages: `RegisterRequest`, `RegisterResponse`, `LoginRequest`, `LoginResponse`, `GetUserRequest`, `GetUserResponse`.

## Risks

- **protoc version drift**: Generated code depends on the installed protoc version. Existing genproto.sh scripts use the legacy `plugins=grpc` mode. We follow the same approach for consistency.
- **No compilation test in CI**: The repo has no proto lint or compile step in CI. Manual verification required.
