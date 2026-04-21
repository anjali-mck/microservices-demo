# Development Rules — Online Boutique Microservices Demo

This directory contains **development rules** that define patterns, conventions, and best practices
for the Online Boutique cloud-native microservices demo application.

---

## Directory Structure

```
.cursor/rules/
├── README.md (this file)
├── specify-rules.mdc          # SDD process and project tech stack summary
├── spec-driven-development.mdc # Mandatory Spec Kit cycle; overrides minimal-markdown defaults
├── spec-folder-management.mdc # SDD spec folder rules (1 branch = 1 spec folder)
├── roam.mdc                   # Roam MCP navigation rules
├── coderabbit.mdc             # CodeRabbit automated code review rules
└── active-rules/              # Machine-readable rules (.mdc) for AI/Cursor
    ├── tech-stack.mdc         # Polyglot stack reference (Go, C#, Node.js, Python, Java)
    ├── api-design.mdc         # gRPC + Protocol Buffer design patterns
    ├── proto-patterns.mdc     # Proto file conventions and gRPC service patterns
    ├── package-structure.mdc  # Per-service directory and K8s manifest structure
    ├── exception-handling.mdc # gRPC status codes and error handling per language
    ├── unit-testing-patterns.mdc # Per-language testing patterns
    ├── kubernetes-patterns.mdc   # K8s manifest, Skaffold, deployment patterns
    └── observability-patterns.mdc # OpenCensus tracing, logging, health checks
```

---

## Purpose

### active-rules/ (.mdc files)
- **For AI/Cursor**: Machine-readable format referenced automatically during code assistance
- **Format**: Markdown with code examples per language (Go, C#, Node.js, Python, Java)
- **Maintenance**: Updated when patterns evolve or new services are added

### Top-level .mdc files
- **specify-rules.mdc**: SDD workflow reference and active tech stack summary
- **spec-driven-development.mdc**: Non-negotiable Spec Kit phases and `specs/` artifacts; waives generic “avoid markdown” guidance for SDD
- **spec-folder-management.mdc**: Enforces the 1-branch = 1-spec-folder rule
- **roam.mdc**: Roam MCP commands for codebase navigation
- **coderabbit.mdc**: CodeRabbit CLI usage and review rules

---

## Rule Categories

### 1. Technology Stack (`tech-stack.mdc`)
- Service-to-language mapping (all 10 services)
- gRPC + Protocol Buffers as the communication layer
- Kubernetes deployment with Skaffold
- Per-language testing frameworks and dependency management

### 2. API Design (`api-design.mdc`)
- Proto-first contract approach
- gRPC status codes and semantic mapping
- Deadline propagation patterns
- Frontend HTTP-to-gRPC translation

### 3. Proto Patterns (`proto-patterns.mdc`)
- Proto file conventions and naming
- Backward compatibility rules
- Adding new RPC methods step-by-step
- Proto compilation for each language

### 4. Package Structure (`package-structure.mdc`)
- Per-service directory structure by language
- Kubernetes manifest structure
- SDD specs folder layout
- Naming conventions

### 5. Exception Handling (`exception-handling.mdc`)
- gRPC status code semantics and correct usage
- Per-language error handling patterns (Go, Node.js, Python, C#, Java)
- Client-side retry logic
- Frontend HTTP error mapping

### 6. Unit Testing (`unit-testing-patterns.mdc`)
- Per-language testing setup and patterns
- Mocking gRPC clients
- Table-driven tests (Go)
- Coverage goals per service

### 7. Kubernetes Patterns (`kubernetes-patterns.mdc`)
- Canonical Deployment + Service manifest structure
- Resource requests and limits guidance
- Health probe configuration
- Adding a new service checklist

### 8. Observability (`observability-patterns.mdc`)
- OpenCensus setup per language
- Jaeger (local) vs Stackdriver (GCP) exporters
- Structured logging conventions
- Health check protocol implementation

---

## Usage Guidelines

### For Developers

1. **Before implementation**: Check `proto-patterns.mdc` and update `pb/demo.proto` first
2. **During development**: Reference language-specific patterns in the active rules
3. **Before PR**: Verify `kubernetes-patterns.mdc` checklist; run `skaffold run`
4. **Code reviews**: Check gRPC status codes against `exception-handling.mdc`

### For Cursor AI

1. **Code generation**: Active rules are automatically applied via `alwaysApply: true`
2. **Service context**: Always check `tech-stack.mdc` for which language a service uses
3. **API changes**: Always check `api-design.mdc` and `proto-patterns.mdc` first

---

## Quick Reference

### Essential Commands

```bash
# Deploy to local Kubernetes
skaffold dev                              # Continuous rebuild + redeploy

# Access the application
kubectl port-forward svc/frontend 8080:80 # Then open http://localhost:8080

# Run tests per service
cd src/productcatalogservice && go test ./...
cd src/paymentservice && npm test
cd src/recommendationservice && pytest
cd src/adservice && gradle test
```

### Code Quality Checklist

- [ ] Proto definition in `pb/demo.proto` before implementing any new gRPC method
- [ ] Generated stubs (`genproto/`) regenerated and committed
- [ ] Correct gRPC status codes (not INTERNAL for validation errors)
- [ ] Deadline context propagated in all downstream gRPC calls
- [ ] OpenCensus trace interceptors registered
- [ ] No hardcoded service addresses (use environment variables)
- [ ] Unit tests for new gRPC handlers
- [ ] Kubernetes manifest updated if new service added
- [ ] `skaffold run` succeeds locally
- [ ] No PII in logs

---

## Related Documentation

- **Constitution**: `.specify/memory/constitution.md` — authoritative governance
- **Master Spec**: `.specify/memory/master-spec.md` — service capabilities reference
- **SDD Commands**: `.cursor/commands/` — sp.specify, sp.plan, sp.implement, etc.
- **Proto Contracts**: `pb/demo.proto`
- **K8s Manifests**: `kubernetes-manifests/`

---

**Status**: Active
**Version**: 1.0.0
**Last Updated**: 2026-04-10
