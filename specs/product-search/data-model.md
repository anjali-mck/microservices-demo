# Data Model: Product Search

Reuses the Product and Money entities from PRD-01-01 (Product Catalog Management).
See `specs/product-catalog-management/data-model.md` for full entity definitions.

## Search-Specific Messages

### SearchProductsRequest

| Field | Type | Description |
|-------|------|-------------|
| `query` | string | Keyword to search for in product name/description |

### SearchProductsResponse

| Field | Type | Description |
|-------|------|-------------|
| `results` | repeated Product | Products matching the query |

## Frontend View Model

### productView (Go struct, defined inline in handler)

| Field | Type | Description |
|-------|------|-------------|
| `Item` | `*pb.Product` | Product from search results |
| `Price` | `*pb.Money` | Price converted to buyer's selected currency |

### Template Data (map passed to search.html)

| Key | Type | Description |
|-----|------|-------------|
| `products` | `[]productView` | Search results with converted prices |
| `query` | `string` | The search query string |
| `result_count` | `int` | Number of matching products |
| `user_currency` | `string` | Buyer's selected currency code |
| `currencies` | `[]string` | Available currencies for selector |
| `cart_size` | `int` | Items in cart (for cart badge) |
| `ad` | `*pb.Ad` | Contextual ad |
