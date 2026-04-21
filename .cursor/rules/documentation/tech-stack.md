# NestJS Technology Stack and Versions

## Core Stack

### Framework and Runtime
- **NestJS**: 10.x (latest stable)
- **Node.js**: 20.x LTS
- **TypeScript**: 5.x

### Database and ORM
- **TypeORM**: 0.3.x
- **PostgreSQL**: 15.x or later
- Database migrations via TypeORM CLI

### Validation and Transformation
- **class-validator**: For DTO validation
- **class-transformer**: For object transformation and serialization

### Testing
- **Jest**: Primary testing framework
- **@nestjs/testing**: NestJS testing utilities
- Unit tests with mocking only (no integration tests)

## Architectural Patterns

### Module-Based Architecture
- Feature-based module organization
- Clear separation of concerns
- Dependency injection throughout

### Layering
```
Controller Layer → Service Layer → Repository Layer → Database
```

### Key Principles
1. **Dependency Injection**: Use NestJS DI container
2. **DTOs**: Separate request and response DTOs
3. **Validation**: Declarative validation with decorators
4. **Type Safety**: Full TypeScript strict mode
5. **Testing**: Unit tests with repository mocking

## Package Management
- **npm** or **pnpm** preferred
- Lock file must be committed
- Semantic versioning for dependencies

## TypeScript Configuration
```json
{
  "compilerOptions": {
    "strict": true,
    "strictNullChecks": true,
    "noImplicitAny": true,
    "esModuleInterop": true,
    "declaration": true,
    "emitDecoratorMetadata": true,
    "experimentalDecorators": true
  }
}
```

## Build and Runtime
- Development: `npm run start:dev` (watch mode)
- Production: Compiled JavaScript with source maps
- Environment-based configuration via ConfigModule
