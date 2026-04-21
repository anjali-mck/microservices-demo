# NestJS Controller Patterns

## Purpose

Controllers handle incoming HTTP requests and return responses to clients.

**Contract-First Development**: All controllers MUST implement endpoints defined in the OpenAPI contract:
- **OpenAPI Specification**: `design-inputs/api-contracts/restaurant-management.yaml`
- Validate implementation matches contract exactly
- Document endpoints with `@ApiOperation()` and `@ApiResponse()` decorators

See Constitution Principle I for contract-first requirements.

## Basic Controller Structure

```typescript
import { Controller, Get, Post, Put, Patch, Delete, Body, Param, Query } from '@nestjs/common';
import { RestaurantsService } from './restaurants.service';
import { CreateRestaurantDto } from './dto/request/create-restaurant.dto';
import { UpdateRestaurantDto } from './dto/request/update-restaurant.dto';
import { RestaurantResponseDto } from './dto/response/restaurant.response.dto';

@Controller('restaurants')
export class RestaurantsController {
  constructor(private readonly restaurantsService: RestaurantsService) {}

  @Get()
  findAll(): Promise<RestaurantResponseDto[]> {
    return this.restaurantsService.findAll();
  }

  @Get(':id')
  findOne(@Param('id') id: string): Promise<RestaurantResponseDto> {
    return this.restaurantsService.findOne(id);
  }

  @Post()
  create(@Body() createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    return this.restaurantsService.create(createDto);
  }

  @Patch(':id')
  update(
    @Param('id') id: string,
    @Body() updateDto: UpdateRestaurantDto,
  ): Promise<RestaurantResponseDto> {
    return this.restaurantsService.update(id, updateDto);
  }

  @Delete(':id')
  remove(@Param('id') id: string): Promise<void> {
    return this.restaurantsService.remove(id);
  }
}
```

## HTTP Method Decorators

```typescript
@Controller('restaurants')
export class RestaurantsController {
  @Get()           // GET /restaurants
  findAll() {}

  @Get(':id')      // GET /restaurants/:id
  findOne() {}

  @Post()          // POST /restaurants
  create() {}

  @Put(':id')      // PUT /restaurants/:id
  replace() {}

  @Patch(':id')    // PATCH /restaurants/:id
  update() {}

  @Delete(':id')   // DELETE /restaurants/:id
  remove() {}
}
```

## Parameter Decorators

### Path Parameters
```typescript
@Get(':id')
findOne(@Param('id') id: string) {
  return this.service.findOne(id);
}

// Multiple params
@Get(':restaurantId/reviews/:reviewId')
findReview(
  @Param('restaurantId') restaurantId: string,
  @Param('reviewId') reviewId: string,
) {
  return this.service.findReview(restaurantId, reviewId);
}

// All params as object
@Get(':id')
findOne(@Param() params: { id: string }) {
  return this.service.findOne(params.id);
}
```

### Query Parameters
```typescript
import { Query } from '@nestjs/common';

@Get()
findAll(@Query('page') page: number, @Query('limit') limit: number) {
  return this.service.findAll(page, limit);
}

// With DTO (recommended)
@Get()
findAll(@Query() query: PaginationQueryDto) {
  return this.service.findAll(query);
}
```

### Request Body
```typescript
import { Body } from '@nestjs/common';

@Post()
create(@Body() createDto: CreateRestaurantDto) {
  return this.service.create(createDto);
}

// Specific field from body
@Post()
create(@Body('name') name: string) {
  return this.service.create(name);
}
```

### Headers
```typescript
import { Headers } from '@nestjs/common';

@Get()
findAll(@Headers('authorization') auth: string) {
  // Use auth token
}
```

## Response Status Codes

```typescript
import { HttpCode, HttpStatus } from '@nestjs/common';

@Post()
@HttpCode(HttpStatus.CREATED) // 201
create(@Body() createDto: CreateRestaurantDto) {
  return this.service.create(createDto);
}

@Delete(':id')
@HttpCode(HttpStatus.NO_CONTENT) // 204
remove(@Param('id') id: string) {
  return this.service.remove(id);
}
```

## Async Controllers

```typescript
@Controller('restaurants')
export class RestaurantsController {
  constructor(private readonly restaurantsService: RestaurantsService) {}

  @Get()
  async findAll(): Promise<RestaurantResponseDto[]> {
    return await this.restaurantsService.findAll();
  }

  @Get(':id')
  async findOne(@Param('id') id: string): Promise<RestaurantResponseDto> {
    return await this.restaurantsService.findOne(id);
  }
}
```

## Pagination

```typescript
import { Query } from '@nestjs/common';
import { PaginationQueryDto } from './dto/request/pagination-query.dto';

@Controller('restaurants')
export class RestaurantsController {
  @Get()
  async findAll(
    @Query() paginationQuery: PaginationQueryDto,
  ): Promise<PaginatedResponseDto<RestaurantResponseDto>> {
    return this.restaurantsService.findAll(paginationQuery);
  }
}
```

## Filtering and Searching

```typescript
import { Query } from '@nestjs/common';

@Get()
async findAll(
  @Query('cuisine') cuisine?: string,
  @Query('minRating') minRating?: number,
  @Query('search') search?: string,
): Promise<RestaurantResponseDto[]> {
  return this.restaurantsService.findAll({ cuisine, minRating, search });
}

// With DTO (better)
@Get()
async findAll(@Query() filterDto: RestaurantFilterDto): Promise<RestaurantResponseDto[]> {
  return this.restaurantsService.findAll(filterDto);
}
```

## Route Versioning

```typescript
// Version in path
@Controller('v1/restaurants')
export class RestaurantsV1Controller {}

@Controller('v2/restaurants')
export class RestaurantsV2Controller {}

// Or use NestJS versioning
import { Version } from '@nestjs/common';

@Controller('restaurants')
export class RestaurantsController {
  @Version('1')
  @Get()
  findAllV1() {}

  @Version('2')
  @Get()
  findAllV2() {}
}
```

## Error Handling

```typescript
import { NotFoundException, BadRequestException } from '@nestjs/common';

@Get(':id')
async findOne(@Param('id') id: string): Promise<RestaurantResponseDto> {
  const restaurant = await this.restaurantsService.findOne(id);
  
  if (!restaurant) {
    throw new NotFoundException(`Restaurant with ID ${id} not found`);
  }
  
  return restaurant;
}

@Post()
async create(@Body() createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
  if (!createDto.name) {
    throw new BadRequestException('Name is required');
  }
  
  return this.restaurantsService.create(createDto);
}
```

## Validation Pipe

Validation is automatically applied with global ValidationPipe:

```typescript
// Already configured in main.ts, so DTOs are validated automatically

@Post()
create(@Body() createDto: CreateRestaurantDto) {
  // createDto is already validated
  return this.restaurantsService.create(createDto);
}
```

## Dependency Injection

```typescript
@Controller('restaurants')
export class RestaurantsController {
  constructor(
    private readonly restaurantsService: RestaurantsService,
    private readonly logger: LoggerService, // Inject other services as needed
  ) {}

  @Get()
  async findAll() {
    this.logger.log('Fetching all restaurants');
    return this.restaurantsService.findAll();
  }
}
```

## Nested Routes

```typescript
@Controller('restaurants/:restaurantId/reviews')
export class ReviewsController {
  constructor(private readonly reviewsService: ReviewsService) {}

  @Get()
  findAllForRestaurant(@Param('restaurantId') restaurantId: string) {
    return this.reviewsService.findAllForRestaurant(restaurantId);
  }

  @Post()
  createForRestaurant(
    @Param('restaurantId') restaurantId: string,
    @Body() createReviewDto: CreateReviewDto,
  ) {
    return this.reviewsService.create(restaurantId, createReviewDto);
  }
}
```

## File Upload

```typescript
import { UseInterceptors, UploadedFile } from '@nestjs/common';
import { FileInterceptor } from '@nestjs/platform-express';

@Controller('restaurants')
export class RestaurantsController {
  @Post('upload')
  @UseInterceptors(FileInterceptor('file'))
  uploadFile(@UploadedFile() file: Express.Multer.File) {
    return {
      filename: file.filename,
      size: file.size,
    };
  }
}
```

## Response Serialization

```typescript
import { UseInterceptors, ClassSerializerInterceptor } from '@nestjs/common';

@Controller('restaurants')
@UseInterceptors(ClassSerializerInterceptor)
export class RestaurantsController {
  // Responses are automatically serialized using DTOs with @Expose/@Exclude
  
  @Get(':id')
  async findOne(@Param('id') id: string): Promise<RestaurantResponseDto> {
    return this.restaurantsService.findOne(id);
  }
}
```

## Best Practices

1. **Thin controllers**: Business logic belongs in services
2. **Use DTOs**: For request validation and response formatting
3. **Async/await**: Use async methods for database operations
4. **Explicit types**: Define return types for all methods
5. **Inject services**: Use constructor injection
6. **Handle errors**: Throw appropriate HTTP exceptions
7. **Validate inputs**: Use ValidationPipe with DTOs
8. **Consistent naming**: `findAll`, `findOne`, `create`, `update`, `remove`
9. **RESTful routes**: Follow REST conventions
10. **One responsibility**: Each controller handles one resource

## Controller Testing

See `unit-testing-patterns.mdc` for detailed controller testing patterns.

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { RestaurantsController } from './restaurants.controller';
import { RestaurantsService } from './restaurants.service';

describe('RestaurantsController', () => {
  let controller: RestaurantsController;
  let service: RestaurantsService;

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      controllers: [RestaurantsController],
      providers: [
        {
          provide: RestaurantsService,
          useValue: {
            findAll: jest.fn(),
            findOne: jest.fn(),
            create: jest.fn(),
          },
        },
      ],
    }).compile();

    controller = module.get<RestaurantsController>(RestaurantsController);
    service = module.get<RestaurantsService>(RestaurantsService);
  });

  it('should be defined', () => {
    expect(controller).toBeDefined();
  });
});
```
