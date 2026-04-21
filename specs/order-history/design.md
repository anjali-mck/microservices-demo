# Design Reference — Order History

## Implementation status (repository)

- **`GET /orders`** — Implemented (FP-39): `ListOrders` via **`ORDER_SERVICE_ADDR`**, cursor **`?cursor=`**, **`page_size: 20`**, **`total_count`** for “Showing X–Y of Z”, totals converted with currencyservice, **`orders.html`**, **“My Orders”** in **`header.html`** when authenticated. Unauthenticated → **`/login?redirect=…`**.
- **`GET /orders/{id}`** — Implemented (FP-40): `GetOrder` with **`user_id`**; detail template **`order_detail`** in **`order_detail.html`** (checkout confirmation remains **`{{ define "order" }}`** in **`order.html`**). See **`specs/order-detail-fp40/spec.md`**.
- **Checkout confirmation** still uses **`PlaceOrder`** response (template **`order`**); persisted orders are created via **`checkoutservice` → `CreateOrder`** when orderservice is configured.

**Empty list:** use **`user_id`** from cookie **`shop_user-id`**, not username. Frontend must have **`ORDER_SERVICE_ADDR`** (503 if missing).

## Figma File
- **URL**: https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt
- **Page**: "Order History" (within the existing Online Boutique reference file)
- **Created**: 2026-04-13
- **Status**: Draft — ready for review
- **Source PRD**: `docs/prds/PRD-02-01-order-history.md`

---

## Screens

### 1. Order History — Default (GET /orders)
- **Figma Frame**: [Order History — Default](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-3) (node `25:3`)
- **Template**: `{{ define "orders" }}` in `orders.html`
- **States**: Default (shown), Loading, Error (see Service Error screen)
- **Key elements**:
  - "My Orders" page heading
  - "Showing X of Y orders" count
  - Order cards (white, rounded, shadow) with:
    - Order ID (bold)
    - Date + item count (gray subtext)
    - Status badge (pill, color-coded)
    - Total price (bold, right-aligned)
    - "View Details →" link (teal)
  - "Load More" button (outlined, centered) for cursor-based pagination
- **Status badge colors**:
  | Status | Text Color | Background |
  |--------|-----------|------------|
  | Delivered | `#28A652` (green) | `#E3F2E8` |
  | Shipped | `#007AFF` (blue) | `#E0F0FF` |
  | Processing | `#D9A600` (yellow) | `#FDF5E0` |
  | Confirmed | `#999999` (gray) | `#EDEDED` |
  | Cancelled | `#DB3545` (red) | `#FAE8EA` |
- **Interactions**:
  - Click order card → navigate to `/orders/{id}`
  - Click "Load More" → fetch next page via `?cursor=<token>`
  - "My Orders" nav link highlighted as active

### 2. Order History — Empty (GET /orders, no orders)
- **Figma Frame**: [Order History — Empty](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-49) (node `25:49`)
- **Template**: Same template with `{{ if eq (len .Orders) 0 }}` conditional
- **Key elements**:
  - Package icon (centered)
  - "You haven't placed any orders yet." heading
  - "Items you purchase will appear here..." subtext
  - "START SHOPPING →" button (teal, links to `/`)
- **When shown**: Authenticated user with zero orders in `ListOrdersResponse`

### 3. Order Detail — Default (GET /orders/{id})
- **Figma Frame**: [Order Detail — Default](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=26-2) (node `26:2`)
- **Template**: `{{ define "order_detail" }}` in `order_detail.html` (not `order.html` — that template is checkout confirmation only)
- **Key elements**:
  - "← Back to My Orders" link (teal, top of content)
  - Order heading card: Order ID (h1), placement date/time, status badge
  - **Status timeline**: Horizontal stepper showing Confirmed → Processing → Shipped → Out for Delivery → Delivered
    - Completed steps: green circle with checkmark, green connecting line
    - Current step: blue circle with dot, blue label
    - Future steps: gray circle, gray connecting line, gray label
  - **Items section**: Product table with image thumbnail, name (linked to `/product/{id}`, teal), SKU, quantity, unit price, line total
  - **Order Summary card**: Subtotal, Shipping, Total (bold), original currency note
  - **Shipping Info card**: Tracking ID (teal, clickable link to carrier page), shipping address
  - **Payment card**: "Paid with Visa ending 4242", transaction ID
  - **Print Order button**: Outlined button, triggers `window.print()`
- **Interactions**:
  - Click "← Back to My Orders" → navigate to `/orders`
  - Click product name → navigate to `/product/{id}`
  - Click tracking ID → open external carrier tracking page
  - Click "Print Order" → browser print dialog (print-friendly CSS)

### 4. Order Detail — Not Found (GET /orders/{id}, invalid ID)
- **Figma Frame**: [Order Detail — Not Found](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-2) (node `27:2`)
- **Template**: `{{ define "order_not_found" }}` in `order_not_found.html` (HTTP 404)
- **Key elements**:
  - Warning icon on pink background
  - "Order not found" heading
  - Explanation text
  - "GO TO MY ORDERS" button (teal, links to `/orders`)
- **When shown**: gRPC `NOT_FOUND` from `GetOrder` (invalid ID or different user's order)

### 5. Order History — Service Error
- **Figma Frame**: [Service Error](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-23) (node `27:23`)
- **Template**: Error state within `orders.html`
- **Key elements**:
  - Yellow warning banner with icon
  - "Something went wrong" heading + subtext
  - Troubleshooting bullet points
  - "TRY AGAIN" button (teal)
- **When shown**: gRPC `UNAVAILABLE` from `ListOrders` (orderservice or DB down)

---

## User Flows
- **Order History Flow**: [FigJam Diagram](https://www.figma.com/online-whiteboard/create-diagram/2a1f83bf-98ef-447f-b622-7ffd1f501372)

---

## Header Navigation Update

The "My Orders" link must be added to `header.html`:
- **Position**: Between the search bar and Cart link in the dark nav bar
- **Visibility**: Only when `{{ if .user_id }}` (authenticated via PRD-03-01)
- **Style**: Teal text (#4CC8C6), Roboto Medium 15px
- **Active state**: When current route is `/orders` or `/orders/{id}`

---

## Design Tokens Used

| Token | Value | Usage |
|-------|-------|-------|
| Primary accent | `#4CC8C6` (teal) | Buttons, links, "My Orders" nav, "View Details" |
| Success/Delivered | `#28A652` (green) | Delivered badge, completed timeline steps |
| Info/Shipped | `#007AFF` (blue) | Shipped badge, current timeline step |
| Warning/Processing | `#D9A600` (yellow) | Processing badge, warning banners |
| Error | `#DB3545` (red) | Cancelled badge, error states |
| Neutral/Confirmed | `#999999` (gray) | Confirmed badge, secondary text |
| Background | `#F0F0F0` | Content area background |
| Surface | `#FFFFFF` | Cards, order cards |
| Text primary | `#111111` | Headings, prices, primary text |
| Text secondary | `#999999` | Dates, labels, subtitles |
| Font | Roboto | All text (Regular, Medium, Bold) |
| Card radius | 8px | All content cards |
| Card shadow | `0 2px 8px rgba(0,0,0,0.08)` | All elevated cards |
| Badge radius | 14px (pill) | Status badges |
| Spacing grid | 8px | All margins and padding |
| Content max-width | 1200px (centered) | Main content container |

---

## Design Decisions

| Decision | Choice | Rationale |
|----------|--------|-----------|
| Card-based order list | White cards with shadow on gray bg | Matches existing cart page pattern; clear visual hierarchy |
| Horizontal status timeline | Linear stepper with circles + lines | Standard e-commerce pattern; maps directly to PRD status enum |
| Color-coded badges | Pill badges with tinted backgrounds | Instant status recognition without reading text |
| Cursor-based pagination | "Load More" button (not infinite scroll) | Server-rendered pages — no JS-based scroll detection; matches PRD Section 5 cursor pagination |
| Back navigation | Text link, not breadcrumb | Simple 2-level hierarchy (list → detail); breadcrumbs overkill |
| Print button | Browser print dialog, not PDF | Zero backend dependency; CSS `@media print` handles layout |

---

## Routes → Template → Figma Mapping

| Route | Method | Template | Figma Frame |
|-------|--------|----------|-------------|
| `/orders` | GET | `orders` | [node 25:3](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-3) |
| `/orders` (empty) | GET | `orders` | [node 25:49](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=25-49) |
| `/orders/{id}` | GET | `order` | [node 26:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=26-2) |
| `/orders/{id}` (not found) | GET | `order` | [node 27:2](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-2) |
| `/orders` (error) | GET | `orders` | [node 27:23](https://www.figma.com/design/223EP40bwXVQizWi4vQ2Jt?node-id=27-23) |

---

## Open Questions
- [ ] Should "My Orders" link appear in mobile hamburger menu or only desktop nav?
- [ ] Should order cards show a preview of item thumbnails (like Amazon)?
- [ ] Should the status timeline include estimated dates for future steps?
- [ ] Print layout — should it include the header/footer or just the order content?
