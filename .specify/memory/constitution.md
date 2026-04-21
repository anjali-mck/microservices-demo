<!--
Sync Impact Report:
Version change: 1.0.0 → 1.1.0 (MINOR — comprehensive architecture audit; principles expanded
  with precise implementation patterns, connection lifecycle, known tech debt, chaos patterns,
  logging format, service dependency wiring, and canonical code patterns derived from actual
  source code audit of checkoutservice, productcatalogservice, frontend, and K8s manifests)

Modified sections (v1.1.0):
- Overview: added exact library versions, precise architecture context
- Service dependency graph: added to describe the checkout orchestration flow
- Principles I–XVII: all expanded with precise code-derived requirements
- New: Principle XVIII (gRPC Connection Lifecycle — addresses known per-request debt)
- New: Appendix: Known Technical Debt Registry
- New: Appendix: Canonical Environment Variable Reference
- New: Appendix: Checkout Orchestration Contract

Previous version: 1.0.0 — Initial constitution (2026-04-10)
-->

# Online Boutique Microservices Constitution

## Overview

This constitution governs the development and evolution of the **Online Boutique** cloud-native
microservices demo application — a 10-service polyglot e-commerce system demonstrating
Kubernetes, gRPC, Istio, OpenCensus, and cloud-native patterns on GCP and local clusters.

**Codebase Purpose (from `docs/development-principles.md`)**:
Each service is an example of "a gRPC application that runs on Kubernetes". Keeping source code
short and navigable serves this purpose. **Intentional inefficiencies** exist to illustrate
profiling and diagnostics offerings — do not "fix" them without understanding their demo intent.

**Technology Stack**:
- Go 1.21+ — `frontend`, `productcatalogservice`, `checkoutservice`, `shippingservice`
- C# .NET 8 — `cartservice` (gRPC + Redis)
- Node.js 20 LTS — `currencyservice`, `paymentservice`
- Python 3.11+ — `emailservice`, `recommendationservice`, `loadgenerator`
- Java 11 / Gradle — `adservice`

**Core Libraries (Go services)**:
- `github.com/sirupsen/logrus` — structured JSON logging (all Go services)
- `go.opencensus.io` — distributed tracing and stats
- `contrib.go.opencensus.io/exporter/jaeger` — local trace export
- `contrib.go.opencensus.io/exporter/stackdriver` — GCP trace + stats export
- `cloud.google.com/go/profiler` — Stackdriver Profiler
- `google.golang.org/grpc` — gRPC server and client
- `google.golang.org/grpc/health/grpc_health_v1` — health check protocol

**Communication**: gRPC — `pb/demo.proto` is the single authoritative API contract.

**Deployment**: Kubernetes via `skaffold.yaml` + `kubernetes-manifests/*.yaml`.

---

## Service Dependency Graph

```
Browser
  └── frontend (HTTP :8080)
        ├── productcatalogservice (gRPC :3550)  ← list, get, search products
        ├── currencyservice       (gRPC :7000)  ← convert prices + currency list
        ├── cartservice           (gRPC :7070)  ← get/add/empty cart
        ├── recommendationservice (gRPC :8080)  ← product recommendations
        ├── shippingservice       (gRPC :50051) ← shipping quote (cart view)
        ├── checkoutservice       (gRPC :5050)  ← place order
        └── adservice             (gRPC :9555)  ← contextual ads [100ms timeout]

checkoutservice (gRPC :5050)
  ├── cartservice           — GetCart, EmptyCart
  ├── productcatalogservice — GetProduct (per item)
  ├── currencyservice       — Convert (per item + shipping)
  ├── shippingservice       — GetQuote, ShipOrder
  ├── paymentservice        — Charge
  └── emailservice          — SendOrderConfirmation [fire-and-forget, non-blocking]
```

**Critical Checkout Ordering** (PlaceOrder is sequential, not concurrent):
1. `GetCart` → get items
2. `GetProduct` per item + `Convert` per item price → enriched order items
3. `GetQuote` + `Convert` → localized shipping cost
4. `Charge` → payment (BLOCKING — failure aborts checkout)
5. `ShipOrder` → tracking ID (BLOCKING — failure aborts checkout)
6. `EmptyCart` → cart cleanup (error **silently ignored**)
7. `SendOrderConfirmation` → email (error **logged as WARN, does NOT fail the order**)

---

## Core Principles

### I. Proto-First API Development (NON-NEGOTIABLE)

**Rule**: `pb/demo.proto` is the single source of truth for all inter-service gRPC contracts.
No gRPC handler MUST be implemented before the corresponding `rpc` definition is approved.

**Proto file facts** (actual as of v1.1.0):
- Package: `hipstershop`
- 9 gRPC services, all in one file
- `Empty` message defined inline (no import of `google.protobuf.Empty`)
- `Money` uses `int64 units` + `int32 nanos` (nanos range: −999,999,999 to +999,999,999)
- `PlaceOrderRequest` has a **gap in field numbers**: fields skip 4 (field 5 = email, field 6 = credit_card)
- Each Go service embeds a local copy of generated stubs in its own `genproto/` directory

**Requirements**:
- Approve and merge proto changes before writing any handler implementation
- ALL proto changes must be backward-compatible:
  - **Add** fields (new numbers only — never reuse reserved numbers)
  - **Never remove**, rename, or renumber existing fields
  - **Never change** field types
- After any `pb/demo.proto` change: regenerate all affected `genproto/` directories
- Add `reserved N;` + `reserved "field_name";` for any field removed from a future version
- Field numbers 1–15 encode in 1 byte — assign them to the most-frequently-used fields

**Regenerating Go stubs**:
```bash
# From repo root — run for each service that has a local genproto/
protoc --go_out=paths=source_relative:src/checkoutservice/genproto \
       --go-grpc_out=paths=source_relative:src/checkoutservice/genproto \
       pb/demo.proto
```

**Rationale**: A single proto file for all services enforces shared vocabulary and prevents
service-specific message drift. The fact that generated stubs are per-service (not shared)
reflects intentional polyglot independence — each service compiles exactly what it needs.

---

### II. Polyglot Service Independence (NON-NEGOTIABLE)

**Rule**: Each service is an autonomous deployable unit. Services MUST NOT share source code,
build artifacts, or have compile-time dependencies on other services' code.

**Requirements**:
- Each service lives in `src/<servicename>/` with its own build system
- Proto stubs are compiled **per-service** — each `genproto/` is independent
- Cross-service communication happens **only** via gRPC, never via shared packages
- The `money` package (currency arithmetic) is **intentionally duplicated** in both
  `frontend/money/` and `checkoutservice/money/` — this duplication is acceptable per
  the demo's design; do NOT create a shared Go module to eliminate it
- If a new shared utility is genuinely needed, discuss in an ADR first

**Dependency files per language**:

| Language | Dependency file | Lock file |
|----------|----------------|-----------|
| Go | `go.mod` | `go.sum` |
| C# | `*.csproj` | — |
| Node.js | `package.json` | `package-lock.json` |
| Python | `requirements.txt` | — |
| Java | `build.gradle` | — |

**Rationale**: Polyglot independence is a first-class design goal. The intentional code duplication
across services (e.g., `initTracing`, `initProfiling`, `money`) demonstrates how each service
is a standalone deployable — this is the architecture lesson, not a deficiency.

---

### III. gRPC Communication Standards (NON-NEGOTIABLE)

**Rule**: All inter-service communication MUST use gRPC. Services MUST use `ocgrpc` interceptors
for both server-side stats and client-side trace propagation.

**Server Setup Pattern** (Go canonical):
```go
// Controlled by DISABLE_STATS env var
var srv *grpc.Server
if os.Getenv("DISABLE_STATS") == "" {
    srv = grpc.NewServer(grpc.StatsHandler(&ocgrpc.ServerHandler{}))
} else {
    srv = grpc.NewServer()
}
pb.RegisterCheckoutServiceServer(srv, svc)
healthpb.RegisterHealthServer(srv, svc)
```

**Client Connection Pattern** (Go canonical):
```go
conn, err := grpc.DialContext(ctx, addr,
    grpc.WithInsecure(),               // No TLS (Istio handles mTLS at mesh level)
    grpc.WithStatsHandler(&ocgrpc.ClientHandler{}))
```

**Requirements**:
- ALL gRPC servers MUST register `ocgrpc.ServerHandler` unless `DISABLE_STATS=1`
- ALL gRPC client connections MUST use `ocgrpc.ClientHandler` for trace propagation
- ALL gRPC servers MUST register the health server: `healthpb.RegisterHealthServer(srv, svc)`
- `Watch` on the health server: return `codes.Unimplemented` (existing pattern)
- Use `grpc.WithInsecure()` for all inter-service connections — TLS is handled by Istio
- Port assignments are canonical — never change them without updating K8s manifests and this constitution:

| Service | Port | Protocol |
|---------|------|----------|
| `frontend` | 8080 | HTTP |
| `cartservice` | 7070 | gRPC |
| `productcatalogservice` | 3550 | gRPC |
| `currencyservice` | 7000 | gRPC |
| `paymentservice` | 50051 | gRPC |
| `shippingservice` | 50051 | gRPC |
| `emailservice` | 5000 | gRPC (note: not 8080 — see K8s manifest) |
| `checkoutservice` | 5050 | gRPC |
| `recommendationservice` | 8080 | gRPC |
| `adservice` | 9555 | gRPC |

**Rationale**: `ocgrpc.ServerHandler` and `ocgrpc.ClientHandler` are the critical enablers of
distributed tracing across service boundaries. Without them, trace spans cannot propagate and
the distributed tracing capability is broken.

---

### IV. gRPC Connection Lifecycle

**Rule**: gRPC client connections MUST be created at startup and reused — NOT created per RPC
call. New code MUST follow the `frontend` pattern (startup connections), not the
`checkoutservice` pattern (per-request connections).

**Correct Pattern (frontend — startup connections)**:
```go
// Create at startup, store in server struct, reuse for lifetime of process
type frontendServer struct {
    productCatalogSvcConn *grpc.ClientConn
    cartSvcConn           *grpc.ClientConn
    // ...
}

func mustConnGRPC(ctx context.Context, conn **grpc.ClientConn, addr string) {
    *conn, err = grpc.DialContext(ctx, addr,
        grpc.WithInsecure(),
        grpc.WithTimeout(time.Second*3),
        grpc.WithStatsHandler(&ocgrpc.ClientHandler{}))
    // fatal on error
}

// In every RPC call — reuse the stored connection
pb.NewCartServiceClient(fe.cartSvcConn).GetCart(ctx, req)
```

**Anti-Pattern (checkoutservice — per-request connections)**:
```go
// DO NOT follow this pattern in new code
func (cs *checkoutService) getUserCart(ctx context.Context, userID string) (...) {
    conn, err := grpc.DialContext(ctx, cs.cartSvcAddr, ...)  // new conn per call
    defer conn.Close()                                        // immediately closed
    // ...
}
// TODO: Dial and create client once, reuse. (existing comment in code)
```

**Requirements**:
- New services MUST initialize gRPC connections at server startup
- Store `*grpc.ClientConn` in the server struct
- Create gRPC service clients from the stored connection: `pb.NewXxxServiceClient(conn)`
- Use `grpc.WithTimeout(time.Second*3)` on initial connection dial
- Do NOT `defer conn.Close()` per request — connections are long-lived

**Rationale**: Per-request connection creation is expensive (TCP handshake + TLS negotiation
overhead) and undermines the multiplexing advantage of HTTP/2. It is flagged as technical debt
in the existing codebase (`// TODO: Dial and create client once, reuse.`).

---

### V. Observability & Distributed Tracing (NON-NEGOTIABLE)

**Rule**: All services MUST be instrumented with OpenCensus. Tracing must be configurable at
runtime via environment variables — never hardcoded off.

**Canonical Go Tracing Initialization** (from actual source):
```go
func main() {
    if os.Getenv("DISABLE_TRACING") == "" {
        log.Info("Tracing enabled.")
        go initTracing()   // goroutine — non-blocking startup
    } else {
        log.Info("Tracing disabled.")
    }
    // ...
}

func initTracing() {
    initJaegerTracing()      // local dev: if JAEGER_SERVICE_ADDR is set
    initStackdriverTracing() // GCP: with 3-retry exponential backoff
}
```

**Stackdriver Retry Pattern** (canonical — replicate in new services):
```go
func initStackdriverTracing() {
    for i := 1; i <= 3; i++ {
        exporter, err := stackdriver.NewExporter(stackdriver.Options{})
        if err != nil {
            log.Infof("failed to initialize stackdriver exporter: %+v", err)
        } else {
            trace.RegisterExporter(exporter)
            initStats(exporter)  // also register stats views
            return
        }
        d := time.Second * 10 * time.Duration(i) // 10s, 20s, 30s backoff
        log.Infof("sleeping %v to retry initializing Stackdriver exporter", d)
        time.Sleep(d)
    }
    log.Warn("could not initialize Stackdriver exporter after retrying, giving up")
}
```

**Stats** (separate from tracing):
```go
func initStats(exporter *stackdriver.Exporter) {
    view.SetReportingPeriod(60 * time.Second)
    view.RegisterExporter(exporter)
    view.Register(ocgrpc.DefaultServerViews...)  // gRPC server metrics
    // frontend also registers: ochttp.DefaultServerViews, ocgrpc.DefaultClientViews
}
```

**Trace Sampling**:
```go
// All Go services use AlwaysSample — appropriate for demo/low QPS
trace.ApplyConfig(trace.Config{DefaultSampler: trace.AlwaysSample()})
// Production note: use trace.ProbabilitySampler for high-QPS services
```

**Frontend HTTP Trace Propagation** (B3 format):
```go
handler = &ochttp.Handler{
    Handler:     handler,
    Propagation: &b3.HTTPFormat{},  // B3 trace context in HTTP headers
}
```

**Environment Variables**:
```
DISABLE_TRACING=1      — Skip all trace initialization
DISABLE_STATS=1        — Skip ocgrpc stats registration
DISABLE_PROFILER=1     — Skip Stackdriver Profiler
JAEGER_SERVICE_ADDR    — host:port (e.g., "jaeger-collector:14268") — local dev tracing
```

**Profiling** (GCP Stackdriver Profiler):
```go
func initProfiling(service, version string) {
    for i := 1; i <= 3; i++ {
        if err := profiler.Start(profiler.Config{
            Service:        service,    // e.g., "checkoutservice"
            ServiceVersion: version,   // e.g., "1.0.0"
        }); err == nil {
            return // success
        }
        time.Sleep(time.Second * 10 * time.Duration(i))
    }
}
```

**Requirements**:
- ALL new Go services MUST include `initTracing()` and `initProfiling()` following the canonical pattern
- Tracing MUST run in a goroutine (`go initTracing()`) to avoid blocking server startup
- Stats MUST be initialized inside `initStackdriverTracing()` (same exporter object)
- ALL gRPC clients MUST use `ocgrpc.ClientHandler` (trace propagation across service boundaries)
- Tracing configuration MUST be controlled by `DISABLE_TRACING` env var

---

### VI. Structured Logging (NON-NEGOTIABLE)

**Rule**: All Go services MUST use `logrus` with JSON formatting and GCP-compatible field names.
Never use `fmt.Println`, `fmt.Printf`, or the stdlib `log` package directly.

**Canonical Logger Initialization** (replicate exactly in new Go services):
```go
var log *logrus.Logger

func init() {
    log = logrus.New()
    log.Level = logrus.DebugLevel
    log.Formatter = &logrus.JSONFormatter{
        FieldMap: logrus.FieldMap{
            logrus.FieldKeyTime:  "timestamp",  // GCP field name
            logrus.FieldKeyLevel: "severity",   // GCP field name
            logrus.FieldKeyMsg:   "message",    // GCP field name
        },
        TimestampFormat: time.RFC3339Nano,
    }
    log.Out = os.Stdout  // Always stdout — never files
}
```

**Log Levels and Usage**:
```
log.Debugf(...)   — detailed diagnostic, high-frequency (used for retry sleep messages)
log.Infof(...)    — normal operations: startup config, successful operations
log.Warnf(...)    — recoverable conditions: email failed, retrying exporter, empty cart silently ignored
log.Fatalf(...)   — unrecoverable startup errors: env var not set, port bind failure
log.Errorf(...)   — unexpected runtime errors (use sparingly — prefer Warnf for expected failures)
```

**Log Field Conventions**:
```go
// Include context identifiers
log.Infof("[PlaceOrder] user_id=%q user_currency=%q", req.UserId, req.UserCurrency)
log.Infof("payment went through (transaction_id: %s)", txID)

// Warning for non-critical failures
log.Warnf("failed to send order confirmation to %q: %+v", req.Email, err)
```

**Logging per Language**:
- Go: `logrus` with JSON formatter as above
- Node.js: `pino` preferred; `console.log`/`console.error` acceptable in existing services
- Python: `structlog` or stdlib `logging` with JSON handler
- C#: `Microsoft.Extensions.Logging.ILogger<T>` with structured parameters
- Java: `org.slf4j.Logger` (SLF4J)

**PII Logging Rules**:
- NEVER log: full email addresses, credit card numbers/CVV/expiry, phone numbers
- ALLOWED: session IDs (anonymous), transaction IDs (UUIDs), order IDs (UUIDs)
- Acceptable reference: `"failed to send order confirmation to %q"` logs the email — this is
  an existing pattern in checkoutservice; new code SHOULD mask or omit email in production logs

**Requirements**:
- New Go services MUST initialize `log` in `init()` using the exact canonical pattern above
- Logs MUST go to stdout (not files) — `kubectl logs` and Stackdriver Logging both read stdout
- Service name MUST appear in log messages for multi-service log filtering
- All services MUST log their startup configuration after loading environment variables

---

### VII. Configuration & Environment Variables (NON-NEGOTIABLE)

**Rule**: All runtime configuration MUST come from environment variables. Services MUST use
`mustMapEnv` (or equivalent) to enforce required variables at startup. Missing required env
vars MUST cause immediate fatal startup failure.

**Canonical Go Pattern**:
```go
func mustMapEnv(target *string, envKey string) {
    v := os.Getenv(envKey)
    if v == "" {
        panic(fmt.Sprintf("environment variable %q not set", envKey))
    }
    *target = v
}

// In main():
mustMapEnv(&svc.cartSvcAddr, "CART_SERVICE_ADDR")
mustMapEnv(&svc.productCatalogSvcAddr, "PRODUCT_CATALOG_SERVICE_ADDR")
```

**Canonical Service Address Environment Variables** (from K8s manifests — authoritative):
```
PRODUCT_CATALOG_SERVICE_ADDR = "productcatalogservice:3550"
CART_SERVICE_ADDR            = "cartservice:7070"
CURRENCY_SERVICE_ADDR        = "currencyservice:7000"
RECOMMENDATION_SERVICE_ADDR  = "recommendationservice:8080"
CHECKOUT_SERVICE_ADDR        = "checkoutservice:5050"
SHIPPING_SERVICE_ADDR        = "shippingservice:50051"
PAYMENT_SERVICE_ADDR         = "paymentservice:50051"
EMAIL_SERVICE_ADDR           = "emailservice:5000"
AD_SERVICE_ADDR              = "adservice:9555"
REDIS_ADDR                   = "redis-cart:6379"
PORT                         = "<service-port>"
LISTEN_ADDR                  = "" (empty = bind all interfaces; used by frontend and cartservice)
```

**Feature Flags** (all default-enabled; set to "1" to disable):
```
DISABLE_TRACING=1    — Disable OpenCensus tracing
DISABLE_STATS=1      — Disable ocgrpc stats collection
DISABLE_PROFILER=1   — Disable Stackdriver Profiler
```

**Chaos / Demo Flags** (productcatalogservice only):
```
EXTRA_LATENCY="500ms"  — Inject artificial latency per request (Go time.Duration format)
```

**Frontend-Specific Flags**:
```
ENV_PLATFORM="gcp"     — Platform banner: gcp|aws|azure|onprem (for UI demonstration)
BANNER_COLOR="#FF0000"  — Canary deployment demonstration via banner color
```

**Requirements**:
- New services MUST use `mustMapEnv` (or language equivalent) for all required addresses
- Optional env vars MUST have documented defaults in the service's `README.md`
- NEVER hardcode `"cartservice:7070"` or similar addresses — always use env vars
- New env vars MUST be added to the corresponding `kubernetes-manifests/<service>.yaml`
- Secrets (if any) MUST use Kubernetes Secrets — never ConfigMaps or source code

---

### VIII. Kubernetes-Native Deployment (NON-NEGOTIABLE)

**Rule**: All services MUST be deployable via `skaffold run` using manifests in
`kubernetes-manifests/`. All K8s manifests MUST include resource limits and health probes.

**Canonical Manifest Structure** (from actual `cartservice.yaml`):
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: <servicename>
spec:
  selector:
    matchLabels:
      app: <servicename>
  template:
    metadata:
      labels:
        app: <servicename>
      # Istio annotation (only on services with Istio HTTP rewriting needed):
      # annotations:
      #   sidecar.istio.io/rewriteAppHTTPProbers: "true"
    spec:
      terminationGracePeriodSeconds: 5  # For gRPC services
      containers:
      - name: server
        image: <servicename>             # Filled by Skaffold tagPolicy: gitCommit
        ports:
        - containerPort: <PORT>
        env:
        - name: PORT
          value: "<PORT>"
        - name: LISTEN_ADDR            # If service needs to bind to all interfaces
          value: "0.0.0.0"
        resources:
          requests:
            cpu: 100m
            memory: 64Mi
          limits:
            cpu: 200m
            memory: 128Mi
        readinessProbe:
          initialDelaySeconds: 15
          exec:
            command: ["/bin/grpc_health_probe", "-addr=:<PORT>", "-rpc-timeout=5s"]
        livenessProbe:
          initialDelaySeconds: 15
          periodSeconds: 10
          exec:
            command: ["/bin/grpc_health_probe", "-addr=:<PORT>", "-rpc-timeout=5s"]
---
apiVersion: v1
kind: Service
metadata:
  name: <servicename>
spec:
  type: ClusterIP            # ALL internal services use ClusterIP
  selector:
    app: <servicename>
  ports:
  - name: grpc
    port: <PORT>
    targetPort: <PORT>
```

**Frontend Special Case** (two Service resources):
```yaml
# Internal ClusterIP (port 80 → 8080)
apiVersion: v1
kind: Service
metadata:
  name: frontend
spec:
  type: ClusterIP
  ports:
  - port: 80
    targetPort: 8080
---
# External LoadBalancer for browser access
apiVersion: v1
kind: Service
metadata:
  name: frontend-external
spec:
  type: LoadBalancer
  ports:
  - port: 80
    targetPort: 8080
```

**Resource Guidelines by Language** (from actual manifests):
| Service | CPU Request/Limit | Memory Request/Limit |
|---------|------------------|---------------------|
| Go services | 100m / 200m | 64Mi / 128Mi |
| C# (cartservice) | 200m / 300m | 64Mi / 128Mi |
| Java (adservice) | 200m / 300m | 180Mi / 300Mi |
| Python services | 100m / 200m | 64Mi / 128Mi |
| Node.js services | 100m / 200m | 64Mi / 128Mi |

**Skaffold Tag Policy** (from `skaffold.yaml`):
```yaml
tagPolicy:
  gitCommit: {}   # Images tagged with git commit SHA
```

**Requirements**:
- EVERY container MUST have `resources.requests` and `resources.limits`
- EVERY gRPC container MUST have `readinessProbe` + `livenessProbe` using `grpc_health_probe`
- `frontend` MUST use HTTP probes (`/_healthz` endpoint)
- ALL services MUST be listed in `skaffold.yaml` artifacts
- `terminationGracePeriodSeconds: 5` on gRPC services
- `skaffold run` MUST succeed before any PR is opened

---

### IX. Health Check Protocol (NON-NEGOTIABLE)

**Rule**: Every gRPC service MUST implement the gRPC health check protocol
(`grpc.health.v1.Health`) and register it alongside the service implementation.

**Canonical Go Implementation**:
```go
import healthpb "google.golang.org/grpc/health/grpc_health_v1"

// Registration alongside service
healthpb.RegisterHealthServer(srv, svc)

// Handler methods (implement on service struct)
func (s *myService) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
    return &healthpb.HealthCheckResponse{Status: healthpb.HealthCheckResponse_SERVING}, nil
}

func (s *myService) Watch(req *healthpb.HealthCheckRequest, ws healthpb.Health_WatchServer) error {
    return status.Errorf(codes.Unimplemented, "health check via Watch not implemented")
}
```

**frontend** uses HTTP health check instead:
```go
r.HandleFunc("/_healthz", func(w http.ResponseWriter, _ *http.Request) {
    fmt.Fprint(w, "ok")
})
```

**Kubernetes probes** use `grpc_health_probe` binary (embedded in container images):
```yaml
exec:
  command: ["/bin/grpc_health_probe", "-addr=:5050", "-rpc-timeout=5s"]
```

**Requirements**:
- ALL gRPC services MUST implement `Check` and `Watch`
- `Check` MUST return `SERVING` when the service can handle requests
- `Watch` MUST return `codes.Unimplemented` (do not leave unimplemented silently)
- `grpc_health_probe` binary MUST be present in the container image at `/bin/grpc_health_probe`
- `frontend` health check is HTTP-only: `/_healthz` returns `"ok"` with `200 OK`

---

### X. gRPC Error Handling (NON-NEGOTIABLE)

**Rule**: All gRPC handlers MUST return semantically correct gRPC status codes. INTERNAL is
reserved for truly unexpected server-side failures.

**Status Code Mapping** (canonical for this project):
```
INVALID_ARGUMENT (3)   — missing/malformed input: empty user_id, invalid product_id
NOT_FOUND (5)          — resource not found: "no product with ID %s"
INTERNAL (13)          — server bug or unrecoverable infra failure
UNAVAILABLE (14)       — dependency unavailable: "shipping error: ..."
UNIMPLEMENTED (12)     — Watch() on health server
DEADLINE_EXCEEDED (4)  — propagated from context timeout
```

**Canonical Pattern** (Go — from productcatalogservice):
```go
// NOT_FOUND for missing resource
if found == nil {
    return nil, status.Errorf(codes.NotFound, "no product with ID %s", req.Id)
}

// INTERNAL for infrastructure failure
return nil, status.Errorf(codes.Internal, "failed to generate order uuid")

// UNAVAILABLE for dependency failure
return nil, status.Errorf(codes.Unavailable, "shipping error: %+v", err)
```

**Checkout Service Error Semantics**:
- Payment failure → `codes.Internal` (fatal — cannot proceed)
- Shipping failure → `codes.Unavailable` (retry-able)
- Email failure → **WARNING only — does NOT fail the order** (fire-and-forget)
- Cart empty failure → **silently ignored** (non-critical cleanup)

**Requirements**:
- NEVER return `codes.Unknown` — always use a specific code
- NEVER return `codes.Internal` for missing resources — use `codes.NotFound`
- NEVER return `codes.Internal` for client input errors — use `codes.InvalidArgument`
- Wrap error messages with context: `"failed to get shipping quote: %+v"` not just `err.Error()`
- Frontend MUST map gRPC errors to appropriate HTTP status codes in `renderHTTPError`

---

### XI. Frontend Architecture (Non-Negotiable for frontend service)

**Rule**: `frontend` is the only service exposing HTTP. It acts as an aggregating API gateway,
not a pass-through proxy. It MUST maintain long-lived gRPC connections to all downstream services.

**Connection Management** (startup, not per-request):
```go
// Connections established once at startup and reused
mustConnGRPC(ctx, &svc.currencySvcConn, svc.currencySvcAddr)
mustConnGRPC(ctx, &svc.productCatalogSvcConn, svc.productCatalogSvcAddr)
mustConnGRPC(ctx, &svc.cartSvcConn, svc.cartSvcAddr)
mustConnGRPC(ctx, &svc.recommendationSvcConn, svc.recommendationSvcAddr)
mustConnGRPC(ctx, &svc.shippingSvcConn, svc.shippingSvcAddr)
mustConnGRPC(ctx, &svc.checkoutSvcConn, svc.checkoutSvcAddr)
mustConnGRPC(ctx, &svc.adSvcConn, svc.adSvcAddr)
```

**Session Management**:
- Session ID: cookie `shop_session-id`, max age 48 hours
- Currency preference: cookie `shop_currency`, default `"USD"`
- Sessions are anonymous — no user identity, no persistence

**Currency Whitelist** (hardcoded in frontend):
```go
whitelistedCurrencies = map[string]bool{
    "USD": true, "EUR": true, "CAD": true,
    "JPY": true, "GBP": true, "TRY": true,
}
```

**Ad Service Timeout** (hardcoded 100ms):
```go
func (fe *frontendServer) getAd(ctx context.Context, ctxKeys []string) ([]*pb.Ad, error) {
    ctx, cancel := context.WithTimeout(ctx, time.Millisecond*100)
    defer cancel()
    // ...
}
```

**HTTP Route Table** (canonical from actual `main.go`):
```
GET  /                  → homeHandler
GET  /search            → searchHandler
GET  /product/{id}      → productHandler
GET  /cart              → viewCartHandler
POST /cart              → addToCartHandler
POST /cart/empty        → emptyCartHandler
POST /setCurrency       → setCurrencyHandler
GET  /register          → registerHandler
GET  /login             → loginHandler
POST /register          → registerHandler
POST /login             → loginHandler
GET  /logout            → logoutHandler
GET  /orders            → orderHistoryHandler
GET  /orders/{id}       → orderDetailHandler
POST /cart/checkout     → placeOrderHandler
GET  /static/*          → static file server
GET  /robots.txt        → "User-agent: *\nDisallow: /"
GET  /_healthz          → "ok"
```

**Recommendation Limit**: Top 4 recommendations shown in UI (`if len(out) > 4 { out = out[:4] }`)

**Design fidelity (NON-NEGOTIABLE when `design.md` exists)**:
For features that include **`specs/<feature>/design.md`** (Figma handoff), implementations MUST follow **`.cursor/rules/active-rules/design-patterns.mdc`** — **Token-accurate implementation** — so user-visible HTML/CSS matches documented tokens (colors, typography, badges, pagination copy). Generic Bootstrap palette MUST NOT replace token-defined branded styles without an explicit design update.

**Template Safety (NON-NEGOTIABLE)**:

Go `html/template` silently produces empty or partial output on execution errors,
returning HTTP 200 with an empty body — the browser shows a blank page with no error.

**Requirements**:
- Before referencing a sub-template (`{{ template "name" . }}`), ALWAYS read the target
  `.html` file and verify the exact `{{ define "name" }}` string. Template names are **not**
  the same as file names (e.g., `ad.html` defines `{{ define "text_ad" }}`, not `"ad"`).
- Use `{{ with $.field }}{{ template "sub" . }}{{ end }}` when the sub-template expects a
  specific object (not the full data map). Follow the pattern in `product.html` for ads.
- New handlers MUST execute templates into a `bytes.Buffer` first, then write to
  `http.ResponseWriter` only on success. On template error, call `renderHTTPError` to show
  a proper error page. Example:
  ```go
  var buf bytes.Buffer
  if err := templates.ExecuteTemplate(&buf, "mypage", data); err != nil {
      renderHTTPError(log, r, w, errors.Wrap(err, "template render failed"), http.StatusInternalServerError)
      return
  }
  buf.WriteTo(w)
  ```
- NEVER write directly to `http.ResponseWriter` from `ExecuteTemplate` — a mid-render
  failure produces a corrupt partial response that cannot be recovered.

**Existing Template Reference** (canonical names from `templates/*.html`):
```
{{ define "header" }}     — templates/header.html
{{ define "footer" }}     — templates/footer.html
{{ define "home" }}       — templates/home.html
{{ define "product" }}    — templates/product.html
{{ define "cart" }}       — templates/cart.html
{{ define "register" }}   — templates/register.html
{{ define "login" }}      — templates/login.html
{{ define "order" }}      — templates/order.html (checkout confirmation after PlaceOrder)
{{ define "orders" }}     — templates/orders.html    (order history list)
{{ define "order_detail" }} — templates/order_detail.html (order detail GET /orders/{id})
{{ define "order_not_found" }} — templates/order_not_found.html
{{ define "error" }}      — templates/error.html
{{ define "search" }}     — templates/search.html
{{ define "text_ad" }}    — templates/ad.html       ← NOTE: "text_ad", NOT "ad"
{{ define "recommendations" }} — templates/recommendations.html
```

**Other Requirements**:
- New HTTP routes MUST use `gorilla/mux` with explicit method constraints (`.Methods(...)`)
- ALL handler errors MUST use `renderHTTPError` — never `http.Error`
- Context MUST propagate to all gRPC calls: `fe.getProducts(r.Context())`
- `ENV_PLATFORM` and `BANNER_COLOR` MUST be read from env, not hardcoded
- `ochttp.Handler` with B3 propagation MUST wrap the mux router

---

### XII. Service-Specific Patterns

#### productcatalogservice — Hot Reload via Signal

```go
// SIGUSR1 enables catalog reload; SIGUSR2 disables it
var reloadCatalog bool

go func() {
    for sig := range sigs {
        if sig == syscall.SIGUSR1 {
            reloadCatalog = true
        } else {
            reloadCatalog = false
        }
    }
}()

// Catalog parsed from products.json (jsonpb format)
var catalogMutex *sync.Mutex  // guards reads during reload
```

**EXTRA_LATENCY**: Artificial delay injected per RPC for profiling demos.
New code SHOULD support `EXTRA_LATENCY` for parity:
```go
if s := os.Getenv("EXTRA_LATENCY"); s != "" {
    extraLatency, _ = time.ParseDuration(s)
}
// In each handler:
time.Sleep(extraLatency)
```

#### checkoutservice — Money Arithmetic

The `money` package provides safe arithmetic for the `Money` proto message:
```go
// Sum two Money values (same currency, returns error on mismatch)
total = money.Must(money.Sum(total, *prep.shippingCostLocalized))

// Multiply (slow via repeated addition — intentional for profiling demo)
money.MultiplySlow(price, quantity)
```

**Known Bug**: `convertCurrency` in checkoutservice uses `context.TODO()`:
```go
// BUG: should propagate ctx, not context.TODO()
result, err := pb.NewCurrencyServiceClient(conn).Convert(context.TODO(), &pb.CurrencyConversionRequest{...})
```
New callers MUST use the passed `ctx`, not `context.TODO()`.

#### Frontend — Platform Banner

`ENV_PLATFORM` drives the platform-specific UI banner. Valid values:
`"gcp"`, `"aws"`, `"azure"`, `"onprem"` (or any string for generic display).

---

### XIII. Container Image Standards

**Rule**: All service images MUST be minimal, reproducible, and non-root.

**Requirements**:
- Use multi-stage Docker builds (build stage + minimal runtime stage)
- Runtime base images: `scratch` or `distroless` for Go; `alpine` for others
- `grpc_health_probe` binary MUST be copied from official release into all gRPC images
- NEVER run containers as root — use `USER nonroot` or equivalent
- Pin base image versions in Dockerfile (`FROM golang:1.21-alpine` not `FROM golang:latest`)
- Images are tagged with git commit SHA by Skaffold (`tagPolicy: gitCommit: {}`)

---

### XIV. Security & Least Privilege

**Rule**: Services MUST follow least-privilege and MUST NOT log sensitive data.

**PII and Sensitive Data Rules**:
- `paymentservice` MUST NOT log card number, CVV, or expiry — even partial
- `emailservice` MUST NOT log full email addresses in production log output
- `cartservice` stores only `product_id` + `quantity` in Redis — no user PII
- Session IDs (UUIDs) are acceptable in logs — they are opaque identifiers
- Transaction IDs (UUIDs) are acceptable in logs

**Network Security**:
- gRPC connections use `grpc.WithInsecure()` — TLS handled by Istio mTLS at mesh level
- With Istio: mutual TLS is enforced between all services automatically
- `frontend` annotation: `sidecar.istio.io/rewriteAppHTTPProbers: "true"` allows HTTP health
  probes to work through Istio sidecar

**Requirements**:
- ALL containers MUST run as non-root
- NEVER commit `.env` files, GCP service account keys, or API keys to git
- gRPC between services: always `WithInsecure()` (trust Istio for encryption)
- New services MUST add `terminationGracePeriodSeconds: 5` to their Deployment

---

### XV. Idempotency & Checkout Reliability

**Rule**: Operations that can be retried MUST be safe to retry. The checkout flow has
documented idempotency semantics that MUST be preserved.

**Checkout Idempotency Contract**:
- `AddItem` — idempotent (adding same item twice increases quantity)
- `EmptyCart` — idempotent (emptying empty cart = success)
- `Charge` (paymentservice) — mock implementation; **NOT idempotent** in current form;
  a real payment processor integration MUST implement idempotency keys
- `ShipOrder` — mock implementation; returns a new UUID each call
- `SendOrderConfirmation` — fire-and-forget; may send duplicate on retry (acceptable for demo)

**Retry-Safe gRPC Codes** (clients SHOULD retry with backoff):
- `UNAVAILABLE (14)` — transient dependency issue
- `DEADLINE_EXCEEDED (4)` — timeout, increase deadline and retry

**Do NOT Retry**:
- `INVALID_ARGUMENT (3)`, `NOT_FOUND (5)`, `ALREADY_EXISTS (6)`, `PERMISSION_DENIED (7)`

---

### XVI. Testing Standards

**Rule**: Each service MUST have unit tests covering gRPC handler logic and key business
functions. Tests MUST NOT make real network calls or require a running cluster.

**Coverage Targets**:
| Service | Min Coverage | Priority Test Areas |
|---------|-------------|---------------------|
| `productcatalogservice` | 80% | ListProducts, GetProduct (NOT_FOUND), SearchProducts (case-insensitive), hot reload |
| `checkoutservice` | 70% | PlaceOrder orchestration, money arithmetic (`money_test.go` exists) |
| `paymentservice` | 90% | Charge validation, Luhn check, card expiry |
| `currencyservice` | 80% | Convert, GetSupportedCurrencies, ECB data parse |
| `recommendationservice` | 75% | ListRecommendations (excludes current items, max 5) |
| `adservice` | 75% | GetAds (keyword match, random fallback) |
| `cartservice` | 80% | AddItem, GetCart (empty = valid), EmptyCart (idempotent) |

**Existing Tests** (reference for patterns):
- `src/productcatalogservice/server_test.go` — Go in-process test
- `src/checkoutservice/money/money_test.go` — unit tests for money arithmetic

**Go Test Pattern**:
```go
// In-process gRPC test (no network needed)
func TestGetProduct(t *testing.T) {
    srv := run("0") // port "0" = random available port
    // test via direct function call on productCatalog struct
    cat := &productCatalog{}
    resp, err := cat.GetProduct(context.Background(), &pb.GetProductRequest{Id: "OLJCESPC7Z"})
    // assert
}
```

**Requirements**:
- Tests MUST run with `go test ./...` (or equivalent) with no external dependencies
- Mock gRPC clients via interfaces for service-layer tests
- Test MUST cover at least one NOT_FOUND / INVALID_ARGUMENT error path per handler
- CI pipeline (`.github/workflows/`) MUST run all tests on every PR

---

### XVII. SDD Process (Spec-Driven Development)

**Rule**: All new features and significant refactors MUST follow the SDD workflow before
implementation begins.

**SDD Workflow**:
```
/sp.specify → /sp.clarify (if needed) → /sp.plan → /sp.tasks → /sp.implement → /sp.review → /sp.sync-master-spec
```

**When SDD is MANDATORY**:
- Adding a new gRPC RPC method to `pb/demo.proto`
- Adding a new service
- Changes affecting checkout orchestration flow
- Changes to Kubernetes manifests (resource limits, probes, new env vars)
- Cross-service changes (modifying how two or more services interact)
- Adding new environment variables with behavioral impact

**When SDD is RECOMMENDED but optional**:
- Bug fixes confined to one service
- Performance improvements to existing logic
- Documentation updates
- Load generator scenario additions

**SDD Commands Reference**:
| Command | Purpose |
|---------|---------|
| `/sp.specify` | Create feature spec from description or Jira/Linear ticket |
| `/sp.clarify` | Clarify existing spec (does NOT create new spec folder) |
| `/sp.plan` | Generate implementation plan from approved spec |
| `/sp.tasks` | Generate incremental task list from plan |
| `/sp.implement` | Execute tasks from the task list |
| `/sp.review` | Run CodeRabbit review; inject findings into tasks |
| `/sp.checklist` | Pre-merge quality checklist |
| `/sp.sync-master-spec` | Sync master-spec.md after feature completion |
| `/sp.constitution` | Amend this constitution |
| `/sp.adr` | Create Architecture Decision Record |
| `/sp.git.commit_pr` | Commit + create PR |

---

### XVIII. Roam MCP Integration

**Rule**: Use the Roam MCP server (`user-roam-code`) for codebase navigation during SDD
commands. Prefer MCP over raw grep/find for exploration.

**Roam Quick Reference**:
```
roam_understand        — Full codebase briefing: stack, architecture, health
roam_search_symbol     — Find symbols by name/pattern (e.g., "mustMapEnv")
roam_prepare_change    — Preflight + context + effects before modifying a symbol
roam_context           — Minimal files + line ranges for a named symbol
roam_diff              — Review uncommitted changes
roam_impact            — What breaks if this symbol changes
roam_deps              — File-level import graph
roam_batch_get         — Fetch up to 50 symbols at once
roam_review_change     — PR risk + breaking changes + diff summary
```

**Before any SDD command**: run `roam_understand` for full codebase context.
**Before modifying a symbol**: run `roam_prepare_change` to understand blast radius.

---

### XIX. CodeRabbit Automated Code Review (MANDATORY)

**Rule**: CodeRabbit MUST be run after implementation and before PR creation.

```bash
cr review --prompt-only -t uncommitted                          # standard
cr review --prompt-only -t uncommitted -c specs/<feature>/spec.md  # with spec context
cr review --plain -t uncommitted                               # human-readable detail
```

- Run after every `/sp.implement` completion
- Fix all CRITICAL and HIGH severity findings before PR
- NEVER run more than 3 times on the same set of changes
- Always use `--prompt-only` for programmatic invocation

---

### XX. Agent Implementation Quality (NON-NEGOTIABLE)

**Rule**: AI agents MUST NOT introduce code that references non-existent symbols, uses
incorrect signatures, swallows errors silently, or is deployed without being exercised.
Every line of generated code must be verified against the actual codebase, not assumed.

**The core failure mode**: Agents produce plausible-looking code by pattern-matching, but
the code references things that don't exist or work differently than assumed. This creates
bugs that are hard to catch because the code "looks right."

#### A. Read Before Write

Before modifying any file, the agent MUST read:
- The **target file** being edited (never edit a file you haven't read in this session)
- Any file containing a **symbol you're about to reference** (function, struct, template,
  constant, interface, package export)
- The **nearest similar implementation** in the codebase to use as a pattern

Examples of violations:
- Writing `{{ template "ad" . }}` without reading `ad.html` to see it defines `"text_ad"`
- Calling `svc.DoThing(ctx, id)` without reading the actual function signature
- Importing `"github.com/some/pkg"` without verifying the module path exists in `go.mod`

#### B. Verify Every Cross-Reference

When code in file A references something defined in file B, the agent MUST verify:
1. The **exact name** (including case, underscores, hyphens)
2. The **exact signature** (argument count, types, return types)
3. The **expected input shape** (what data structure does the callee expect?)
4. The **interface compliance** (does the struct implement all methods the interface requires?)

| Reference Type | Verify By |
|---------------|-----------|
| Go function call | Read the function definition, confirm args + returns |
| Go interface impl | Read the interface definition, confirm all methods are present |
| Template `{{ template "name" }}` | Read the `.html` file, confirm `{{ define "name" }}` |
| Template data `$.field` | Confirm the handler passes that key in the data map |
| gRPC client call | Read the proto definition or generated client interface |
| Package import | Confirm the package path exists in `go.mod` or stdlib |
| Struct field access | Read the struct definition, confirm the field name and type |
| Env var reference | Confirm the env var is set in K8s manifest or documented |

#### C. Compile and Lint After Every Edit

After editing Go code, the agent MUST run:
```bash
cd src/<service> && go vet ./...
```
If `go vet` reports errors, fix them before proceeding. Do NOT move on with known
compilation failures.

For other languages, run the equivalent:
- Node.js: `npm run lint` or `npx tsc --noEmit`
- Python: `python -m py_compile <file>` or `ruff check`
- C#: `dotnet build`

#### D. Exercise Every Code Path You Create

Every new endpoint, handler, or template MUST be verified by the agent before marking
the task as complete:

| What Changed | How to Verify |
|-------------|---------------|
| New HTTP route | `curl -s -w "\nHTTP %{http_code}, %{size_download} bytes\n" "<url>"` — confirm non-zero body and correct status |
| New gRPC handler | Run `go test` covering the handler, or call it via an existing client |
| New template | `curl` the page that renders it, confirm HTML output contains expected content |
| Modified template | `curl` and `grep` for a known string that should appear |
| Error path | Test the error condition (e.g., missing ID, empty input) and confirm the error response |

A "works on my machine" claim without evidence is NOT acceptable. The agent MUST show
the verification output.

#### E. Never Swallow Errors Silently

- Go: NEVER use `_ = someFunc()` for functions that return errors, unless the constitution
  explicitly documents it as intentional (see TD-004)
- Templates: NEVER write directly to `http.ResponseWriter` — buffer first, so template
  errors can be caught and rendered as error pages
- gRPC: ALWAYS check `err != nil` after client calls; ALWAYS return a meaningful status code

#### F. Adapt Patterns, Don't Guess

When implementing something similar to existing code:
1. Find the closest existing pattern in the codebase (e.g., `product.html` for how to
   include ads, `homeHandler` for how to render a page)
2. Copy the pattern structure
3. Adapt every identifier — do NOT assume parallel naming (e.g., file `ad.html` does NOT
   mean template name `"ad"`)
4. Verify each adapted reference per rule B above

**Common Agent Pitfalls** (from actual bugs in this project):
| Pitfall | Example | Prevention |
|---------|---------|------------|
| Template name ≠ filename | `ad.html` defines `"text_ad"` not `"ad"` | Read the file, check `{{ define }}` |
| Wrong template scope | `{{ template "text_ad" . }}` passes full map, but template expects ad object | Use `{{ with $.ad }}{{ template "text_ad" . }}{{ end }}` |
| Missing interface method | New gRPC version added `List()` to health interface | Run `go vet` after `go mod tidy` |
| Test expectation mismatch | Assumed "vintage" matches 4 products but only 3 have it in name/desc | Read the actual data + search logic before writing assertions |
| Silent empty response | Template error + direct `ResponseWriter` = blank page | Buffer into `bytes.Buffer`, render error page on failure |

---

## Code Review Checklist

### Proto / API Contract
- [ ] `pb/demo.proto` updated for any new gRPC method BEFORE implementation
- [ ] Field numbers not removed, renamed, or renumbered
- [ ] All affected `genproto/` directories regenerated and committed
- [ ] Backward compatibility verified (add-only changes)

### Service Implementation
- [ ] gRPC connections created at startup, not per-request (Principle IV)
- [ ] `ocgrpc.ServerHandler` and `ocgrpc.ClientHandler` registered (Principle V)
- [ ] Health server registered (`healthpb.RegisterHealthServer`) (Principle IX)
- [ ] Correct gRPC status codes used (Principle X)
- [ ] `logrus` JSON logger initialized in `init()` for new Go services (Principle VI)
- [ ] `mustMapEnv` used for all required environment variables (Principle VII)
- [ ] `DISABLE_TRACING` / `DISABLE_STATS` / `DISABLE_PROFILER` respected (Principle V)
- [ ] No PII in log output (Principle XIV)
- [ ] No hardcoded service addresses (Principle VII)

### Frontend Templates (Principle XI)
- [ ] All `{{ template "name" }}` references verified against actual `{{ define "name" }}` in target file
- [ ] Sub-templates scoped with `{{ with }}` when they expect a specific object (not the full data map)
- [ ] Handler uses `bytes.Buffer` for template execution, falling back to `renderHTTPError` on failure
- [ ] New templates manually tested with `curl` verifying non-empty response body

### Kubernetes
- [ ] `kubernetes-manifests/<service>.yaml` created/updated
- [ ] `skaffold.yaml` artifacts updated if new service added
- [ ] Resource requests AND limits set on all containers
- [ ] `readinessProbe` and `livenessProbe` configured
- [ ] `terminationGracePeriodSeconds: 5` for gRPC services
- [ ] `skaffold run` succeeds locally

### Testing
- [ ] Unit tests for new/changed gRPC handlers
- [ ] At least one error path (NOT_FOUND or INVALID_ARGUMENT) tested per handler
- [ ] Tests run with no external dependencies (`go test ./...`)
- [ ] CI pipeline passes

### Agent Verification (Principle XX)
- [ ] Every referenced symbol (function, template, struct, interface) verified by reading the source
- [ ] `go vet ./...` (or language equivalent) passes with no new errors after every code edit
- [ ] Every new endpoint/template exercised with `curl` and output verified non-empty + correct
- [ ] Error paths tested (missing input, invalid data) — confirmed proper error pages render
- [ ] No `_ = fn()` error swallowing unless explicitly documented as intentional
- [ ] Patterns adapted from existing code with every identifier individually verified

### Quality
- [ ] CodeRabbit review completed and findings addressed (Principle XIX)
- [ ] No `context.TODO()` in new code — always propagate `ctx` from the handler
- [ ] No per-request gRPC connection creation (Principle IV)

---

## Architecture Decision Records

ADRs live in `documentation/adr/`. Create with `/sp.adr` for:
- Adding a new service
- Changing the communication protocol for any service boundary
- Changing a service's language or major library
- Resolving known technical debt (e.g., per-request connections in checkoutservice)
- Adding a persistent data store

---

## Known Technical Debt Registry

Document known technical debt here. Do not silently "fix" these without an ADR.

| ID | Location | Description | Severity |
|----|----------|-------------|----------|
| TD-001 | `src/checkoutservice/main.go` | gRPC connections created per-RPC-call, not reused. Comment: `// TODO: Dial and create client once, reuse.` | Medium |
| TD-002 | All Go services | `initTracing()` and `initProfiling()` functions are copy-pasted across every service. Comment: `// TODO(ahmetb) this method is duplicated in other microservices using Go since they are not sharing packages.` | Low (intentional per polyglot design) |
| TD-003 | `src/checkoutservice/main.go` | `convertCurrency()` uses `context.TODO()` instead of propagating `ctx` — breaks trace propagation for currency calls during checkout | Medium |
| TD-004 | `src/checkoutservice/main.go` | `emptyUserCart` error is silently ignored (`_ = cs.emptyUserCart(...)`) — cart may not be emptied on checkout success | Low |
| TD-005 | `src/checkoutservice/money/money.go` | `MultiplySlow` uses O(n) repeated addition — intentional for Stackdriver Profiler demo | Intentional |

---

## Amendment History

| Version | Date | Description |
|---------|------|-------------|
| 1.0.0 | 2026-04-10 | Initial constitution for Online Boutique project |
| 1.1.0 | 2026-04-10 | Comprehensive architecture audit: precise implementation patterns from source, connection lifecycle, logging format, checkout orchestration contract, tech debt registry, frontend architecture, signal handling, env var reference |
| 1.2.0 | 2026-04-12 | Added Template Safety rules to Principle XI and Frontend Templates checklist (FP-25: blank search page caused by wrong template name) |
| 1.3.0 | 2026-04-12 | Added Principle XX: Agent Implementation Quality — read-before-write, verify-every-reference, compile-after-edit, exercise-every-path, no silent errors, adapt-don't-guess. Added Agent Verification checklist. |
| 1.3.1 | 2026-04-14 | Principle XI: HTTP route table and template reference updated for `/search`, auth routes (`/register`, `/login`), and order routes (`/orders`, `/orders/{id}`); documented `orders`, `order_detail`, `order_not_found` templates vs checkout `order` template. |

---

**Ratification Date**: 2026-04-10
**Last Amended**: 2026-04-14
**Constitution Version**: 1.3.1
**Governing Repo**: `microservices-demo`
