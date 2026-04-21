---
feature: login-username
jira: FP-30
epic: FP-26
prd: PRD-03-01
brd: BRD-03
depends-on: FP-31
status: approved
---

# Frontend Login Flow

**Jira**: FP-30
**PRD**: PRD-03-01: User Authentication
**BRD**: BRD-03: Identity & Authentication

## Summary

Add the frontend login flow: GET/POST /login routes, login.html template, redirect parameter support for post-login navigation. Builds on the auth infrastructure created in FP-31 (register).

## Acceptance Criteria

| AC | Criterion |
|----|-----------|
| AC-1 | `GET /login` renders login.html template with username form |
| AC-2 | `GET /login?redirect=/orders` stores redirect URL for post-login navigation |
| AC-3 | `POST /login` calls `Login` RPC on authservice |
| AC-4 | On success: session upgraded with user_id, redirect to `redirect` param or `/` |
| AC-5 | On `NOT_FOUND`: re-render form with "No account found" error and link to /register |
| AC-6 | Already-authenticated users visiting /login are redirected |

## Scope

**In scope**: Login route, handler, template, redirect parameter support, cart migration on login.
**Out of scope**: Password auth, auth middleware for protected routes (e.g., /orders), session expiry management.
