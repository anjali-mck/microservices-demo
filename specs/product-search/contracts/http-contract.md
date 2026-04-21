# HTTP Contract: Product Search

## Route

| Aspect | Detail |
|--------|--------|
| Method | `GET` |
| Path | `/search` |
| Query Params | `q` (string, required — empty redirects to `/`) |
| Response | HTML page (search results or redirect) |
| Template | `search` |

## Behavior

| Scenario | Response |
|----------|----------|
| `q` has value, matches products | 200 — search results page with product grid |
| `q` has value, no matches | 200 — search results page with empty state message |
| `q` is empty or missing | 302 redirect to `/` |
| gRPC error from ProductCatalogService | 500 — error page via `renderHTTPError` |

## Backend gRPC Dependency

Uses existing `SearchProducts` RPC on ProductCatalogService (see `specs/product-catalog-management/contracts/grpc-contract.md`).

```
SearchProducts(SearchProductsRequest{query: q}) → SearchProductsResponse{results: [Product]}
```

## Currency Conversion

Same pattern as homepage: `fe.convertCurrency(ctx, product.PriceUsd, currentCurrency(r))`.
