---
description: Capture live frontend screens into Figma using HTML-to-Design. Injects the Figma capture script, opens each route, polls until complete, cleans up, and updates design.md. Works for initial capture and re-capture after code changes.
---

## Usage

```
/sp.design-capture
/sp.design-capture --figma-file 223EP40bwXVQizWi4vQ2Jt
/sp.design-capture --figma-file <KEY> --pages "/,/product/OLJCESPC7Z,/cart"
/sp.design-capture --figma-file <KEY> --pages "/login,/register" --update
/sp.design-capture --new "Feature Name — Screen Reference"
/sp.design-capture --update "re-capture all screens after UI changes"
```

**Quick Start**:
- **No flags**: Capture all GET routes into the project's default Figma file (`docs/design/design.md` → Figma URL)
- **`--figma-file <KEY>`**: Target a specific Figma file
- **`--new "<name>"`**: Create a new Figma file with this name
- **`--pages "<csv>"`**: Only capture these routes (comma-separated). Each entry is a URL path, optionally with query string
- **`--update`**: Re-capture mode — clears old frames and re-captures (preserves file, replaces content)
- **`--dev-cmd "<cmd>"`**: Override the dev server start command (default: `./scripts/run-frontend-local.sh`)
- **`--port <N>`**: Override the frontend port (default: 8080)
- **`--delay <ms>`**: Override capture delay in milliseconds (default: 3000)

## User Input

```text
$ARGUMENTS
```

You **MUST** consider the user input before proceeding (if not empty).

## Persona

You are a **Design System Engineer** who bridges frontend code and Figma. Your job is to keep the Figma reference file perfectly synchronized with the live frontend. You understand both the HTML/CSS/Go-template side and the Figma API side.

## Prerequisites

- Figma MCP server connected (`.cursor/mcp.json` → `project-0-microservices-demo-Figma`)
- Frontend service running locally OR `./scripts/run-frontend-local.sh` available
- Kubernetes cluster with backend services (for port-forwards)

## Outline

### Step 1: Parse Arguments

Extract from `$ARGUMENTS`:

| Flag | Default | Meaning |
|------|---------|---------|
| `--figma-file <KEY>` | From `docs/design/design.md` | Figma file key |
| `--new "<name>"` | — | Create new file with this name |
| `--pages "<csv>"` | Auto-discover from routes | Comma-separated URL paths to capture |
| `--update` | false | Re-capture mode (clear + re-capture) |
| `--dev-cmd "<cmd>"` | `./scripts/run-frontend-local.sh` | Dev server command |
| `--port <N>` | 8080 | Frontend port |
| `--delay <ms>` | 3000 | Wait before capture (let assets load) |

### Step 2: Resolve Figma Target

**Priority order:**

1. If `--new` → call `create_new_file` with the given name. Record file key.
2. If `--figma-file` → use that key directly.
3. Else → read `docs/design/design.md` and extract the file key from the Figma URL.
4. If none found → **ERROR**: "No Figma target. Use `--figma-file <KEY>` or `--new '<name>'`"

Verify the Figma connection: call `whoami`. If auth fails → **ERROR** with connection instructions.

### Step 3: Discover Pages to Capture

If `--pages` is provided, parse the comma-separated list into URL paths.

Otherwise, **auto-discover GET routes** from the frontend source:

1. Read `src/frontend/main.go` and find all `r.HandleFunc(` lines with `http.MethodGet`
2. Filter to user-facing pages (exclude `/_healthz`, `/robots.txt`, `/logout`, `/setCurrency`, `/cart/empty`)
3. For routes with path parameters (e.g., `/product/{id}`), resolve a concrete URL:
   - Fetch the homepage HTML, extract the first product link → use that product ID
   - For `/search`, use `?q=camera` as a default query
4. Build the capture list:

```yaml
pages:
  - path: /
    name: Home
  - path: /search?q=camera
    name: Search Results
  - path: /product/<first-product-id>
    name: Product Detail
  - path: /cart
    name: Cart + Checkout
  - path: /login
    name: Login
  - path: /register
    name: Registration
```

Log the discovered pages and proceed.

### Step 4: Ensure Frontend is Running

1. Check if the frontend is already running:
   ```
   curl -s -o /dev/null -w "%{http_code}" http://localhost:<port>/
   ```
2. If HTTP 200 → frontend is up. Proceed.
3. If connection refused:
   a. Start the dev server: run `<dev-cmd>` in a background shell
   b. Poll every 2 seconds for up to 60 seconds until HTTP 200
   c. If timeout → **ERROR**: "Frontend did not start. Check `<dev-cmd>` output."

### Step 5: Inject Capture Script

1. Find the HTML head close tag in the frontend templates:
   - Read `src/frontend/templates/header.html`
   - Locate the `</head>` tag
2. **Before** `</head>`, inject:
   ```html
   <script src="https://mcp.figma.com/mcp/html-to-design/capture.js" async></script>
   ```
3. **Check if the server caches templates** (Go servers typically do):
   - Compare `curl http://localhost:<port>/` response before and after injection
   - If response unchanged → server needs restart
4. If restart needed:
   a. Kill the existing frontend process (`lsof -i :<port> -t | xargs kill`)
   b. Wait 2 seconds
   c. Restart with `<dev-cmd>` in background
   d. Poll for HTTP 200 (up to 60 seconds)
   e. Verify the capture script appears in the HTML response:
      ```
      curl -s http://localhost:<port>/ | grep -c "figma.com/mcp"
      ```
   f. If not present → **ERROR**: "Capture script not injected. Template may not include header.html."

**CRITICAL**: Record that the script was injected so Step 9 can clean it up. This is a temporary change — NEVER commit it.

### Step 6: Clear Old Frames (if --update)

If `--update` mode is active:

1. Call `use_figma` on the target file to remove all children from the current page:
   ```javascript
   const pg = figma.currentPage;
   for (const c of pg.children.slice()) c.remove();
   figma.notify('Cleared all frames for re-capture');
   ```
2. Log: "Cleared existing frames from Figma file"

### Step 7: Generate Capture IDs

For each page in the capture list:

1. Call `generate_figma_design` with `outputMode: "existingFile"` and the file key
2. Record the returned capture ID paired with the page path and name

All capture IDs can be generated in parallel (the tool supports this for existing files).

### Step 8: Capture Each Page

For each page, execute the capture sequence:

#### 8a. Open the Page

Use `open` (macOS) / `xdg-open` (Linux) to open the page with capture parameters:

```
open "http://localhost:<port><path>#figmacapture=<captureId>&figmaendpoint=https%3A%2F%2Fmcp.figma.com%2Fmcp%2Fcapture%2F<captureId>%2Fsubmit&figmadelay=<delay>"
```

**Tip**: For pages that share the same base URL path (e.g., opening `/product/ABC` when `/product/ABC` is already open), add a cache-busting query parameter `?_t=<timestamp>` to force a new tab/reload. Use `open -n` on macOS if available.

**Stagger opens** by ~2 seconds between pages to avoid overwhelming the browser and the capture endpoint.

#### 8b. Poll for Completion

For each capture ID, poll using `generate_figma_design` with `captureId`:

1. Wait `delay + 5000ms` after opening (give the page time to render and the script to serialize)
2. Poll every 5 seconds
3. Continue until status is `completed`
4. If still `pending` after 10 polls (50 seconds):
   - Re-open the page URL (browser may not have loaded the hash fragment)
   - Reset poll count and try again
5. If still pending after 2 re-open attempts → **WARN** and skip this page

Record the Figma node ID from the completed response (extract from the URL: `?node-id=X-Y` → node `X:Y`).

#### 8c. Track Results

Build a results table as captures complete:

```yaml
captures:
  - page: Home
    path: /
    status: completed
    node_id: "9:2"
    figma_url: "https://www.figma.com/design/<KEY>?node-id=9-2"
  - page: Search Results
    status: completed
    node_id: "11:2"
    ...
```

### Step 9: Clean Up (MANDATORY)

**This step MUST execute even if captures fail.**

1. **Remove the capture script** from `src/frontend/templates/header.html`:
   - Restore the original `</head>` without the `<script>` tag
   - Verify the file matches its pre-injection state (use string replacement to remove exactly the added line)

2. **Do NOT restart the server** after cleanup — the developer may be using it. The old templates (with the script) are still in memory, which is fine since the capture is complete.

3. **Verify cleanup**: Confirm the capture script line is no longer in `header.html`.

### Step 10: Update Design Reference Document

Read or create `docs/design/design.md` and update it with the new capture results.

For each captured page, update the **Figma Frame** field with the direct link and node ID:

```markdown
### <Page Name> (GET <path>)
- **Template**: `{{ define "<template>" }}` in `<template>.html`
- **Figma Frame**: [<Page Name>](https://www.figma.com/design/<KEY>?node-id=<X>-<Y>) (node `X:Y`)
```

Also update the **Routes → Template → Figma Mapping** table.

If pages were skipped (capture failed), mark them as `*Not yet captured*`.

### Step 11: Verify Captures

For each completed capture, run a quick verification:

1. Call `get_metadata` with the node ID (depth 1) to confirm the frame exists and has children
2. Check that the frame has reasonable dimensions (width > 100, height > 100)
3. If a frame appears empty or tiny → **WARN**: "Capture for <page> may be incomplete — verify in Figma"

### Step 12: Report Completion

```text
Capture Complete!

Figma File: <URL>
Captured: <N>/<total> pages

| Page | Route | Node | Status |
|------|-------|------|--------|
| Home | / | 9:2 | captured |
| Search Results | /search?q=camera | 11:2 | captured |
| Product Detail | /product/<id> | 14:2 | captured |
| Cart | /cart | 13:2 | captured |
| Login | /login | — | skipped (pending) |

Design doc: docs/design/design.md (updated)
Cleanup: capture script removed from header.html

Next steps:
  1. Open Figma to review captured screens
  2. Run /sp.design to create new screen designs using these as reference
  3. After code changes, run /sp.design-capture --update to re-sync
```

## Error Recovery

| Error | Recovery |
|-------|----------|
| Figma MCP not connected | Print connection instructions; abort |
| Frontend won't start | Check port conflicts, K8s port-forwards, env vars |
| Capture stays pending | Re-open page with cache-busting param; check browser console |
| Script not in HTML response | Server caches templates — needs restart |
| Frame captured at 0x0 or tiny | Page may have loading issues — increase `--delay` |
| cleanup failed | CRITICAL: Manually remove the `<script>` line from `header.html`; never commit it |

## Integration with Existing Commands

| Command | Relationship |
|---------|-------------|
| `/sp.design` | Creates NEW screen designs from PRDs/specs. **This command** captures EXISTING screens for reference. Use both together: capture first, then design new screens. |
| `/sp.design-capture --update` | Re-sync Figma after `/sp.implement` makes UI changes |
| `/sp.feature-build` | Can invoke this command in Phase 2.5 alongside `/sp.design` when existing screens need updating |
| `/sp.implement` | After implementation, run `--update` to refresh the Figma reference |

## Pipeline Position

```
Code changes (implement / manual edit)
    → /sp.design-capture --update (re-sync Figma with live UI)
    → /sp.design (create new screens from spec, using captured reference)
    → /sp.implement (build from designs, referencing Figma via design.md)
    → /sp.design-capture --update (verify final UI matches design intent)
```

## Capture Script Safety

The capture script (`https://mcp.figma.com/mcp/html-to-design/capture.js`) is:
- **Injected temporarily** into `header.html` during capture only
- **Removed immediately** after all captures complete (Step 9)
- **Never committed** to the repository
- **Safe**: It only reads DOM structure and styles; it does not modify the page or send data to any endpoint other than the Figma capture API

If the agent crashes mid-capture, the script may be left in `header.html`. A pre-commit hook or manual check should verify no Figma capture artifacts remain:
```bash
grep -r "figma.com/mcp" src/frontend/templates/ && echo "WARNING: Figma capture script still in templates"
```
