# Comprehensive Documentation

## Table of Contents
1. [API Reference Documentation](#api-reference-documentation)
2. [Developer Onboarding Guide](#developer-onboarding-guide)
3. [Architectural Decision Records](#architectural-decision-records)
4. [Maintenance Procedures](#maintenance-procedures)

---

## API Reference Documentation

### Overview
The Todo CRUD API is a RESTful service built with Go that provides comprehensive user and todo management functionality. The API follows REST principles and returns JSON responses.

### Base URL
```
Production: https://api.todoapp.com/api/v1
Staging: https://staging-api.todoapp.com/api/v1
Development: http://localhost:8080/api/v1
```

### Authentication
The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```http
Authorization: Bearer <your-jwt-token>
```

### Common Response Format

#### Success Response
```json
{
  "success": true,
  "data": {
    // Response data
  },
  "message": "Operation completed successfully",
  "timestamp": "2024-01-15T10:30:00Z",
  "request_id": "req_123456789"
}
```

#### Error Response
```json
{
  "success": false,
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input data",
    "details": {
      "field": "email",
      "reason": "Invalid email format"
    }
  },
  "timestamp": "2024-01-15T10:30:00Z",
  "request_id": "req_123456789"
}
```

### HTTP Status Codes
- `200 OK` - Request successful
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Authentication required
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists
- `422 Unprocessable Entity` - Validation error
- `429 Too Many Requests` - Rate limit exceeded
- `500 Internal Server Error` - Server error

### API Endpoints

#### Health Check

**GET /health**

Check API health status.

```http
GET /api/v1/health
```

**Response:**
```json
{
  "success": true,
  "data": {
    "status": "healthy",
    "version": "1.0.0",
    "uptime": "72h30m15s",
    "database": "connected",
    "redis": "connected"
  }
}
```

#### Authentication

**POST /auth/register**

Register a new user.

```http
POST /api/v1/auth/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "securePassword123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-01-15T10:30:00Z"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-16T10:30:00Z"
  }
}
```

**POST /auth/login**

Authenticate user and get access token.

```http
POST /api/v1/auth/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "securePassword123"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com"
    },
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expires_at": "2024-01-16T10:30:00Z"
  }
}
```

**POST /auth/refresh**

Refresh access token.

```http
POST /api/v1/auth/refresh
Authorization: Bearer <refresh-token>
```

**POST /auth/logout**

Logout user and invalidate token.

```http
POST /api/v1/auth/logout
Authorization: Bearer <access-token>
```

#### User Management

**GET /users/me**

Get current user profile.

```http
GET /api/v1/users/me
Authorization: Bearer <access-token>
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**PUT /users/me**

Update current user profile.

```http
PUT /api/v1/users/me
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "name": "John Smith",
  "email": "johnsmith@example.com"
}
```

**DELETE /users/me**

Delete current user account.

```http
DELETE /api/v1/users/me
Authorization: Bearer <access-token>
```

#### Todo Management

**GET /todos**

Get user's todos with pagination and filtering.

```http
GET /api/v1/todos?page=1&limit=20&status=pending&search=meeting
Authorization: Bearer <access-token>
```

**Query Parameters:**
- `page` (int): Page number (default: 1)
- `limit` (int): Items per page (default: 20, max: 100)
- `status` (string): Filter by status (pending, completed, all)
- `search` (string): Search in title and description
- `sort` (string): Sort field (created_at, updated_at, title)
- `order` (string): Sort order (asc, desc)

**Response:**
```json
{
  "success": true,
  "data": {
    "todos": [
      {
        "id": 1,
        "title": "Team meeting",
        "description": "Weekly team sync meeting",
        "completed": false,
        "priority": "high",
        "due_date": "2024-01-16T15:00:00Z",
        "created_at": "2024-01-15T10:30:00Z",
        "updated_at": "2024-01-15T10:30:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 45,
      "total_pages": 3,
      "has_next": true,
      "has_prev": false
    }
  }
}
```

**POST /todos**

Create a new todo.

```http
POST /api/v1/todos
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "title": "Complete project documentation",
  "description": "Write comprehensive API documentation",
  "priority": "high",
  "due_date": "2024-01-20T17:00:00Z"
}
```

**Response:**
```json
{
  "success": true,
  "data": {
    "id": 2,
    "title": "Complete project documentation",
    "description": "Write comprehensive API documentation",
    "completed": false,
    "priority": "high",
    "due_date": "2024-01-20T17:00:00Z",
    "created_at": "2024-01-15T11:00:00Z",
    "updated_at": "2024-01-15T11:00:00Z"
  }
}
```

**GET /todos/{id}**

Get a specific todo by ID.

```http
GET /api/v1/todos/1
Authorization: Bearer <access-token>
```

**PUT /todos/{id}**

Update a specific todo.

```http
PUT /api/v1/todos/1
Authorization: Bearer <access-token>
Content-Type: application/json

{
  "title": "Updated todo title",
  "description": "Updated description",
  "completed": true,
  "priority": "medium"
}
```

**DELETE /todos/{id}**

Delete a specific todo.

```http
DELETE /api/v1/todos/1
Authorization: Bearer <access-token>
```

**PATCH /todos/{id}/complete**

Mark todo as completed.

```http
PATCH /api/v1/todos/1/complete
Authorization: Bearer <access-token>
```

**PATCH /todos/{id}/uncomplete**

Mark todo as not completed.

```http
PATCH /api/v1/todos/1/uncomplete
Authorization: Bearer <access-token>
```

### Rate Limiting

The API implements rate limiting to ensure fair usage:

- **Authenticated requests**: 1000 requests per hour per user
- **Unauthenticated requests**: 100 requests per hour per IP
- **Login attempts**: 5 attempts per 15 minutes per IP

Rate limit headers are included in responses:
```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1642248000
```

### Error Codes

| Code | Description |
|------|-------------|
| `VALIDATION_ERROR` | Request validation failed |
| `AUTHENTICATION_REQUIRED` | Authentication token required |
| `INVALID_CREDENTIALS` | Invalid login credentials |
| `INSUFFICIENT_PERMISSIONS` | User lacks required permissions |
| `RESOURCE_NOT_FOUND` | Requested resource not found |
| `RESOURCE_CONFLICT` | Resource already exists |
| `RATE_LIMIT_EXCEEDED` | Too many requests |
| `INTERNAL_ERROR` | Internal server error |
| `DATABASE_ERROR` | Database operation failed |
| `CACHE_ERROR` | Cache operation failed |

---

## Developer Onboarding Guide

### Prerequisites

#### Required Software
- **Go 1.21+**: [Download Go](https://golang.org/dl/)
- **PostgreSQL 14+**: [Download PostgreSQL](https://www.postgresql.org/download/)
- **Redis 6+**: [Download Redis](https://redis.io/download)
- **Docker & Docker Compose**: [Download Docker](https://www.docker.com/get-started)
- **Git**: [Download Git](https://git-scm.com/downloads)

#### Recommended Tools
- **VS Code** with Go extension
- **Postman** or **Insomnia** for API testing
- **pgAdmin** for PostgreSQL management
- **Redis CLI** for Redis management

### Development Environment Setup

#### 1. Clone the Repository
```bash
git clone https://github.com/company/todo-api.git
cd todo-api
```

#### 2. Environment Configuration

Copy the example environment file:
```bash
cp .env.example .env
```

Update `.env` with your local configuration:
```env
# Application
APP_ENV=development
APP_PORT=8080
APP_DEBUG=true

# Database
DB_HOST=localhost
DB_PORT=5432
DB_NAME=todoapp_dev
DB_USER=postgres
DB_PASSWORD=password
DB_SSL_MODE=disable

# Redis
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# JWT
JWT_SECRET=your-super-secret-jwt-key
JWT_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h

# Logging
LOG_LEVEL=debug
LOG_FORMAT=json
```

#### 3. Database Setup

**Option A: Using Docker Compose (Recommended)**
```bash
# Start PostgreSQL and Redis
docker-compose up -d postgres redis

# Run database migrations
make migrate-up
```

**Option B: Local Installation**
```bash
# Create database
createdb todoapp_dev

# Run migrations
make migrate-up
```

#### 4. Install Dependencies
```bash
# Download Go modules
go mod download

# Install development tools
make install-tools
```

#### 5. Run the Application
```bash
# Start the development server
make run

# Or with hot reload
make dev
```

The API will be available at `http://localhost:8080`

### Project Structure

```
todo-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/                  # Configuration management
│   ├── domain/                  # Domain entities and interfaces
│   ├── handler/                 # HTTP handlers
│   ├── middleware/              # HTTP middleware
│   ├── repository/              # Data access layer
│   ├── service/                 # Business logic layer
│   └── util/                    # Utility functions
├── pkg/
│   ├── auth/                    # Authentication utilities
│   ├── cache/                   # Caching utilities
│   ├── database/                # Database utilities
│   ├── logger/                  # Logging utilities
│   └── validator/               # Validation utilities
├── migrations/                  # Database migrations
├── scripts/                     # Build and deployment scripts
├── tests/                       # Test files
├── docs/                        # Documentation
├── docker-compose.yml           # Docker services
├── Dockerfile                   # Application container
├── Makefile                     # Build automation
├── go.mod                       # Go module definition
└── README.md                    # Project overview
```

### Development Workflow

#### 1. Feature Development
```bash
# Create feature branch
git checkout -b feature/new-feature

# Make changes and commit
git add .
git commit -m "feat: add new feature"

# Run tests
make test

# Run linting
make lint

# Push changes
git push origin feature/new-feature
```

#### 2. Testing
```bash
# Run all tests
make test

# Run tests with coverage
make test-coverage

# Run integration tests
make test-integration

# Run specific test
go test ./internal/service -v -run TestUserService
```

#### 3. Database Migrations
```bash
# Create new migration
make migrate-create name=add_user_table

# Run migrations
make migrate-up

# Rollback migration
make migrate-down

# Check migration status
make migrate-status
```

#### 4. Code Quality
```bash
# Format code
make fmt

# Run linter
make lint

# Run security check
make security

# Generate mocks
make generate
```

### Debugging

#### Using Delve Debugger
```bash
# Install delve
go install github.com/go-delve/delve/cmd/dlv@latest

# Start debugging session
dlv debug cmd/api/main.go

# Set breakpoint and continue
(dlv) break main.main
(dlv) continue
```

#### Logging
The application uses structured logging with different levels:

```go
// In your code
logger.Debug("Debug message", "key", "value")
logger.Info("Info message", "user_id", userID)
logger.Warn("Warning message", "error", err)
logger.Error("Error message", "error", err)
```

#### Common Issues

**Database Connection Issues**
```bash
# Check if PostgreSQL is running
ps aux | grep postgres

# Test connection
psql -h localhost -U postgres -d todoapp_dev
```

**Redis Connection Issues**
```bash
# Check if Redis is running
redis-cli ping

# Monitor Redis commands
redis-cli monitor
```

**Port Already in Use**
```bash
# Find process using port 8080
lsof -i :8080

# Kill process
kill -9 <PID>
```

### Code Style Guidelines

#### Go Conventions
- Follow [Effective Go](https://golang.org/doc/effective_go.html)
- Use `gofmt` for formatting
- Use meaningful variable and function names
- Write comments for exported functions
- Keep functions small and focused

#### Naming Conventions
```go
// Good
type UserService struct {}
func (s *UserService) CreateUser(ctx context.Context, req CreateUserRequest) (*User, error)

// Bad
type userservice struct {}
func (s *userservice) createuser(ctx context.Context, req createuserrequest) (*user, error)
```

#### Error Handling
```go
// Good
user, err := s.userRepo.GetByID(ctx, userID)
if err != nil {
    return nil, fmt.Errorf("failed to get user: %w", err)
}

// Bad
user, _ := s.userRepo.GetByID(ctx, userID)
```

### Testing Guidelines

#### Unit Tests
```go
func TestUserService_CreateUser(t *testing.T) {
    // Arrange
    mockRepo := &mocks.UserRepository{}
    service := NewUserService(mockRepo)
    
    req := CreateUserRequest{
        Name:  "John Doe",
        Email: "john@example.com",
    }
    
    mockRepo.On("Create", mock.Anything, mock.AnythingOfType("*domain.User")).Return(nil)
    
    // Act
    user, err := service.CreateUser(context.Background(), req)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, req.Name, user.Name)
    assert.Equal(t, req.Email, user.Email)
    mockRepo.AssertExpectations(t)
}
```

#### Integration Tests
```go
func TestUserAPI_CreateUser(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer cleanupTestDB(t, db)
    
    // Create test server
    server := setupTestServer(t, db)
    
    // Test request
    payload := `{"name":"John Doe","email":"john@example.com"}`
    req := httptest.NewRequest("POST", "/api/v1/users", strings.NewReader(payload))
    req.Header.Set("Content-Type", "application/json")
    
    w := httptest.NewRecorder()
    server.ServeHTTP(w, req)
    
    // Assertions
    assert.Equal(t, http.StatusCreated, w.Code)
    
    var response map[string]interface{}
    err := json.Unmarshal(w.Body.Bytes(), &response)
    assert.NoError(t, err)
    assert.True(t, response["success"].(bool))
}
```

---

## Architectural Decision Records

### ADR-001: Go as Primary Backend Language

**Status**: Accepted

**Context**: We need to choose a backend programming language for our Todo API that provides good performance, maintainability, and team expertise.

**Decision**: Use Go (Golang) as the primary backend language.

**Rationale**:
- **Performance**: Go provides excellent performance with low memory footprint
- **Concurrency**: Built-in goroutines and channels for handling concurrent requests
- **Simplicity**: Simple syntax and strong standard library
- **Deployment**: Single binary deployment with no runtime dependencies
- **Team Expertise**: Team has experience with Go
- **Ecosystem**: Rich ecosystem for web development (Gin, GORM, etc.)

**Consequences**:
- **Positive**: Fast development, good performance, easy deployment
- **Negative**: Less flexible than dynamic languages, smaller talent pool

### ADR-002: Clean Architecture Pattern

**Status**: Accepted

**Context**: We need an architectural pattern that promotes separation of concerns, testability, and maintainability.

**Decision**: Implement Clean Architecture with domain-driven design principles.

**Rationale**:
- **Separation of Concerns**: Clear boundaries between layers
- **Testability**: Easy to unit test business logic
- **Independence**: Business logic independent of frameworks and databases
- **Maintainability**: Easy to modify and extend

**Structure**:
```
Domain Layer (Entities, Interfaces)
    ↑
Use Case Layer (Business Logic)
    ↑
Interface Layer (Controllers, Presenters)
    ↑
Infrastructure Layer (Database, External Services)
```

**Consequences**:
- **Positive**: Better testability, maintainability, and flexibility
- **Negative**: More complex initial setup, potential over-engineering for simple features

### ADR-003: PostgreSQL as Primary Database

**Status**: Accepted

**Context**: We need a reliable, scalable database for storing user and todo data.

**Decision**: Use PostgreSQL as the primary database.

**Rationale**:
- **ACID Compliance**: Strong consistency guarantees
- **Performance**: Excellent performance for read/write operations
- **Features**: Rich feature set (JSON support, full-text search, etc.)
- **Scalability**: Good horizontal and vertical scaling options
- **Community**: Large community and ecosystem
- **Team Expertise**: Team familiarity with PostgreSQL

**Consequences**:
- **Positive**: Reliable, feature-rich, good performance
- **Negative**: More complex than NoSQL for simple use cases

### ADR-004: Redis for Caching and Session Storage

**Status**: Accepted

**Context**: We need fast caching and session storage to improve API performance.

**Decision**: Use Redis for caching and session storage.

**Rationale**:
- **Performance**: In-memory storage provides sub-millisecond latency
- **Data Structures**: Rich data structures (strings, hashes, lists, sets)
- **Persistence**: Optional persistence for durability
- **Scalability**: Good clustering and replication support
- **Integration**: Excellent Go client libraries

**Consequences**:
- **Positive**: Significant performance improvements, flexible data structures
- **Negative**: Additional infrastructure complexity, memory usage

### ADR-005: JWT for Authentication

**Status**: Accepted

**Context**: We need a stateless authentication mechanism for the API.

**Decision**: Use JWT (JSON Web Tokens) for authentication.

**Rationale**:
- **Stateless**: No server-side session storage required
- **Scalability**: Easy to scale across multiple servers
- **Standards**: Industry standard with good library support
- **Flexibility**: Can include custom claims
- **Mobile-Friendly**: Works well with mobile applications

**Implementation**:
- Access tokens: 24-hour expiry
- Refresh tokens: 7-day expiry
- Token blacklisting for logout

**Consequences**:
- **Positive**: Stateless, scalable, standard
- **Negative**: Token size, revocation complexity

### ADR-006: Gin Framework for HTTP Routing

**Status**: Accepted

**Context**: We need a fast, lightweight HTTP framework for building REST APIs.

**Decision**: Use Gin framework for HTTP routing and middleware.

**Rationale**:
- **Performance**: One of the fastest Go HTTP frameworks
- **Simplicity**: Easy to learn and use
- **Middleware**: Rich middleware ecosystem
- **JSON Binding**: Built-in JSON binding and validation
- **Community**: Large community and good documentation

**Consequences**:
- **Positive**: Fast development, good performance, rich features
- **Negative**: Framework lock-in, less flexibility than standard library

### ADR-007: GORM for Database ORM

**Status**: Accepted

**Context**: We need an ORM for database operations that balances productivity and performance.

**Decision**: Use GORM as the primary ORM with raw SQL for complex queries.

**Rationale**:
- **Productivity**: Reduces boilerplate code
- **Features**: Auto-migration, associations, hooks
- **Performance**: Good performance for most use cases
- **Flexibility**: Allows raw SQL when needed
- **Community**: Large community and good documentation

**Guidelines**:
- Use GORM for simple CRUD operations
- Use raw SQL for complex queries and performance-critical operations
- Always use prepared statements

**Consequences**:
- **Positive**: Faster development, less boilerplate
- **Negative**: Potential performance overhead, ORM complexity

### ADR-008: Structured Logging with Logrus

**Status**: Accepted

**Context**: We need comprehensive logging for debugging, monitoring, and auditing.

**Decision**: Use structured logging with Logrus.

**Rationale**:
- **Structure**: JSON-formatted logs for easy parsing
- **Levels**: Multiple log levels (debug, info, warn, error, fatal)
- **Fields**: Contextual fields for better debugging
- **Integration**: Good integration with monitoring tools
- **Performance**: Good performance characteristics

**Log Format**:
```json
{
  "level": "info",
  "msg": "User created successfully",
  "user_id": 123,
  "request_id": "req_456",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

**Consequences**:
- **Positive**: Better debugging, monitoring integration
- **Negative**: Larger log files, JSON parsing overhead

### ADR-009: Docker for Containerization

**Status**: Accepted

**Context**: We need consistent deployment across different environments.

**Decision**: Use Docker for application containerization.

**Rationale**:
- **Consistency**: Same environment across dev, staging, and production
- **Isolation**: Application isolation from host system
- **Scalability**: Easy horizontal scaling with orchestration
- **Deployment**: Simplified deployment process
- **Dependencies**: Bundled dependencies in container

**Implementation**:
- Multi-stage Dockerfile for optimized images
- Docker Compose for local development
- Kubernetes for production orchestration

**Consequences**:
- **Positive**: Consistent deployments, easy scaling
- **Negative**: Additional complexity, resource overhead

### ADR-010: GitHub Actions for CI/CD

**Status**: Accepted

**Context**: We need automated testing and deployment pipeline.

**Decision**: Use GitHub Actions for CI/CD pipeline.

**Rationale**:
- **Integration**: Native GitHub integration
- **Cost**: Free for public repositories, reasonable pricing
- **Flexibility**: Powerful workflow configuration
- **Ecosystem**: Large marketplace of actions
- **Simplicity**: Easy to set up and maintain

**Pipeline Stages**:
1. Code quality checks (linting, formatting)
2. Unit and integration tests
3. Security scanning
4. Build and push Docker images
5. Deploy to staging/production

**Consequences**:
- **Positive**: Automated quality checks, fast feedback
- **Negative**: GitHub vendor lock-in, potential cost for private repos

---

## Maintenance Procedures

### Daily Maintenance

#### 1. Health Monitoring
```bash
# Check application health
curl -f http://localhost:8080/api/v1/health || echo "API is down"

# Check database connections
psql -h localhost -U postgres -d todoapp -c "SELECT 1;" || echo "Database connection failed"

# Check Redis
redis-cli ping || echo "Redis is down"
```

#### 2. Log Review
```bash
# Check error logs from last 24 hours
journalctl -u todoapi --since "24 hours ago" --grep "ERROR"

# Check application logs
tail -f /var/log/todoapi/app.log | grep -E "ERROR|FATAL"

# Monitor disk space
df -h | grep -E "(8[0-9]|9[0-9])%" && echo "Disk space warning"
```

#### 3. Performance Metrics
```bash
# Check response times
curl -w "@curl-format.txt" -s -o /dev/null http://localhost:8080/api/v1/health

# Monitor active connections
ss -tuln | grep :8080

# Check memory usage
ps aux | grep todoapi | awk '{print $4}' | head -1
```

### Weekly Maintenance

#### 1. Database Maintenance
```sql
-- Analyze database statistics
ANALYZE;

-- Check for slow queries
SELECT query, mean_time, calls 
FROM pg_stat_statements 
ORDER BY mean_time DESC 
LIMIT 10;

-- Check database size
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Vacuum analyze for performance
VACUUM ANALYZE;
```

#### 2. Cache Maintenance
```bash
# Check Redis memory usage
redis-cli info memory

# Check cache hit ratio
redis-cli info stats | grep keyspace

# Clear expired keys if needed
redis-cli --scan --pattern "expired:*" | xargs redis-cli del
```

#### 3. Security Updates
```bash
# Update system packages
sudo apt update && sudo apt upgrade -y

# Update Go dependencies
go get -u ./...
go mod tidy

# Scan for vulnerabilities
govulncheck ./...
```

### Monthly Maintenance

#### 1. Performance Review
```bash
# Generate performance report
go tool pprof http://localhost:8080/debug/pprof/profile?seconds=30

# Analyze memory usage
go tool pprof http://localhost:8080/debug/pprof/heap

# Check goroutine leaks
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

#### 2. Database Optimization
```sql
-- Reindex heavily used tables
REINDEX TABLE users;
REINDEX TABLE todos;

-- Update table statistics
ANALYZE users;
ANALYZE todos;

-- Check for unused indexes
SELECT 
    schemaname,
    tablename,
    indexname,
    idx_tup_read,
    idx_tup_fetch
FROM pg_stat_user_indexes 
WHERE idx_tup_read = 0 AND idx_tup_fetch = 0;
```

#### 3. Backup Verification
```bash
# Test database backup restoration
pg_dump todoapp > backup_test.sql
createdb todoapp_test
psql todoapp_test < backup_test.sql

# Verify backup integrity
psql todoapp_test -c "SELECT COUNT(*) FROM users;"
psql todoapp_test -c "SELECT COUNT(*) FROM todos;"

# Cleanup test database
dropdb todoapp_test
rm backup_test.sql
```

### Quarterly Maintenance

#### 1. Dependency Updates
```bash
# Update all Go dependencies
go get -u ./...
go mod tidy

# Run full test suite
make test-all

# Update Docker base images
docker pull golang:1.21-alpine
docker pull postgres:14-alpine
docker pull redis:6-alpine
```

#### 2. Security Audit
```bash
# Run security scan
gosec ./...

# Check for known vulnerabilities
govulncheck ./...

# Review access logs for suspicious activity
grep -E "(401|403|429)" /var/log/nginx/access.log | tail -100
```

#### 3. Capacity Planning
```bash
# Analyze growth trends
psql todoapp -c "
    SELECT 
        DATE_TRUNC('month', created_at) as month,
        COUNT(*) as new_users
    FROM users 
    WHERE created_at >= NOW() - INTERVAL '12 months'
    GROUP BY month
    ORDER BY month;
"

# Check storage usage trends
df -h /var/lib/postgresql/data
du -sh /var/log/todoapi/*
```

### Emergency Procedures

#### 1. Application Crash
```bash
# Check application status
systemctl status todoapi

# View recent logs
journalctl -u todoapi --since "10 minutes ago"

# Restart application
sudo systemctl restart todoapi

# Verify restart
curl -f http://localhost:8080/api/v1/health
```

#### 2. Database Issues
```bash
# Check PostgreSQL status
sudo systemctl status postgresql

# Check database connections
psql -h localhost -U postgres -c "SELECT count(*) FROM pg_stat_activity;"

# Kill long-running queries if needed
psql -h localhost -U postgres -c "
    SELECT pg_terminate_backend(pid)
    FROM pg_stat_activity
    WHERE state = 'active' AND query_start < NOW() - INTERVAL '5 minutes';
"
```

#### 3. High Load
```bash
# Check system resources
top -p $(pgrep todoapi)
free -h
df -h

# Scale horizontally if using orchestration
kubectl scale deployment todoapi --replicas=5

# Enable rate limiting if not already active
# Update nginx configuration or application settings
```

#### 4. Security Incident
```bash
# Block suspicious IPs
sudo iptables -A INPUT -s <suspicious_ip> -j DROP

# Review access logs
grep <suspicious_ip> /var/log/nginx/access.log

# Check for unauthorized access
psql todoapp -c "
    SELECT * FROM users 
    WHERE created_at > NOW() - INTERVAL '1 hour'
    ORDER BY created_at DESC;
"

# Rotate JWT secrets if compromised
# Update JWT_SECRET in environment and restart application
```

### Monitoring and Alerting

#### Key Metrics to Monitor
- **Response Time**: 95th percentile < 200ms
- **Error Rate**: < 1% of total requests
- **Throughput**: Requests per second
- **Database Connections**: < 80% of max connections
- **Memory Usage**: < 80% of available memory
- **Disk Usage**: < 85% of available space
- **Cache Hit Ratio**: > 90% for frequently accessed data

#### Alert Thresholds
```yaml
# Prometheus alert rules
groups:
  - name: todoapi
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.01
        for: 2m
        labels:
          severity: critical
        annotations:
          summary: High error rate detected
          
      - alert: HighResponseTime
        expr: histogram_quantile(0.95, rate(http_request_duration_seconds_bucket[5m])) > 0.2
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: High response time detected
          
      - alert: DatabaseConnectionsHigh
        expr: db_connections_active / db_connections_max > 0.8
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: Database connections usage high
```

### Backup and Recovery

#### Database Backup
```bash
#!/bin/bash
# Daily backup script

BACKUP_DIR="/backups/postgresql"
DATE=$(date +%Y%m%d_%H%M%S)
BACKUP_FILE="todoapp_${DATE}.sql"

# Create backup
pg_dump -h localhost -U postgres todoapp > "${BACKUP_DIR}/${BACKUP_FILE}"

# Compress backup
gzip "${BACKUP_DIR}/${BACKUP_FILE}"

# Remove backups older than 30 days
find "${BACKUP_DIR}" -name "*.sql.gz" -mtime +30 -delete

# Upload to cloud storage (optional)
# aws s3 cp "${BACKUP_DIR}/${BACKUP_FILE}.gz" s3://backups/postgresql/
```

#### Recovery Procedure
```bash
# Stop application
sudo systemctl stop todoapi

# Create new database
createdb todoapp_new

# Restore from backup
gunzip -c /backups/postgresql/todoapp_20240115_120000.sql.gz | psql todoapp_new

# Verify restoration
psql todoapp_new -c "SELECT COUNT(*) FROM users;"
psql todoapp_new -c "SELECT COUNT(*) FROM todos;"

# Switch databases
psql -c "ALTER DATABASE todoapp RENAME TO todoapp_old;"
psql -c "ALTER DATABASE todoapp_new RENAME TO todoapp;"

# Start application
sudo systemctl start todoapi

# Verify application
curl -f http://localhost:8080/api/v1/health
```

This comprehensive documentation provides everything needed for developers to understand, develop, and maintain the Todo API backend effectively.