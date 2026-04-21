# Tasks: Product Search

**Feature**: product-search
**Generated**: 2026-04-12
**Total Tasks**: 8

## Phase 1: SDD Artifacts

- [X] T001 Write spec.md from FP-23 + Confluence PRD-01-02
- [X] T002 Write plan.md with architecture
- [X] T003 Write data-model.md
- [X] T004 Write contracts/http-contract.md

## Phase 2: Implementation

- [X] T005 Add searchProducts RPC helper to src/frontend/rpc.go
- [X] T006 Add searchHandler to src/frontend/handlers.go + register GET /search route in main.go
- [X] T007 Create src/frontend/templates/search.html with product grid, empty state, and results header
- [X] T008 Add search bar form to src/frontend/templates/header.html in the sub-navbar

## Phase 3: Bugfix (FP-25)

- [X] T009 Fix search.html: rename `{{ template "ad" . }}` → `{{ with $.ad }}{{ template "text_ad" . }}{{ end }}` to match ad.html definition and product.html pattern
- [X] T010 Harden searchHandler in handlers.go: buffer template output via bytes.Buffer so template errors render the error page instead of a blank response

## Dependencies

```
T001-T004 are parallel (SDD artifacts)
T005 → T006 (rpc helper needed by handler)
T007 → T006 (template needed by handler)
T008 is independent (header change)
T009-T010 are the FP-25 bugfix (post-implementation)
```
