---
feature: orderservice-grpc
jira: FP-37
epic: FP-27
prd: PRD-02-01
brd: BRD-02
status: approved
---

# Orderservice gRPC Server

**Input**: `/sp.pdlc --jira FP-37`
**Jira**: FP-37 — Create orderservice gRPC server with PostgreSQL order store
**PRD**: PRD-02-01: Order History
**BRD**: BRD-02: Order Management
**Depends on**: FP-36 (OrderService proto contract)

## Summary

Create the `orderservice` Go microservice following constitution patterns: gRPC server on port 5250, PostgreSQL persistence, health checks, OpenCensus tracing, structured logging. Implements CreateOrder, ListOrders, GetOrder, UpdateOrderStatus handlers with full business logic.

## Functional Requirements

| ID | Requirement |
|----|------------|
| FR-1 | gRPC server on port 5250 with OpenCensus stats handler |
| FR-2 | PostgreSQL connection with pool settings (25 open, 5 idle, 5min lifetime) |
| FR-3 | Auto-migration: orders table, order_items table, status_history table |
| FR-4 | CreateOrder: persist order with all fields from checkout, return Order with CONFIRMED status |
| FR-5 | ListOrders: return paginated orders by user_id, newest first, cursor-based |
| FR-6 | GetOrder: return order by order_id, validate user_id ownership (NOT_FOUND for wrong user) |
| FR-7 | UpdateOrderStatus: validate forward-only transitions, append to status_history |
| FR-8 | gRPC health check endpoint |
| FR-9 | Structured JSON logging via logrus |
| FR-10 | Dockerfile multi-stage build with grpc_health_probe |
| FR-11 | K8s manifest: Deployment (CPU 200m-500m, memory 128Mi-256Mi) + Service + PostgreSQL |
| FR-12 | skaffold.yaml updated with orderservice build artifact |

## Success Criteria

| SC | Criterion |
|----|-----------|
| SC-1 | `go build ./...` compiles without errors |
| SC-2 | `go vet ./...` passes |
| SC-3 | Docker image builds successfully |
| SC-4 | Go version in go.mod matches Dockerfile golang base image |
| SC-5 | gRPC health probe configured with TARGETARCH (not hardcoded amd64) |
