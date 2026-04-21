# NestJS Repository and TypeORM Patterns

## Overview

TypeORM is the recommended ORM for NestJS. Repositories handle data persistence.

**Schema-First Development**: All entities MUST match the database schema design:
- **Database Schema**: `design-inputs/database-schema-design/restaurant-schema.sql`
- **Schema Name**: `restaurant` (all tables in this schema)
- **Key Tables**: `restaurant.restaurant`, `restaurant.menu`, `restaurant.menu_ratings`
- **Extensions**: pgcrypto, pg_trgm, postgis

See Constitution Principle II (Schema-First Database Design) for requirements.

## Entity Definition

```typescript
import {
  Entity,
  PrimaryGeneratedColumn,
  Column,
  CreateDateColumn,
  UpdateDateColumn,
  ManyToOne,
  OneToMany,
} from 'typeorm';

@Entity('restaurants')
export class Restaurant {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @Column({ length: 100 })
  name: string;

  @Column({ type: 'text', nullable: true })
  description: string;

  @Column({ type: 'enum', enum: ['ITALIAN', 'CHINESE', 'INDIAN'] })
  cuisine: string;

  @Column({ type: 'decimal', precision: 2, scale: 1, default: 0 })
  rating: number;

  @Column({ default: true })
  isActive: boolean;

  @CreateDateColumn()
  createdAt: Date;

  @UpdateDateColumn()
  updatedAt: Date;
}
```

## Column Types

```typescript
@Entity()
export class Example {
  @Column()
  stringColumn: string;

  @Column({ type: 'int' })
  intColumn: number;

  @Column({ type: 'decimal', precision: 10, scale: 2 })
  decimalColumn: number;

  @Column({ type: 'boolean', default: false })
  booleanColumn: boolean;

  @Column({ type: 'timestamp' })
  timestampColumn: Date;

  @Column({ type: 'text' })
  textColumn: string;

  @Column({ type: 'json', nullable: true })
  jsonColumn: object;

  @Column({ type: 'simple-array', nullable: true })
  arrayColumn: string[];
}
```

## Relationships

### One-to-Many
```typescript
// Restaurant has many Reviews
@Entity('restaurants')
export class Restaurant {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @Column()
  name: string;

  @OneToMany(() => Review, review => review.restaurant)
  reviews: Review[];
}

@Entity('reviews')
export class Review {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @Column()
  rating: number;

  @ManyToOne(() => Restaurant, restaurant => restaurant.reviews)
  restaurant: Restaurant;

  @Column()
  restaurantId: string; // Foreign key
}
```

### Many-to-One
```typescript
@Entity('orders')
export class Order {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @ManyToOne(() => User, user => user.orders)
  user: User;

  @Column()
  userId: string;
}
```

### Many-to-Many
```typescript
@Entity('restaurants')
export class Restaurant {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @ManyToMany(() => Tag, tag => tag.restaurants)
  @JoinTable()
  tags: Tag[];
}

@Entity('tags')
export class Tag {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @ManyToMany(() => Restaurant, restaurant => restaurant.tags)
  tags: Restaurant[];
}
```

## Using Repository in Service

```typescript
import { Injectable } from '@nestjs/common';
import { InjectRepository } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { Restaurant } from './entities/restaurant.entity';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
  ) {}

  // Repository methods available:
  // find, findOne, findAndCount, save, remove, etc.
}
```

## Basic Repository Operations

### Find All
```typescript
async findAll(): Promise<Restaurant[]> {
  return this.restaurantRepository.find();
}
```

### Find One
```typescript
async findOne(id: string): Promise<Restaurant> {
  return this.restaurantRepository.findOne({ where: { id } });
}

// Find by other field
async findByName(name: string): Promise<Restaurant> {
  return this.restaurantRepository.findOne({ where: { name } });
}
```

### Create and Save
```typescript
async create(createDto: CreateRestaurantDto): Promise<Restaurant> {
  const restaurant = this.restaurantRepository.create(createDto);
  return this.restaurantRepository.save(restaurant);
}
```

### Update
```typescript
async update(id: string, updateDto: UpdateRestaurantDto): Promise<Restaurant> {
  const restaurant = await this.findOne(id);
  Object.assign(restaurant, updateDto);
  return this.restaurantRepository.save(restaurant);
}
```

### Delete
```typescript
async remove(id: string): Promise<void> {
  const restaurant = await this.findOne(id);
  await this.restaurantRepository.remove(restaurant);
}

// Or use delete (doesn't load entity first)
async delete(id: string): Promise<void> {
  await this.restaurantRepository.delete(id);
}
```

## Query Builder

### Basic Query
```typescript
async findByCuisine(cuisine: string): Promise<Restaurant[]> {
  return this.restaurantRepository
    .createQueryBuilder('restaurant')
    .where('restaurant.cuisine = :cuisine', { cuisine })
    .getMany();
}
```

### Complex Queries
```typescript
async findWithFilters(filterDto: RestaurantFilterDto): Promise<Restaurant[]> {
  const { cuisine, minRating, search } = filterDto;
  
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

  return queryBuilder
    .orderBy('restaurant.createdAt', 'DESC')
    .getMany();
}
```

### Pagination with Query Builder
```typescript
async findAllPaginated(page: number, limit: number): Promise<[Restaurant[], number]> {
  const queryBuilder = this.restaurantRepository.createQueryBuilder('restaurant');
  
  const [results, total] = await queryBuilder
    .skip((page - 1) * limit)
    .take(limit)
    .orderBy('restaurant.createdAt', 'DESC')
    .getManyAndCount();
    
  return [results, total];
}
```

### Joins
```typescript
async findWithReviews(id: string): Promise<Restaurant> {
  return this.restaurantRepository
    .createQueryBuilder('restaurant')
    .leftJoinAndSelect('restaurant.reviews', 'review')
    .where('restaurant.id = :id', { id })
    .getOne();
}
```

## Find Options

### Basic Find Options
```typescript
async findAll(): Promise<Restaurant[]> {
  return this.restaurantRepository.find({
    where: { isActive: true },
    order: { createdAt: 'DESC' },
    take: 10,
    skip: 0,
  });
}
```

### With Relations
```typescript
async findOne(id: string): Promise<Restaurant> {
  return this.restaurantRepository.findOne({
    where: { id },
    relations: ['reviews', 'menuItems'],
  });
}
```

### Select Specific Fields
```typescript
async findAll(): Promise<Restaurant[]> {
  return this.restaurantRepository.find({
    select: ['id', 'name', 'rating'],
  });
}
```

## Pagination

```typescript
async findAllPaginated(page: number, limit: number): Promise<[Restaurant[], number]> {
  const skip = (page - 1) * limit;
  
  return this.restaurantRepository.findAndCount({
    skip,
    take: limit,
    order: { createdAt: 'DESC' },
  });
}
```

## Transactions

```typescript
import { DataSource } from 'typeorm';

@Injectable()
export class RestaurantsService {
  constructor(
    @InjectRepository(Restaurant)
    private readonly restaurantRepository: Repository<Restaurant>,
    private readonly dataSource: DataSource,
  ) {}

  async createWithTransaction(createDto: CreateRestaurantDto): Promise<Restaurant> {
    const queryRunner = this.dataSource.createQueryRunner();
    
    await queryRunner.connect();
    await queryRunner.startTransaction();
    
    try {
      const restaurant = queryRunner.manager.create(Restaurant, createDto);
      const saved = await queryRunner.manager.save(restaurant);
      
      // Perform other operations
      
      await queryRunner.commitTransaction();
      return saved;
    } catch (error) {
      await queryRunner.rollbackTransaction();
      throw error;
    } finally {
      await queryRunner.release();
    }
  }
}
```

## Custom Repository Pattern (Recommended)

**Pattern**: Use DataSource injection pattern for custom repositories following [NestJS TypeORM Repository Pattern](https://docs.nestjs.com/techniques/database#repository-pattern).

### DataSource Injection Pattern

```typescript
import { Injectable } from '@nestjs/common';
import { DataSource, Repository } from 'typeorm';
import { Restaurant } from './entities/restaurant.entity';

@Injectable()
export class RestaurantsRepository {
  private readonly repository: Repository<Restaurant>;

  constructor(private readonly dataSource: DataSource) {
    this.repository = this.dataSource.getRepository(Restaurant);
  }

  async findOneById(id: string): Promise<Restaurant | null> {
    return this.repository.findOne({ where: { id } });
  }

  async findByRatingRange(min: number, max: number): Promise<Restaurant[]> {
    return this.repository
      .createQueryBuilder('restaurant')
      .where('restaurant.rating BETWEEN :min AND :max', { min, max })
      .getMany();
  }
}
```

### Repository Return Types

- **Repositories return entities** (raw database results)
- **Services handle DTO transformation** and business logic
- **Repositories return null** for not found (services throw exceptions)

### Custom Result Types for Complex Queries

For queries with computed fields (e.g., distance calculation):

```typescript
export interface NearbyRestaurantsResult {
  entities: Restaurant[];
  raw: Array<{ distance: number }>;
  total: number;
}

@Injectable()
export class RestaurantsRepository {
  async findNearby(
    latitude: number,
    longitude: number,
    radius: number,
    limit: number,
    offset: number,
    activeOnly: boolean,
  ): Promise<NearbyRestaurantsResult> {
    const queryBuilder = this.repository
      .createQueryBuilder('restaurant')
      .addSelect(
        `ST_Distance(...) / 1000`,
        'distance',
      )
      .limit(limit)
      .offset(offset);

    const [{ entities, raw }, total] = await Promise.all([
      queryBuilder.getRawAndEntities(),
      queryBuilder.getCount(),
    ]);

    return { entities, raw, total };
  }
}
```

### Error Handling

- **Repositories**: Return `null` or `undefined` for not found
- **Services**: Throw exceptions (e.g., `NotFoundException`)

```typescript
// Repository returns null
async findOneById(id: string): Promise<Restaurant | null> {
  return this.repository.findOne({ where: { id } });
}

// Service throws exception
async findOne(id: string): Promise<RestaurantDetailsResponseDto> {
  const restaurant = await this.restaurantsRepository.findOneById(id);
  if (!restaurant) {
    throw new NotFoundException(`Restaurant with ID ${id} not found`);
  }
  return plainToClass(RestaurantDetailsResponseDto, restaurant);
}
```

### Module Registration

```typescript
@Module({
  imports: [
    TypeOrmModule.forFeature([Restaurant, Menu, MenuRatings]),
  ],
  providers: [
    RestaurantsRepository,
    MenuRepository,
    MenuRatingsRepository,
    RestaurantsService,
  ],
  exports: [RestaurantsService],
})
export class RestaurantsModule {}
```

### Testing Custom Repositories

```typescript
describe('RestaurantsRepository', () => {
  let repository: RestaurantsRepository;
  let dataSource: DataSource;

  beforeEach(async () => {
    const module: TestingModule = await Test.createTestingModule({
      providers: [
        RestaurantsRepository,
        {
          provide: DataSource,
          useValue: {
            getRepository: jest.fn().mockReturnValue({
              findOne: jest.fn(),
              createQueryBuilder: jest.fn(),
            }),
          },
        },
      ],
    }).compile();

    repository = module.get<RestaurantsRepository>(RestaurantsRepository);
    dataSource = module.get<DataSource>(DataSource);
  });
});
```

## Aggregations

```typescript
async getAverageRating(): Promise<number> {
  const result = await this.restaurantRepository
    .createQueryBuilder('restaurant')
    .select('AVG(restaurant.rating)', 'average')
    .getRawOne();
    
  return parseFloat(result.average) || 0;
}

async getRestaurantCount(): Promise<number> {
  return this.restaurantRepository.count();
}

async getCountByCuisine(): Promise<{ cuisine: string; count: number }[]> {
  return this.restaurantRepository
    .createQueryBuilder('restaurant')
    .select('restaurant.cuisine', 'cuisine')
    .addSelect('COUNT(*)', 'count')
    .groupBy('restaurant.cuisine')
    .getRawMany();
}
```

## Soft Delete

```typescript
import { Entity, DeleteDateColumn } from 'typeorm';

@Entity('restaurants')
export class Restaurant {
  @PrimaryGeneratedColumn('uuid')
  id: string;

  @Column()
  name: string;

  @DeleteDateColumn()
  deletedAt: Date; // Automatically managed
}

// Usage
await this.restaurantRepository.softDelete(id);

// Find including soft-deleted
await this.restaurantRepository.find({ withDeleted: true });

// Restore
await this.restaurantRepository.restore(id);
```

## Module Registration

```typescript
import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';
import { RestaurantsController } from './restaurants.controller';
import { RestaurantsService } from './restaurants.service';
import { Restaurant } from './entities/restaurant.entity';

@Module({
  imports: [TypeOrmModule.forFeature([Restaurant])],
  controllers: [RestaurantsController],
  providers: [RestaurantsService],
  exports: [RestaurantsService],
})
export class RestaurantsModule {}
```

## Database Module Setup

```typescript
// app.module.ts
import { Module } from '@nestjs/common';
import { TypeOrmModule } from '@nestjs/typeorm';

@Module({
  imports: [
    TypeOrmModule.forRoot({
      type: 'postgres',
      host: process.env.DB_HOST || 'localhost',
      port: parseInt(process.env.DB_PORT) || 5432,
      username: process.env.DB_USERNAME,
      password: process.env.DB_PASSWORD,
      database: process.env.DB_NAME,
      entities: [__dirname + '/**/*.entity{.ts,.js}'],
      synchronize: false, // Never true in production
      migrations: [__dirname + '/migrations/*{.ts,.js}'],
    }),
  ],
})
export class AppModule {}
```

## Migrations

```bash
# Generate migration
npm run typeorm migration:generate -- -n CreateRestaurants

# Run migrations
npm run typeorm migration:run

# Revert migration
npm run typeorm migration:revert
```

## Best Practices

1. **Never use synchronize in production**: Use migrations instead
2. **Use transactions**: For multi-step operations
3. **Lazy loading**: Avoid N+1 queries, use eager loading or query builder
4. **Indexes**: Add indexes to frequently queried columns
5. **Use Query Builder**: For complex queries
6. **Pagination**: Always paginate large datasets
7. **Type safety**: Leverage TypeScript for entity definitions
8. **Soft delete**: Consider soft deletes for audit trails
9. **Connection pooling**: Configure appropriately for your load
10. **Avoid circular dependencies**: Between entities

## Testing Repository

See `unit-testing-patterns.mdc` for repository mocking in tests.

```typescript
import { Test, TestingModule } from '@nestjs/testing';
import { getRepositoryToken } from '@nestjs/typeorm';
import { Repository } from 'typeorm';
import { RestaurantsService } from './restaurants.service';
import { Restaurant } from './entities/restaurant.entity';

describe('RestaurantsService', () => {
  let service: RestaurantsService;
  let repository: Repository<Restaurant>;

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
          },
        },
      ],
    }).compile();

    service = module.get<RestaurantsService>(RestaurantsService);
    repository = module.get<Repository<Restaurant>>(getRepositoryToken(Restaurant));
  });
});
```
