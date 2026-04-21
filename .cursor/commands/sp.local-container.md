---
description: Rebuild and restart local containers for one or more services using Skaffold or Docker
---

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Overview

**This command rebuilds and restarts containers for the specified service(s).**

Modes:
- **No arguments**: Rebuild and redeploy all services via `skaffold run`
- **Service name(s)**: Rebuild only the specified service(s)
- **`frontend-only`**: Use `scripts/run-frontend-local.sh` for fast frontend iteration

**Execution Time**: 1-5 minutes depending on scope

---

## Usage

```
/sp.local-container                         # Full cluster rebuild
/sp.local-container authservice             # Single service
/sp.local-container frontend authservice    # Multiple services
/sp.local-container frontend-only           # Frontend outside cluster
```

---

## Process Flow

### Full Cluster (default)

```bash
skaffold run
kubectl get pods
```

### Single Service Rebuild

1. **Build the image**:
   ```bash
   docker build -t <service>:latest src/<service>/
   ```

2. **Restart the pod** (Skaffold-managed):
   ```bash
   kubectl rollout restart deployment/<service>
   ```

3. **Wait for rollout**:
   ```bash
   kubectl rollout status deployment/<service> --timeout=120s
   ```

4. **Verify health**:
   ```bash
   kubectl get pods -l app=<service>
   ```

### Frontend-Only (fast iteration)

```bash
# Kill existing process on port 8080 if running
lsof -ti:8080 | xargs kill -9 2>/dev/null || true

# Start frontend with port-forwards to cluster backends
bash scripts/run-frontend-local.sh
```

---

## Service Reference

| Service | Port | Build Command | Health Check |
|---------|------|---------------|-------------|
| `frontend` | 8080 (HTTP) | `cd src/frontend && go build ./...` | `curl http://localhost:8080/_healthz` |
| `authservice` | 5150 (gRPC) | `cd src/authservice && go build ./...` | `grpcurl -plaintext localhost:5150 grpc.health.v1.Health/Check` |
| `cartservice` | 7070 (gRPC) | `cd src/cartservice && dotnet build` | via `grpc_health_probe` |
| `productcatalogservice` | 3550 (gRPC) | `cd src/productcatalogservice && go build ./...` | via `grpc_health_probe` |
| `checkoutservice` | 5050 (gRPC) | `cd src/checkoutservice && go build ./...` | via `grpc_health_probe` |
| `currencyservice` | 7000 (gRPC) | `cd src/currencyservice && npm install` | via `grpc_health_probe` |
| `shippingservice` | 50051 (gRPC) | `cd src/shippingservice && go build ./...` | via `grpc_health_probe` |
| `adservice` | 9555 (gRPC) | `cd src/adservice && gradle build` | via `grpc_health_probe` |

---

## Pre-build Checks

Before rebuilding, verify:

```bash
# Go services: compilation + vet
./scripts/go-workspace-verify.sh

# Go version alignment
GO_VER=$(grep '^go ' go.mod | awk '{print $2}' | cut -d. -f1,2)
DOCKER_VER=$(grep 'FROM golang:' Dockerfile | head -1 | sed 's/.*golang:\([0-9]*\.[0-9]*\).*/\1/')
[ "$GO_VER" = "$DOCKER_VER" ] && echo "MATCH" || echo "MISMATCH: fix Dockerfile"
```

---

## Troubleshooting

### Pod Not Starting

```bash
kubectl describe pod -l app=<service>
kubectl logs -l app=<service> --tail=50
```

### Image Build Fails

```bash
# Check Docker build output
docker build --no-cache -t <service>:debug src/<service>/

# Common fixes:
# - Deprecated base image → update FROM tag
# - ARM architecture → ensure TARGETARCH in Dockerfile
# - go.mod version mismatch → align with Dockerfile golang version
```

### Port Already In Use

```bash
lsof -ti:<port> | xargs kill -9
```

### Skaffold Schema Error

```bash
skaffold schema list    # Check supported API versions
skaffold diagnose       # Validate current config
```

---

## Related Commands

- `/sp.implement` — Run implementation tasks
- `/sp.feature-build` — Full feature build lifecycle

---

**Last Updated**: 2026-04-13
