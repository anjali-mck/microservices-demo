# NestJS Unit Testing Patterns with Jest

## Overview

Unit tests focus on testing individual components in isolation using mocks.

## Setup

### Test File Naming
- Controllers: `*.controller.spec.ts`
- Services: `*.service.spec.ts`
- Other: `*.spec.ts`

### Test Structure
```typescript
import { Test, TestingModule } from '@nestjs/testing';

describe('ComponentName', () => {
  let component: ComponentType;
  let dependency: DependencyType;

  beforeEach(async () => {
    // Setup test module
  });

  afterEach(() => {
    // Cleanup
    jest.clearAllMocks();
  });

  describe('methodName', () => {
    it('should do something', () => {
      // Test case
    });
  });
});
```

## Controller Testing

### Basic Controller Test
```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { RestaurantsController } from './restaurants.controller';
import { RestaurantsService } from './restaurants.service';
import { CreateRestaurantDto } from './dto/request/create-restaurant.dto';

describe('RestaurantsController', () => {
  let controller: RestaurantsController;
  let service: RestaurantsService;

  const mockRestaurantsService = {
    findAll: jest.fn(),
    findOne: jest.fn(),
    create: jest.fn(),
    update: jest.fn(),
    remove: jest.fn(),
  };

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      controllers: [RestaurantsController],
      providers: [
        {
          provide: RestaurantsService,
          useValue: mockRestaurantsService,
        },
      ],
    }).compile();

    controller = module.get<RestaurantsController>(RestaurantsController);
    service = module.get<RestaurantsService>(RestaurantsService);
  });

  afterEach(() => {
    jest.clearAllMocks();
  });

  it('should be defined', () => {
    expect(controller).toBeDefined();
  });

  describe('findAll', () => {
    it('should return an array of restaurants', async () => {
      const mockRestaurants = [
        { id: '1', name: 'Restaurant 1', cuisine: 'ITALIAN', rating: 4.5 },
        { id: '2', name: 'Restaurant 2', cuisine: 'CHINESE', rating: 4.0 },
      ];

      mockRestaurantsService.findAll.mockResolvedValue(mockRestaurants);

      const result = await controller.findAll();

      expect(result).toEqual(mockRestaurants);
      expect(service.findAll).toHaveBeenCalledTimes(1);
    });
  });

  describe('findOne', () => {
    it('should return a single restaurant', async () => {
      const mockRestaurant = {
        id: '1',
        name: 'Restaurant 1',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      mockRestaurantsService.findOne.mockResolvedValue(mockRestaurant);

      const result = await controller.findOne('1');

      expect(result).toEqual(mockRestaurant);
      expect(service.findOne).toHaveBeenCalledWith('1');
    });
  });

  describe('create', () => {
    it('should create a restaurant', async () => {
      const createDto: CreateRestaurantDto = {
        name: 'New Restaurant',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      const mockCreated = {
        id: '1',
        ...createDto,
      };

      mockRestaurantsService.create.mockResolvedValue(mockCreated);

      const result = await controller.create(createDto);

      expect(result).toEqual(mockCreated);
      expect(service.create).toHaveBeenCalledWith(createDto);
    });
  });

  describe('update', () => {
    it('should update a restaurant', async () => {
      const updateDto = { name: 'Updated Name' };
      const mockUpdated = {
        id: '1',
        name: 'Updated Name',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      mockRestaurantsService.update.mockResolvedValue(mockUpdated);

      const result = await controller.update('1', updateDto);

      expect(result).toEqual(mockUpdated);
      expect(service.update).toHaveBeenCalledWith('1', updateDto);
    });
  });

  describe('remove', () => {
    it('should remove a restaurant', async () => {
      mockRestaurantsService.remove.mockResolvedValue(undefined);

      await controller.remove('1');

      expect(service.remove).toHaveBeenCalledWith('1');
    });
  });
});
```

## Service Testing with Repository Mock

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { getRepositoryToken } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { RestaurantsService } from './restaurants.service';
import { Restaurant } from './entities/restaurant.entity';
import { NotFoundException } from '@nestjs/common';

describe('RestaurantsService', () => {
  let service: RestaurantsService;
  let repository: Repository<Restaurant>;

  const mockRepository = {
    find: jest.fn(),
    findOne: jest.fn(),
    findAndCount: jest.fn(),
    create: jest.fn(),
    save: jest.fn(),
    remove: jest.fn(),
    delete: jest.fn(),
    createQueryBuilder: jest.fn(),
  };

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        RestaurantsService,
        {
          provide: getRepositoryToken(Restaurant),
          useValue: mockRepository,
        },
      ],
    }).compile();

    service = module.get<RestaurantsService>(RestaurantsService);
    repository = module.get<Repository<Restaurant>>(
      getRepositoryToken(Restaurant),
    );
  });

  afterEach(() => {
    jest.clearAllMocks();
  });

  it('should be defined', () => {
    expect(service).toBeDefined();
  });

  describe('findAll', () => {
    it('should return an array of restaurants', async () => {
      const mockRestaurants = [
        { id: '1', name: 'Restaurant 1', cuisine: 'ITALIAN', rating: 4.5 },
        { id: '2', name: 'Restaurant 2', cuisine: 'CHINESE', rating: 4.0 },
      ];

      mockRepository.find.mockResolvedValue(mockRestaurants);

      const result = await service.findAll();

      expect(result).toEqual(mockRestaurants);
      expect(repository.find).toHaveBeenCalledTimes(1);
    });
  });

  describe('findOne', () => {
    it('should return a single restaurant', async () => {
      const mockRestaurant = {
        id: '1',
        name: 'Restaurant 1',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      mockRepository.findOne.mockResolvedValue(mockRestaurant);

      const result = await service.findOne('1');

      expect(result).toEqual(mockRestaurant);
      expect(repository.findOne).toHaveBeenCalledWith({ where: { id: '1' } });
    });

    it('should throw NotFoundException when restaurant not found', async () => {
      mockRepository.findOne.mockResolvedValue(null);

      await expect(service.findOne('999')).rejects.toThrow(NotFoundException);
      expect(repository.findOne).toHaveBeenCalledWith({ where: { id: '999' } });
    });
  });

  describe('create', () => {
    it('should create a restaurant', async () => {
      const createDto = {
        name: 'New Restaurant',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      const mockCreated = {
        id: '1',
        ...createDto,
        createdAt: new Date(),
        updatedAt: new Date(),
      };

      mockRepository.create.mockReturnValue(createDto);
      mockRepository.save.mockResolvedValue(mockCreated);

      const result = await service.create(createDto);

      expect(result).toEqual(mockCreated);
      expect(repository.create).toHaveBeenCalledWith(createDto);
      expect(repository.save).toHaveBeenCalledWith(createDto);
    });
  });

  describe('update', () => {
    it('should update a restaurant', async () => {
      const updateDto = { name: 'Updated Name' };
      const existingRestaurant = {
        id: '1',
        name: 'Old Name',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };
      const updatedRestaurant = {
        ...existingRestaurant,
        ...updateDto,
      };

      mockRepository.findOne.mockResolvedValue(existingRestaurant);
      mockRepository.save.mockResolvedValue(updatedRestaurant);

      const result = await service.update('1', updateDto);

      expect(result).toEqual(updatedRestaurant);
      expect(repository.findOne).toHaveBeenCalledWith({ where: { id: '1' } });
      expect(repository.save).toHaveBeenCalled();
    });
  });

  describe('remove', () => {
    it('should remove a restaurant', async () => {
      const mockRestaurant = {
        id: '1',
        name: 'Restaurant 1',
        cuisine: 'ITALIAN',
        rating: 4.5,
      };

      mockRepository.findOne.mockResolvedValue(mockRestaurant);
      mockRepository.remove.mockResolvedValue(mockRestaurant);

      await service.remove('1');

      expect(repository.findOne).toHaveBeenCalledWith({ where: { id: '1' } });
      expect(repository.remove).toHaveBeenCalledWith(mockRestaurant);
    });
  });
});
```

## Testing with Multiple Dependencies

```typescript
describe('OrdersService', () => {
  let service: OrdersService;
  let orderRepository: Repository<Order>;
  let restaurantService: RestaurantsService;

  const mockOrderRepository = {
    find: jest.fn(),
    findOne: jest.fn(),
    create: jest.fn(),
    save: jest.fn(),
  };

  const mockRestaurantService = {
    findOne: jest.fn(),
  };

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        OrdersService,
        {
          provide: getRepositoryToken(Order),
          useValue: mockOrderRepository,
        },
        {
          provide: RestaurantsService,
          useValue: mockRestaurantService,
        },
      ],
    }).compile();

    service = module.get<OrdersService>(OrdersService);
    orderRepository = module.get<Repository<Order>>(getRepositoryToken(Order));
    restaurantService = module.get<RestaurantsService>(RestaurantsService);
  });

  it('should create an order', async () => {
    const createOrderDto = {
      restaurantId: '1',
      items: ['item1', 'item2'],
    };

    const mockRestaurant = { id: '1', name: 'Restaurant 1' };
    const mockOrder = { id: '1', ...createOrderDto };

    mockRestaurantService.findOne.mockResolvedValue(mockRestaurant);
    mockOrderRepository.create.mockReturnValue(mockOrder);
    mockOrderRepository.save.mockResolvedValue(mockOrder);

    const result = await service.create(createOrderDto);

    expect(result).toEqual(mockOrder);
    expect(restaurantService.findOne).toHaveBeenCalledWith('1');
  });
});
```

## Testing Query Builder

```typescript
describe('findByCuisine', () => {
  it('should return restaurants by cuisine', async () => {
    const mockRestaurants = [
      { id: '1', name: 'Restaurant 1', cuisine: 'ITALIAN' },
    ];

    const mockQueryBuilder = {
      where: jest.fn().mockReturnThis(),
      getMany: jest.fn().mockResolvedValue(mockRestaurants),
    };

    mockRepository.createQueryBuilder.mockReturnValue(mockQueryBuilder);

    const result = await service.findByCuisine('ITALIAN');

    expect(result).toEqual(mockRestaurants);
    expect(repository.createQueryBuilder).toHaveBeenCalledWith('restaurant');
    expect(mockQueryBuilder.where).toHaveBeenCalledWith(
      'restaurant.cuisine = :cuisine',
      { cuisine: 'ITALIAN' },
    );
    expect(mockQueryBuilder.getMany).toHaveBeenCalled();
  });
});
```

## Testing Pagination

```typescript
describe('findAllPaginated', () => {
  it('should return paginated results', async () => {
    const mockRestaurants = [
      { id: '1', name: 'Restaurant 1' },
      { id: '2', name: 'Restaurant 2' },
    ];
    const total = 10;

    mockRepository.findAndCount.mockResolvedValue([mockRestaurants, total]);

    const result = await service.findAllPaginated(1, 20);

    expect(result.data).toEqual(mockRestaurants);
    expect(result.meta.total).toBe(total);
    expect(result.meta.page).toBe(1);
    expect(result.meta.limit).toBe(20);
    expect(repository.findAndCount).toHaveBeenCalledWith({
      skip: 0,
      take: 20,
      order: { createdAt: 'DESC' },
    });
  });
});
```

## Testing Error Cases

```typescript
describe('error handling', () => {
  it('should throw NotFoundException when restaurant not found', async () => {
    mockRepository.findOne.mockResolvedValue(null);

    await expect(service.findOne('999')).rejects.toThrow(NotFoundException);
    await expect(service.findOne('999')).rejects.toThrow(
      'Restaurant with ID 999 not found',
    );
  });

  it('should handle database errors', async () => {
    mockRepository.save.mockRejectedValue(new Error('Database error'));

    await expect(service.create({ name: 'Test' })).rejects.toThrow();
  });
});
```

## Testing DTOs

```typescript
import { validate } from 'class-validator';
import { plainToClass } from 'class-transformer';
import { CreateRestaurantDto } from './create-restaurant.dto';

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

  it('should fail validation with empty name', async () => {
    const dto = plainToClass(CreateRestaurantDto, {
      name: '',
      cuisine: 'ITALIAN',
      rating: 4.5,
    });

    const errors = await validate(dto);
    expect(errors.length).toBeGreaterThan(0);
    expect(errors[0].property).toBe('name');
  });

  it('should fail validation with invalid rating', async () => {
    const dto = plainToClass(CreateRestaurantDto, {
      name: 'Test Restaurant',
      cuisine: 'ITALIAN',
      rating: 6, // Invalid: max is 5
    });

    const errors = await validate(dto);
    expect(errors.length).toBeGreaterThan(0);
  });
});
```

## Test Coverage

### Run Tests
```bash
# Run all tests
npm run test

# Run with coverage
npm run test:cov

# Watch mode
npm run test:watch

# Specific file
npm run test restaurants.service.spec.ts
```

### Coverage Goals
- Aim for 80%+ code coverage
- Focus on critical business logic
- Test happy paths and error cases

## Best Practices

1. **Mock dependencies**: Always mock external dependencies
2. **Clear mocks**: Use `afterEach(() => jest.clearAllMocks())`
3. **Test isolation**: Each test should be independent
4. **Descriptive names**: Use clear test descriptions
5. **Arrange-Act-Assert**: Follow AAA pattern
6. **Test edge cases**: Include error scenarios
7. **Mock return values**: Use realistic mock data
8. **Verify calls**: Assert that mocks were called correctly
9. **Avoid integration tests**: Unit tests should be fast and isolated
10. **Test business logic**: Focus on service layer logic

## Common Test Utilities

```typescript
// Test data factory
export class TestDataFactory {
  static createRestaurant(overrides?: Partial<Restaurant>): Restaurant {
    return {
      id: '1',
      name: 'Test Restaurant',
      cuisine: 'ITALIAN',
      rating: 4.5,
      createdAt: new Date(),
      updatedAt: new Date(),
      ...overrides,
    };
  }
}

// Usage
const mockRestaurant = TestDataFactory.createRestaurant({ name: 'Custom Name' });
```

## Async Testing

```typescript
describe('async operations', () => {
  it('should handle async operations', async () => {
    mockRepository.findOne.mockResolvedValue(mockRestaurant);
    
    const result = await service.findOne('1');
    
    expect(result).toEqual(mockRestaurant);
  });

  it('should handle rejected promises', async () => {
    mockRepository.findOne.mockRejectedValue(new Error('Database error'));
    
    await expect(service.findOne('1')).rejects.toThrow('Database error');
  });
});
```
