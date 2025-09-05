openapi: 3.1.0
info:
title: Notes Sharing API
version: 1.0.0
summary: REST API for a Notes Sharing App with JWT auth, logging, and optional image uploads built with Go, Fiber, and GORM.
description: >
Implements user registration & login, CRUD over notes, optional image uploads,
and request logging via correlation IDs. All time values are ISO 8601 (UTC).
Built using Go programming language with Fiber web framework and GORM ORM for database operations.

# Technical Stack Requirements:

- **Language**: Go (Golang) 1.21+
- **Web Framework**: Fiber v2 (Express-inspired web framework)
- **ORM**: GORM v2 (Go Object Relational Mapping)
- **Database**: PostgreSQL (primary), SQLite (development)
- **Authentication**: JWT tokens using golang-jwt/jwt library
- **File Upload**: Multipart form handling for image uploads
- **Logging**: Structured logging with correlation IDs
- **Rate Limiting**: Fiber middleware for API rate limiting
- **Validation**: Go validator for request validation

servers:

- url: https://api.example.com
  description: Production
- url: http://localhost:8080
  description: Local development

tags:

- name: Auth
  description: User registration and authentication
- name: Notes
  description: CRUD for notes & attachments
- name: Health
  description: Service health checks

paths:
/healthz:
get:
tags: [Health]
summary: Liveness/Readiness probe
responses:
'200':
description: OK

/auth/register:
post:
tags: [Auth]
summary: Register a new user
requestBody:
required: true
content:
application/json:
schema:
$ref: '#/components/schemas/RegisterRequest'
examples:
default:
value:
name: Jane Doe
email: jane@example.com
password: S3cureP@ssw0rd
responses:
'201':
description: User created
headers:
X-Request-ID:
description: Correlation ID for logging
schema: { type: string }
content:
application/json:
schema:
$ref: '#/components/schemas/User'
'400': { $ref: '#/components/responses/BadRequest' }
'409': { $ref: '#/components/responses/Conflict' }

/auth/login:
post:
tags: [Auth]
summary: Obtain JWT access token
requestBody:
required: true
content:
application/json:
schema:
$ref: '#/components/schemas/LoginRequest'
examples:
default:
value:
email: jane@example.com
password: S3cureP@ssw0rd
responses:
'200':
description: Authenticated
headers:
X-Request-ID:
description: Correlation ID for logging
schema: { type: string }
content:
application/json:
schema:
$ref: '#/components/schemas/TokenResponse'
'401': { $ref: '#/components/responses/Unauthorized' }

/notes:
get:
tags: [Notes]
summary: List notes (paginated)
security: [{ BearerAuth: [] }]
parameters: - in: query
name: q
description: Optional search (title/body)
schema: { type: string } - in: query
name: page
schema: { type: integer, minimum: 1, default: 1 } - in: query
name: pageSize
schema: { type: integer, minimum: 1, maximum: 100, default: 20 }
responses:
'200':
description: Notes page
headers:
X-Request-ID:
description: Correlation ID for logging
schema: { type: string }
X-RateLimit-Remaining:
description: Requests remaining in the current window
schema: { type: integer }
content:
application/json:
schema:
$ref: '#/components/schemas/NotePage'
'401': { $ref: '#/components/responses/Unauthorized' }

    post:
      tags: [Notes]
      summary: Create a note
      security: [{ BearerAuth: [] }]
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/NoteCreate' }
            examples:
              default:
                value:
                  title: Trip ideas
                  body: "Bali, Lombok, Komodo"
      responses:
        '201':
          description: Note created
          headers:
            Location:
              description: URL to the created note
              schema: { type: string, format: uri }
            X-Request-ID:
              description: Correlation ID for logging
              schema: { type: string }
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Note' }
        '400': { $ref: '#/components/responses/BadRequest' }
        '401': { $ref: '#/components/responses/Unauthorized' }

/notes/{id}:
get:
tags: [Notes]
summary: Get a note
security: [{ BearerAuth: [] }]
parameters: - $ref: '#/components/parameters/NoteId'
responses:
'200':
description: Note
headers:
X-Request-ID:
schema: { type: string }
content:
application/json:
schema: { $ref: '#/components/schemas/Note' }
'401': { $ref: '#/components/responses/Unauthorized' }
'404': { $ref: '#/components/responses/NotFound' }

    patch:
      tags: [Notes]
      summary: Update a note (partial)
      security: [{ BearerAuth: [] }]
      parameters:
        - $ref: '#/components/parameters/NoteId'
      requestBody:
        required: true
        content:
          application/json:
            schema: { $ref: '#/components/schemas/NoteUpdate' }
      responses:
        '200':
          description: Note updated
          headers:
            X-Request-ID:
              schema: { type: string }
          content:
            application/json:
              schema: { $ref: '#/components/schemas/Note' }
        '400': { $ref: '#/components/responses/BadRequest' }
        '401': { $ref: '#/components/responses/Unauthorized' }
        '404': { $ref: '#/components/responses/NotFound' }

    delete:
      tags: [Notes]
      summary: Delete a note
      security: [{ BearerAuth: [] }]
      parameters:
        - $ref: '#/components/parameters/NoteId'
      responses:
        '204':
          description: Deleted
          headers:
            X-Request-ID:
              schema: { type: string }
        '401': { $ref: '#/components/responses/Unauthorized' }
        '404': { $ref: '#/components/responses/NotFound' }

/notes/{id}/images:
post:
tags: [Notes]
summary: Upload an image for a note (bonus)
description: >
Accepts JPEG/PNG/WebP <= 5 MB. Returns a stored object reference/URL.
security: [{ BearerAuth: [] }]
parameters: - $ref: '#/components/parameters/NoteId'
requestBody:
required: true
content:
multipart/form-data:
schema:
type: object
required: [file]
properties:
file:
type: string
format: binary
responses:
'201':
description: Image uploaded
headers:
X-Request-ID:
schema: { type: string }
content:
application/json:
schema: { $ref: '#/components/schemas/ImageUploadResponse' }
'400': { $ref: '#/components/responses/BadRequest' }
'401': { $ref: '#/components/responses/Unauthorized' }
'404': { $ref: '#/components/responses/NotFound' }
'413': { $ref: '#/components/responses/PayloadTooLarge' }
'415': { $ref: '#/components/responses/UnsupportedMediaType' }

components:
securitySchemes:
BearerAuth:
type: http
scheme: bearer
bearerFormat: JWT
description: >
Send `Authorization: Bearer <token>` header on protected endpoints.

parameters:
NoteId:
in: path
name: id
required: true
description: Note UUID
schema: { type: string, format: uuid }

responses:
BadRequest:
description: Invalid input
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }
Unauthorized:
description: Missing/invalid credentials
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }
NotFound:
description: Resource not found
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }
Conflict:
description: Unique constraint violation (e.g., email already used)
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }
PayloadTooLarge:
description: File too large
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }
UnsupportedMediaType:
description: Unsupported file type
content:
application/json: { schema: { $ref: '#/components/schemas/Error' } }

schemas:
RegisterRequest:
type: object
required: [name, email, password]
properties:
name: { type: string, minLength: 1, maxLength: 100 }
email: { type: string, format: email }
password: { type: string, minLength: 8, maxLength: 72 }

    LoginRequest:
      type: object
      required: [email, password]
      properties:
        email: { type: string, format: email }
        password: { type: string, minLength: 8, maxLength: 72 }

    TokenResponse:
      type: object
      required: [accessToken, tokenType, expiresIn]
      properties:
        accessToken: { type: string, description: 'JWT' }
        tokenType: { type: string, enum: [Bearer] }
        expiresIn: { type: integer, description: 'Seconds until expiry' }
        user:
          $ref: '#/components/schemas/User'

    User:
      type: object
      required: [id, name, email, createdAt, updatedAt]
      properties:
        id: { type: string, format: uuid }
        name: { type: string }
        email: { type: string, format: email }
        createdAt: { type: string, format: date-time }
        updatedAt: { type: string, format: date-time }

    Note:
      type: object
      required: [id, title, body, ownerId, createdAt, updatedAt]
      properties:
        id: { type: string, format: uuid }
        title: { type: string, maxLength: 200 }
        body: { type: string }
        imageUrl:
          type: string
          format: uri
          nullable: true
        ownerId: { type: string, format: uuid }
        createdAt: { type: string, format: date-time }
        updatedAt: { type: string, format: date-time }

    NoteCreate:
      type: object
      required: [title, body]
      properties:
        title: { type: string, maxLength: 200 }
        body: { type: string }

    NoteUpdate:
      type: object
      properties:
        title: { type: string, maxLength: 200 }
        body: { type: string }
        imageUrl:
          type: string
          format: uri
          nullable: true

    NotePage:
      type: object
      required: [data, meta]
      properties:
        data:
          type: array
          items: { $ref: '#/components/schemas/Note' }
        meta:
          $ref: '#/components/schemas/PageMeta'

    PageMeta:
      type: object
      required: [page, pageSize, totalItems, totalPages, hasNext]
      properties:
        page: { type: integer, minimum: 1 }
        pageSize: { type: integer, minimum: 1 }
        totalItems: { type: integer, minimum: 0 }
        totalPages: { type: integer, minimum: 0 }
        hasNext: { type: boolean }

    ImageUploadResponse:
      type: object
      required: [noteId, imageUrl]
      properties:
        noteId: { type: string, format: uuid }
        imageUrl: { type: string, format: uri }

    Error:
      type: object
      required: [error, message]
      properties:
        error: { type: string }           # e.g., "BadRequest"
        message: { type: string }         # human-friendly message
        details:
          type: array
          items:
            type: object
            additionalProperties: true

security:

- BearerAuth: []

---

# Implementation Guidelines

## Project Structure (Adapted for go-fiber-boilerplate)

The existing boilerplate structure is well-organized. For the Notes API, you'll need to add:

```
notes-be/
├── src/
│   ├── config/                 # ✅ Already exists - Configuration management
│   ├── controller/
│   │   ├── auth_controller.go  # ✅ Already exists - Keep as is
│   │   ├── health_check_controller.go # ✅ Already exists - Keep as is
│   │   ├── user_controller.go  # ✅ Already exists - Keep as is
│   │   └── note_controller.go  # ➕ ADD - Notes CRUD controller
│   ├── database/               # ✅ Already exists - Database connection
│   ├── middleware/             # ✅ Already exists - JWT, CORS, etc.
│   ├── model/
│   │   ├── user_model.go       # ✅ Already exists - Keep as is
│   │   ├── token_model.go      # ✅ Already exists - Keep as is
│   │   └── note_model.go       # ➕ ADD - Note GORM model
│   ├── response/               # ✅ Already exists - Response helpers
│   ├── router/
│   │   └── router.go           # 📝 MODIFY - Add note routes
│   ├── service/
│   │   └── note_service.go     # ➕ ADD - Notes business logic
│   ├── utils/                  # ✅ Already exists - JWT, hash utilities
│   ├── validation/             # ✅ Already exists - Request validation
│   └── main.go                 # ✅ Already exists - Entry point
├── uploads/                    # ➕ ADD - Directory for uploaded files
├── .env.example               # ✅ Already exists
├── .gitignore                 # ✅ Already exists
├── go.mod                     # ✅ Already exists
├── go.sum                     # ✅ Already exists
└── README.md                  # ✅ Already exists
```

## Dependencies Status

✅ **All required dependencies are already included in the boilerplate:**

- Fiber v2 web framework
- GORM v2 with PostgreSQL driver
- JWT authentication (golang-jwt/jwt)
- UUID generation (google/uuid)
- Password hashing (golang.org/x/crypto)
- Request validation (go-playground/validator)
- Environment configuration (joho/godotenv)

📝 **Optional additions for enhanced file upload:**

```go
// Add these only if you need advanced image processing
require (
    github.com/disintegration/imaging v1.6.2  // Image resizing/processing
    github.com/h2non/bimg v1.1.9              // High-performance image processing
)
```

## Implementation Requirements

### Files to Create/Modify

#### 1. Add Note Model (`src/model/note_model.go`)

Create the Note model following the existing User model pattern:

- Use UUID primary key with `BeforeCreate` hook
- Include proper GORM struct tags and JSON tags
- Add relationship to User model (foreign key)
- Include ImageURL field for file uploads

#### 2. Create Note Service (`src/service/note_service.go`)

Implement business logic following existing service patterns:

- CRUD operations with proper error handling
- Search functionality for title/body
- Pagination support using existing patterns
- User ownership validation
- Image upload handling

#### 3. Create Note Controller (`src/controller/note_controller.go`)

Follow the existing controller pattern from auth_controller.go:

- Use existing response patterns from `response` package
- Implement proper validation using existing `validation` package
- Follow the same dependency injection pattern
- Include proper HTTP status codes and error handling

#### 4. Update Router (`src/router/router.go`)

Add note routes to existing router:

- Create `NoteRoutes` function following existing patterns
- Add it to the main `Routes` function
- Use existing middleware for JWT authentication
- Group under `/v1/notes` prefix

#### 5. Create Note Route File (`src/router/note_routes.go`)

Follow pattern from existing route files:

- Define all note-related routes
- Apply JWT middleware to protected routes
- Include file upload route for images

### Key Implementation Guidelines

#### Authentication & Middleware

- ✅ **Use existing JWT middleware** - Don't recreate auth logic
- ✅ **Follow existing middleware patterns** - Rate limiting, CORS, logging already implemented
- ✅ **Use existing token validation** - Token service already handles JWT validation

#### Database Operations

- ✅ **Follow existing GORM patterns** - Database connection already established
- ✅ **Use existing User model relationships** - Add Notes relationship to existing User
- 📝 **Implement pagination** - Follow existing service patterns for consistent pagination
- 📝 **Add proper error handling** - Use existing error response patterns

#### File Upload (New Feature)

- 📝 **Create uploads directory** - Store uploaded files locally
- 📝 **Validate file types and sizes** - JPEG/PNG/WebP, max 5MB
- 📝 **Generate unique filenames** - Prevent conflicts and security issues
- 📝 **Return proper URLs** - Include full URL path for accessing files

#### Validation & Responses

- ✅ **Use existing validation package** - Don't recreate validation logic
- ✅ **Follow existing response patterns** - Use established response structure
- ✅ **Maintain consistency** - Follow same naming conventions and patterns

#### Configuration

- ✅ **Use existing config package** - Database, JWT, and app configs already set up
- 📝 **Add upload path config** - Add file upload directory to existing config
- ✅ **Environment variables** - Follow existing .env pattern

### Dependencies Already Available

The boilerplate already includes all required dependencies. No need to modify go.mod for basic functionality. Only add image processing libraries if needed for advanced features.

### Testing

- ✅ **Follow existing test patterns** - Test structure already established
- 📝 **Add note-specific tests** - Unit tests for note service and integration tests for API
- ✅ **Use existing test utilities** - Database mocking and test helpers available

---

## Implementation Checklist

### Phase 1: Core Note Functionality

- [ ] Create `src/model/note_model.go` with proper GORM model
- [ ] Add Notes relationship to existing User model
- [ ] Create `src/service/note_service.go` with CRUD operations
- [ ] Create `src/controller/note_controller.go` following existing patterns
- [ ] Create `src/router/note_routes.go` with all endpoints
- [ ] Update `src/router/router.go` to include note routes
- [ ] Test basic CRUD operations (GET, POST, PATCH, DELETE)

### Phase 2: Search and Pagination

- [ ] Implement search functionality in note service
- [ ] Add pagination support following existing patterns
- [ ] Test search and pagination endpoints

### Phase 3: File Upload (Optional)

- [ ] Create `uploads/` directory
- [ ] Add file upload logic to note service
- [ ] Implement image upload endpoint `/notes/{id}/images`
- [ ] Add file serving endpoint for accessing uploaded images
- [ ] Test file upload functionality

### Phase 4: Security and Validation

- [ ] Ensure proper JWT middleware on all protected routes
- [ ] Add request validation for all note endpoints
- [ ] Implement user ownership checks (users can only access their own notes)
- [ ] Add proper error handling and logging with correlation IDs

### Phase 5: Testing and Documentation

- [ ] Write unit tests for note service
- [ ] Add integration tests for note API endpoints
- [ ] Update API documentation (Swagger)
- [ ] Test end-to-end functionality

### Endpoints to Implement

1. `GET /v1/notes` - List user's notes (with search and pagination)
2. `POST /v1/notes` - Create new note
3. `GET /v1/notes/{id}` - Get specific note
4. `PATCH /v1/notes/{id}` - Update note
5. `DELETE /v1/notes/{id}` - Delete note
6. `POST /v1/notes/{id}/images` - Upload image (optional)

### Environment Variables to Add

Add these to your `.env` file:

```env
# File Upload Configuration (add to existing .env)
UPLOAD_PATH=./uploads
MAX_FILE_SIZE=5242880  # 5MB in bytes
ALLOWED_FILE_TYPES=image/jpeg,image/png,image/webp
```
