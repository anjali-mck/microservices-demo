# Feature Specification: Product Search

**Feature Branch**: `product-search`
**Created**: 2026-04-12
**Status**: Draft
**Input**: `/sp.pdlc --confluence 510164993 --name "product-search" --jira FP-23 --no-jira-create --project FP --base main`

**Confluence**: PRD-01-02: Product Search (page 510164993, version 3)
**BRD**: BRD-01: Catalog & Product Discovery
**Jira**: FP-23 — As a buyer, I can search products from the frontend search bar
**Epic**: FP-17 — Catalog & Product Discovery

## User Scenarios & Testing

### User Story 1 - Search Products from Frontend (Priority: P1)

A buyer sees a search bar in the top navigation of the Online Boutique. They type a keyword (e.g., "camera") and press Enter. The frontend calls `SearchProducts` via gRPC, receives matching products, converts prices to the buyer's selected currency, and renders a search results page with matching products in a grid layout identical to the homepage.

**Why this priority**: This is the primary feature — without it, the `SearchProducts` gRPC API is unreachable from the UI. Buyers currently have no way to search.

**Independent Test**: Navigate to `/search?q=camera` and verify matching products display with correct prices.

**Acceptance Scenarios**:

1. **Given** the frontend is running, **When** a buyer types "camera" in the search bar and presses Enter, **Then** the browser navigates to `/search?q=camera` and displays Vintage Camera Lens and Film Camera with prices in the buyer's selected currency.
2. **Given** the search results page is rendered, **Then** the search bar is visible in the top navigation with the current query pre-filled.
3. **Given** search results are returned, **Then** a header reads "Search results for 'camera' (2 items)".
4. **Given** the buyer is on any page (home, product detail, cart), **Then** the search bar is visible and functional in the top navigation.

---

### User Story 2 - No Results Empty State (Priority: P1)

A buyer searches for a keyword that matches no products. The search results page displays a friendly message with a link back to the homepage.

**Why this priority**: Essential UX — without this, buyers see a blank page on no-match queries.

**Independent Test**: Navigate to `/search?q=xyznonexistent` and verify the empty state message appears.

**Acceptance Scenarios**:

1. **Given** no products match the query, **When** the search results render, **Then** the page shows "No products found for 'xyznonexistent'" with a "Browse all products" link to `/`.
2. **Given** the no-results page, **Then** the search bar retains the query for easy modification.

---

### User Story 3 - Empty Query Redirect (Priority: P2)

A buyer submits the search form with an empty query. They are redirected to the homepage rather than seeing an empty search results page.

**Why this priority**: Edge case UX polish. Lower priority because it doesn't block core functionality.

**Independent Test**: Navigate to `/search?q=` and verify redirect to `/`.

**Acceptance Scenarios**:

1. **Given** the buyer submits the search bar with no text, **When** the request hits `/search?q=`, **Then** the frontend redirects (302) to `/`.

---

### Edge Cases

- What happens when ProductCatalogService is unavailable? Frontend renders the error page via `renderHTTPError`.
- What happens with special characters in the query (e.g., `<script>`)? Treated as literal characters by `strings.Contains`; HTML-escaped by Go templates on render.
- What happens with very long query strings? Processed as-is by the backend; no validation.
- What happens when the search template fails to render (e.g., missing sub-template)? The handler executes the template into a buffer; on error it falls through to `renderHTTPError` with a 500 page instead of returning a blank response. (See FP-25.)

## Requirements

### Functional Requirements

- **FR-001**: System MUST display a search bar in the top navigation (header) on all pages.
- **FR-002**: System MUST route search submissions to `GET /search?q=<query>`.
- **FR-003**: System MUST call `SearchProducts` gRPC API with the query parameter and display matching products.
- **FR-004**: System MUST convert product prices to the buyer's selected currency before display.
- **FR-005**: System MUST display a results header showing the query and result count.
- **FR-006**: System MUST display a friendly empty state when no products match, with a link to the homepage.
- **FR-007**: System MUST redirect to the homepage when the query is empty.
- **FR-008**: System MUST display contextual ads on the search results page.
- **FR-009**: Search results MUST use the same product card layout as the homepage grid.

### Key Entities

- **Product**: id, name, description, picture, priceUsd, categories (same as PRD-01-01)
- **SearchProductsRequest**: query (string)
- **SearchProductsResponse**: results (repeated Product)

## Success Criteria

### Measurable Outcomes

- **SC-001**: Buyer can type a keyword in the search bar and see matching products on a results page.
- **SC-002**: Search bar is visible on all pages (home, product detail, cart, search results).
- **SC-003**: No-results page shows friendly empty state with link to homepage.
- **SC-004**: Prices on search results are displayed in the buyer's selected currency.
- **SC-005**: Empty query redirects to homepage.
- **SC-006**: Search results page includes contextual ads.
