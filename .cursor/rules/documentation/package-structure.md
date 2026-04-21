# NestJS Package and Module Structure

## Module Organization

### Feature-Based Structure
Organize code by feature/domain, not by technical layer:

```
src/
├── main.ts
├── app.module.ts
├── common/                    # Shared utilities
│   ├── constants/
│   ├── decorators/
│   ├── dto/                   # Base DTOs
│   ├── exceptions/            # Custom exceptions
│   ├── filters/               # Exception filters
│   ├── guards/                # Guards (when needed)
│   ├── interfaces/
│   ├── pipes/                 # Custom pipes
│   └── utils/
├── config/                    # Configuration module
│   ├── config.module.ts
│   └── configuration.ts
├── database/                  # Database module
│   ├── database.module.ts
│   └── migrations/
├── restaurants/               # Feature module
│   ├── dto/
│   │   ├── request/
│   │   │   ├── create-restaurant.dto.ts
│   │   │   └── update-restaurant.dto.ts
│   │   └── response/
│   │       └── restaurant.response.dto.ts
│   ├── entities/
│   │   └── restaurant.entity.ts
│   ├── restaurants.controller.ts
│   ├── restaurants.service.ts
│   ├── restaurants.repository.ts
│   ├── restaurants.module.ts
│   └── restaurants.controller.spec.ts
│   └── restaurants.service.spec.ts
└── users/                     # Another feature module
    └── ...
```

## Naming Conventions

### Files
- Controllers: `*.controller.ts`
- Services: `*.service.ts`
- Repositories: `*.repository.ts` (custom) or use TypeORM Repository
- Modules: `*.module.ts`
- Entities: `*.entity.ts`
- DTOs: `*.dto.ts`
- Tests: `*.spec.ts`
- Interfaces: `*.interface.ts`
- Enums: `*.enum.ts`
- Constants: `*.constants.ts`

### Classes
- PascalCase: `RestaurantController`, `RestaurantService`
- Suffix with type: Controller, Service, Module, Entity, etc.

### Variables and Functions
- camelCase: `findAllRestaurants`, `restaurantId`

## Module Structure

### Feature Module Template
```typescript
// restaurants/restaurants.module.ts
import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { RestaurantsController } from './restaurants.controller';
import { RestaurantsService } from './restaurants.service';
import { Restaurant } from './entities/restaurant.entity';

@Module({
  imports: [TypeOrmModule.forFeature([Restaurant])],
  controllers: [RestaurantsController],
  providers: [RestaurantsService],
  exports: [RestaurantsService], // Export if used by other modules
})
export class RestaurantsModule {}
```

## Common Folder Guidelines

### Constants
Place in `common/constants/` or feature-specific constants in feature folder:

```typescript
// common/constants/pagination.constants.ts
export const DEFAULT_PAGE_SIZE = 20;
export const MAX_PAGE_SIZE = 100;
```

### Enums
Place in feature folder or `common/enums/`:

```typescript
// restaurants/enums/cuisine-type.enum.ts
export enum CuisineType {
  ITALIAN = 'ITALIAN',
  CHINESE = 'CHINESE',
  INDIAN = 'INDIAN',
}
```

### Exceptions
Custom exceptions in `common/exceptions/`:

```typescript
// common/exceptions/business-exception.ts
export class BusinessException extends Error {
  constructor(message: string) {
    super(message);
    this.name = 'BusinessException';
  }
}
```

### Utils
Helper functions in `common/utils/`:

```typescript
// common/utils/string.utils.ts
export class StringUtils {
  static capitalize(str: string): string {
    return str.charAt(0).toUpperCase() + str.slice(1);
  }
}
```

## DTO Organization

### Request DTOs
Place in `feature/dto/request/`:
- `create-*.dto.ts`
- `update-*.dto.ts`
- `*-filter.dto.ts`

### Response DTOs
Place in `feature/dto/response/`:
- `*.response.dto.ts`

### Shared/Base DTOs
Place in `common/dto/`:
- `pagination.dto.ts`
- `base-response.dto.ts`

## Import Organization

Order imports as follows:
1. External libraries (NestJS, TypeORM, etc.)
2. Internal common modules
3. Feature modules
4. Types and interfaces
5. Constants and enums

```typescript
// External
import { Controller, Get, Post, Body } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';

// Common
import { PaginationDto } from '../../common/dto/pagination.dto';

// Feature
import { CreateRestaurantDto } from './dto/request/create-restaurant.dto';
import { RestaurantsService } from './restaurants.service';

// Types
import { Restaurant } from './entities/restaurant.entity';

// Constants/Enums
import { CuisineType } from './enums/cuisine-type.enum';
```

## Module Dependencies

### Import Rules
- Feature modules should be self-contained
- Share services via module exports
- Avoid circular dependencies
- Use forwardRef() only when absolutely necessary

### Circular Dependency Resolution
If you must have circular dependencies:
```typescript
@Module({
  imports: [forwardRef(() => OtherModule)],
})
export class MyModule {}
```

## Best Practices

1. **One feature, one module**: Each domain feature gets its own module
2. **Keep common/ generic**: Only truly shared code belongs in common/
3. **Explicit exports**: Only export what other modules need
4. **Cohesive modules**: Related functionality stays together
5. **Shallow nesting**: Avoid deeply nested folder structures
