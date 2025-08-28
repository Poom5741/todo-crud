# Backoffice Architecture Overview

## Introduction

The Sphere E-learning platform's Backoffice architecture provides administrative capabilities for content management, user administration, analytics, and system configuration. Running on port 8090, it implements role-based access control and comprehensive audit logging.

## Architectural Overview

```mermaid
graph TB
    subgraph "Admin Interface"
        DASHBOARD[Admin Dashboard]
        CMS[Content Management]
        USER_ADMIN[User Administration]
        ANALYTICS[Analytics & Reports]
    end

    subgraph "Backoffice API"
        API[Backoffice API :8090]
        AUTH[Admin Authentication]
        RBAC[Role-Based Access Control]
        AUDIT[Audit Logging]
    end

    subgraph "Core Services"
        CONTENT_SVC[Content Service]
        USER_SVC[User Service]
        ANALYTICS_SVC[Analytics Service]
        NOTIFICATION[Notification Service]
    end

    subgraph "Data Storage"
        PG[(PostgreSQL)]
        MONGO[(MongoDB)]
        REDIS[(Redis Cache)]
    end

    DASHBOARD --> API
    CMS --> API
    USER_ADMIN --> API
    ANALYTICS --> API

    API --> AUTH
    AUTH --> RBAC
    RBAC --> AUDIT

    API --> CONTENT_SVC
    API --> USER_SVC
    API --> ANALYTICS_SVC
    API --> NOTIFICATION

    CONTENT_SVC --> PG
    CONTENT_SVC --> MONGO
    USER_SVC --> PG
    ANALYTICS_SVC --> PG
    NOTIFICATION --> REDIS
```

## Role-Based Access Control (RBAC)

### Permission System

```go
type Role struct {
    ID          string       `json:"id"`
    Name        string       `json:"name"`
    Permissions []Permission `json:"permissions"`
    CreatedAt   time.Time    `json:"created_at"`
}

type Permission struct {
    Resource string   `json:"resource"`  // courses, users, analytics
    Actions  []string `json:"actions"`   // create, read, update, delete
    Scope    string   `json:"scope"`     // all, own, department
}

// Default roles hierarchy
var DefaultRoles = []Role{
    {
        Name: "super_admin",
        Permissions: []Permission{
            {Resource: "*", Actions: []string{"*"}, Scope: "all"},
        },
    },
    {
        Name: "content_manager",
        Permissions: []Permission{
            {Resource: "courses", Actions: []string{"create", "read", "update"}, Scope: "own"},
            {Resource: "lessons", Actions: []string{"*"}, Scope: "own"},
        },
    },
}
```

### RBAC Middleware

```go
func NewRBACMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        userRoles := c.GetStringSlice("user_roles")
        resource := extractResource(c.Request.URL.Path)
        action := mapHTTPMethodToAction(c.Request.Method)

        if !checkPermission(userRoles, resource, action) {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "Insufficient permissions",
            })
            c.Abort()
            return
        }
        c.Next()
    }
}
```

## Content Management System

### Course Administration

```go
type AdminContentHandler struct {
    usecase AdminContentUsecase
    logger  *log.Logger
}

func (h *AdminContentHandler) CreateCourse(c *gin.Context) {
    var req CreateCourseRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse(err))
        return
    }

    course, err := h.usecase.CreateCourse(c.Request.Context(), &req)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    // Log admin action
    h.logAdminAction(c, "course_created", map[string]interface{}{
        "course_id": course.ID,
        "title":     course.Title,
    })

    c.JSON(http.StatusCreated, SuccessResponse(course))
}

func (h *AdminContentHandler) BulkCourseOperations(c *gin.Context) {
    var req BulkOperationRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse(err))
        return
    }

    results := make([]BulkOperationResult, len(req.CourseIDs))
    for i, courseID := range req.CourseIDs {
        switch req.Operation {
        case "publish":
            err := h.usecase.PublishCourse(c.Request.Context(), courseID)
            results[i] = BulkOperationResult{
                CourseID: courseID,
                Success:  err == nil,
                Error:    err,
            }
        case "archive":
            err := h.usecase.ArchiveCourse(c.Request.Context(), courseID)
            results[i] = BulkOperationResult{
                CourseID: courseID,
                Success:  err == nil,
                Error:    err,
            }
        }
    }

    c.JSON(http.StatusOK, SuccessResponse(results))
}
```

## Analytics Dashboard

### Metrics Collection

```go
type DashboardService struct {
    storage AnalyticsStorage
    cache   cache.Service
}

type DashboardMetrics struct {
    Overview      OverviewMetrics   `json:"overview"`
    UserMetrics   UserMetrics      `json:"user_metrics"`
    CourseMetrics CourseMetrics    `json:"course_metrics"`
    Revenue       RevenueMetrics   `json:"revenue"`
}

func (s *DashboardService) GetDashboardMetrics(ctx context.Context, timeRange string) (*DashboardMetrics, error) {
    cacheKey := fmt.Sprintf("dashboard_metrics:%s", timeRange)
    if cached, err := s.cache.Get(ctx, cacheKey); err == nil {
        var metrics DashboardMetrics
        json.Unmarshal(cached, &metrics)
        return &metrics, nil
    }

    startDate, endDate := parseTimeRange(timeRange)

    metrics := &DashboardMetrics{
        Overview: OverviewMetrics{
            TotalUsers:       s.getTotalUsers(ctx, startDate, endDate),
            ActiveUsers:      s.getActiveUsers(ctx, startDate, endDate),
            TotalCourses:     s.getTotalCourses(ctx),
            CompletionRate:   s.getCompletionRate(ctx, startDate, endDate),
        },
        UserMetrics: UserMetrics{
            NewUsers:         s.getNewUsers(ctx, startDate, endDate),
            UserRetention:    s.getUserRetention(ctx, startDate, endDate),
        },
    }

    // Cache for 5 minutes
    metricsJSON, _ := json.Marshal(metrics)
    s.cache.Set(ctx, cacheKey, metricsJSON, 5*time.Minute)

    return metrics, nil
}
```

## Audit Logging System

### Comprehensive Audit Trail

```go
type AuditLogger struct {
    storage AuditStorage
    config  AuditConfig
}

type AuditEntry struct {
    ID         string                 `json:"id"`
    UserID     string                 `json:"user_id"`
    Action     string                 `json:"action"`
    Resource   string                 `json:"resource"`
    Details    map[string]interface{} `json:"details"`
    IPAddress  string                 `json:"ip_address"`
    Timestamp  time.Time             `json:"timestamp"`
}

func (a *AuditLogger) LogAction(ctx context.Context, entry *AuditEntry) error {
    entry.ID = generateAuditID()
    entry.Timestamp = time.Now()

    if err := a.storage.CreateAuditEntry(ctx, entry); err != nil {
        log.Printf("Failed to store audit entry: %v", err)
        return err
    }

    return nil
}

// Middleware for automatic audit logging
func NewAuditMiddleware(logger *AuditLogger) gin.HandlerFunc {
    return func(c *gin.Context) {
        c.Next()

        if shouldAudit(c.Request.URL.Path, c.Request.Method) {
            entry := &AuditEntry{
                UserID:    c.GetString("user_id"),
                Action:    mapMethodToAction(c.Request.Method),
                Resource:  extractResource(c.Request.URL.Path),
                IPAddress: c.ClientIP(),
                Details: map[string]interface{}{
                    "status_code": c.Writer.Status(),
                    "path":        c.Request.URL.Path,
                    "method":      c.Request.Method,
                },
            }

            logger.LogAction(c.Request.Context(), entry)
        }
    }
}
```

## User Administration

### User Management Interface

```go
type AdminUserHandler struct {
    usecase AdminUserUsecase
    logger  *log.Logger
}

func (h *AdminUserHandler) GetUsers(c *gin.Context) {
    filters := ParseUserFilters(c)

    users, pagination, err := h.usecase.GetUsersWithFilters(c.Request.Context(), filters)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "users":      users,
        "pagination": pagination,
    })
}

func (h *AdminUserHandler) UpdateUserRoles(c *gin.Context) {
    userID := c.Param("user_id")

    var req UpdateRolesRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, ErrorResponse(err))
        return
    }

    err := h.usecase.UpdateUserRoles(c.Request.Context(), userID, req.Roles)
    if err != nil {
        c.JSON(http.StatusInternalServerError, ErrorResponse(err))
        return
    }

    c.JSON(http.StatusOK, SuccessResponse("Roles updated successfully"))
}
```

## Security Implementation

### Enhanced Authentication

- Multi-factor authentication for sensitive operations
- IP whitelisting for super admin access
- Session management with automatic timeout
- Regular security scans and vulnerability assessments

### Data Protection

- Sensitive data encryption at rest
- Audit trail for all admin actions
- Compliance with data protection regulations
- Automated alerts for suspicious activities

## API Endpoints

### Core Admin Endpoints

#### Dashboard and Analytics

- `GET /api/v1/admin/dashboard/metrics` - Dashboard metrics
- `GET /api/v1/admin/analytics/users` - User analytics
- `GET /api/v1/admin/analytics/courses` - Course analytics

#### User Management

- `GET /api/v1/admin/users` - List users with filters
- `PUT /api/v1/admin/users/{id}/roles` - Update user roles
- `POST /api/v1/admin/users/{id}/suspend` - Suspend user

#### Content Management

- `GET /api/v1/admin/courses` - List all courses
- `POST /api/v1/admin/courses` - Create new course
- `POST /api/v1/admin/courses/bulk` - Bulk operations

## Performance Optimization

### Caching Strategy

- Dashboard metrics cached for 5 minutes
- Database query optimization with proper indexing
- Async processing for bulk operations

### Scalability

- Horizontal scaling with load balancing
- Database read replicas for analytics
- Event-driven architecture for real-time updates

This backoffice architecture ensures comprehensive administrative capabilities with robust security, audit trails, and performance optimization.
