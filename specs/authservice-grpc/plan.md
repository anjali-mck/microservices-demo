# Plan: AuthService gRPC Server

## Architecture

```
                    ┌─────────────┐
                    │  PostgreSQL  │
                    │  (users DB)  │
                    └──────┬──────┘
                           │
              ┌────────────┴────────────┐
              │      authservice        │
              │  (Go, gRPC, port 5150)  │
              │                         │
              │  Register / Login /     │
              │  GetUser handlers       │
              └────────────┬────────────┘
                           │ gRPC
              ┌────────────┴────────────┐
              │       frontend          │
              │  (future: FP-30/31)     │
              └─────────────────────────┘
```

## Design Decisions

1. **Go modules** (not dep): New service uses `go.mod`. Existing services use dep but it's deprecated; new services should use modules.
2. **database/sql + lib/pq**: Standard PostgreSQL driver. Simple, well-tested, no ORM overhead.
3. **UUID via google/uuid**: Matches checkoutservice pattern for ID generation.
4. **Schema auto-migration**: `main.go` runs CREATE TABLE IF NOT EXISTS on startup for dev convenience.
5. **Port 5150**: As specified in the proto contract plan.
6. **Health check**: DB ping-based — SERVING only when DB is reachable.

## Data Model

```sql
CREATE TABLE IF NOT EXISTS users (
    user_id       VARCHAR(36) PRIMARY KEY,
    username      VARCHAR(32) NOT NULL,
    username_lower VARCHAR(32) NOT NULL UNIQUE,
    created_at    BIGINT NOT NULL,
    updated_at    BIGINT NOT NULL,
    auth_method   VARCHAR(20) NOT NULL DEFAULT 'username',
    password_hash VARCHAR(255),
    email         VARCHAR(255),
    is_active     BOOLEAN NOT NULL DEFAULT TRUE
);
CREATE INDEX IF NOT EXISTS idx_users_username_lower ON users(username_lower);
```
