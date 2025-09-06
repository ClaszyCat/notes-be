# Sarana Notes - Backend API

A robust RESTful API built with Go, Fiber, and GORM for the Sarana Notes application. This backend provides user authentication, note management, and image upload functionality with JWT-based security.

## Features

- **User Authentication**: Registration, login, logout with JWT tokens
- **Note Management**: Complete CRUD operations for notes
- **Image Upload**: Support for note image attachments
- **Search**: Search notes by title and content
- **Pagination**: Efficient paginated responses
- **Security**: JWT authentication, CORS, Helmet security headers
- **Validation**: Request validation using Go Playground Validator
- **Documentation**: Auto-generated Swagger API documentation
- **Testing**: Comprehensive unit and integration tests

## Tech Stack

- **Framework**: Go Fiber v2
- **Language**: Go 1.22+
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens
- **Validation**: Go Playground Validator
- **Documentation**: Swagger/OpenAPI
- **Logging**: Logrus
- **Configuration**: Viper
- **Email**: Gomail
- **Testing**: Testify

## Project Structure

```
src/
├── config/                 # Configuration management
│   ├── config.go          # Environment variables
│   ├── fiber.go           # Fiber app configuration
│   ├── oauth2.go          # OAuth2 configuration
│   ├── roles.go           # User roles configuration
│   └── tokens.go          # JWT token configuration
├── controller/            # HTTP handlers
│   ├── auth_controller.go # Authentication endpoints
│   ├── note_controller.go # Notes CRUD endpoints
│   ├── user_controller.go # User management endpoints
│   └── health_check_controller.go
├── database/              # Database configuration
│   ├── database.go        # Database connection
│   ├── init/              # Database initialization
│   └── migrations/        # Database migrations
├── docs/                  # Swagger documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
├── middleware/            # HTTP middleware
│   ├── auth.go            # Authentication middleware
│   ├── jwt.go             # JWT validation
│   ├── limiter.go         # Rate limiting
│   ├── logger.go          # Request logging
│   └── recover.go         # Panic recovery
├── model/                 # Database models
│   ├── note_model.go      # Note entity
│   ├── user_model.go      # User entity
│   └── token_model.go     # Token entity
├── response/              # API response structures
│   ├── auth_response.go   # Authentication responses
│   ├── error_response.go  # Error responses
│   ├── response.go        # Base response structure
│   └── user_response.go   # User responses
├── router/                # Route definitions
│   ├── auth_route.go      # Authentication routes
│   ├── note_route.go      # Notes routes
│   ├── user_route.go      # User routes
│   ├── docs_route.go      # Documentation routes
│   └── router.go          # Main router
├── service/               # Business logic
│   ├── auth_service.go    # Authentication logic
│   ├── note_service.go    # Notes business logic
│   ├── user_service.go    # User management logic
│   ├── token_service.go   # Token management
│   └── email_service.go   # Email functionality
├── utils/                 # Utility functions
│   ├── bcrypt.go          # Password hashing
│   ├── error.go           # Error handling
│   ├── logrus.go          # Logging utilities
│   └── verify.go          # Verification utilities
├── validation/            # Request validation
│   ├── auth_validation.go # Authentication validation
│   ├── note_validation.go # Notes validation
│   ├── user_validation.go # User validation
│   └── validation.go      # Base validation
└── main.go                # Application entry point
```

## Environment Variables

Create a `.env` file in the root directory:

```env
# Application Configuration
APP_NAME=sarana-notes-api
APP_URL=http://localhost
APP_HOST=localhost
APP_PORT=8080
APP_ENV=development

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_NAME=sarana_notes
DB_USER=postgres
DB_PASSWORD=password

# JWT Configuration
JWT_SECRET=your-jwt-secret-key
JWT_EXPIRES_IN=24h

# OAuth2 Configuration (optional)
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret

# Email Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USERNAME=your-email@gmail.com
SMTP_PASSWORD=your-app-password
```

## Getting Started

1. **Install Go dependencies**:

   ```bash
   go mod tidy
   ```

2. **Set up environment variables**:

   ```bash
   cp .env.example .env
   # Edit .env with your configuration
   ```

3. **Set up PostgreSQL database**:

   ```bash
   # Create database
   createdb sarana_notes
   
   # Run migrations
   make migrate-up
   ```

4. **Start the development server**:

   ```bash
   make start
   # or with live reload using Air
   air
   ```

5. **Access the API**:
   - API: `http://localhost:8080`
   - Swagger Docs: `http://localhost:8080/v1/docs`

## API Endpoints

### Authentication

- `POST /v1/auth/register` - User registration
- `POST /v1/auth/login` - User login
- `POST /v1/auth/logout` - User logout
- `POST /v1/auth/refresh` - Refresh JWT token
- `POST /v1/auth/forgot-password` - Request password reset
- `POST /v1/auth/reset-password` - Reset password

### Notes

- `GET /v1/notes` - Get paginated notes with search
- `POST /v1/notes` - Create new note
- `GET /v1/notes/{id}` - Get specific note
- `PATCH /v1/notes/{id}` - Update note
- `DELETE /v1/notes/{id}` - Delete note
- `POST /v1/notes/{id}/images` - Upload image to note

### Users

- `GET /v1/users/profile` - Get user profile
- `PATCH /v1/users/profile` - Update user profile
- `DELETE /v1/users/profile` - Delete user account

### Health Check

- `GET /v1/health-check` - API health status

## Commands

### Development

```bash
# Start development server
make start

# Start with live reload (requires Air)
air

# Generate Swagger documentation
make swagger
```

### Testing

```bash
# Run all tests
make tests

# Run tests with formatted output
make testsum

# Run specific test
make tests-TestUserModel

# Run tests in Docker
make docker-test
```

### Database

```bash
# Create migration
make migration-<table-name>

# Run migrations up
make migrate-up

# Run migrations down
make migrate-down

# Run migrations in Docker
make migrate-docker-up
make migrate-docker-down
```

### Docker

```bash
# Build and run with Docker Compose
make docker

# Stop and clean up
make docker-down

# Clean Docker cache
make docker-cache
```

### Code Quality

```bash
# Run linter
make lint
```

## Features Implemented

### Authentication System

- **JWT Token Management**: Secure token generation and validation
- **Password Security**: Bcrypt hashing for password storage
- **Token Refresh**: Automatic token refresh mechanism
- **Role-based Access**: User role management system
- **OAuth2 Integration**: Google OAuth2 login support

### Notes Management

- **CRUD Operations**: Complete Create, Read, Update, Delete functionality
- **Search & Filter**: Search notes by title and content
- **Pagination**: Efficient pagination with customizable page sizes
- **Image Upload**: Support for JPEG, PNG, WebP images up to 5MB
- **Soft Delete**: Soft deletion with recovery capabilities
- **File Management**: Automatic cleanup of associated image files

### Security Features

- **JWT Authentication**: Stateless authentication using JWT tokens
- **CORS Protection**: Configurable Cross-Origin Resource Sharing
- **Helmet Security**: Security headers for HTTP responses
- **Rate Limiting**: Request rate limiting on authentication endpoints
- **Input Validation**: Comprehensive request validation
- **SQL Injection Prevention**: GORM ORM with parameterized queries

### API Documentation

- **Swagger Integration**: Auto-generated API documentation
- **Interactive Testing**: Built-in API testing interface
- **Request/Response Examples**: Comprehensive API examples
- **Authentication Documentation**: JWT authentication guide

## Database Models

### User Model

```go
type User struct {
    ID        uuid.UUID `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
    Name      string    `gorm:"not null"`
    Email     string    `gorm:"uniqueIndex;not null"`
    Password  string    `gorm:"not null"`
    Role      string    `gorm:"default:'user'"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

### Note Model

```go
type Note struct {
    ID        uuid.UUID  `gorm:"type:uuid;default:gen_random_uuid();primaryKey"`
    Title     string     `gorm:"not null"`
    Body      string     `gorm:"type:text"`
    ImageURL  *string    `gorm:"type:varchar(255)"`
    OwnerID   uuid.UUID  `gorm:"type:uuid;not null"`
    Owner     User       `gorm:"foreignKey:OwnerID"`
    CreatedAt time.Time
    UpdatedAt time.Time
    DeletedAt gorm.DeletedAt `gorm:"index"`
}
```

## Error Handling

The API uses a centralized error handling system with consistent error responses:

```json
{
  "status": "error",
  "message": "Error description",
  "errors": {
    "field": ["validation error messages"]
  }
}
```

## Validation

Request validation using Go Playground Validator with custom validation rules:

- **Email validation**: Valid email format
- **Password strength**: Minimum length and complexity
- **Required fields**: Non-empty validation
- **Custom validators**: Business logic validation

## Security Headers

The API includes security headers via Fiber Helmet:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Strict-Transport-Security` (in production)

## Development

### Prerequisites

- Go 1.22 or later
- PostgreSQL 12 or later
- Air (for live reload, optional)

### Code Style

- Follow Go standard formatting (`gofmt`)
- Use meaningful variable and function names
- Add comprehensive comments for public functions
- Follow the project structure conventions

## Deployment

### Docker Deployment

```bash
# Build and run
docker-compose up --build

# Production deployment
docker-compose -f docker-compose.prod.yml up -d
```

### Environment Configuration

Set production environment variables:

```env
APP_ENV=production
APP_PORT=8080
DB_HOST=your-postgres-host
JWT_SECRET=your-secure-jwt-secret
```

## Monitoring

### Health Check

The API provides a health check endpoint that verifies:

- Database connectivity
- Application status
- System resources

### Logging

Structured logging with Logrus:

- Request/response logging
- Error tracking
- Performance monitoring
- Security event logging

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

### Development Guidelines

- Write tests for new features
- Follow Go coding standards
- Update documentation
- Add migration files for database changes

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions:

- Create an issue in the GitHub repository
- Check the API documentation at `/v1/docs`
- Review the test files for usage examples
