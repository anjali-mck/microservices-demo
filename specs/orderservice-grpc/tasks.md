# Tasks: Orderservice gRPC Server

## Implementation Order

- [x] T1: Create go.mod and main.go (gRPC server, DB, health, tracing)
- [x] T2: Create handler.go with all 4 RPC handlers
- [x] T3: Create Dockerfile (multi-stage, grpc_health_probe with TARGETARCH)
- [x] T4: Create kubernetes-manifests/orderservice.yaml (Deployment + Service + PostgreSQL)
- [x] T5: Update skaffold.yaml with orderservice build artifact
- [x] T6: Build verification (go build OK, go vet OK, Go version alignment 1.25 OK)
