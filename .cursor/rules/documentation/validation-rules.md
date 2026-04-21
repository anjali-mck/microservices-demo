# Validation Rules with class-validator

## Setup

### Installation
```bash
npm install class-validator class-transformer
```

### Global Validation Pipe

Enable validation globally in `main.ts`:

```typescript
import { ValidationPipe } from '@nestjs/common';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  
  app.useGlobalPipes(
    new ValidationPipe({
      whitelist: true, // Strip properties not in DTO
      forbidNonWhitelisted: true, // Throw error for extra properties
      transform: true, // Auto-transform payloads to DTO instances
      transformOptions: {
        enableImplicitConversion: true, // Convert primitive types
      },
    }),
  );
  
  await app.listen(3000);
}
```

## Basic Validation Decorators

### String Validators
```typescript
import {
  IsString,
  IsNotEmpty,
  IsEmpty,
  Length,
  MinLength,
  MaxLength,
  Matches,
  IsEmail,
  IsUrl,
  IsUUID,
  Contains,
  IsAlpha,
  IsAlphanumeric,
} from 'class-validator';

export class StringValidationDto {
  @IsString()
  @IsNotEmpty()
  name: string;

  @IsString()
  @Length(5, 20)
  username: string;

  @IsString()
  @MinLength(8)
  password: string;

  @IsEmail()
  email: string;

  @IsUrl()
  website: string;

  @IsUUID()
  id: string;

  @Matches(/^[A-Z]{2}\d{4}$/, {
    message: 'Code must be 2 uppercase letters followed by 4 digits',
  })
  code: string;

  @IsAlphanumeric()
  alphanumeric: string;
}
```

### Number Validators
```typescript
import {
  IsNumber,
  IsInt,
  IsPositive,
  IsNegative,
  Min,
  Max,
  IsDivisibleBy,
} from 'class-validator';

export class NumberValidationDto {
  @IsNumber()
  price: number;

  @IsInt()
  quantity: number;

  @IsPositive()
  positiveNumber: number;

  @Min(0)
  @Max(100)
  percentage: number;

  @IsNumber({ maxDecimalPlaces: 2 })
  currency: number;
}
```

### Boolean Validators
```typescript
import { IsBoolean } from 'class-validator';

export class BooleanValidationDto {
  @IsBoolean()
  isActive: boolean;

  @IsBoolean()
  agreeToTerms: boolean;
}
```

### Date Validators
```typescript
import { IsDate, MinDate, MaxDate } from 'class-validator';
import { Type } from 'class-transformer';

export class DateValidationDto {
  @IsDate()
  @Type(() => Date)
  birthDate: Date;

  @IsDate()
  @MinDate(new Date())
  @Type(() => Date)
  futureDate: Date;
}
```

### Enum Validators
```typescript
import { IsEnum } from 'class-validator';

export enum Status {
  ACTIVE = 'ACTIVE',
  INACTIVE = 'INACTIVE',
  PENDING = 'PENDING',
}

export class EnumValidationDto {
  @IsEnum(Status)
  status: Status;

  @IsEnum(Status, { each: true }) // For arrays
  statuses: Status[];
}
```

## Array Validation

```typescript
import {
  IsArray,
  IsString,
  ArrayMinSize,
  ArrayMaxSize,
  ArrayNotEmpty,
  ArrayUnique,
} from 'class-validator';

export class ArrayValidationDto {
  @IsArray()
  @IsString({ each: true })
  tags: string[];

  @IsArray()
  @ArrayMinSize(1)
  @ArrayMaxSize(10)
  items: string[];

  @IsArray()
  @ArrayNotEmpty()
  categories: string[];

  @IsArray()
  @ArrayUnique()
  uniqueIds: string[];
}
```

## Nested Object Validation

```typescript
import { ValidateNested, IsString } from 'class-validator';
import { Type } from 'class-transformer';

export class AddressDto {
  @IsString()
  street: string;

  @IsString()
  city: string;

  @IsString()
  @Length(5, 10)
  zipCode: string;
}

export class UserDto {
  @IsString()
  name: string;

  @ValidateNested()
  @Type(() => AddressDto)
  address: AddressDto;

  @IsArray()
  @ValidateNested({ each: true })
  @Type(() => AddressDto)
  additionalAddresses: AddressDto[];
}
```

## Optional Fields

```typescript
import { IsOptional, IsString, IsNumber } from 'class-validator';

export class OptionalFieldsDto {
  @IsString()
  required: string;

  @IsOptional()
  @IsString()
  optional?: string;

  @IsOptional()
  @IsNumber()
  optionalNumber?: number;
}
```

## Conditional Validation

```typescript
import { ValidateIf, IsString, IsNotEmpty } from 'class-validator';

export class ConditionalDto {
  @IsString()
  type: string; // 'email' or 'phone'

  @ValidateIf(o => o.type === 'email')
  @IsEmail()
  email?: string;

  @ValidateIf(o => o.type === 'phone')
  @IsString()
  @Matches(/^\d{10}$/)
  phone?: string;
}
```

## Custom Validation

### Custom Validator Decorator
```typescript
import {
  registerDecorator,
  ValidationOptions,
  ValidationArguments,
  ValidatorConstraint,
  ValidatorConstraintInterface,
} from 'class-validator';

@ValidatorConstraint({ name: 'isStrongPassword', async: false })
export class IsStrongPasswordConstraint implements ValidatorConstraintInterface {
  validate(password: string, args: ValidationArguments) {
    const regex = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[@$!%*?&])[A-Za-z\d@$!%*?&]{8,}$/;
    return regex.test(password);
  }

  defaultMessage(args: ValidationArguments) {
    return 'Password must be at least 8 characters with uppercase, lowercase, number, and special character';
  }
}

export function IsStrongPassword(validationOptions?: ValidationOptions) {
  return function (object: Object, propertyName: string) {
    registerDecorator({
      target: object.constructor,
      propertyName: propertyName,
      options: validationOptions,
      constraints: [],
      validator: IsStrongPasswordConstraint,
    });
  };
}

// Usage
export class CreateUserDto {
  @IsStrongPassword()
  password: string;
}
```

### Custom Async Validator
```typescript
@ValidatorConstraint({ name: 'isEmailUnique', async: true })
@Injectable()
export class IsEmailUniqueConstraint implements ValidatorConstraintInterface {
  constructor(private readonly userService: UserService) {}

  async validate(email: string, args: ValidationArguments) {
    const user = await this.userService.findByEmail(email);
    return !user; // Returns true if email is unique
  }

  defaultMessage(args: ValidationArguments) {
    return 'Email already exists';
  }
}

export function IsEmailUnique(validationOptions?: ValidationOptions) {
  return function (object: Object, propertyName: string) {
    registerDecorator({
      target: object.constructor,
      propertyName: propertyName,
      options: validationOptions,
      constraints: [],
      validator: IsEmailUniqueConstraint,
    });
  };
}
```

## Validation Groups

```typescript
import { IsString, IsOptional } from 'class-validator';

export class UserDto {
  @IsString({ groups: ['create'] })
  @IsNotEmpty({ groups: ['create'] })
  username: string;

  @IsOptional({ groups: ['update'] })
  @IsString({ groups: ['update'] })
  username: string;
}

// In controller
@Post()
create(@Body(new ValidationPipe({ groups: ['create'] })) dto: UserDto) {
  return this.service.create(dto);
}

@Patch(':id')
update(@Body(new ValidationPipe({ groups: ['update'] })) dto: UserDto) {
  return this.service.update(dto);
}
```

## Custom Error Messages

```typescript
import { IsString, IsEmail, MinLength } from 'class-validator';

export class CustomMessagesDto {
  @IsString({ message: 'Name must be a string' })
  @IsNotEmpty({ message: 'Name is required' })
  name: string;

  @IsEmail({}, { message: 'Please provide a valid email address' })
  email: string;

  @MinLength(8, {
    message: 'Password must be at least $constraint1 characters long',
  })
  password: string;
}
```

## Transformation with Validation

```typescript
import { Transform } from 'class-transformer';
import { IsString, IsEmail } from 'class-validator';

export class TransformDto {
  @Transform(({ value }) => value?.trim().toLowerCase())
  @IsEmail()
  email: string;

  @Transform(({ value }) => value?.trim())
  @IsString()
  name: string;

  @Transform(({ value }) => parseInt(value, 10))
  @IsInt()
  age: number;
}
```

## Validation Exceptions

### Handle Validation Errors
NestJS automatically formats validation errors:

```json
{
  "statusCode": 400,
  "message": [
    "email must be an email",
    "password must be longer than or equal to 8 characters"
  ],
  "error": "Bad Request"
}
```

### Custom Exception Factory
```typescript
app.useGlobalPipes(
  new ValidationPipe({
    whitelist: true,
    transform: true,
    exceptionFactory: (errors) => {
      const formattedErrors = errors.map(error => ({
        field: error.property,
        errors: Object.values(error.constraints || {}),
      }));
      
      return new BadRequestException({
        statusCode: 400,
        message: 'Validation failed',
        errors: formattedErrors,
      });
    },
  }),
);
```

## Query Parameter Validation

```typescript
import { IsOptional, IsInt, Min, Max, IsString, IsEnum } from 'class-validator';
import { Type } from 'class-transformer';

export class PaginationQueryDto {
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

  @IsOptional()
  @IsString()
  search?: string;

  @IsOptional()
  @IsEnum(['name', 'createdAt', 'rating'])
  sortBy?: string;
}
```

## Best Practices

1. **Always validate input**: Use validation on all request DTOs
2. **Use whitelist**: Strip unknown properties with `whitelist: true`
3. **Transform types**: Enable `transform: true` for automatic type conversion
4. **Custom messages**: Provide clear, user-friendly error messages
5. **Nested validation**: Use `@ValidateNested()` for nested objects
6. **Optional vs Required**: Use `@IsOptional()` explicitly
7. **Combine validators**: Stack multiple validators for comprehensive checks
8. **Custom validators**: Create reusable custom validators for business rules
9. **Type transformation**: Use `@Type()` for proper type conversion
10. **Test validation**: Write tests to verify validation logic

## Testing Validation

```typescript
import { validate } from 'class-validator';
import { plainToClass } from 'class-transformer';

describe('CreateRestaurantDto', () => {
  it('should validate successfully with valid data', async () => {
    const dto = plainToClass(CreateRestaurantDto, {
      name: 'Test Restaurant',
      cuisine: 'ITALIAN',
      rating: 4.5,
    });

    const errors = await validate(dto);
    expect(errors.length).toBe(0);
  });

  it('should fail validation with invalid data', async () => {
    const dto = plainToClass(CreateRestaurantDto, {
      name: '',
      cuisine: 'INVALID',
      rating: 6, // Max is 5
    });

    const errors = await validate(dto);
    expect(errors.length).toBeGreaterThan(0);
  });
});
```
