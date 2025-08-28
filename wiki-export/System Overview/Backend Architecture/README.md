# Backend Architecture Overview

## Introduction

The Sphere E-learning platform's backend architecture is built on Go (Golang) following clean architecture principles with a microservices-oriented design. The backend service runs on port 8080 and provides the core API functionality for user authentication, course management, enrollment processing, and learning progress tracking.

## Architectural Principles

### Clean Architecture Implementation

```mermaid
graph TB
    subgraph "External Layer"
        HTTP[HTTP Handlers]
        DB[Database]
        CACHE[Redis Cache]
        FILES[File Storage]
    end

    subgraph "Interface Adapters"
        HANDLER[HTTP Controllers]
        STORAGE[Storage Implementations]
        EXTERNAL[External Services]
    end

    subgraph "Application Business Rules"
        USECASE[Use Cases]
        SERVICES[Domain Services]
    end

    subgraph "Enterprise Business Rules"
        ENTITIES[Domain Entities]
        INTERFACES[Repository Interfaces]
    end

    HTTP --> HANDLER
    HANDLER --> USECASE
    USECASE --> ENTITIES
    USECASE --> INTERFACES
    STORAGE --> INTERFACES
    STORAGE --> DB
    STORAGE --> CACHE
    EXTERNAL --> FILES
```

### Core Design Patterns

1. **Dependency Injection**: All dependencies are injected at the application layer
2. **Repository Pattern**: Data access is abstracted through repository interfaces
3. **Factory Pattern**: Used for creating service instances and configurations
4. **Strategy Pattern**: Implemented for different authentication providers and payment methods
5. **Observer Pattern**: Event-driven architecture for domain events

## Service Layer Architecture

### HTTP Server Configuration

```go
// Server initialization with middleware stack
func NewServer(cfg *config.Config, deps *Dependencies) *Server {
    gin.SetMode(cfg.Server.Mode)

    router := gin.New()

    // Middleware stack
    router.Use(
        middleware.Logger(),
        middleware.Recovery(),
        middleware.CORS(),
        middleware.RateLimit(cfg.RateLimit),
        middleware.Timeout(30 * time.Second),
    )

    // Health check endpoint
    router.GET("/health", handlers.HealthCheck)

    // API versioning
    v1 := router.Group("/api/v1")
    {
        // Authentication routes
        auth := v1.Group("/auth")
        auth.POST("/login", deps.AuthHandler.Login)
        auth.POST("/register", deps.AuthHandler.Register)
        auth.POST("/refresh", deps.AuthHandler.RefreshToken)

        // Protected routes
        protected := v1.Group("/")
        protected.Use(middleware.JWTAuth())
        {
            // User routes
            users := protected.Group("/users")
            users.GET("/me", deps.UserHandler.GetProfile)
            users.PUT("/me", deps.UserHandler.UpdateProfile)

            // Course routes
            courses := protected.Group("/courses")
            courses.GET("/", deps.CourseHandler.ListCourses)
            courses.GET("/:id", deps.CourseHandler.GetCourse)
            courses.POST("/:id/enroll", deps.EnrollmentHandler.Enroll)
        }
    }

    return &Server{
        router: router,
        config: cfg,
    }
}
```

### Use Case Layer

The use case layer contains the application's business logic and orchestrates data flow between entities and external services.

```go
// Example: Course enrollment use case
type EnrollmentUsecase struct {
    courseRepo     repository.CourseRepository
    userRepo       repository.UserRepository
    enrollmentRepo repository.EnrollmentRepository
    paymentService service.PaymentService
    eventBus       event.EventBus
    logger         *log.Logger
}

func (u *EnrollmentUsecase) EnrollUser(ctx context.Context, req *EnrollUserRequest) (*Enrollment, error) {
    // 1. Validate business rules
    course, err := u.courseRepo.GetByID(ctx, req.CourseID)
    if err != nil {
        return nil, fmt.Errorf("course not found: %w", err)
    }

    if !course.IsEnrollmentOpen() {
        return nil, ErrEnrollmentClosed
    }

    // 2. Check user eligibility
    user, err := u.userRepo.GetByID(ctx, req.UserID)
    if err != nil {
        return nil, fmt.Errorf("user not found: %w", err)
    }

    if exists, err := u.enrollmentRepo.UserAlreadyEnrolled(ctx, req.UserID, req.CourseID); err != nil {
        return nil, err
    } else if exists {
        return nil, ErrAlreadyEnrolled
    }

    // 3. Process payment if course is paid
    var paymentResult *PaymentResult
    if course.IsPaid() {
        paymentResult, err = u.paymentService.ProcessPayment(ctx, &PaymentRequest{
            UserID:    req.UserID,
            CourseID:  req.CourseID,
            Amount:    course.Price,
            Currency:  course.Currency,
        })
        if err != nil {
            return nil, fmt.Errorf("payment failed: %w", err)
        }
    }

    // 4. Create enrollment
    enrollment := &Enrollment{
        ID:        generateEnrollmentID(),
        UserID:    req.UserID,
        CourseID:  req.CourseID,
        Status:    EnrollmentStatusActive,
        PaymentID: paymentResult.PaymentID,
        EnrolledAt: time.Now(),
    }

    if err := u.enrollmentRepo.Create(ctx, enrollment); err != nil {
        // Rollback payment if enrollment fails
        if paymentResult != nil {
            u.paymentService.RefundPayment(ctx, paymentResult.PaymentID)
        }
        return nil, fmt.Errorf("failed to create enrollment: %w", err)
    }

    // 5. Publish domain event
    u.eventBus.Publish(ctx, &UserEnrolledEvent{
        UserID:       req.UserID,
        CourseID:     req.CourseID,
        EnrollmentID: enrollment.ID,
        Timestamp:    time.Now(),
    })

    return enrollment, nil
}
```

### Domain Layer

The domain layer contains business entities and core business rules.

```go
// Domain entity example
type Course struct {
    ID            string           `json:"id"`
    Title         string           `json:"title"`
    Description   string           `json:"description"`
    InstructorID  string           `json:"instructor_id"`
    Category      CourseCategory   `json:"category"`
    Difficulty    CourseDifficulty `json:"difficulty"`
    Price         Money            `json:"price"`
    Currency      string           `json:"currency"`
    Status        CourseStatus     `json:"status"`
    EnrollmentCap int              `json:"enrollment_cap"`
    CreatedAt     time.Time        `json:"created_at"`
    UpdatedAt     time.Time        `json:"updated_at"`

    // Embedded value objects
    Metadata      CourseMetadata   `json:"metadata"`
    Settings      CourseSettings   `json:"settings"`
}

// Business rules as methods
func (c *Course) IsEnrollmentOpen() bool {
    return c.Status == CourseStatusPublished &&
           c.Settings.EnrollmentEnabled &&
           c.enrollmentCount < c.EnrollmentCap
}

func (c *Course) IsPaid() bool {
    return c.Price.Amount > 0
}

func (c *Course) CanBeAccessedBy(user *User) bool {
    if c.Status != CourseStatusPublished {
        return c.InstructorID == user.ID || user.HasRole(RoleAdmin)
    }
    return true
}
```

## Database Layer

### Database Schema Design

```sql
-- Core user management
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    roles TEXT[] DEFAULT '{"student"}',
    status user_status DEFAULT 'active',
    profile JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Course management
CREATE TABLE courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    description TEXT,
    instructor_id UUID REFERENCES users(id),
    category VARCHAR(100) NOT NULL,
    difficulty VARCHAR(50) DEFAULT 'beginner',
    price DECIMAL(10,2) DEFAULT 0,
    currency VARCHAR(3) DEFAULT 'USD',
    status course_status DEFAULT 'draft',
    enrollment_cap INTEGER,
    metadata JSONB DEFAULT '{}',
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Enrollment tracking
CREATE TABLE enrollments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID REFERENCES courses(id) ON DELETE CASCADE,
    status enrollment_status DEFAULT 'active',
    payment_id UUID,
    progress_percentage DECIMAL(5,2) DEFAULT 0,
    enrolled_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,

    UNIQUE(user_id, course_id)
);
```

### Repository Implementation

```go
// Repository interface
type CourseRepository interface {
    Create(ctx context.Context, course *Course) error
    GetByID(ctx context.Context, id string) (*Course, error)
    List(ctx context.Context, filters CourseFilters) ([]*Course, *Pagination, error)
    Update(ctx context.Context, course *Course) error
    Delete(ctx context.Context, id string) error
}

// PostgreSQL implementation
type PostgresCourseRepository struct {
    db     *sqlx.DB
    logger *log.Logger
}

func (r *PostgresCourseRepository) Create(ctx context.Context, course *Course) error {
    query := `
        INSERT INTO courses (id, title, description, instructor_id, category, difficulty, price, currency, status, metadata, settings)
        VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
    `

    _, err := r.db.ExecContext(ctx, query,
        course.ID,
        course.Title,
        course.Description,
        course.InstructorID,
        course.Category,
        course.Difficulty,
        course.Price.Amount,
        course.Currency,
        course.Status,
        course.Metadata,
        course.Settings,
    )

    if err != nil {
        r.logger.Printf("Failed to create course: %v", err)
        return fmt.Errorf("failed to create course: %w", err)
    }

    return nil
}

func (r *PostgresCourseRepository) List(ctx context.Context, filters CourseFilters) ([]*Course, *Pagination, error) {
    query := r.buildListQuery(filters)
    countQuery := r.buildCountQuery(filters)

    // Get total count
    var total int
    err := r.db.GetContext(ctx, &total, countQuery, filters.Args()...)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to get course count: %w", err)
    }

    // Get courses
    rows, err := r.db.QueryContext(ctx, query, filters.Args()...)
    if err != nil {
        return nil, nil, fmt.Errorf("failed to query courses: %w", err)
    }
    defer rows.Close()

    courses := make([]*Course, 0)
    for rows.Next() {
        course := &Course{}
        err := rows.Scan(
            &course.ID,
            &course.Title,
            &course.Description,
            &course.InstructorID,
            &course.Category,
            &course.Difficulty,
            &course.Price.Amount,
            &course.Currency,
            &course.Status,
            &course.CreatedAt,
            &course.UpdatedAt,
        )
        if err != nil {
            return nil, nil, fmt.Errorf("failed to scan course: %w", err)
        }
        courses = append(courses, course)
    }

    pagination := &Pagination{
        Page:       filters.Page,
        Limit:      filters.Limit,
        Total:      total,
        TotalPages: (total + filters.Limit - 1) / filters.Limit,
    }

    return courses, pagination, nil
}
```

## Service Integration

### External Service Integration

```go
// Payment service integration
type PaymentService struct {
    client     *http.Client
    config     PaymentConfig
    logger     *log.Logger
}

func (s *PaymentService) ProcessPayment(ctx context.Context, req *PaymentRequest) (*PaymentResult, error) {
    // Validate payment request
    if err := s.validatePaymentRequest(req); err != nil {
        return nil, fmt.Errorf("invalid payment request: %w", err)
    }

    // Prepare payment payload
    payload := &PaymentPayload{
        Amount:      req.Amount,
        Currency:    req.Currency,
        Customer:    req.UserID,
        Description: fmt.Sprintf("Course enrollment: %s", req.CourseID),
        Metadata: map[string]string{
            "user_id":   req.UserID,
            "course_id": req.CourseID,
        },
    }

    // Call external payment processor
    response, err := s.callPaymentAPI(ctx, payload)
    if err != nil {
        s.logger.Printf("Payment API call failed: %v", err)
        return nil, fmt.Errorf("payment processing failed: %w", err)
    }

    // Process response
    result := &PaymentResult{
        PaymentID:     response.ID,
        Status:        response.Status,
        TransactionID: response.TransactionID,
        ProcessedAt:   time.Now(),
    }

    // Store payment record
    if err := s.storePaymentRecord(ctx, req, result); err != nil {
        s.logger.Printf("Failed to store payment record: %v", err)
        // Don't fail the payment, just log the error
    }

    return result, nil
}
```

### Event-Driven Architecture

```go
// Event bus implementation
type EventBus struct {
    handlers map[string][]EventHandler
    queue    chan DomainEvent
    workers  int
    logger   *log.Logger
}

type DomainEvent struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Data      map[string]interface{} `json:"data"`
    UserID    string                 `json:"user_id"`
    Timestamp time.Time             `json:"timestamp"`
}

func (b *EventBus) Publish(ctx context.Context, event DomainEvent) {
    event.ID = generateEventID()
    event.Timestamp = time.Now()

    select {
    case b.queue <- event:
        b.logger.Printf("Event published: %s", event.Type)
    case <-ctx.Done():
        b.logger.Printf("Failed to publish event: context cancelled")
    default:
        b.logger.Printf("Event queue full, dropping event: %s", event.Type)
    }
}

func (b *EventBus) processEvents() {
    for event := range b.queue {
        handlers, exists := b.handlers[event.Type]
        if !exists {
            b.logger.Printf("No handlers for event type: %s", event.Type)
            continue
        }

        for _, handler := range handlers {
            go func(h EventHandler, e DomainEvent) {
                defer func() {
                    if r := recover(); r != nil {
                        b.logger.Printf("Event handler panicked: %v", r)
                    }
                }()

                if err := h.Handle(context.Background(), e); err != nil {
                    b.logger.Printf("Event handler failed: %v", err)
                }
            }(handler, event)
        }
    }
}
```

## Performance Optimization

### Caching Strategy

```go
// Multi-layer caching implementation
type CacheService struct {
    redis      *redis.Client
    inmemory   *sync.Map
    config     CacheConfig
    logger     *log.Logger
}

func (c *CacheService) Get(ctx context.Context, key string) ([]byte, error) {
    // L1: Check in-memory cache
    if value, ok := c.inmemory.Load(key); ok {
        if cacheItem, ok := value.(*CacheItem); ok && !cacheItem.IsExpired() {
            return cacheItem.Data, nil
        }
        c.inmemory.Delete(key)
    }

    // L2: Check Redis
    result, err := c.redis.Get(ctx, key).Bytes()
    if err == nil {
        // Store in L1 cache
        c.inmemory.Store(key, &CacheItem{
            Data:      result,
            ExpiresAt: time.Now().Add(c.config.InMemoryTTL),
        })
        return result, nil
    }

    if err != redis.Nil {
        c.logger.Printf("Redis get error: %v", err)
    }

    return nil, ErrCacheMiss
}

func (c *CacheService) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
    // Store in Redis
    if err := c.redis.Set(ctx, key, value, ttl).Err(); err != nil {
        c.logger.Printf("Redis set error: %v", err)
        return err
    }

    // Store in L1 cache
    c.inmemory.Store(key, &CacheItem{
        Data:      value,
        ExpiresAt: time.Now().Add(c.config.InMemoryTTL),
    })

    return nil
}
```

### Database Connection Pooling

```go
// Optimized database configuration
func NewPostgreSQLConnection(cfg DatabaseConfig) (*sqlx.DB, error) {
    db, err := sqlx.Connect("postgres", cfg.URL)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    // Connection pool configuration
    db.SetMaxOpenConns(cfg.MaxOpenConnections)
    db.SetMaxIdleConns(cfg.MaxIdleConnections)
    db.SetConnMaxLifetime(cfg.ConnectionMaxLifetime)
    db.SetConnMaxIdleTime(cfg.ConnectionMaxIdleTime)

    // Verify connection
    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("database ping failed: %w", err)
    }

    return db, nil
}
```

## Security Implementation

### JWT Authentication

```go
// JWT service implementation
type JWTService struct {
    secretKey     []byte
    issuer        string
    accessTTL     time.Duration
    refreshTTL    time.Duration
}

func (j *JWTService) GenerateTokenPair(user *User) (*TokenPair, error) {
    // Access token claims
    accessClaims := &jwt.RegisteredClaims{
        Subject:   user.ID,
        Issuer:    j.issuer,
        IssuedAt:  jwt.NewNumericDate(time.Now()),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessTTL)),
    }

    // Add custom claims
    customClaims := map[string]interface{}{
        "email": user.Email,
        "roles": user.Roles,
        "type":  "access",
    }

    accessToken, err := j.generateToken(accessClaims, customClaims)
    if err != nil {
        return nil, fmt.Errorf("failed to generate access token: %w", err)
    }

    // Refresh token
    refreshClaims := &jwt.RegisteredClaims{
        Subject:   user.ID,
        Issuer:    j.issuer,
        IssuedAt:  jwt.NewNumericDate(time.Now()),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshTTL)),
    }

    refreshCustomClaims := map[string]interface{}{
        "type": "refresh",
    }

    refreshToken, err := j.generateToken(refreshClaims, refreshCustomClaims)
    if err != nil {
        return nil, fmt.Errorf("failed to generate refresh token: %w", err)
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(j.accessTTL.Seconds()),
    }, nil
}
```

## Monitoring and Observability

### Application Metrics

```go
// Metrics collection
type MetricsCollector struct {
    requestCounter   *prometheus.CounterVec
    requestDuration  *prometheus.HistogramVec
    activeUsers      prometheus.Gauge
    dbConnections    prometheus.Gauge
}

func NewMetricsCollector() *MetricsCollector {
    return &MetricsCollector{
        requestCounter: prometheus.NewCounterVec(
            prometheus.CounterOpts{
                Name: "http_requests_total",
                Help: "Total number of HTTP requests",
            },
            []string{"method", "endpoint", "status"},
        ),
        requestDuration: prometheus.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "http_request_duration_seconds",
                Help:    "HTTP request duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "endpoint"},
        ),
    }
}

// Middleware for metrics collection
func (m *MetricsCollector) MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()

        c.Next()

        duration := time.Since(start).Seconds()
        status := strconv.Itoa(c.Writer.Status())

        m.requestCounter.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
            status,
        ).Inc()

        m.requestDuration.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
        ).Observe(duration)
    }
}
```

## Testing Strategy

### Unit Testing Example

```go
// Use case unit test
func TestEnrollmentUsecase_EnrollUser(t *testing.T) {
    // Setup
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()

    mockCourseRepo := mock.NewMockCourseRepository(ctrl)
    mockUserRepo := mock.NewMockUserRepository(ctrl)
    mockEnrollmentRepo := mock.NewMockEnrollmentRepository(ctrl)
    mockPaymentService := mock.NewMockPaymentService(ctrl)

    usecase := NewEnrollmentUsecase(
        mockCourseRepo,
        mockUserRepo,
        mockEnrollmentRepo,
        mockPaymentService,
        nil, // event bus
        log.New(os.Stdout, "", 0),
    )

    // Test data
    courseID := "course_123"
    userID := "user_456"

    course := &Course{
        ID:     courseID,
        Status: CourseStatusPublished,
        Price:  Money{Amount: 99.99, Currency: "USD"},
    }

    user := &User{
        ID:    userID,
        Email: "test@example.com",
        Roles: []string{"student"},
    }

    // Expectations
    mockCourseRepo.EXPECT().GetByID(gomock.Any(), courseID).Return(course, nil)
    mockUserRepo.EXPECT().GetByID(gomock.Any(), userID).Return(user, nil)
    mockEnrollmentRepo.EXPECT().UserAlreadyEnrolled(gomock.Any(), userID, courseID).Return(false, nil)
    mockPaymentService.EXPECT().ProcessPayment(gomock.Any(), gomock.Any()).Return(&PaymentResult{
        PaymentID: "payment_789",
        Status:    "completed",
    }, nil)
    mockEnrollmentRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)

    // Execute
    enrollment, err := usecase.EnrollUser(context.Background(), &EnrollUserRequest{
        UserID:   userID,
        CourseID: courseID,
    })

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, enrollment)
    assert.Equal(t, userID, enrollment.UserID)
    assert.Equal(t, courseID, enrollment.CourseID)
    assert.Equal(t, EnrollmentStatusActive, enrollment.Status)
}
```

## Configuration Management

### Environment-based Configuration

```go
// Configuration structure
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    Redis    RedisConfig    `mapstructure:"redis"`
    JWT      JWTConfig      `mapstructure:"jwt"`
    Payment  PaymentConfig  `mapstructure:"payment"`
}

type ServerConfig struct {
    Port         int           `mapstructure:"port" default:"8080"`
    Mode         string        `mapstructure:"mode" default:"development"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout" default:"30s"`
    WriteTimeout time.Duration `mapstructure:"write_timeout" default:"30s"`
}

// Configuration loading
func LoadConfig() (*Config, error) {
    viper.SetConfigName("config")
    viper.SetConfigType("yaml")
    viper.AddConfigPath(".")
    viper.AddConfigPath("./config")

    // Environment variable support
    viper.AutomaticEnv()
    viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

    // Set defaults
    viper.SetDefault("server.port", 8080)
    viper.SetDefault("server.mode", "development")

    if err := viper.ReadInConfig(); err != nil {
        return nil, fmt.Errorf("failed to read config: %w", err)
    }

    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }

    return &config, nil
}
```

## Deployment Considerations

### Docker Configuration

```dockerfile
# Multi-stage build for optimized production image
FROM golang:1.20-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main ./cmd/backend

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /root/

COPY --from=builder /app/main .
COPY --from=builder /app/config ./config

EXPOSE 8080
CMD ["./main"]
```

### Health Check Implementation

```go
// Health check handler
func (h *HealthHandler) CheckHealth(c *gin.Context) {
    ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
    defer cancel()

    health := &HealthStatus{
        Status:    "ok",
        Timestamp: time.Now(),
        Version:   h.version,
        Checks:    make(map[string]CheckResult),
    }

    // Database check
    if err := h.db.PingContext(ctx); err != nil {
        health.Status = "error"
        health.Checks["database"] = CheckResult{
            Status: "error",
            Error:  err.Error(),
        }
    } else {
        health.Checks["database"] = CheckResult{Status: "ok"}
    }

    // Redis check
    if err := h.redis.Ping(ctx).Err(); err != nil {
        health.Status = "error"
        health.Checks["redis"] = CheckResult{
            Status: "error",
            Error:  err.Error(),
        }
    } else {
        health.Checks["redis"] = CheckResult{Status: "ok"}
    }

    statusCode := http.StatusOK
    if health.Status == "error" {
        statusCode = http.StatusServiceUnavailable
    }

    c.JSON(statusCode, health)
}
```

This backend architecture provides a solid foundation for scalable, maintainable, and secure e-learning platform development with clear separation of concerns and comprehensive testing strategies.
