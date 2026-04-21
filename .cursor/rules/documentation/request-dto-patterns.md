# Request DTO Patterns

## Purpose

Request DTOs define and validate incoming data from clients.

## Location
Place in `feature/dto/request/`:
- `create-*.dto.ts`
- `update-*.dto.ts`
- `*-filter.dto.ts`
- `*-query.dto.ts`

## Basic Request DTO

```typescript
import { IsString, IsNotEmpty, IsEnum, IsNumber, Min, Max } from 'class-validator';
import { CuisineType } from '../../enums/cuisine-type.enum';

export class CreateRestaurantDto {
  @IsString()
  @IsNotEmpty()
  name: string;

  @IsString()
  @IsNotEmpty()
  address: string;

  @IsEnum(CuisineType)
  cuisine: CuisineType;

  @IsNumber()
  @Min(0)
  @Max(5)
  rating: number;
}
```

## Update DTO Pattern

Use `PartialType` to make all fields optional:

```typescript
import { PartialType } from '@nestjs/mapped-types';
import { CreateRestaurantDto } from './create-restaurant.dto';

export class UpdateRestaurantDto extends PartialType(CreateRestaurantDto) {
  // All fields from CreateRestaurantDto are now optional
}
```

## Validation Decorators

### String Validation
```typescript
import { IsString, IsNotEmpty, Length, Matches, IsEmail } from 'class-validator';

export class ExampleDto {
  @IsString()
  @IsNotEmpty()
  @Length(3, 100)
  name: string;

  @IsEmail()
  email: string;

  @Matches(/^[A-Z]{2}\d{4}$/)
  code: string; // e.g., AB1234
}
```

### Number Validation
```typescript
import { IsNumber, IsInt, Min, Max, IsPositive } from 'class-validator';

export class PriceDto {
  @IsNumber()
  @Min(0)
  @Max(10000)
  price: number;

  @IsInt()
  @IsPositive()
  quantity: number;
}
```

### Boolean Validation
```typescript
import { IsBoolean, IsOptional } from 'class-validator';

export class SettingsDto {
  @IsBoolean()
  isActive: boolean;

  @IsOptional()
  @IsBoolean()
  sendNotifications?: boolean;
}
```

### Date Validation
```typescript
import { IsDate, IsOptional } from 'class-validator';
import { Type } from 'class-transformer';

export class EventDto {
  @IsDate()
  @Type(() => Date)
  startDate: Date;

  @IsOptional()
  @IsDate()
  @Type(() => Date)
  endDate?: Date;
}
```

### Enum Validation
```typescript
import { IsEnum } from 'class-validator';

export enum Status {
  ACTIVE = 'ACTIVE',
  INACTIVE = 'INACTIVE',
  PENDING = 'PENDING',
}

export class UpdateStatusDto {
  @IsEnum(Status)
  status: Status;
}
```

### Array Validation
```typescript
import { IsArray, IsString, ArrayMinSize, ArrayMaxSize } from 'class-validator';

export class TagsDto {
  @IsArray()
  @IsString({ each: true })
  @ArrayMinSize(1)
  @ArrayMaxSize(10)
  tags: string[];
}
```

## Nested Objects

```typescript
import { ValidateNested, IsString, IsNumber } from 'class-validator';
import { Type } from 'class-transformer';

export class AddressDto {
  @IsString()
  street: string;

  @IsString()
  city: string;

  @IsString()
  zipCode: string;
}

export class CreateRestaurantDto {
  @IsString()
  name: string;

  @ValidateNested()
  @Type(() => AddressDto)
  address: AddressDto;
}
```

## Array of Objects

```typescript
import { ValidateNested, IsArray } from 'class-validator';
import { Type } from 'class-transformer';

export class MenuItemDto {
  @IsString()
  name: string;

  @IsNumber()
  price: number;
}

export class CreateMenuDto {
  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => MenuItemDto)
  items: MenuItemDto[];
}
```

## Optional Fields

```typescript
import { IsOptional, IsString, IsNumber } from 'class-validator';

export class UpdateRestaurantDto {
  @IsOptional()
  @IsString()
  name?: string;

  @IsOptional()
  @IsString()
  description?: string;

  @IsOptional()
  @IsNumber()
  @Min(0)
  @Max(5)
  rating?: number;
}
```

## Query Parameter DTOs

```typescript
import { IsOptional, IsString, IsEnum, IsInt, Min } from 'class-validator';
import { Type } from 'class-transformer';

export class RestaurantQueryDto {
  @IsOptional()
  @IsString()
  search?: string;

  @IsOptional()
  @IsEnum(CuisineType)
  cuisine?: CuisineType;

  @IsOptional()
  @Type(() => Number)
  @IsInt()
  @Min(0)
  minRating?: number;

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
```

## Custom Validation

```typescript
import { registerDecorator, ValidationOptions, ValidationArguments } from 'class-validator';

// Custom validator function
export function IsStrongPassword(validationOptions?: ValidationOptions) {
  return function (object: Object, propertyName: string) {
    registerDecorator({
      name: 'isStrongPassword',
      target: object.constructor,
      propertyName: propertyName,
      options: validationOptions,
      validator: {
        validate(value: any, args: ValidationArguments) {
          if (typeof value !== 'string') return false;
          return /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{8,}$/.test(value);
        },
        defaultMessage(args: ValidationArguments) {
          return 'Password must contain uppercase, lowercase, number, and special character';
        },
      },
    });
  };
}

// Usage
export class CreateUserDto {
  @IsStrongPassword()
  password: string;
}
```

## Conditional Validation

```typescript
import { ValidateIf, IsString } from 'class-validator';

export class ShippingDto {
  @IsString()
  method: string; // 'PICKUP' or 'DELIVERY'

  @ValidateIf(o => o.method === 'DELIVERY')
  @IsString()
  deliveryAddress?: string;
}
```

## Transformation

```typescript
import { Transform } from 'class-transformer';
import { IsString, IsEmail } from 'class-validator';

export class CreateUserDto {
  @Transform(({ value }) => value?.trim().toLowerCase())
  @IsEmail()
  email: string;

  @Transform(({ value }) => value?.trim())
  @IsString()
  name: string;
}
```

## File Upload DTO

```typescript
import { IsNotEmpty } from 'class-validator';

export class UploadFileDto {
  @IsNotEmpty()
  file: Express.Multer.File;
}
```

## Validation Groups

```typescript
import { IsString, IsOptional } from 'class-validator';

export class RestaurantDto {
  @IsString({ groups: ['create'] })
  name: string;

  @IsOptional({ groups: ['update'] })
  @IsString({ groups: ['update'] })
  name: string;
}

// In controller
@Post()
create(@Body(new ValidationPipe({ groups: ['create'] })) dto: RestaurantDto) {
  return this.service.create(dto);
}
```

## Best Practices

1. **Always validate**: Use appropriate decorators for all fields
2. **Use Type transformations**: Convert query params with `@Type(() => Number)`
3. **Set sensible defaults**: For optional query parameters
4. **Trim strings**: Use `@Transform()` to trim whitespace
5. **Use PartialType for updates**: Avoid duplication
6. **Validate nested objects**: Use `@ValidateNested()` and `@Type()`
7. **Custom validators for complex logic**: Create reusable validators
8. **Document with Swagger**: Add `@ApiProperty()` decorators
9. **Keep DTOs focused**: One DTO per specific operation
10. **Explicit over implicit**: Be clear about required vs optional fields

## Controller Usage

```typescript
import { Controller, Post, Body, Query, Get } from '@nestjs/common';
import { CreateRestaurantDto } from './dto/request/create-restaurant.dto';
import { RestaurantQueryDto } from './dto/request/restaurant-query.dto';

@Controller('restaurants')
export class RestaurantsController {
  @Post()
  create(@Body() createDto: CreateRestaurantDto) {
    return this.restaurantsService.create(createDto);
  }

  @Get()
  findAll(@Query() query: RestaurantQueryDto) {
    return this.restaurantsService.findAll(query);
  }
}
```
