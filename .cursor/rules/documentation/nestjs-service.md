# NestJS Service Layer Patterns

## Purpose

Services contain business logic and orchestrate data operations:
- Business rules and validation
- Data transformation
- Repository/database interactions
- Communication with external services

## Basic Service Structure

```typescript
import { Injectable, NotFoundException } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { Restaurant } from './entities/restaurant.entity';
import { CreateRestaurantDto } from './dto/request/create-restaurant.dto';
import { UpdateRestaurantDto } from './dto/request/update-restaurant.dto';
import { RestaurantResponseDto } from './dto/response/restaurant.response.dto';
import { plainToInstance } from 'class-transformer';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
  ) {}

  async findAll(): Promise<RestaurantResponseDto[]> {
    const restaurants = await this.restaurantRepository.find();
    return plainToInstance(RestaurantResponseDto, restaurants, {
      excludeExtraneousValues: true,
    });
  }

  async findOne(id: string): Promise<RestaurantResponseDto> {
    const restaurant = await this.restaurantRepository.findOne({ where: { id } });
    
    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }
    
    return plainToInstance(RestaurantResponseDto, restaurant, {
      excludeExtraneousValues: true,
    });
  }

  async create(createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    const restaurant = this.restaurantRepository.create(createDto);
    const saved = await this.restaurantRepository.save(restaurant);
    
    return plainToInstance(RestaurantResponseDto, saved, {
      excludeExtraneousValues: true,
    });
  }

  async update(id: string, updateDto: UpdateRestaurantDto): Promise<RestaurantResponseDto> {
    const restaurant = await this.findOne(id); // Throws if not found
    
    Object.assign(restaurant, updateDto);
    const updated = await this.restaurantRepository.save(restaurant);
    
    return plainToInstance(RestaurantResponseDto, updated, {
      excludeExtraneousValues: true,
    });
  }

  async remove(id: string): Promise<void> {
    const restaurant = await this.findOne(id); // Throws if not found
    await this.restaurantRepository.remove(restaurant);
  }
}
```

## Service with Pagination

```typescript
import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { PaginationQueryDto } from './dto/request/pagination-query.dto';
import { PaginatedResponseDto } from './dto/response/paginated-response.dto';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
  ) {}

  async findAll(
    paginationQuery: PaginationQueryDto,
  ): Promise<PaginatedResponseDto<RestaurantResponseDto>> {
    const { page = 1, limit = 20 } = paginationQuery;
    const skip = (page - 1) * limit;

    const [restaurants, total] = await this.restaurantRepository.findAndCount({
      skip,
      take: limit,
      order: { createdAt: 'DESC' },
    });

    const data = plainToInstance(RestaurantResponseDto, restaurants, {
      excludeExtraneousValues: true,
    });

    return new PaginatedResponseDto(data, page, limit, total);
  }
}
```

## Service with Filtering

```typescript
import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository, FindManyOptions, Like } from 'typeorm';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
  ) {}

  async findAll(filterDto: RestaurantFilterDto): Promise<RestaurantResponseDto[]> {
    const { cuisine, minRating, search, page = 1, limit = 20 } = filterDto;
    
    const queryBuilder = this.restaurantRepository.createQueryBuilder('restaurant');

    if (cuisine) {
      queryBuilder.andWhere('restaurant.cuisine = :cuisine', { cuisine });
    }

    if (minRating) {
      queryBuilder.andWhere('restaurant.rating >= :minRating', { minRating });
    }

    if (search) {
      queryBuilder.andWhere('restaurant.name ILIKE :search', {
        search: `%${search}%`,
      });
    }

    const restaurants = await queryBuilder
      .skip((page - 1) * limit)
      .take(limit)
      .orderBy('restaurant.createdAt', 'DESC')
      .getMany();

    return plainToInstance(RestaurantResponseDto, restaurants, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Service with Relations

```typescript
@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
  ) {}

  async findOne(id: string): Promise<RestaurantResponseDto> {
    const restaurant = await this.restaurantRepository.findOne({
      where: { id },
      relations: ['reviews', 'menuItems'], // Load related entities
    });

    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }

    return plainToInstance(RestaurantResponseDto, restaurant, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Service with Multiple Repositories

```typescript
import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { Restaurant } from './entities/restaurant.entity';
import { Review } from './entities/review.entity';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
    @InjectRepository(Review)
    private readonly reviewRepository: Repository<Review>,
  ) {}

  async create(createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    const restaurant = this.restaurantRepository.create(createDto);
    const saved = await this.restaurantRepository.save(restaurant);

    // Create default review or perform other operations
    await this.reviewRepository.save({
      restaurant: saved,
      rating: 0,
      comment: 'No reviews yet',
    });

    return plainToInstance(RestaurantResponseDto, saved, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Service with Transactions

```typescript
import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository, DataSource } from 'typeorm';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
    private readonly dataSource: DataSource,
  ) {}

  async createWithMenuItems(
    createDto: CreateRestaurantDto,
  ): Promise<RestaurantResponseDto> {
    const queryRunner = this.dataSource.createQueryRunner();
    await queryRunner.connect();
    await queryRunner.startTransaction();

    try {
      // Create restaurant
      const restaurant = queryRunner.manager.create(Restaurant, createDto);
      const savedRestaurant = await queryRunner.manager.save(restaurant);

      // Create menu items
      const menuItems = createDto.menuItems.map(item =>
        queryRunner.manager.create(MenuItem, {
          ...item,
          restaurant: savedRestaurant,
        }),
      );
      await queryRunner.manager.save(menuItems);

      await queryRunner.commitTransaction();

      return plainToInstance(RestaurantResponseDto, savedRestaurant, {
        excludeExtraneousValues: true,
      });
    } catch (error) {
      await queryRunner.rollbackTransaction();
      throw error;
    } finally {
      await queryRunner.release();
    }
  }
}
```

## Service Composition

```typescript
import { Injectable } from '@nestjs/common';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
    private readonly reviewsService: ReviewsService, // Inject another service
    private readonly notificationService: NotificationService,
  ) {}

  async create(createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    const restaurant = this.restaurantRepository.create(createDto);
    const saved = await this.restaurantRepository.save(restaurant);

    // Use other services
    await this.reviewsService.createDefaultReview(saved.id);
    await this.notificationService.sendNewRestaurantNotification(saved);

    return plainToInstance(RestaurantResponseDto, saved, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Error Handling

```typescript
import {
  Injectable,
  NotFoundException,
  BadRequestException,
  ConflictException,
} from '@nestjs/common';

@Injectable()
export class RestaurantsService {
  async findOne(id: string): Promise<RestaurantResponseDto> {
    if (!id) {
      throw new BadRequestException('Restaurant ID is required');
    }

    const restaurant = await this.restaurantRepository.findOne({ where: { id } });

    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }

    return plainToInstance(RestaurantResponseDto, restaurant, {
      excludeExtraneousValues: true,
    });
  }

  async create(createDto: CreateRestaurantDto): Promise<RestaurantResponseDto> {
    // Check for duplicate
    const existing = await this.restaurantRepository.findOne({
      where: { name: createDto.name },
    });

    if (existing) {
      throw new ConflictException(
        `Restaurant with name ${createDto.name} already exists`,
      );
    }

    const restaurant = this.restaurantRepository.create(createDto);
    const saved = await this.restaurantRepository.save(restaurant);

    return plainToInstance(RestaurantResponseDto, saved, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Business Logic Validation

```typescript
import { Injectable, BadRequestException } from '@nestjs/common';

@Injectable()
export class RestaurantsService {
  async updateRating(
    id: string,
    newRating: number,
  ): Promise<RestaurantResponseDto> {
    const restaurant = await this.findOne(id);

    // Business rule: rating must be between 0 and 5
    if (newRating < 0 || newRating > 5) {
      throw new BadRequestException('Rating must be between 0 and 5');
    }

    // Business rule: can't decrease rating below current
    if (newRating < restaurant.rating) {
      throw new BadRequestException('Cannot decrease restaurant rating');
    }

    restaurant.rating = newRating;
    const updated = await this.restaurantRepository.save(restaurant);

    return plainToInstance(RestaurantResponseDto, updated, {
      excludeExtraneousValues: true,
    });
  }
}
```

## Mapper Pattern (Alternative to class-transformer)

```typescript
import { Injectable } from '@nestjs/common';
import { RestaurantMapper } from './mappers/restaurant.mapper';

@Injectable()
export class RestaurantsService {
  async findAll(): Promise<RestaurantResponseDto[]> {
    const restaurants = await this.restaurantRepository.find();
    return RestaurantMapper.toResponseDtoList(restaurants);
  }

  async findOne(id: string): Promise<RestaurantResponseDto> {
    const restaurant = await this.restaurantRepository.findOne({ where: { id } });
    
    if (!restaurant) {
      throw new NotFoundException(`Restaurant with ID ${id} not found`);
    }
    
    return RestaurantMapper.toResponseDto(restaurant);
  }
}
```

## Best Practices

1. **Single Responsibility**: Each service should handle one domain/feature
2. **Dependency Injection**: Inject repositories and other services via constructor
3. **Error Handling**: Throw appropriate HTTP exceptions
4. **Use DTOs**: Transform entities to response DTOs
5. **Async/Await**: Use async methods for all I/O operations
6. **Transactions**: Use transactions for multi-step operations
7. **Business Logic**: Keep business logic in services, not controllers
8. **Validation**: Validate business rules in services
9. **Type Safety**: Use TypeScript types everywhere
10. **Testability**: Design services to be easily unit tested

## Service Testing

See `unit-testing-patterns.mdc` for detailed service testing patterns.

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { getRepositoryToken } from '@nestjs/typeorm';
import { RestaurantsService } from './restaurants.service';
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
            find: jest.fn(),
            findOne: jest.fn(),
            create: jest.fn(),
            save: jest.fn(),
            remove: jest.fn(),
          },
        },
      ],
    }).compile();

    service = module.get<RestaurantsService>(RestaurantsService);
    repository = module.get(getRepositoryToken(Restaurant));
  });

  it('should be defined', () => {
    expect(service).toBeDefined();
  });
});
```
