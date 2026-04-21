# Design Reference — Online Boutique (Existing Screens)

## Figma File
- **URL**: https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt
- **Created**: 2026-04-13
- **Status**: Reference baseline — live-captured from running frontend
- **Purpose**: Visual reference for all implemented screens; use as the foundation when designing new features
- **Capture method**: Figma `generate_figma_design` (HTML-to-Design) from `localhost:8080`

---

## Screens

### 1. Home (GET /)
- **Template**: `{{ define "home" }}` in `home.html`
- **Figma Frame**: [Home](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=9-2) (node `9:2`)
- **Layout**:
  - Header (promo bar + currency selector, nav bar with logo + search + cart)
  - Hero jumbotron with logo and tagline
  - "Hot Products" label
  - 3-column product card grid (9 products: image, name, price)
  - Footer (disclaimer)
- **Key elements**: Product cards with hover overlay, teal accent color, centered grid

### 2. Search Results (GET /search?q=...)
- **Template**: `{{ define "search" }}` in `search.html`
- **Figma Frame**: [Search Results](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=11-2) (node `11:2`)
- **Layout**:
  - Header (same as home)
  - Search heading showing query and result count
  - Product card grid (same card component as home)
  - Ad banner (blue info alert)
  - Footer
- **States to design for new features**:
  - Results found (shown)
  - No results / empty state ("No products found for '...'" with "Browse all products" link)

### 3. Product Detail (GET /product/{id})
- **Template**: `{{ define "product" }}` in `product.html`
- **Figma Frame**: [Product Detail](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=14-2) (node `14:2`)
- **Layout**:
  - Header
  - Two-column: large product image | product info (name, price, description, quantity selector, "Add to Cart" button)
  - Recommendations section (4 product cards)
  - Ad banner
  - Footer
- **Key interactions**: Quantity dropdown (1-5, 10), "Add to Cart" button (POST /cart)

### 4. Cart + Checkout (GET /cart)
- **Template**: `{{ define "cart" }}` in `cart.html`
- **Figma Frame**: [Cart + Checkout](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=13-2) (node `13:2`)
- **Layout**:
  - Header
  - Gray background cart area:
    - Cart header (item count + "Empty cart" / "Keep browsing" buttons)
    - Cart items (thumbnail, name, SKU, quantity, price per item)
    - Totals (shipping cost + total cost)
    - Checkout form (email, address, city/state/country, credit card fields, "Place Order" button)
  - Recommendations section
  - Footer
- **States to design for new features**:
  - Cart with items (shown)
  - Empty cart ("Your shopping cart is empty!" with "Browse Products" button)
- **Form fields**: E-mail, Street Address, Zip Code, City, State, Country, Credit Card Number, Month, Year, CVV

### 5. Login (GET /login)
- **Template**: `{{ define "login" }}` in `login.html`
- **Figma Frame**: [Login](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=19-2) (node `19:2`)
- **Layout**:
  - Header
  - Centered login form:
    - "Sign In" heading
    - Username input
    - Password input
    - "Sign In" button (primary)
    - Link to registration page
  - Footer
- **States**: Default, Error (invalid credentials)

### 6. Registration (GET /register)
- **Template**: `{{ define "register" }}` in `register.html`
- **Figma Frame**: [Registration](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=20-2) (node `20:2`)
- **Layout**:
  - Header
  - Centered registration form:
    - "Create Account" heading
    - Username input
    - Password input
    - Confirm Password input
    - "Register" button (primary)
    - Link to login page
  - Footer
- **States**: Default, Error (validation), Success (redirect to login)

### 7. Error Page
- **Template**: `{{ define "error" }}` in `error.html`
- **Figma Frame**: *Not yet captured*
- **Layout**:
  - Header
  - Light gray content area:
    - "Uh, oh!" heading (red)
    - Debug description
    - HTTP status display
    - Error details box (red-bordered)
  - Footer

### 8. Order Confirmation (GET /order via POST /cart/checkout)
- **Template**: `{{ define "order" }}` in `order.html`
- **Figma Frame**: *Not yet captured* (requires checkout flow)
- **Layout**:
  - Header
  - Gray background centered content:
    - "Your order is complete!" heading
    - Order Confirmation ID
    - Shipping Tracking ID
    - Shipping Cost
    - Total Paid
    - "Keep Browsing" button
  - Recommendations section
  - Footer

---

## Shared Components

| Component | Used in | Notes |
|-----------|---------|-------|
| **Header** | All pages | Two-tier: promo bar (free shipping + currency) + nav bar (logo, search, cart badge) |
| **Footer** | All pages | Single-line disclaimer |
| **Product Card** | Home, Search, Recommendations | Image + name + price; hover darkens image |
| **Recommendations** | Product, Cart, Order | "Other Products" section with 4 cards |
| **Ad Banner** | Search, Product | Blue info-style alert with ad text and link |
| **Button (Primary)** | All forms | Teal (#4CC8C6), white text, 4px radius |
| **Button (Secondary)** | Cart | Gray, white text |

## Visual Language

| Token | Value |
|-------|-------|
| **Primary accent** | Teal `#4CC8C6` (rgb 0.30, 0.78, 0.78) |
| **Error** | Red `#DB3545` |
| **Text primary** | Dark `#333333` |
| **Text secondary** | Gray `#999999` |
| **Background** | Light gray `#F5F5F5` |
| **Surface** | White `#FFFFFF` |
| **Font** | Roboto (via Google Fonts), fallback Inter |
| **Base size** | 16px, 1.5 line-height |
| **Grid** | 8px spacing unit |
| **Card radius** | 4px |
| **Button radius** | 4px |
| **Search bar radius** | 16px (pill shape) |
| **Max content width** | ~1200px centered |

## Routes → Template → Figma Mapping

| Route | Method | Template | Figma Frame |
|-------|--------|----------|-------------|
| `/` | GET | `home` | [node 9:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=9-2) |
| `/search?q=...` | GET | `search` | [node 11:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=11-2) |
| `/product/{id}` | GET | `product` | [node 14:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=14-2) |
| `/cart` | GET | `cart` | [node 13:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=13-2) |
| `/cart` | POST | — | Redirects to `/cart` |
| `/login` | GET | `login` | [node 19:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=19-2) |
| `/register` | GET | `register` | [node 20:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=20-2) |
| `/cart/checkout` | POST | `order` | *Not yet captured* |
| `/cart/empty` | POST | — | Redirects to `/` |
| `/setCurrency` | POST | — | Redirects to referer |
| `/logout` | GET | — | Redirects to `/` |
| Any error | — | `error` | *Not yet captured* |

## Order History Screens (PRD-02-01)

Designed on the "Order History" page in the same Figma file. See `specs/order-history/design.md` for full details.

| Screen | Route | Figma Frame |
|--------|-------|-------------|
| Order History — Default | `GET /orders` | [node 25:3](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-3) |
| Order History — Empty | `GET /orders` (no orders) | [node 25:49](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-49) |
| Order Detail — Default | `GET /orders/{id}` | [node 26:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=26-2) |
| Order Detail — Not Found | `GET /orders/{id}` (invalid) | [node 27:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-2) |
| Order History — Service Error | `GET /orders` (unavailable) | [node 27:23](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-23) |

### Order cancellation (PRD-06-02) — two screens

Page **`PRD-06-02 — Cancel (2 screens)`** in the same file. Handoff: `specs/prd-06-02-order-cancellation/design.md`.

| Screen | Route / context | Figma Frame |
|--------|-----------------|-------------|
| Order detail · Cancel CTA | `GET /orders/{id}` (eligible statuses) | [node 94:3](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=94-3) |
| Order detail · Confirm modal | Before `POST /orders/{id}/cancel` | [node 94:98](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=94-98) |

---

## Screens NOT Yet Designed (Pending Features)

These screens will need to be designed for upcoming features:

| Feature | Jira | Screens Needed | Status |
|---------|------|----------------|--------|
| Login UI | FP-30 | Login page, login form in header | Captured (node 19:2) |
| Registration UI | FP-31 | Registration page, success state | Captured (node 20:2) |
| Order History | FP-39, FP-40, FP-41, FP-42 | History list, detail, empty, error states | Designed (nodes 25:3, 25:49, 26:2, 27:2, 27:23) |
| User Profile | Future | Profile page, session indicator in header | Pending |
| Cart with Auth | Future | Cart linked to user account | Pending |

When designing new screens, use this file and the Figma reference as the baseline to maintain visual consistency.
