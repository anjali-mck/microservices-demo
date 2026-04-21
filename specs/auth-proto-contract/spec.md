---
feature: auth-proto-contract
jira: FP-28
epic: FP-26
prd: PRD-03-01
brd: BRD-03
status: approved
---

# Auth Proto Contract

**Input**: `/sp.pdlc --jira FP-28`
**Jira**: FP-28 — Add AuthService to pb/demo.proto with Register, Login, GetUser RPCs
**PRD**: PRD-03-01: User Authentication
**BRD**: BRD-03: Identity & Authentication

## Summary

Define the gRPC `AuthService` contract in `pb/demo.proto` with `Register`, `Login`, and `GetUser` RPCs. This is the foundational proto contract for the Identity & Authentication epic. No service implementation — only the contract and generated stubs.

## User Stories

1. As the **authservice developer**, I need a gRPC AuthService definition so I can implement user registration, login, and user lookup handlers (FP-29).
2. As the **frontend developer**, I need generated AuthService client stubs so I can call Register/Login/GetUser from the frontend (FP-30, FP-31).
3. As a **platform architect**, I need reserved proto field gaps so V2 features (password, OAuth, MFA) can be added without breaking backward compatibility.

## Functional Requirements

| ID | Requirement |
|----|------------|
| FR-1 | `AuthService` defined in `pb/demo.proto` with `Register`, `Login`, `GetUser` RPCs |
| FR-2 | `RegisterRequest` accepts `username`; `RegisterResponse` returns `user_id` + `username` |
| FR-3 | `LoginRequest` accepts `username`; `LoginResponse` returns `user_id` + `username` |
| FR-4 | `GetUserRequest` accepts `user_id`; `GetUserResponse` returns `user_id` + `username` + `created_at` |
| FR-5 | Response messages reserve field numbers 4-10 for V2 fields (auth_method, email, etc.) |
| FR-6 | Generated Go stubs (`demo.pb.go`) created for `src/authservice/genproto/` |
| FR-7 | Existing Go service stubs regenerated: frontend, checkoutservice, productcatalogservice, shippingservice |
| FR-8 | Proto changes are backward-compatible (additive only — new service, no existing message changes) |

## Success Criteria

| SC | Criterion |
|----|-----------|
| SC-1 | `protoc` compiles `pb/demo.proto` without errors |
| SC-2 | Generated `demo.pb.go` contains `AuthServiceClient` and `AuthServiceServer` interfaces |
| SC-3 | Generated code includes `Register`, `Login`, `GetUser` method signatures |
| SC-4 | Existing services compile without changes after regeneration |
| SC-5 | No existing proto messages are modified |

## Scope

**In scope**: Proto definition, message types, field reservations, Go stub generation.
**Out of scope**: authservice implementation (FP-29), frontend integration (FP-30/31), K8s manifests, Dockerfile, database schema.

## Dependencies

| Dependency | Direction |
|-----------|-----------|
| PRD-03-01 (User Authentication) | Upstream — defines the RPC contract requirements |
| FP-29 (authservice implementation) | Downstream — depends on this proto contract |
| FP-30/31 (frontend login/register) | Downstream — depends on generated client stubs |
