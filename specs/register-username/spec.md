---
feature: register-username
jira: FP-31
epic: FP-26
prd: PRD-03-01
brd: BRD-03
depends-on: FP-29
status: approved
---

# Frontend Registration Flow

**Jira**: FP-31
**PRD**: PRD-03-01: User Authentication
**BRD**: BRD-03: Identity & Authentication

## Summary

Add the frontend registration flow: GET/POST /register routes, register.html template, auth session management via cookies, cart migration from anonymous to authenticated user, and shared auth infrastructure (middleware, header updates, cartID helper) used by both register and login stories.

## Acceptance Criteria

| AC | Criterion |
|----|-----------|
| AC-1 | `GET /register` renders register.html template with username form |
| AC-2 | `POST /register` calls `Register` RPC on authservice |
| AC-3 | On success: session upgraded with user_id, redirect to `/` |
| AC-4 | On `ALREADY_EXISTS`: re-render form with "Username already taken" error |
| AC-5 | On `INVALID_ARGUMENT`: re-render form with validation error |
| AC-6 | Already-authenticated users visiting /register are redirected to homepage |
| AC-7 | Navigation shows "Hi, {username}" + Logout when authenticated |
| AC-8 | Navigation shows Register + Sign In when anonymous |
| AC-9 | Anonymous cart items are migrated to authenticated user's cart on register |

## Scope

**In scope**: Register route, handler, template, auth middleware, session cookies, cart migration, header auth state, cartID helper for all existing handlers.
**Out of scope**: Login flow (FP-30), password auth, email verification, auth middleware for protected routes.
