# Tasks: Auth Proto Contract

## Implementation Order

- [x] T1: Add AuthService definition to pb/demo.proto
- [x] T2: Create src/authservice/ directory and genproto.sh
- [x] T3: Regenerate Go stubs for authservice
- [x] T4: Regenerate Go stubs for frontend, checkoutservice, productcatalogservice, shippingservice
- [x] T5: Verify proto compiles and generated code contains AuthService interfaces

## Task Details

### T1: Add AuthService to pb/demo.proto
- Append after AdService block (line ~261)
- Add service definition with 3 RPCs: Register, Login, GetUser
- Add 6 message types with V2 field reservations
- No changes to existing messages

### T2: Create src/authservice/ scaffold
- Create `src/authservice/` directory
- Create `src/authservice/genproto.sh` matching existing Go service pattern

### T3: Generate authservice stubs
- Run genproto.sh in src/authservice/
- Verify demo.pb.go contains AuthServiceServer and AuthServiceClient

### T4: Regenerate existing service stubs
- Run genproto.sh in: frontend, checkoutservice, productcatalogservice, shippingservice
- Verify no compilation errors in existing code

### T5: Verification
- grep for AuthServiceClient in generated code
- grep for Register, Login, GetUser methods
- Ensure no existing service interfaces changed
