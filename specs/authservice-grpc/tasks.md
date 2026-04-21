# Tasks: AuthService gRPC Server

## Implementation Order

- [ ] T1: Create src/authservice/go.mod with dependencies
- [ ] T2: Create src/authservice/main.go — gRPC server, DB, health, tracing
- [ ] T3: Create src/authservice/handler.go — Register, Login, GetUser
- [ ] T4: Create src/authservice/Dockerfile — multi-stage build
- [ ] T5: Create kubernetes-manifests/authservice.yaml — Deployment + Service + PostgreSQL
- [ ] T6: Update skaffold.yaml — add authservice artifact
