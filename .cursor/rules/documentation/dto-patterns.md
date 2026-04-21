# DTO (Data Transfer Object) Patterns

## Overview

DTOs are used to:
- Define the shape of data transferred between client and server
- Provide validation rules
- Decouple external API from internal entities
- Control data serialization

## DTO Categories

### 1. Request DTOs
Located in `dto/request/`:
- Validation with `class-validator`
- Transform with `class-transformer`
- Used in controller method parameters

### 2. Response DTOs
Located in `dto/response/`:
- Control what data is exposed to clients
- Exclude sensitive fields
- Format data for presentation

## Basic Principles

### Separation of Concerns
```typescript
// Request DTO - incoming data validation
export class CreateRestaurantDto {
  @IsString()
  @IsNotEmpty()
  name: string;
}

// Response DTO - outgoing data formatting
export class RestaurantResponseDto {
  id: string;
  name: string;
  createdAt: Date;
  // No password or sensitive fields
}
```

### Immutability
```typescript
// Use readonly properties
export class RestaurantResponseDto {
  readonly id: string;
  readonly name: string;
  readonly rating: number;
}
```

### Type Safety
```typescript
// Strong typing
export class UpdateRestaurantDto {
  @IsOptional()
  @IsString()
  name?: string;

  @IsOptional()
  @IsNumber()
  @Min(0)
  @Max(5)
  rating?: number;
}
```

## Validation Decorators

### Common Validators
```typescript
import {
  IsString,
  IsNumber,
  IsEmail,
  IsEnum,
  IsOptional,
  IsNotEmpty,
  Min,
  Max,
  Length,
  IsArray,
  ValidateNested,
} from 'class-validator';

export class ExampleDto {
  @IsString()
  @IsNotEmpty()
  name: string;

  @IsEmail()
  email: string;

  @IsNumber()
  @Min(0)
  @Max(100)
  age: number;

  @IsEnum(CuisineType)
  cuisine: CuisineType;

  @IsOptional()
  @IsString()
  description?: string;

  @IsArray()
  @IsString({ each: true })
  tags: string[];
}
```

## Transformation

### Class Transformer
```typescript
import { Exclude, Expose, Transform, Type } from 'class-transformer';

export class RestaurantResponseDto {
  @Expose()
  id: string;

  @Expose()
  name: string;

  @Exclude()
  internalCode: string; // Won't be in response

  @Transform(({ value }) => value.toFixed(2))
  rating: number;

  @Type(() => Date)
  createdAt: Date;
}
```

## DTO Reuse

### Inheritance
```typescript
// Base DTO
export class BaseRestaurantDto {
  @IsString()
  @IsNotEmpty()
  name: string;

  @IsEnum(CuisineType)
  cuisine: CuisineType;
}

// Create extends base
export class CreateRestaurantDto extends BaseRestaurantDto {
  @IsString()
  @IsNotEmpty()
  address: string;
}

// Update uses PartialType
import { PartialType } from '@nestjs/mapped-types';

export class UpdateRestaurantDto extends PartialType(CreateRestaurantDto) {
  // All fields are now optional
}
```

### Composition
```typescript
import { Type } from 'class-transformer';
import { ValidateNested } from 'class-validator';

export class AddressDto {
  @IsString()
  street: string;

  @IsString()
  city: string;
}

export class RestaurantDto {
  @IsString()
  name: string;

  @ValidateNested()
  @Type(() => AddressDto)
  address: AddressDto;
}
```

## Nested DTOs

```typescript
export class MenuItemDto {
  @IsString()
  name: string;

  @IsNumber()
  price: number;
}

export class CreateRestaurantDto {
  @IsString()
  name: string;

  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => MenuItemDto)
  menuItems: MenuItemDto[];
}
```

## Pagination DTOs

```typescript
// Common pagination request
export class PaginationDto {
  @IsOptional()
  @Type(() => Number)
  @IsInt()
  @Min(1)
  page?: number = 1;

  @IsOptional()
  @Type(() => Number)
  @IsInt()
  @Min(1)
  @Max(100)
  limit?: number = 20;
}

// Paginated response
export class PaginatedResponseDto<T> {
  data: T[];
  meta: {
    page: number;
    limit: number;
    total: number;
    totalPages: number;
  };
}
```

## Mapping Between DTOs and Entities

```typescript
// Service method example
async create(createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
  // DTO to Entity
  const restaurant = this.restaurantRepository.create(createDto);
  const saved = await this.restaurantRepository.save(restaurant);

  // Entity to Response DTO
  return plainToClass(RestaurantResponseDto, saved, {
    excludeExtraneousValues: true,
  });
}
```

## Best Practices

1. **Never expose entities directly**: Always use DTOs for API responses
2. **Validate all inputs**: Use class-validator decorators
3. **Use PartialType for updates**: Avoid code duplication
4. **Keep DTOs flat when possible**: Avoid deep nesting
5. **Document with Swagger**: Use `@ApiProperty()` decorators
6. **Separate request from response**: Different DTOs for input/output
7. **Use explicit types**: Avoid `any` or overly generic types
8. **Transform dates properly**: Use `@Type(() => Date)`
9. **Exclude sensitive data**: Use `@Exclude()` for internal fields
10. **Group related validations**: Use custom validators for complex rules
