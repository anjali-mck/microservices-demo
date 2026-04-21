# Master Specification - Online Boutique Microservices Demo

**Owner Squad**: Platform Team
**Service Repo**: [https://github.com/GoogleCloudPlatform/microservices-demo](https://github.com/GoogleCloudPlatform/microservices-demo)
**Last Updated**: 2026-04-14
**Personas Covered**: End users (shoppers), internal services, platform operators
**Constitution Version**: 1.3.0
**PRD Source(s)**: `README.md`, `pb/demo.proto`, `kubernetes-manifests/`

> This file is maintained by the `sp.sync-master-spec` command.
> Do not manually edit — run `/sp.sync-master-spec` to sync after implementing a feature.

---

## About This Document

This Master Specification defines **what capabilities** the Online Boutique application provides.
It is organized by business capabilities (service-mapped) and describes the integration patterns
(gRPC APIs, HTTP routes, events) that enable those capabilities.

**Relationship to Constitution**:

- **Constitution** (`constitution.md`) defines **HOW to build** (technical standards, principles, patterns)
- **Master Spec** (this document) defines **WHAT to build** (business capabilities, integration patterns)

---

## Capability Catalogue

| Cap Id    | Capability Name              | Owned By                   | Summary                                                                          | Status      |
| --------- | ---------------------------- | -------------------------- | -------------------------------------------------------------------------------- | ----------- |
| OB-001    | Product Catalog              | productcatalogservice (Go) | Browse, search, and retrieve product details from a static catalog               | Implemented |
| OB-002    | Shopping Cart                | cartservice (C#) + Redis   | Add, update, and retrieve cart items; empty cart after checkout                  | Implemented |
| OB-003    | Checkout & Order Placement   | checkoutservice (Go)       | Orchestrates cart retrieval, currency conversion, payment, shipping, and email   | Implemented |
| OB-004    | Currency Conversion          | currencyservice (Node.js)  | Convert monetary amounts between currencies using real ECB exchange rate data    | Implemented |
| OB-005    | Payment Processing           | paymentservice (Node.js)   | Charge a credit card (mock) and return a transaction ID                          | Implemented |
| OB-006    | Shipping & Fulfillment       | shippingservice (Go)       | Estimate shipping cost and trigger mock order shipment                           | Implemented |
| OB-007    | Email Notifications          | emailservice (Python)      | Send order confirmation emails (mock) after successful checkout                  | Implemented |
| OB-008    | Product Recommendations      | recommendationservice (Py) | Suggest other products based on items in the user's cart                         | Implemented |
| OB-009    | Contextual Advertising       | adservice (Java)           | Return relevant text ads based on product context keywords                       | Implemented |
| OB-010    | Frontend & User Experience   | frontend (Go)              | HTTP web interface that aggregates all service calls for the shopping experience  | Implemented |
| OB-011    | User Authentication          | authservice (Go)           | Register, login, and retrieve users via gRPC (username-only V1, scalable to V2)  | In Progress |
| OB-012    | Order Management             | orderservice (Go)          | Persist, retrieve, and manage order lifecycle (create, list, detail, status)      | Implemented |

**Status Legend**:

- Implemented — Live and functional
- Planned — In roadmap, not yet started
- In Progress — Currently under development
- Deprecated — No longer supported

---

## Table of Contents

### Business Capabilities

1. [Product Catalog](#1-product-catalog)
2. [Shopping Cart](#2-shopping-cart)
3. [Checkout & Order Placement](#3-checkout--order-placement)
4. [Currency Conversion](#4-currency-conversion)
5. [Payment Processing](#5-payment-processing)
6. [Shipping & Fulfillment](#6-shipping--fulfillment)
7. [Email Notifications](#7-email-notifications)
8. [Product Recommendations](#8-product-recommendations)
9. [Contextual Advertising](#9-contextual-advertising)
10. [Frontend & User Experience](#10-frontend--user-experience)

### Meta Sections

1. [User Authentication](#11-user-authentication)
2. [Order Management](#12-order-management)
3. [Adding New Capabilities](#adding-new-capabilities)
3. [Integration Pattern Templates](#integration-pattern-templates)
4. [Document Maintenance](#document-maintenance)

---

## 1. Product Catalog

### gRPC APIs

#### 1.1 List Products

**User Story**: As a shopper, I want to browse all available products so that I can discover items to purchase.

**Service**: `productcatalogservice`

**Business Requirements**:
- System returns all products from the catalog with name, description, price, and image URL
- System does not require authentication to list products (public catalog)
- System supports product data refresh at runtime without service restart (hot reload)

**Implementation Details**:
- **RPC**: `ListProducts(Empty) → ListProductsResponse`
- **Response**: `ListProductsResponse { products: [Product] }`
- **Product fields**: `id`, `name`, `description`, `picture`, `price_usd`, `categories`
- **Data source**: `products.json` embedded in the service binary
- **Performance SLO**: P95 < 100ms
- **Error codes**:
  - `INTERNAL` — JSON parse failure or file I/O error

#### 1.2 Get Single Product

**User Story**: As a shopper, I want to view full details of a specific product so that I can make an informed purchase decision.

**Business Requirements**:
- System returns complete product details for a valid product ID
- System returns NOT_FOUND for unknown product IDs
- Product data includes all catalog fields including all image URLs

**Implementation Details**:
- **RPC**: `GetProduct(GetProductRequest) → Product`
- **Request**: `GetProductRequest { id: string }`
- **Error codes**:
  - `NOT_FOUND` — product ID does not exist
  - `INVALID_ARGUMENT` — empty product ID
- **Performance SLO**: P95 < 50ms

#### 1.3 Search Products

**User Story**: As a shopper, I want to search products by keyword so that I can quickly find what I'm looking for.

**Business Requirements**:
- System returns products whose name or description matches the query string (case-insensitive)
- System returns an empty list (not an error) when no products match
- System validates that query string is non-empty

**Implementation Details**:
- **RPC**: `SearchProducts(SearchProductsRequest) → SearchProductsResponse`
- **Request**: `SearchProductsRequest { query: string }`
- **Matching**: Case-insensitive substring match on `name` and `description`
- **Error codes**:
  - `INVALID_ARGUMENT` — empty query string
- **Performance SLO**: P95 < 100ms

---

## 2. Shopping Cart

### gRPC APIs

#### 2.1 Add Item to Cart

**User Story**: As a shopper, I want to add products to my cart so that I can collect items before checkout.

**Service**: `cartservice`

**Business Requirements**:
- System adds the specified product and quantity to the user's cart (Redis-backed)
- System creates a new cart if one does not exist for the user session
- Adding an existing product increases its quantity (not duplicate items)
- User identity is a string session ID generated by the frontend (no authentication)

**Implementation Details**:
- **RPC**: `AddItem(AddItemRequest) → Empty`
- **Request**: `AddItemRequest { user_id: string, item: CartItem }`
- **CartItem fields**: `product_id: string, quantity: int32`
- **Storage**: Redis hash keyed by `user_id`
- **Error codes**:
  - `INVALID_ARGUMENT` — missing user_id, product_id, or invalid quantity
  - `INTERNAL` — Redis write failure

#### 2.2 Get Cart

**User Story**: As a shopper, I want to view my current cart so that I can review items before checkout.

**Business Requirements**:
- System returns all items in the user's cart with product IDs and quantities
- System returns an empty cart (not an error) if no cart exists for the user
- Frontend enriches the cart response with product details from productcatalogservice

**Implementation Details**:
- **RPC**: `GetCart(GetCartRequest) → Cart`
- **Request**: `GetCartRequest { user_id: string }`
- **Response**: `Cart { user_id: string, items: [CartItem] }`
- **Error codes**:
  - `INVALID_ARGUMENT` — missing user_id
  - `INTERNAL` — Redis read failure

#### 2.3 Empty Cart

**User Story**: As a checkout service, I want to empty a user's cart after successful order placement so that the cart is clean for the next shopping session.

**Business Requirements**:
- System deletes all items from the user's cart
- Operation is idempotent — emptying an already-empty cart returns success
- Triggered by checkoutservice after successful checkout

**Implementation Details**:
- **RPC**: `EmptyCart(EmptyCartRequest) → Empty`
- **Request**: `EmptyCartRequest { user_id: string }`
- **Error codes**:
  - `INVALID_ARGUMENT` — missing user_id
  - `INTERNAL` — Redis delete failure

---

## 3. Checkout & Order Placement

### gRPC APIs

#### 3.1 Place Order

**User Story**: As a shopper, I want to place an order so that my selected items are purchased and shipped to me.

**Service**: `checkoutservice`

**Business Requirements**:
- System retrieves the user's current cart items
- System calls currencyservice to convert all item prices to the user's requested currency
- System calls shippingservice to calculate shipping cost
- System calls paymentservice to charge the user's credit card
- System calls emailservice to send an order confirmation
- System calls cartservice to empty the user's cart after successful payment
- System returns a complete order summary including order ID, all items, costs, and shipping tracking
- System fails the entire checkout if payment fails (no partial orders)
- System propagates deadline context to all downstream calls

**Implementation Details**:
- **RPC**: `PlaceOrder(PlaceOrderRequest) → PlaceOrderResponse`
- **Request**: `PlaceOrderRequest { user_id, user_currency, address, email, credit_card }`
- **Response**: `PlaceOrderResponse { order: OrderResult }`
- **OrderResult fields**: `order_id`, `shipping_tracking_id`, `shipping_cost`, `shipping_address`, `items`
- **Orchestration sequence**:
  1. `GetCart(user_id)` → retrieve items
  2. `GetProduct(product_id)` for each item → enrich with catalog data
  3. `Convert(price, user_currency)` for each item + shipping
  4. `GetQuote(address, items)` → shipping cost
  5. `Charge(amount, credit_card)` → transaction ID
  6. `ShipOrder(address, items)` → tracking ID
  7. `SendOrderConfirmation(email, order)` → confirmation
  8. `EmptyCart(user_id)` → clean up
- **Error codes**:
  - `INVALID_ARGUMENT` — missing required fields
  - `INTERNAL` — payment or shipping failure
  - `DEADLINE_EXCEEDED` — downstream service timeout
- **Performance SLO**: P95 < 5s (multiple sequential downstream calls)

---

## 4. Currency Conversion

### gRPC APIs

#### 4.1 Get Supported Currencies

**User Story**: As a user, I want to see which currencies are available so that I can choose my preferred currency for shopping.

**Service**: `currencyservice`

**Business Requirements**:
- System returns a list of all supported currency codes (ISO 4217)
- Data is sourced from European Central Bank XML feed
- No authentication required

**Implementation Details**:
- **RPC**: `GetSupportedCurrencies(Empty) → GetSupportedCurrenciesResponse`
- **Response**: `GetSupportedCurrenciesResponse { currency_codes: [string] }`
- **Performance SLO**: P95 < 50ms

#### 4.2 Convert Currency

**User Story**: As a checkout service, I want to convert product prices to the user's chosen currency so that shoppers see prices in their preferred currency.

**Business Requirements**:
- System converts a given Money amount from one currency to another
- Uses real exchange rate data fetched from ECB (updated on service startup)
- All conversions happen via USD as the base currency
- Returns converted amount in the target currency with correct decimal precision

**Implementation Details**:
- **RPC**: `Convert(CurrencyConversionRequest) → Money`
- **Request**: `CurrencyConversionRequest { from: Money, to_code: string }`
- **Money fields**: `currency_code: string, units: int64, nanos: int32`
- **Error codes**:
  - `INVALID_ARGUMENT` — unsupported currency code, invalid money fields
- **Performance SLO**: P95 < 50ms

---

## 5. Payment Processing

### gRPC APIs

#### 5.1 Charge Credit Card

**User Story**: As the checkout service, I want to charge the user's credit card so that payment is collected before fulfilling the order.

**Service**: `paymentservice`

**Business Requirements**:
- System accepts credit card details and a charge amount
- System validates the card number format using Luhn algorithm
- System returns a transaction ID for the successful charge
- This is a mock implementation — no real payment processor is called
- System MUST NOT log any card details (number, CVV, expiry)

**Implementation Details**:
- **RPC**: `Charge(ChargeRequest) → ChargeResponse`
- **Request**: `ChargeRequest { amount: Money, credit_card: CreditCardInfo }`
- **CreditCardInfo fields**: `credit_card_number`, `credit_card_cvv`, `credit_card_expiration_year`, `credit_card_expiration_month`
- **Response**: `ChargeResponse { transaction_id: string }`
- **Validation**: Luhn algorithm check on card number; expiry date not in the past
- **Mock behavior**: Returns UUID as transaction ID for any valid-format card
- **Error codes**:
  - `INVALID_ARGUMENT` — invalid card number (Luhn check fail), expired card
  - `INTERNAL` — unexpected processing error
- **Performance SLO**: P95 < 200ms

---

## 6. Shipping & Fulfillment

### gRPC APIs

#### 6.1 Get Shipping Quote

**User Story**: As a shopper, I want to see the shipping cost before completing my purchase so that I can make an informed decision.

**Service**: `shippingservice`

**Business Requirements**:
- System calculates a shipping cost estimate based on cart items and destination address
- Cost is returned as a Money value in USD
- This is a mock calculation — cost is based on item count, not real carrier rates

**Implementation Details**:
- **RPC**: `GetQuote(GetQuoteRequest) → GetQuoteResponse`
- **Request**: `GetQuoteRequest { address: Address, items: [CartItem] }`
- **Response**: `GetQuoteResponse { cost_usd: Money }`
- **Mock formula**: `$8.99 base + $0.01 * total_item_count`
- **Error codes**:
  - `INVALID_ARGUMENT` — missing address or items
- **Performance SLO**: P95 < 100ms

#### 6.2 Ship Order

**User Story**: As the checkout service, I want to trigger order shipment so that items are dispatched after payment.

**Business Requirements**:
- System records the shipment and returns a tracking ID
- Mock implementation — no real shipping carrier is called

**Implementation Details**:
- **RPC**: `ShipOrder(ShipOrderRequest) → ShipOrderResponse`
- **Request**: `ShipOrderRequest { address: Address, items: [CartItem] }`
- **Response**: `ShipOrderResponse { tracking_id: string }`
- **Mock behavior**: Returns UUID as tracking ID
- **Error codes**:
  - `INVALID_ARGUMENT` — missing address or items

---

## 7. Email Notifications

### gRPC APIs

#### 7.1 Send Order Confirmation

**User Story**: As a shopper, I want to receive an order confirmation email so that I have a record of my purchase.

**Service**: `emailservice`

**Business Requirements**:
- System sends an order confirmation email to the provided address after checkout
- Email contains order summary, items purchased, shipping details, and total cost
- This is a mock implementation — no real email is sent
- System MUST NOT log full email addresses

**Implementation Details**:
- **RPC**: `SendOrderConfirmation(SendOrderConfirmationRequest) → Empty`
- **Request**: `SendOrderConfirmationRequest { email: string, order: OrderResult }`
- **Mock behavior**: Logs a summary without the full email address; renders an HTML template
- **Error codes**:
  - `INVALID_ARGUMENT` — missing email or order
  - `INTERNAL` — template rendering failure
- **Performance SLO**: P95 < 500ms (async rendering)

---

## 8. Product Recommendations

### gRPC APIs

#### 8.1 Get Product Recommendations

**User Story**: As a shopper browsing a product, I want to see related product recommendations so that I can discover other items I might like.

**Service**: `recommendationservice`

**Business Requirements**:
- System returns a list of recommended product IDs based on the current user's cart
- Recommendations are randomly selected from the catalog excluding already-carted items
- No ML model required — random selection is acceptable for demo purposes
- System fetches the full product catalog from productcatalogservice to pick from

**Implementation Details**:
- **RPC**: `ListRecommendations(ListRecommendationsRequest) → ListRecommendationsResponse`
- **Request**: `ListRecommendationsRequest { user_id: string, product_ids: [string] }`
- **Response**: `ListRecommendationsResponse { product_ids: [string] }`
- **Algorithm**: Fetch all products; randomly return up to 5 that are NOT in `product_ids`
- **Error codes**:
  - `INVALID_ARGUMENT` — missing user_id
  - `INTERNAL` — failure calling productcatalogservice
- **Performance SLO**: P95 < 500ms

---

## 9. Contextual Advertising

### gRPC APIs

#### 9.1 Get Ads

**User Story**: As a user browsing the store, I want to see relevant advertisements so that I discover promotions and related products.

**Service**: `adservice`

**Business Requirements**:
- System returns relevant text ads based on a list of context keywords (product categories)
- When no keywords match, system returns random ads from the catalog
- Ads are hardcoded — no real ad network integration

**Implementation Details**:
- **RPC**: `GetAds(AdRequest) → AdResponse`
- **Request**: `AdRequest { context_keys: [string] }`
- **Response**: `AdResponse { ads: [Ad] }`
- **Ad fields**: `redirect_url: string, text: string`
- **Matching**: Keyword-to-ad map lookup; fallback to random selection
- **Performance SLO**: P95 < 100ms
- **Error codes**:
  - `INTERNAL` — unexpected error in ad selection

---

## 10. Frontend & User Experience

### HTTP Routes

The `frontend` service exposes HTTP routes for the browser UI. It acts as an API gateway,
translating HTTP requests into gRPC calls to downstream services.

**UI fidelity**: For features with **`specs/<feature>/design.md`**, templates and CSS MUST align with that handoff and **`.cursor/rules/active-rules/design-patterns.mdc`** (token-accurate implementation — see Constitution Principle XI).

#### 10.1 Homepage (Product Listing)

- **Route**: `GET /`
- **Behavior**: Lists all products (productcatalogservice), shows ads (adservice), shows
  recommendations (recommendationservice), shows current currency
- **Session**: Auto-generates session cookie for cart identity

#### 10.2 Product Detail Page

- **Route**: `GET /product/{id}`
- **Behavior**: Retrieves product (productcatalogservice), shows recommendations, shows ads
  based on product categories

#### 10.2.1 Product Search

- **Route**: `GET /search?q={query}`
- **Behavior**: Calls SearchProducts (productcatalogservice) with the query, converts prices
  to user currency (currencyservice), displays matching products in homepage grid layout,
  shows contextual ads (adservice). Empty query redirects to homepage. No-match shows
  friendly empty state with link to browse all products.
- **Search bar**: Visible in top navigation on all pages (header.html)

#### 10.3 Add to Cart

- **Route**: `POST /cart`
- **Behavior**: Adds item to cart (cartservice), redirects to cart page

#### 10.4 View Cart

- **Route**: `GET /cart`
- **Behavior**: Retrieves cart (cartservice), enriches with product details
  (productcatalogservice), converts prices (currencyservice), shows recommendations

#### 10.5 Checkout

- **Route**: `POST /cart/checkout`
- **Behavior**: Calls checkoutservice with cart, address, email, credit card data;
  redirects to order confirmation on success

#### 10.6 Order Confirmation

- **Route**: `GET /order`
- **Behavior**: Displays order confirmation with tracking ID and itemized receipt

#### 10.7 Currency Selection

- **Route**: `POST /setCurrency`
- **Behavior**: Sets currency preference cookie, redirects to previous page;
  all subsequent price displays use selected currency

---

## 11. User Authentication

### gRPC APIs

#### 11.1 Register User

**User Story**: As a new visitor, I want to register with a username so that I get a persistent identity for my cart and orders.

**Service**: `authservice`

**Business Requirements**:
- System accepts a unique username and creates a new user record
- System returns a user_id and username upon successful registration
- V1 is username-only; V2 will add password, email, OAuth (fields 3-5 reserved in proto)

**Implementation Details**:
- **RPC**: `Register(RegisterRequest) → RegisterResponse`
- **Request**: `RegisterRequest { username: string }`
- **Response**: `RegisterResponse { user_id: string, username: string }`
- **Port**: 5150
- **Error codes**:
  - `ALREADY_EXISTS` — username is taken
  - `INVALID_ARGUMENT` — empty or invalid username
- **Performance SLO**: P95 < 200ms

#### 11.2 Login User

**User Story**: As a returning user, I want to log in with my username so that I can access my cart and order history.

**Business Requirements**:
- System accepts a username and returns the user identity if found
- V1 has no password check (username-only); V2 will add credential verification

**Implementation Details**:
- **RPC**: `Login(LoginRequest) → LoginResponse`
- **Request**: `LoginRequest { username: string }`
- **Response**: `LoginResponse { user_id: string, username: string }`
- **Error codes**:
  - `NOT_FOUND` — username does not exist
  - `INVALID_ARGUMENT` — empty username
- **Performance SLO**: P95 < 100ms

#### 11.3 Get User

**User Story**: As the frontend, I want to look up a user by ID so that I can display their profile and verify their session.

**Business Requirements**:
- System returns user details for a valid user_id
- Response includes created_at timestamp for profile display

**Implementation Details**:
- **RPC**: `GetUser(GetUserRequest) → GetUserResponse`
- **Request**: `GetUserRequest { user_id: string }`
- **Response**: `GetUserResponse { user_id: string, username: string, created_at: int64 }`
- **Error codes**:
  - `NOT_FOUND` — user_id does not exist
  - `INVALID_ARGUMENT` — empty user_id
- **Performance SLO**: P95 < 50ms

### Implementation Status

- **Contract**: Defined in `pb/demo.proto` (FP-28 — complete)
- **Go stubs**: Generated in `src/authservice/genproto/`, `src/frontend/genproto/`
- **Service implementation**: `src/authservice/` with main.go, handler.go, PostgreSQL (FP-29 — complete)
- **Dockerfile**: Multi-stage build with grpc_health_probe (FP-29 — complete)
- **K8s manifests**: `kubernetes-manifests/authservice.yaml` with PostgreSQL sidecar (FP-29 — complete)
- **Frontend integration**: Pending (FP-30, FP-31)

---

## 12. Order Management

### gRPC APIs

#### 12.1 Create Order

**User Story**: As the checkout service, I want to persist an order after successful payment so that buyers can retrieve their purchase history.

**Service**: `orderservice`

**Business Requirements**:
- System persists a complete order record with items, shipping, payment, and totals
- Order is created only after successful payment and shipment
- Returns the created Order with generated order_id and CONFIRMED status

**Implementation Details**:
- **RPC**: `CreateOrder(CreateOrderRequest) → Order`
- **Request**: `CreateOrderRequest { user_id, email, order_result (from checkout), currency_code, payment_method, transaction_id }`
- **Port**: 5250
- **Error codes**:
  - `INVALID_ARGUMENT` — missing required fields
  - `INTERNAL` — database write failure
- **Performance SLO**: P95 < 300ms

#### 12.2 List Orders

**User Story**: As an authenticated buyer, I want to view my order history so that I can track past purchases.

**Business Requirements**:
- System returns orders for a given user_id, sorted newest first
- Supports cursor-based pagination (page_size, page_token)
- Returns empty list (not error) when user has no orders

**Implementation Details**:
- **RPC**: `ListOrders(ListOrdersRequest) → ListOrdersResponse`
- **Request**: `ListOrdersRequest { user_id, page_size (default 20), page_token }`
- **Response**: `ListOrdersResponse { orders: [Order], next_page_token }`
- **Error codes**:
  - `INVALID_ARGUMENT` — empty user_id or invalid page_token
  - `UNAVAILABLE` — database unavailable
- **Performance SLO**: P95 < 200ms

#### 12.3 Get Order

**User Story**: As an authenticated buyer, I want to view full details of a specific order including status timeline and item details.

**Business Requirements**:
- System returns complete order details for a valid order_id owned by the requesting user_id
- Returns NOT_FOUND for invalid order IDs AND for orders belonging to other users (no information leak)

**Implementation Details**:
- **RPC**: `GetOrder(GetOrderRequest) → Order`
- **Request**: `GetOrderRequest { order_id, user_id }`
- **Error codes**:
  - `NOT_FOUND` — order does not exist or belongs to different user
  - `INVALID_ARGUMENT` — empty order_id or user_id
- **Performance SLO**: P95 < 100ms

#### 12.4 Update Order Status

**User Story**: As the shipping webhook handler, I want to update an order's status so buyers see current delivery progress.

**Business Requirements**:
- System updates order status and appends to status_history audit trail
- Status transitions are forward-only (CONFIRMED → SHIPPED → DELIVERED), except CANCELLED
- Returns updated Order with full status_history

**Implementation Details**:
- **RPC**: `UpdateOrderStatus(UpdateOrderStatusRequest) → Order`
- **Request**: `UpdateOrderStatusRequest { order_id, status, tracking_url }`
- **Error codes**:
  - `NOT_FOUND` — order does not exist
  - `INVALID_ARGUMENT` — invalid status transition
- **Performance SLO**: P95 < 200ms

### Implementation Status

- **Contract**: Defined in `pb/demo.proto` (FP-36 — complete)
- **Go stubs**: Generated in `src/orderservice/genproto/`, `src/frontend/genproto/`, `src/checkoutservice/genproto/`
- **Service implementation**: Implemented (`src/orderservice/`; see `specs/orderservice-grpc/spec.md`, FP-37)
- **Checkout integration**: Implemented (`checkoutservice` calls `OrderService/CreateOrder` when order service is configured; FP-38)
- **Frontend pages**: Implemented — order history list (**FP-39**, `specs/order-history-list/spec.md`); order detail with timeline and catalog enrichment (**FP-40**, `specs/order-detail-fp40/spec.md`)

---

## Adding New Capabilities

This section provides a step-by-step guide for adding new capabilities to the Master Specification.

### Prerequisites

Before adding a new capability:

1. Review **Constitution** (`constitution.md`) for technical standards
2. Update **`pb/demo.proto`** for new gRPC RPC methods (Principle I: Proto-First)
3. Regenerate `genproto/` stubs
4. Update **`kubernetes-manifests/`** if adding a new service
5. Update **`skaffold.yaml`** if adding a new service image

### Update Checklist

When adding a capability:

- Capability added to Capability Catalogue table
- `pb/demo.proto` updated with new RPC and message types
- `genproto/` regenerated
- `kubernetes-manifests/` updated if new service
- `skaffold.yaml` updated if new service
- Performance SLOs defined
- Last Updated date updated (top of file)
- Constitution version verified (top of file)

---

## Integration Pattern Templates

Reference `documentation/master-spec-template.md` for templates (create when needed).

---

## Document Maintenance

### Update Triggers

**Update Master Spec When**:

- New capability planned or implemented
- New gRPC RPC method added, modified, or deprecated
- Service language or framework changed
- New service added to the platform
- Performance SLOs changed

**Update Constitution When**:

- New principle added
- Technical standard changed
- New language/framework added to the polyglot stack
- Deployment model changed

---

**Last Reviewed**: 2026-04-13
**Owner**: Platform Team
**Updated By**: SDD pass for FP-36 (OrderService Proto Contract, Jira FP-36) — OrderService gRPC contract in pb/demo.proto
