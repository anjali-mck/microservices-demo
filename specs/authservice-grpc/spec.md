---
feature: authservice-grpc
jira: FP-29
epic: FP-26
prd: PRD-03-01
brd: BRD-03
depends-on: FP-28
status: approved
---

# AuthService gRPC Server

**Jira**: FP-29
**PRD**: PRD-03-01: User Authentication
**BRD**: BRD-03: Identity & Authentication

## Summary

Create the `authservice` Go microservice implementing the `AuthService` gRPC contract (FP-28). Provides Register, Login, and GetUser handlers backed by PostgreSQL. Follows constitution patterns: structured logging, OpenCensus tracing, gRPC health checks, multi-stage Docker build, K8s manifests.

## Acceptance Criteria

| AC | Criterion |
|----|-----------|
| AC-1 | `src/authservice/main.go` with gRPC server, DB init, health checks, tracing |
| AC-2 | `src/authservice/handler.go` with Register, Login, GetUser implementations |
| AC-3 | PostgreSQL schema: `users` table with user_id (UUID), username, username_lower (unique), created_at, updated_at, auth_method, password_hash (nullable), email (nullable), is_active |
| AC-4 | Register: validate username (3-32 chars, alphanumeric + underscore), check uniqueness, create user |
| AC-5 | Login: lookup by username_lower, return user or NOT_FOUND |
| AC-6 | GetUser: lookup by user_id, return user or NOT_FOUND |
| AC-7 | Dockerfile with multi-stage build and grpc_health_probe |
| AC-8 | K8s manifest with health probes and resource limits |
| AC-9 | skaffold.yaml updated with authservice artifact |

## Scope

**In scope**: authservice main.go, handler.go, Dockerfile, K8s manifest, skaffold update, DB schema.
**Out of scope**: Frontend integration (FP-30/31), cart migration, auth middleware, login/register UI.
