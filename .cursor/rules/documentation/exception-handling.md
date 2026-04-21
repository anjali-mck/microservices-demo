# Exception Handling Patterns

## Built-in HTTP Exceptions

NestJS provides built-in HTTP exceptions:

```typescript
import {
  BadRequestException,
  UnauthorizedException,
  NotFoundException,
  ForbiddenException,
  ConflictException,
  InternalServerErrorException,
  HttpException,
  HttpStatus,
} from '@nestjs/common';

// Usage in service
async findOne(id: string): Promise<Restaurant> {
  const restaurant = await this.restaurantRepository.findOne({ where: { id } });
  
  if (!restaurant) {
    throw new NotFoundException(`Restaurant with ID ${id} not found`);
  }
  
  return restaurant;
}
```

## Common HTTP Exceptions

```typescript
// 400 Bad Request
throw new BadRequestException('Invalid input data');

// 401 Unauthorized
throw new UnauthorizedException('Authentication required');

// 403 Forbidden
throw new ForbiddenException('Access denied');

// 404 Not Found
throw new NotFoundException('Resource not found');

// 409 Conflict
throw new ConflictException('Resource already exists');

// 500 Internal Server Error
throw new InternalServerErrorException('Something went wrong');

// Custom status code
throw new HttpException('Custom error', HttpStatus.PAYMENT_REQUIRED);
```

## Custom Exception

```typescript
import { HttpException, HttpStatus } from '@nestjs/common';

export class BusinessException extends HttpException {
  constructor(message: string) {
    super(
      {
        statusCode: HttpStatus.BAD_REQUEST,
        message: message,
        error: 'Business Rule Violation',
      },
      HttpStatus.BAD_REQUEST,
    );
  }
}

// Usage
if (restaurant.rating < 0) {
  throw new BusinessException('Rating cannot be negative');
}
```

## Exception Filter

### Global Exception Filter

```typescript
import {
  ExceptionFilter,
  Catch,
  ArgumentsHost,
  HttpException,
  HttpStatus,
} from '@nestjs/common';
import { Request, Response } from 'express';

@Catch()
export class GlobalExceptionFilter implements ExceptionFilter {
  catch(exception: unknown, host: ArgumentsHost) {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const request = ctx.getRequest<Request>();

    const status =
      exception instanceof HttpException
        ? exception.getStatus()
        : HttpStatus.INTERNAL_SERVER_ERROR;

    const message =
      exception instanceof HttpException
        ? exception.getResponse()
        : 'Internal server error';

    response.status(status).json({
      statusCode: status,
      timestamp: new Date().toISOString(),
      path: request.url,
      message: typeof message === 'string' ? message : (message as any).message,
    });
  }
}
```

### Register Global Filter

```typescript
// main.ts
import { NestFactory } from '@nestjs/core';
import { AppModule } from './app.module';
import { GlobalExceptionFilter } from './common/filters/global-exception.filter';

async function bootstrap() {
  const app = await NestFactory.create(AppModule);
  
  app.useGlobalFilters(new GlobalExceptionFilter());
  
  await app.listen(3000);
}
bootstrap();
```

## Validation Exception Filter

```typescript
import {
  ExceptionFilter,
  Catch,
  ArgumentsHost,
  BadRequestException,
} from '@nestjs/common';
import { Response } from 'express';

@Catch(BadRequestException)
export class ValidationExceptionFilter implements ExceptionFilter {
  catch(exception: BadRequestException, host: ArgumentsHost) {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const status = exception.getStatus();
    const exceptionResponse: any = exception.getResponse();

    // Format validation errors
    const errors = Array.isArray(exceptionResponse.message)
      ? exceptionResponse.message.map(msg => ({
          field: this.extractField(msg),
          message: msg,
        }))
      : [{ message: exceptionResponse.message }];

    response.status(status).json({
      statusCode: status,
      message: 'Validation failed',
      errors: errors,
      timestamp: new Date().toISOString(),
    });
  }

  private extractField(message: string): string {
    // Extract field name from validation message
    const match = message.match(/^(\w+)/);
    return match ? match[1] : 'unknown';
  }
}
```

## HTTP Exception Filter

```typescript
import {
  ExceptionFilter,
  Catch,
  ArgumentsHost,
  HttpException,
} from '@nestjs/common';
import { Request, Response } from 'express';

@Catch(HttpException)
export class HttpExceptionFilter implements ExceptionFilter {
  catch(exception: HttpException, host: ArgumentsHost) {
    const ctx = host.switchToHttp();
    const response = ctx.getResponse<Response>();
    const request = ctx.getRequest<Request>();
    const status = exception.getStatus();
    const exceptionResponse = exception.getResponse();

    const errorResponse = {
      statusCode: status,
      timestamp: new Date().toISOString(),
      path: request.url,
      method: request.method,
      message:
        typeof exceptionResponse === 'string'
          ? exceptionResponse
          : (exceptionResponse as any).message || 'An error occurred',
    };

    response.status(status).json(errorResponse);
  }
}
```

## Error Response DTO

```typescript
export class ErrorResponseDto {
  statusCode: number;
  message: string;
  errors?: Array<{
    field?: string;
    message: string;
  }>;
  timestamp: string;
  path: string;

  constructor(
    statusCode: number,
    message: string,
    path: string,
    errors?: Array<{ field?: string; message: string }>,
  ) {
    this.statusCode = statusCode;
    this.message = message;
    this.errors = errors;
    this.timestamp = new Date().toISOString();
    this.path = path;
  }
}
```

## Business Exception with Details

```typescript
import { HttpException, HttpStatus } from '@nestjs/common';

export class DetailedBusinessException extends HttpException {
  constructor(
    message: string,
    details?: Record<string, any>,
  ) {
    super(
      {
        statusCode: HttpStatus.BAD_REQUEST,
        message: message,
        error: 'Business Rule Violation',
        details: details,
        timestamp: new Date().toISOString(),
      },
      HttpStatus.BAD_REQUEST,
    );
  }
}

// Usage
throw new DetailedBusinessException('Invalid operation', {
  restaurantId: id,
  reason: 'Restaurant is inactive',
});
```

## Controller Exception Handling

```typescript
import { Controller, Get, Param, NotFoundException } from '@nestjs/common';

@Controller('restaurants')
export class RestaurantsController {
  constructor(private readonly restaurantsService: RestaurantsService) {}

  @Get(':id')
  async findOne(@Param('id') id: string) {
    const restaurant = await this.restaurantsService.findOne(id);
    
    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }
    
    return restaurant;
  }
}
```

## Service Exception Handling

```typescript
import { Injectable, NotFoundException, ConflictException } from '@nestjs/common';

@Injectable()
export class RestaurantsService {
  async findOne(id: string): Promise<Restaurant> {
    const restaurant = await this.restaurantRepository.findOne({ where: { id } });
    
    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }
    
    return restaurant;
  }

  async create(createDto: CreateRestaurantDto): Promise<Restaurant> {
    const existing = await this.restaurantRepository.findOne({
      where: { name: createDto.name },
    });

    if (existing) {
      throw new ConflictException(
        `Restaurant with name "${createDto.name}" already exists`,
      );
    }

    const restaurant = this.restaurantRepository.create(createDto);
    return this.restaurantRepository.save(restaurant);
  }
}
```

## Try-Catch Pattern

```typescript
import { InternalServerErrorException } from '@nestjs/common';

@Injectable()
export class RestaurantsService {
  async create(createDto: CreateRestaurantDto): Promise<Restaurant> {
    try {
      const restaurant = this.restaurantRepository.create(createDto);
      return await this.restaurantRepository.save(restaurant);
    } catch (error) {
      // Log error
      console.error('Error creating restaurant:', error);
      
      // Re-throw as HTTP exception
      throw new InternalServerErrorException('Failed to create restaurant');
    }
  }
}
```

## Database Error Handling

```typescript
import { ConflictException, InternalServerErrorException } from '@nestjs/common';
import { QueryFailedError } from 'typeorm';

@Injectable()
export class RestaurantsService {
  async create(createDto: CreateRestaurantDto): Promise<Restaurant> {
    try {
      const restaurant = this.restaurantRepository.create(createDto);
      return await this.restaurantRepository.save(restaurant);
    } catch (error) {
      if (error instanceof QueryFailedError) {
        // Handle specific database errors
        if (error.message.includes('duplicate key')) {
          throw new ConflictException('Restaurant already exists');
        }
      }
      
      throw new InternalServerErrorException('Database error occurred');
    }
  }
}
```

## Custom Error Messages

```typescript
export class ErrorMessages {
  static readonly RESTAURANT_NOT_FOUND = (id: string) =>
    `Restaurant with ID ${id} not found`;
  
  static readonly RESTAURANT_ALREADY_EXISTS = (name: string) =>
    `Restaurant with name "${name}" already exists`;
  
  static readonly INVALID_RATING = 'Rating must be between 0 and 5';
}

// Usage
throw new NotFoundException(ErrorMessages.RESTAURANT_NOT_FOUND(id));
```

## Exception Response Format

### Standard Error Response
```json
{
  "statusCode": 404,
  "message": "Restaurant with ID 123 not found",
  "timestamp": "2025-01-15T10:30:00.000Z",
  "path": "/restaurants/123"
}
```

### Validation Error Response
```json
{
  "statusCode": 400,
  "message": "Validation failed",
  "errors": [
    {
      "field": "name",
      "message": "name should not be empty"
    },
    {
      "field": "rating",
      "message": "rating must be a number conforming to the specified constraints"
    }
  ],
  "timestamp": "2025-01-15T10:30:00.000Z",
  "path": "/restaurants"
}
```

## Best Practices

1. **Use built-in exceptions**: Prefer NestJS exceptions over custom ones
2. **Meaningful messages**: Provide clear, actionable error messages
3. **Don't expose internals**: Never leak sensitive information in errors
4. **Consistent format**: Use same error response structure
5. **Log errors**: Log server errors for debugging
6. **Validation errors**: Format validation errors consistently
7. **HTTP status codes**: Use appropriate status codes
8. **Global filter**: Use global exception filter for consistency
9. **Business exceptions**: Create custom exceptions for business logic
10. **Test error cases**: Write tests for error scenarios

## Testing Exceptions

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { NotFoundException } from '@nestjs/common';
import { RestaurantsService } from './restaurants.service';
import { getRepositoryToken } from '@nestjs/typeorm';
import { Restaurant } from './entities/restaurant.entity';

describe('RestaurantsService', () => {
  let service: RestaurantsService;
  let repository: any;

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        RestaurantsService,
        {
          provide: getRepositoryToken(Restaurant),
          useValue: {
            findOne: jest.fn(),
          },
        },
      ],
    }).compile();

    service = module.get<RestaurantsService>(RestaurantsService);
    repository = module.get(getRepositoryToken(Restaurant));
  });

  describe('findOne', () => {
    it('should throw NotFoundException when restaurant not found', async () => {
      repository.findOne.mockResolvedValue(null);

      await expect(service.findOne('123')).rejects.toThrow(NotFoundException);
    });
  });
});
```
