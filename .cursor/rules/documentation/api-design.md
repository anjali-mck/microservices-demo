# REST API Design Patterns

## Contract-First Approach

**IMPORTANT**: Before implementing any API endpoint, consult the OpenAPI contract:
- **Location**: `design-inputs/api-contracts/restaurant-management.yaml`
- **Purpose**: Authoritative API specification for all endpoints
- **Rule**: NEVER implement endpoints without approved OpenAPI specification

See Constitution Principle I (Contract-First API Development) for details.

---

## URL Structure

### Resource Naming
- Use plural nouns: `/restaurants`, `/users`
- Use kebab-case for multi-word resources: `/restaurant-reviews`
- Hierarchical relationships: `/restaurants/:id/reviews`

### Path Patterns
```
GET    /restaurants              # List all restaurants
GET    /restaurants/:id          # Get specific restaurant
POST   /restaurants              # Create restaurant
PUT    /restaurants/:id          # Full update
PATCH  /restaurants/:id          # Partial update
DELETE /restaurants/:id          # Delete restaurant
```

### Query Parameters
- Filtering: `?cuisine=ITALIAN&rating=4`
- Sorting: `?sort=name&order=asc`
- Pagination: `?page=1&limit=20`
- Search: `?search=pizza`
- Field selection: `?fields=id,name,rating`

## HTTP Methods

### Method Semantics
- **GET**: Retrieve resources (idempotent, cacheable)
- **POST**: Create new resources (non-idempotent)
- **PUT**: Full replacement (idempotent)
- **PATCH**: Partial update (idempotent)
- **DELETE**: Remove resource (idempotent)

### Status Codes
```typescript
// Success
200 OK              // Successful GET, PUT, PATCH
201 Created         // Successful POST
204 No Content      // Successful DELETE

// Client Errors
400 Bad Request     // Validation errors
404 Not Found       // Resource doesn't exist
409 Conflict        // Business logic conflict

// Server Errors
500 Internal Server Error
```

## Response Format

### Success Response
```typescript
{
  "id": "uuid",
  "name": "Restaurant Name",
  "rating": 4.5,
  "createdAt": "2025-01-15T10:30:00Z"
}
```

### Collection Response with Pagination
```typescript
{
  "data": [
    { "id": "1", "name": "Restaurant 1" },
    { "id": "2", "name": "Restaurant 2" }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 45,
    "totalPages": 3
  }
}
```

### Error Response
```typescript
{
  "statusCode": 400,
  "message": "Validation failed",
  "errors": [
    {
      "field": "email",
      "message": "email must be a valid email address"
    }
  ],
  "timestamp": "2025-01-15T10:30:00Z",
  "path": "/restaurants"
}
```

## Versioning

### URL Versioning (Recommended)
```typescript
// Prefix routes with version
GET /v1/restaurants
GET /v2/restaurants
```

### Implementation in NestJS
```typescript
@Controller('v1/restaurants')
export class RestaurantsV1Controller {}

@Controller('v2/restaurants')
export class RestaurantsV2Controller {}
```

## Filtering and Searching

### Query Parameter Conventions
```
GET /restaurants?cuisine=ITALIAN
GET /restaurants?rating[gte]=4
GET /restaurants?location[near]=40.7128,-74.0060&location[maxDistance]=5000
```

### Search Endpoint
```
GET /restaurants/search?q=pizza&location=NYC
```

## Sorting

### Single Field
```
GET /restaurants?sort=name           # Ascending
GET /restaurants?sort=-rating        # Descending (prefix with -)
```

### Multiple Fields
```
GET /restaurants?sort=cuisine,-rating
```

## Pagination

### Offset-Based (Simple)
```
GET /restaurants?page=2&limit=20
```

### Cursor-Based (For large datasets)
```
GET /restaurants?cursor=eyJpZCI6MTIzfQ==&limit=20
```

## Field Selection

Allow clients to request specific fields:
```
GET /restaurants?fields=id,name,rating
```

## Idempotency

### Idempotent Operations
- GET, PUT, PATCH, DELETE should be idempotent
- Multiple identical requests should produce same result

### Idempotency Keys for POST
```typescript
// Request header
Idempotency-Key: unique-request-id

// Store and check idempotency key for duplicate POST requests
```

## Bulk Operations

### Batch Create
```
POST /restaurants/batch
Body: [{ restaurant1 }, { restaurant2 }]
```

### Batch Update
```
PATCH /restaurants/batch
Body: [
  { "id": "1", "rating": 4.5 },
  { "id": "2", "rating": 3.8 }
]
```

## Naming Conventions

### Resources
- Plural nouns: `restaurants`, `users`, `orders`
- Lowercase, kebab-case for multi-word

### Relationships
```
GET /restaurants/:restaurantId/reviews
GET /restaurants/:restaurantId/menu-items
```

### Actions (Avoid, prefer REST)
If absolutely necessary:
```
POST /restaurants/:id/actions/activate
POST /orders/:id/actions/cancel
```

Better approach - use status field:
```
PATCH /restaurants/:id
Body: { "status": "ACTIVE" }
```

## Headers

### Request Headers
```
Content-Type: application/json
Accept: application/json
```

### Response Headers
```
Content-Type: application/json
Location: /restaurants/123          # After POST/PUT
X-Request-Id: correlation-id        # For request tracing
```

## Best Practices

1. **Be consistent**: Use same patterns across all endpoints
2. **Use nouns, not verbs**: `/restaurants` not `/getRestaurants`
3. **Hierarchical structure**: Reflect relationships in URLs
4. **Return created resource**: POST should return 201 with the created object
5. **Support filtering/sorting**: Make lists flexible
6. **Version your API**: Plan for breaking changes
7. **Document thoroughly**: Use OpenAPI/Swagger
8. **Use standard status codes**: Don't invent new meanings
9. **Keep responses flat**: Avoid deeply nested structures when possible
10. **Validate inputs**: Always validate request data
