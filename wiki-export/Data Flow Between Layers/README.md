# Data Flow Between Layers

## Overview

This document outlines the data flow patterns and communication mechanisms between architectural layers in the Sphere E-learning platform, following clean architecture principles with clear separation of concerns.

## Architecture Layers

```mermaid
graph TB
    subgraph "Presentation Layer"
        UI[React Components]
        API[REST API Handlers]
    end

    subgraph "Business Layer"
        UC[Use Cases]
        DOM[Domain Models]
    end

    subgraph "Data Layer"
        REPO[Repositories]
        DB[(Databases)]
        CACHE[(Cache)]
    end

    UI --> API
    API --> UC
    UC --> DOM
    UC --> REPO
    REPO --> DB
    REPO --> CACHE
```

## Request Flow Patterns

### 1. User Authentication Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant API as API Handler
    participant Auth as Auth Use Case
    participant JWT as JWT Service
    participant Store as User Storage
    participant DB as Database

    FE->>API: POST /auth/login
    API->>Auth: Login(credentials)
    Auth->>Store: ValidateUser(email, password)
    Store->>DB: SELECT user WHERE email = ?
    DB-->>Store: User data
    Store-->>Auth: Validated user
    Auth->>JWT: GenerateToken(user)
    JWT-->>Auth: JWT token
    Auth-->>API: LoginResult{token, user}
    API-->>FE: Response{token, user}
```

### 2. Course Enrollment Flow

```mermaid
sequenceDiagram
    participant FE as Frontend
    participant API as Course Handler
    participant UC as Enrollment Use Case
    participant Course as Course Storage
    participant User as User Storage
    participant PG as PostgreSQL

    FE->>API: POST /courses/{id}/enroll
    API->>UC: EnrollUser(courseId, userId)
    UC->>Course: GetCourse(courseId)
    Course->>PG: SELECT course WHERE id = ?
    PG-->>Course: Course data
    Course-->>UC: Course entity
    UC->>User: CreateEnrollment(courseId, userId)
    User->>PG: INSERT INTO enrollments
    PG-->>User: Enrollment created
    User-->>UC: Enrollment entity
    UC-->>API: EnrollmentResult
    API-->>FE: Success response
```

## Layer Communication Principles

### Dependency Direction

- **Inward Dependencies**: All dependencies point toward the business layer
- **Interface Segregation**: Use interfaces to decouple layers
- **Dependency Injection**: Inject dependencies at application startup

### Data Transformation

```go
// Handler Layer - HTTP to Domain
func (h *CourseHandler) GetCourse(c *gin.Context) {
    courseID := c.Param("id")

    // Transform HTTP request to use case input
    course, err := h.usecase.GetCourse(c.Request.Context(), courseID)
    if err != nil {
        c.JSON(http.StatusNotFound, ErrorResponse(err))
        return
    }

    // Transform domain model to HTTP response
    response := TransformCourseToResponse(course)
    c.JSON(http.StatusOK, SuccessResponse(response))
}

// Use Case Layer - Business Logic
func (u *CourseUsecase) GetCourse(ctx context.Context, id string) (*domain.Course, error) {
    // Validate business rules
    if id == "" {
        return nil, ErrInvalidCourseID
    }

    // Call storage layer
    course, err := u.storage.GetCourse(ctx, id)
    if err != nil {
        return nil, err
    }

    // Apply business logic
    if !course.IsPublished() {
        return nil, ErrCourseNotAvailable
    }

    return course, nil
}

// Storage Layer - Data Access
func (s *CourseStorage) GetCourse(ctx context.Context, id string) (*domain.Course, error) {
    query := "SELECT * FROM courses WHERE id = $1 AND deleted_at IS NULL"

    var course domain.Course
    err := s.db.GetContext(ctx, &course, query, id)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, ErrCourseNotFound
        }
        return nil, err
    }

    return &course, nil
}
```

## Error Handling Flow

### Error Propagation

```mermaid
graph TB
    DB[Database Error] --> Storage[Storage Layer]
    Storage --> UseCase[Use Case Layer]
    UseCase --> Handler[Handler Layer]
    Handler --> Response[HTTP Response]

    Storage -.->|Transform| StorageError[Domain Error]
    UseCase -.->|Add Context| BusinessError[Business Error]
    Handler -.->|Format| HTTPError[HTTP Error Response]
```

### Error Types

```go
// Domain errors
type DomainError struct {
    Code    string
    Message string
    Cause   error
}

// Storage layer error handling
func (s *Storage) handleError(err error) error {
    if err == sql.ErrNoRows {
        return domain.ErrNotFound
    }
    if pqErr, ok := err.(*pq.Error); ok {
        switch pqErr.Code {
        case "23505": // unique_violation
            return domain.ErrAlreadyExists
        case "23503": // foreign_key_violation
            return domain.ErrInvalidReference
        }
    }
    return domain.ErrInternalError
}

// Use case layer error handling
func (u *UseCase) processError(err error, context string) error {
    if domainErr, ok := err.(*DomainError); ok {
        domainErr.Message = fmt.Sprintf("%s: %s", context, domainErr.Message)
        return domainErr
    }
    return &DomainError{
        Code:    "INTERNAL_ERROR",
        Message: fmt.Sprintf("%s failed", context),
        Cause:   err,
    }
}
```

## Caching Strategy

### Multi-Level Caching

```go
// Use case with caching
func (u *CourseUsecase) GetCourse(ctx context.Context, id string) (*domain.Course, error) {
    // Check cache first
    cacheKey := fmt.Sprintf("course:%s", id)
    if cached, err := u.cache.Get(ctx, cacheKey); err == nil {
        var course domain.Course
        json.Unmarshal(cached, &course)
        return &course, nil
    }

    // Fallback to storage
    course, err := u.storage.GetCourse(ctx, id)
    if err != nil {
        return nil, err
    }

    // Cache successful result
    courseJSON, _ := json.Marshal(course)
    u.cache.Set(ctx, cacheKey, courseJSON, 10*time.Minute)

    return course, nil
}
```

## Event-Driven Communication

### Domain Events

```go
type DomainEvent struct {
    ID        string                 `json:"id"`
    Type      string                 `json:"type"`
    Data      map[string]interface{} `json:"data"`
    UserID    string                 `json:"user_id"`
    Timestamp time.Time             `json:"timestamp"`
}

// Event publishing in use case
func (u *EnrollmentUsecase) EnrollUser(ctx context.Context, courseID, userID string) error {
    enrollment, err := u.storage.CreateEnrollment(ctx, courseID, userID)
    if err != nil {
        return err
    }

    // Publish domain event
    event := &DomainEvent{
        ID:   generateEventID(),
        Type: "user_enrolled",
        Data: map[string]interface{}{
            "course_id":     courseID,
            "enrollment_id": enrollment.ID,
        },
        UserID:    userID,
        Timestamp: time.Now(),
    }

    u.eventBus.Publish(ctx, event)

    return nil
}
```

## Database Transaction Management

### Transaction Boundaries

```go
// Use case with transaction
func (u *PaymentUsecase) ProcessPayment(ctx context.Context, req *PaymentRequest) error {
    return u.storage.WithTransaction(ctx, func(tx storage.Transaction) error {
        // 1. Create payment record
        payment, err := tx.CreatePayment(ctx, req)
        if err != nil {
            return err
        }

        // 2. Process enrollment
        enrollment, err := tx.CreateEnrollment(ctx, req.CourseID, req.UserID)
        if err != nil {
            return err
        }

        // 3. Update course statistics
        err = tx.UpdateCourseEnrollmentCount(ctx, req.CourseID)
        if err != nil {
            return err
        }

        // 4. Send notification (outside transaction)
        defer func() {
            u.notificationService.SendEnrollmentConfirmation(ctx, enrollment)
        }()

        return nil
    })
}
```

## Performance Optimization

### Query Optimization

```go
// Optimized data loading with joins
func (s *CourseStorage) GetCoursesWithInstructor(ctx context.Context, limit, offset int) ([]*domain.CourseWithInstructor, error) {
    query := `
        SELECT
            c.id, c.title, c.description,
            u.id as instructor_id, u.name as instructor_name
        FROM courses c
        JOIN users u ON c.instructor_id = u.id
        WHERE c.published = true
        ORDER BY c.created_at DESC
        LIMIT $1 OFFSET $2
    `

    rows, err := s.db.QueryContext(ctx, query, limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var courses []*domain.CourseWithInstructor
    for rows.Next() {
        var course domain.CourseWithInstructor
        err := rows.Scan(
            &course.ID, &course.Title, &course.Description,
            &course.Instructor.ID, &course.Instructor.Name,
        )
        if err != nil {
            return nil, err
        }
        courses = append(courses, &course)
    }

    return courses, nil
}
```

## Best Practices

### Data Flow Guidelines

1. **Single Responsibility**: Each layer has one clear responsibility
2. **Dependency Inversion**: Depend on abstractions, not concretions
3. **Error Handling**: Handle errors at appropriate layer boundaries
4. **Transaction Management**: Keep transactions at use case level
5. **Caching**: Implement caching at use case layer
6. **Validation**: Validate at both handler and use case layers
7. **Logging**: Log at each layer with appropriate context

### Performance Considerations

1. **Batch Operations**: Use bulk operations for multiple records
2. **Connection Pooling**: Configure appropriate pool sizes
3. **Query Optimization**: Use indexes and efficient queries
4. **Lazy Loading**: Load related data only when needed
5. **Caching Strategy**: Cache at multiple levels appropriately

---

This data flow architecture ensures clean separation of concerns, maintainable code, and optimal performance across all system layers.
