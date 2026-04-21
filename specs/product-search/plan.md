# Implementation Plan: Product Search

**Feature**: Product Search (PRD-01-02)
**Branch**: `product-search` (base: `main`)
**Services**: Frontend (Go) + ProductCatalogService (Go, gRPC)

## Architecture

```mermaid
flowchart LR
    Buyer["Buyer (Browser)"] -->|"GET /search?q=camera"| FE["Frontend :8080"]
    FE -->|"SearchProducts(query)"| PCS["ProductCatalogService :3550"]
    FE -->|"Convert(priceUsd, currency)"| CS["CurrencyService"]
    FE -->|"GetAds(contextKeys)"| AS["AdService"]
    FE -->|"render search.html"| Buyer
```

The frontend already connects to ProductCatalogService. The `SearchProducts` gRPC API is already implemented and tested (PRD-01-01). This feature adds the frontend layer only.

## Constitution Check

| Principle | Status | Notes |
|-----------|--------|-------|
| I. Proto-First | PASS | `SearchProducts` already in `pb/demo.proto` |
| II. Polyglot Independence | PASS | Frontend (Go) → ProductCatalogService (Go) via gRPC |
| III. gRPC Standards | PASS | Uses existing `pb.NewProductCatalogServiceClient` |
| X. gRPC Error Handling | PASS | Frontend renders error page on gRPC failure |
| XVI. Testing | NEEDS WORK | No handler test for search route yet |

## Files to Create/Modify

| File | Action | Purpose |
|------|--------|---------|
| `src/frontend/handlers.go` | MODIFY | Add `searchHandler` method |
| `src/frontend/rpc.go` | MODIFY | Add `searchProducts` helper |
| `src/frontend/main.go` | MODIFY | Register `GET /search` route |
| `src/frontend/templates/header.html` | MODIFY | Add search bar to top navigation |
| `src/frontend/templates/search.html` | CREATE | Search results page template |

## Handler Design

`searchHandler` follows the same pattern as `homeHandler`:

1. Extract `q` from `r.URL.Query().Get("q")`
2. If empty, `http.Redirect` to `/`
3. Call `fe.searchProducts(ctx, q)` → `[]*pb.Product`
4. Convert each product's price via `fe.convertCurrency`
5. Build `productView` slice (same struct as homeHandler)
6. Load currencies, cart size, ad
7. Render template `"search"` with query, result count, products, currencies, cart, ad

## Template Design

`search.html` reuses the same `h-card card` product grid from `home.html`:
- Includes `{{ template "header" . }}` and `{{ template "footer" . }}`
- Shows results header: "Search results for '<query>' (N items)"
- If no results: "No products found for '<query>'" + link to homepage
- Product cards identical to homepage grid (col-md-4, card image, name, price)
- Includes ad via `{{ template "ad" . }}`

## Search Bar Design

Added to `header.html` in the `sub-navbar` between the logo and cart:
- `<form>` with `method="GET"` `action="/search"`
- `<input name="q">` with placeholder "Search products..."
- Pre-fills `value` with `$.search_query` when on search results page
