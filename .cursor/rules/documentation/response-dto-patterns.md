# Response DTO Patterns

## Purpose

Response DTOs control what data is sent to clients:
- Exclude sensitive fields
- Format data for presentation
- Ensure consistent response structure
- Control serialization

## Location
Place in `feature/dto/response/`:
- `*.response.dto.ts`
- `paginated-*.response.dto.ts`

## Basic Response DTO

```typescript
import { Expose } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  cuisine: string;

  @Expose()
  rating: number;

  @Expose()
  createdAt: Date;

  // Sensitive fields are automatically excluded
  // if using excludeExtraneousValues: true
}
```

## Using Expose and Exclude

```typescript
import { Expose, Exclude } from 'class-transformer';

export class UserResponseDto {
  @Expose()
  id: string;

  @Expose()
  username: string;

  @Expose()
  email: string;

  @Exclude() // Explicitly exclude password
  password: string;

  @Exclude() // Exclude internal fields
  internalCode: string;

  @Expose()
  createdAt: Date;
}
```

## Transformation

```typescript
import { Expose, Transform } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  @Transform(({ value }) => value?.toFixed(2))
  rating: number; // Always 2 decimal places

  @Expose()
  @Transform(({ value }) => value?.toUpperCase())
  cuisine: string; // Uppercase cuisine type

  @Expose()
  @Transform(({ obj }) => `${obj.firstName} ${obj.lastName}`)
  fullName: string; // Computed field
}
```

## Nested Response DTOs

```typescript
import { Expose, Type } from 'class-transformer';

export class AddressResponseDto {
  @Expose()
  street: string;

  @Expose()
  city: string;

  @Expose()
  zipCode: string;
}

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  @Type(() => AddressResponseDto)
  address: AddressResponseDto;
}
```

## Array of Nested DTOs

```typescript
import { Expose, Type } from 'class-transformer';

export class MenuItemResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  price: number;
}

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  @Type(() => MenuItemResponseDto)
  menuItems: MenuItemResponseDto[];
}
```

## Paginated Response

```typescript
export class PaginationMetaDto {
  page: number;
  limit: number;
  total: number;
  totalPages: number;

  constructor(page: number, limit: number, total: number) {
    this.page = page;
    this.limit = limit;
    this.total = total;
    this.totalPages = Math.ceil(total / limit);
  }
}

export class PaginatedResponseDto<T> {
  data: T[];
  meta: PaginationMetaDto;

  constructor(data: T[], page: number, limit: number, total: number) {
    this.data = data;
    this.meta = new PaginationMetaDto(page, limit, total);
  }
}

// Usage
export class RestaurantsListResponseDto extends PaginatedResponseDto<RestaurantResponseDto> {}
```

## Entity to Response DTO Conversion

```typescript
import { plainToClass, plainToInstance } from 'class-transformer';

// In service
async findOne(id: string): Promise<RestaurantResponseDto> {
  const restaurant = await this.restaurantRepository.findOne({ where: { id } });
  
  return plainToInstance(RestaurantResponseDto, restaurant, {
    excludeExtraneousValues: true, // Only include @Expose() decorated fields
  });
}

// For arrays
async findAll(): Promise<RestaurantResponseDto[]> {
  const restaurants = await this.restaurantRepository.find();
  
  return plainToInstance(RestaurantResponseDto, restaurants, {
    excludeExtraneousValues: true,
  });
}
```

## Conditional Fields

```typescript
import { Expose, Transform } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  // Only include if user is admin (passed via context)
  @Expose()
  @Transform(({ value, obj, options }) => {
    return options?.groups?.includes('admin') ? value : undefined;
  })
  internalNotes?: string;
}

// Usage in service
return plainToInstance(RestaurantResponseDto, restaurant, {
  excludeExtraneousValues: true,
  groups: isAdmin ? ['admin'] : [],
});
```

## Date Formatting

```typescript
import { Expose, Transform } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  @Transform(({ value }) => value?.toISOString())
  createdAt: string; // Return as ISO string

  @Expose()
  updatedAt: Date; // Return as Date object (client will parse)
}
```

## Computed Fields

```typescript
import { Expose, Transform } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  reviewCount: number;

  @Expose()
  totalRating: number;

  @Expose()
  @Transform(({ obj }) => 
    obj.reviewCount > 0 ? (obj.totalRating / obj.reviewCount).toFixed(2) : 0
  )
  averageRating: number; // Computed from other fields
}
```

## Success Response Wrapper

```typescript
export class ApiResponseDto<T> {
  success: boolean;
  data: T;
  message?: string;
  timestamp: string;

  constructor(data: T, message?: string) {
    this.success = true;
    this.data = data;
    this.message = message;
    this.timestamp = new Date().toISOString();
  }
}

// Usage
@Get(':id')
async findOne(@Param('id') id: string) {
  const restaurant = await this.service.findOne(id);
  return new ApiResponseDto(restaurant, 'Restaurant retrieved successfully');
}
```

## Null/Undefined Handling

```typescript
import { Expose, Transform } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Expose()
  @Transform(({ value }) => value ?? 'N/A') // Default for null/undefined
  description: string;

  @Expose()
  @Transform(({ value }) => value ?? 0)
  rating: number;
}
```

## Mapper Pattern (Alternative)

Instead of using class-transformer, you can create explicit mapper functions:

```typescript
// restaurant.mapper.ts
export class RestaurantMapper {
  static toResponseDto(entity: Restaurant): RestaurantResponseDto {
    return {
      id: entity.id,
      name: entity.name,
      cuisine: entity.cuisine,
      rating: parseFloat(entity.rating.toFixed(2)),
      createdAt: entity.createdAt,
    };
  }

  static toResponseDtoList(entities: Restaurant[]): RestaurantResponseDto[] {
    return entities.map(entity => this.toResponseDto(entity));
  }

  static toPaginatedResponse(
    entities: Restaurant[],
    page: number,
    limit: number,
    total: number,
  ): PaginatedResponseDto<RestaurantResponseDto> {
    return new PaginatedResponseDto(
      this.toResponseDtoList(entities),
      page,
      limit,
      total,
    );
  }
}

// Usage in service
async findAll(): Promise<RestaurantResponseDto[]> {
  const restaurants = await this.restaurantRepository.find();
  return RestaurantMapper.toResponseDtoList(restaurants);
}
```

## Error Response DTO

```typescript
export class ErrorResponseDto {
  statusCode: number;
  message: string;
  errors?: Array<{
    field: string;
    message: string;
  }>;
  timestamp: string;
  path: string;

  constructor(
    statusCode: number,
    message: string,
    path: string,
    errors?: Array<{ field: string; message: string }>,
  ) {
    this.statusCode = statusCode;
    this.message = message;
    this.errors = errors;
    this.timestamp = new Date().toISOString();
    this.path = path;
  }
}
```

## Controller Integration

```typescript
import { Controller, Get, Post, Body, Param, UseInterceptors } from '@nestjs/common';
import { ClassSerializerInterceptor } from '@nestjs/common';

@Controller('restaurants')
@UseInterceptors(ClassSerializerInterceptor) // Automatically applies serialization
export class RestaurantsController {
  constructor(private readonly restaurantsService: RestaurantsService) {}

  @Get()
  async findAll(): Promise<RestaurantResponseDto[]> {
    return this.restaurantsService.findAll();
  }

  @Get(':id')
  async findOne(@Param('id') id: string): Promise<RestaurantResponseDto> {
    return this.restaurantsService.findOne(id);
  }

  @Post()
  async create(@Body() createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    return this.restaurantsService.create(createDto);
  }
}
```

## Best Practices

1. **Always use Response DTOs**: Never return entities directly
2. **Exclude sensitive data**: Use `@Exclude()` or `excludeExtraneousValues`
3. **Consistent structure**: Use same patterns across all endpoints
4. **Readonly properties**: Make response DTO properties readonly when possible
5. **Transform dates**: Use ISO strings or consistent date format
6. **Paginate collections**: Wrap lists in paginated response
7. **Computed fields**: Include derived data when useful
8. **Flat over nested**: Keep response structure simple when possible
9. **Document with Swagger**: Use `@ApiProperty()` for API docs
10. **Use mapper classes**: For complex transformations, prefer explicit mappers

## Global Serialization

Enable globally in `main.ts`:

```typescript
import { ClassSerializerInterceptor } from '@nestjs/common';
import { Reflector } from '@nestjs/core';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  
  app.useGlobalInterceptors(new ClassSerializerInterceptor(app.get(Reflector)));
  
  await app.listen(3000);
}
```
