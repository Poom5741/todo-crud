# Testing Methodology Implementation

## Overview
This document outlines a comprehensive testing strategy for the Go-based API backend, including unit testing, integration testing, mocking strategies, and performance testing methodologies.

## Testing Strategy

### Testing Pyramid
```
    /\     E2E Tests (Few)
   /  \    
  /____\   Integration Tests (Some)
 /______\  Unit Tests (Many)
```

### Test Coverage Targets
- **Unit Tests**: 85% code coverage
- **Integration Tests**: 70% critical path coverage
- **E2E Tests**: 90% user journey coverage
- **Performance Tests**: 100% critical endpoint coverage

## Unit Testing

### Testing Framework Setup

#### Test Dependencies
```go
// go.mod additions for testing
require (
    github.com/stretchr/testify v1.8.4
    github.com/golang/mock v1.6.0
    github.com/DATA-DOG/go-sqlmock v1.5.0
    github.com/go-redis/redismock/v9 v9.0.3
    github.com/testcontainers/testcontainers-go v0.20.1
    github.com/testcontainers/testcontainers-go/modules/postgres v0.20.1
    github.com/testcontainers/testcontainers-go/modules/redis v0.20.1
)
```

#### Test Configuration
```go
// internal/testutil/config.go
package testutil

import (
    "os"
    "testing"
)

// TestConfig holds test-specific configuration
type TestConfig struct {
    DatabaseURL string
    RedisURL    string
    LogLevel    string
}

func GetTestConfig() *TestConfig {
    return &TestConfig{
        DatabaseURL: getEnv("TEST_DATABASE_URL", "postgres://test:test@localhost:5432/test_db?sslmode=disable"),
        RedisURL:    getEnv("TEST_REDIS_URL", "redis://localhost:6379/1"),
        LogLevel:    getEnv("TEST_LOG_LEVEL", "error"),
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

// SetupTestEnvironment prepares the test environment
func SetupTestEnvironment(t *testing.T) {
    t.Helper()
    
    // Set test environment variables
    os.Setenv("ENV", "test")
    os.Setenv("LOG_LEVEL", "error")
    
    // Clean up after test
    t.Cleanup(func() {
        os.Unsetenv("ENV")
        os.Unsetenv("LOG_LEVEL")
    })
}
```

### Domain Layer Unit Tests

#### User Domain Tests
```go
// internal/domain/user_test.go
package domain

import (
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestUser_Validate(t *testing.T) {
    tests := []struct {
        name    string
        user    User
        wantErr bool
        errMsg  string
    }{
        {
            name: "valid user",
            user: User{
                Email:    "test@example.com",
                Password: "password123",
                Name:     "Test User",
            },
            wantErr: false,
        },
        {
            name: "invalid email",
            user: User{
                Email:    "invalid-email",
                Password: "password123",
                Name:     "Test User",
            },
            wantErr: true,
            errMsg:  "invalid email format",
        },
        {
            name: "empty password",
            user: User{
                Email:    "test@example.com",
                Password: "",
                Name:     "Test User",
            },
            wantErr: true,
            errMsg:  "password is required",
        },
        {
            name: "short password",
            user: User{
                Email:    "test@example.com",
                Password: "123",
                Name:     "Test User",
            },
            wantErr: true,
            errMsg:  "password must be at least 8 characters",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.user.Validate()
            
            if tt.wantErr {
                require.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
            } else {
                require.NoError(t, err)
            }
        })
    }
}

func TestUser_IsActive(t *testing.T) {
    now := time.Now()
    
    tests := []struct {
        name string
        user User
        want bool
    }{
        {
            name: "active user",
            user: User{
                Status:    UserStatusActive,
                CreatedAt: now.Add(-time.Hour),
            },
            want: true,
        },
        {
            name: "inactive user",
            user: User{
                Status:    UserStatusInactive,
                CreatedAt: now.Add(-time.Hour),
            },
            want: false,
        },
        {
            name: "suspended user",
            user: User{
                Status:    UserStatusSuspended,
                CreatedAt: now.Add(-time.Hour),
            },
            want: false,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := tt.user.IsActive()
            assert.Equal(t, tt.want, got)
        })
    }
}
```

#### Todo Domain Tests
```go
// internal/domain/todo_test.go
package domain

import (
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestTodo_Validate(t *testing.T) {
    tests := []struct {
        name    string
        todo    Todo
        wantErr bool
        errMsg  string
    }{
        {
            name: "valid todo",
            todo: Todo{
                Title:       "Test Todo",
                Description: "Test Description",
                Priority:    PriorityMedium,
                Status:      StatusPending,
                UserID:      "user-123",
            },
            wantErr: false,
        },
        {
            name: "empty title",
            todo: Todo{
                Title:       "",
                Description: "Test Description",
                Priority:    PriorityMedium,
                Status:      StatusPending,
                UserID:      "user-123",
            },
            wantErr: true,
            errMsg:  "title is required",
        },
        {
            name: "invalid priority",
            todo: Todo{
                Title:       "Test Todo",
                Description: "Test Description",
                Priority:    "invalid",
                Status:      StatusPending,
                UserID:      "user-123",
            },
            wantErr: true,
            errMsg:  "invalid priority",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := tt.todo.Validate()
            
            if tt.wantErr {
                require.Error(t, err)
                assert.Contains(t, err.Error(), tt.errMsg)
            } else {
                require.NoError(t, err)
            }
        })
    }
}

func TestTodo_IsOverdue(t *testing.T) {
    now := time.Now()
    
    tests := []struct {
        name string
        todo Todo
        want bool
    }{
        {
            name: "overdue todo",
            todo: Todo{
                DueDate: &[]time.Time{now.Add(-time.Hour)}[0],
                Status:  StatusPending,
            },
            want: true,
        },
        {
            name: "not overdue todo",
            todo: Todo{
                DueDate: &[]time.Time{now.Add(time.Hour)}[0],
                Status:  StatusPending,
            },
            want: false,
        },
        {
            name: "completed todo",
            todo: Todo{
                DueDate: &[]time.Time{now.Add(-time.Hour)}[0],
                Status:  StatusCompleted,
            },
            want: false,
        },
        {
            name: "no due date",
            todo: Todo{
                DueDate: nil,
                Status:  StatusPending,
            },
            want: false,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            got := tt.todo.IsOverdue()
            assert.Equal(t, tt.want, got)
        })
    }
}
```

### Use Case Layer Unit Tests

#### User Use Case Tests with Mocks
```go
// internal/usecase/user_test.go
package usecase

import (
    "context"
    "testing"
    "time"
    
    "github.com/golang/mock/gomock"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "todo-api/internal/domain"
    "todo-api/internal/mocks"
    "todo-api/pkg/errors"
)

func TestUserUseCase_CreateUser(t *testing.T) {
    ctrl := gomock.NewController(t)
    defer ctrl.Finish()
    
    mockRepo := mocks.NewMockUserRepository(ctrl)
    mockPasswordService := mocks.NewMockPasswordService(ctrl)
    mockLogger := mocks.NewMockLogger(ctrl)
    
    useCase := NewUserUseCase(mockRepo, mockPasswordService, mockLogger)
    
    tests := []struct {
        name    string
        input   CreateUserInput
        setup   func()
        wantErr bool
        errCode errors.ErrorCode
    }{
        {
            name: "successful user creation",
            input: CreateUserInput{
                Email:    "test@example.com",
                Password: "password123",
                Name:     "Test User",
            },
            setup: func() {
                mockRepo.EXPECT().
                    GetByEmail(gomock.Any(), "test@example.com").
                    Return(nil, errors.NotFound("user", "test@example.com"))
                
                mockPasswordService.EXPECT().
                    HashPassword("password123").
                    Return("hashed_password", nil)
                
                mockRepo.EXPECT().
                    Create(gomock.Any(), gomock.Any()).
                    DoAndReturn(func(ctx context.Context, user *domain.User) error {
                        user.ID = "user-123"
                        user.CreatedAt = time.Now()
                        return nil
                    })
                
                mockLogger.EXPECT().
                    Info("User created successfully", gomock.Any())
            },
            wantErr: false,
        },
        {
            name: "user already exists",
            input: CreateUserInput{
                Email:    "existing@example.com",
                Password: "password123",
                Name:     "Test User",
            },
            setup: func() {
                existingUser := &domain.User{
                    ID:    "existing-user",
                    Email: "existing@example.com",
                }
                
                mockRepo.EXPECT().
                    GetByEmail(gomock.Any(), "existing@example.com").
                    Return(existingUser, nil)
                
                mockLogger.EXPECT().
                    Warn("Attempt to create user with existing email", gomock.Any())
            },
            wantErr: true,
            errCode: errors.ErrCodeAlreadyExists,
        },
        {
            name: "password hashing fails",
            input: CreateUserInput{
                Email:    "test@example.com",
                Password: "password123",
                Name:     "Test User",
            },
            setup: func() {
                mockRepo.EXPECT().
                    GetByEmail(gomock.Any(), "test@example.com").
                    Return(nil, errors.NotFound("user", "test@example.com"))
                
                mockPasswordService.EXPECT().
                    HashPassword("password123").
                    Return("", assert.AnError)
                
                mockLogger.EXPECT().
                    Error("Failed to hash password", gomock.Any())
            },
            wantErr: true,
            errCode: errors.ErrCodeInternal,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.setup()
            
            result, err := useCase.CreateUser(context.Background(), tt.input)
            
            if tt.wantErr {
                require.Error(t, err)
                var appErr *errors.AppError
                require.True(t, errors.As(err, &appErr))
                assert.Equal(t, tt.errCode, appErr.Code)
                assert.Nil(t, result)
            } else {
                require.NoError(t, err)
                require.NotNil(t, result)
                assert.Equal(t, tt.input.Email, result.Email)
                assert.Equal(t, tt.input.Name, result.Name)
                assert.NotEmpty(t, result.ID)
            }
        })
    }
}
```

### Repository Layer Unit Tests

#### PostgreSQL Repository Tests with SQL Mock
```go
// internal/repository/postgres/user_test.go
package postgres

import (
    "context"
    "database/sql"
    "testing"
    "time"
    
    "github.com/DATA-DOG/go-sqlmock"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "todo-api/internal/domain"
    "todo-api/pkg/errors"
)

func TestUserRepository_Create(t *testing.T) {
    db, mock, err := sqlmock.New()
    require.NoError(t, err)
    defer db.Close()
    
    repo := NewUserRepository(db)
    
    tests := []struct {
        name    string
        user    *domain.User
        setup   func()
        wantErr bool
    }{
        {
            name: "successful creation",
            user: &domain.User{
                Email:    "test@example.com",
                Password: "hashed_password",
                Name:     "Test User",
                Status:   domain.UserStatusActive,
            },
            setup: func() {
                mock.ExpectQuery(`INSERT INTO users`).
                    WithArgs("test@example.com", "hashed_password", "Test User", domain.UserStatusActive).
                    WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).
                        AddRow("user-123", time.Now()))
            },
            wantErr: false,
        },
        {
            name: "duplicate email error",
            user: &domain.User{
                Email:    "existing@example.com",
                Password: "hashed_password",
                Name:     "Test User",
                Status:   domain.UserStatusActive,
            },
            setup: func() {
                mock.ExpectQuery(`INSERT INTO users`).
                    WithArgs("existing@example.com", "hashed_password", "Test User", domain.UserStatusActive).
                    WillReturnError(sql.ErrNoRows) // Simulate unique constraint violation
            },
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.setup()
            
            err := repo.Create(context.Background(), tt.user)
            
            if tt.wantErr {
                require.Error(t, err)
            } else {
                require.NoError(t, err)
                assert.NotEmpty(t, tt.user.ID)
                assert.False(t, tt.user.CreatedAt.IsZero())
            }
            
            assert.NoError(t, mock.ExpectationsWereMet())
        })
    }
}

func TestUserRepository_GetByEmail(t *testing.T) {
    db, mock, err := sqlmock.New()
    require.NoError(t, err)
    defer db.Close()
    
    repo := NewUserRepository(db)
    
    tests := []struct {
        name    string
        email   string
        setup   func()
        want    *domain.User
        wantErr bool
    }{
        {
            name:  "user found",
            email: "test@example.com",
            setup: func() {
                rows := sqlmock.NewRows([]string{"id", "email", "password", "name", "status", "created_at", "updated_at"}).
                    AddRow("user-123", "test@example.com", "hashed_password", "Test User", domain.UserStatusActive, time.Now(), time.Now())
                
                mock.ExpectQuery(`SELECT (.+) FROM users WHERE email = \$1`).
                    WithArgs("test@example.com").
                    WillReturnRows(rows)
            },
            want: &domain.User{
                ID:     "user-123",
                Email:  "test@example.com",
                Name:   "Test User",
                Status: domain.UserStatusActive,
            },
            wantErr: false,
        },
        {
            name:  "user not found",
            email: "notfound@example.com",
            setup: func() {
                mock.ExpectQuery(`SELECT (.+) FROM users WHERE email = \$1`).
                    WithArgs("notfound@example.com").
                    WillReturnError(sql.ErrNoRows)
            },
            want:    nil,
            wantErr: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            tt.setup()
            
            user, err := repo.GetByEmail(context.Background(), tt.email)
            
            if tt.wantErr {
                require.Error(t, err)
                assert.Nil(t, user)
            } else {
                require.NoError(t, err)
                require.NotNil(t, user)
                assert.Equal(t, tt.want.ID, user.ID)
                assert.Equal(t, tt.want.Email, user.Email)
                assert.Equal(t, tt.want.Name, user.Name)
                assert.Equal(t, tt.want.Status, user.Status)
            }
            
            assert.NoError(t, mock.ExpectationsWereMet())
        })
    }
}
```

## Integration Testing

### Test Containers Setup

#### Database Integration Tests
```go
// internal/repository/integration_test.go
package repository

import (
    "context"
    "database/sql"
    "fmt"
    "testing"
    "time"
    
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
    "github.com/testcontainers/testcontainers-go/wait"
    _ "github.com/lib/pq"
    
    "todo-api/internal/domain"
    "todo-api/internal/repository/postgres"
)

type IntegrationTestSuite struct {
    container testcontainers.Container
    db        *sql.DB
    userRepo  domain.UserRepository
    todoRepo  domain.TodoRepository
}

func SetupIntegrationTest(t *testing.T) *IntegrationTestSuite {
    ctx := context.Background()
    
    // Start PostgreSQL container
    postgresContainer, err := postgres.RunContainer(ctx,
        testcontainers.WithImage("postgres:15-alpine"),
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("testuser"),
        postgres.WithPassword("testpass"),
        testcontainers.WithWaitStrategy(
            wait.ForLog("database system is ready to accept connections").
                WithOccurrence(2).
                WithStartupTimeout(5*time.Second)),
    )
    if err != nil {
        t.Fatalf("Failed to start container: %v", err)
    }
    
    // Get connection string
    connStr, err := postgresContainer.ConnectionString(ctx, "sslmode=disable")
    if err != nil {
        t.Fatalf("Failed to get connection string: %v", err)
    }
    
    // Connect to database
    db, err := sql.Open("postgres", connStr)
    if err != nil {
        t.Fatalf("Failed to connect to database: %v", err)
    }
    
    // Run migrations
    if err := runMigrations(db); err != nil {
        t.Fatalf("Failed to run migrations: %v", err)
    }
    
    suite := &IntegrationTestSuite{
        container: postgresContainer,
        db:        db,
        userRepo:  postgres.NewUserRepository(db),
        todoRepo:  postgres.NewTodoRepository(db),
    }
    
    // Cleanup
    t.Cleanup(func() {
        db.Close()
        postgresContainer.Terminate(ctx)
    })
    
    return suite
}

func TestUserRepository_Integration(t *testing.T) {
    suite := SetupIntegrationTest(t)
    ctx := context.Background()
    
    t.Run("Create and Get User", func(t *testing.T) {
        user := &domain.User{
            Email:    "integration@example.com",
            Password: "hashed_password",
            Name:     "Integration Test User",
            Status:   domain.UserStatusActive,
        }
        
        // Create user
        err := suite.userRepo.Create(ctx, user)
        require.NoError(t, err)
        assert.NotEmpty(t, user.ID)
        
        // Get user by email
        retrieved, err := suite.userRepo.GetByEmail(ctx, user.Email)
        require.NoError(t, err)
        assert.Equal(t, user.ID, retrieved.ID)
        assert.Equal(t, user.Email, retrieved.Email)
        assert.Equal(t, user.Name, retrieved.Name)
    })
    
    t.Run("User Todo Relationship", func(t *testing.T) {
        // Create user
        user := &domain.User{
            Email:    "todouser@example.com",
            Password: "hashed_password",
            Name:     "Todo User",
            Status:   domain.UserStatusActive,
        }
        err := suite.userRepo.Create(ctx, user)
        require.NoError(t, err)
        
        // Create todo for user
        todo := &domain.Todo{
            Title:       "Integration Test Todo",
            Description: "Test todo for integration testing",
            Priority:    domain.PriorityHigh,
            Status:      domain.StatusPending,
            UserID:      user.ID,
        }
        err = suite.todoRepo.Create(ctx, todo)
        require.NoError(t, err)
        
        // Get todos by user
        todos, err := suite.todoRepo.GetByUserID(ctx, user.ID)
        require.NoError(t, err)
        assert.Len(t, todos, 1)
        assert.Equal(t, todo.Title, todos[0].Title)
    })
}

func runMigrations(db *sql.DB) error {
    migrations := []string{
        `CREATE EXTENSION IF NOT EXISTS "uuid-ossp";`,
        `CREATE TABLE IF NOT EXISTS users (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            email VARCHAR(255) UNIQUE NOT NULL,
            password VARCHAR(255) NOT NULL,
            name VARCHAR(255) NOT NULL,
            status VARCHAR(50) NOT NULL DEFAULT 'active',
            created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
            updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
        );`,
        `CREATE TABLE IF NOT EXISTS todos (
            id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
            title VARCHAR(255) NOT NULL,
            description TEXT,
            priority VARCHAR(50) NOT NULL DEFAULT 'medium',
            status VARCHAR(50) NOT NULL DEFAULT 'pending',
            due_date TIMESTAMP WITH TIME ZONE,
            user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
            created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
            updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
        );`,
    }
    
    for _, migration := range migrations {
        if _, err := db.Exec(migration); err != nil {
            return fmt.Errorf("failed to execute migration: %w", err)
        }
    }
    
    return nil
}
```

### API Integration Tests

#### HTTP Handler Integration Tests
```go
// internal/handler/integration_test.go
package handler

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "todo-api/internal/domain"
    "todo-api/internal/testutil"
)

type APITestSuite struct {
    router   *gin.Engine
    userRepo domain.UserRepository
    todoRepo domain.TodoRepository
}

func SetupAPITest(t *testing.T) *APITestSuite {
    // Setup test database and repositories
    suite := SetupIntegrationTest(t)
    
    // Setup Gin router
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    // Setup handlers
    userHandler := NewUserHandler(suite.userRepo)
    todoHandler := NewTodoHandler(suite.todoRepo)
    
    // Setup routes
    api := router.Group("/api/v1")
    {
        users := api.Group("/users")
        {
            users.POST("/", userHandler.CreateUser)
            users.GET("/:id", userHandler.GetUser)
        }
        
        todos := api.Group("/todos")
        {
            todos.POST("/", todoHandler.CreateTodo)
            todos.GET("/", todoHandler.GetTodos)
            todos.GET("/:id", todoHandler.GetTodo)
            todos.PUT("/:id", todoHandler.UpdateTodo)
            todos.DELETE("/:id", todoHandler.DeleteTodo)
        }
    }
    
    return &APITestSuite{
        router:   router,
        userRepo: suite.userRepo,
        todoRepo: suite.todoRepo,
    }
}

func TestUserAPI_Integration(t *testing.T) {
    suite := SetupAPITest(t)
    
    t.Run("Create User", func(t *testing.T) {
        payload := map[string]interface{}{
            "email":    "api@example.com",
            "password": "password123",
            "name":     "API Test User",
        }
        
        body, _ := json.Marshal(payload)
        req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusCreated, w.Code)
        
        var response map[string]interface{}
        err := json.Unmarshal(w.Body.Bytes(), &response)
        require.NoError(t, err)
        
        assert.NotEmpty(t, response["id"])
        assert.Equal(t, payload["email"], response["email"])
        assert.Equal(t, payload["name"], response["name"])
    })
    
    t.Run("Create User with Invalid Data", func(t *testing.T) {
        payload := map[string]interface{}{
            "email":    "invalid-email",
            "password": "123", // Too short
            "name":     "",   // Empty
        }
        
        body, _ := json.Marshal(payload)
        req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusBadRequest, w.Code)
        
        var response map[string]interface{}
        err := json.Unmarshal(w.Body.Bytes(), &response)
        require.NoError(t, err)
        
        assert.Contains(t, response, "error")
    })
}

func TestTodoAPI_Integration(t *testing.T) {
    suite := SetupAPITest(t)
    
    // Create a user first
    user := &domain.User{
        Email:    "todoapi@example.com",
        Password: "hashed_password",
        Name:     "Todo API User",
        Status:   domain.UserStatusActive,
    }
    err := suite.userRepo.Create(context.Background(), user)
    require.NoError(t, err)
    
    t.Run("CRUD Operations", func(t *testing.T) {
        // Create Todo
        createPayload := map[string]interface{}{
            "title":       "API Test Todo",
            "description": "Test todo via API",
            "priority":    "high",
            "user_id":     user.ID,
        }
        
        body, _ := json.Marshal(createPayload)
        req := httptest.NewRequest(http.MethodPost, "/api/v1/todos", bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        
        w := httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusCreated, w.Code)
        
        var createResponse map[string]interface{}
        err := json.Unmarshal(w.Body.Bytes(), &createResponse)
        require.NoError(t, err)
        
        todoID := createResponse["id"].(string)
        assert.NotEmpty(t, todoID)
        
        // Get Todo
        req = httptest.NewRequest(http.MethodGet, "/api/v1/todos/"+todoID, nil)
        w = httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        var getResponse map[string]interface{}
        err = json.Unmarshal(w.Body.Bytes(), &getResponse)
        require.NoError(t, err)
        
        assert.Equal(t, todoID, getResponse["id"])
        assert.Equal(t, createPayload["title"], getResponse["title"])
        
        // Update Todo
        updatePayload := map[string]interface{}{
            "title":  "Updated API Test Todo",
            "status": "completed",
        }
        
        body, _ = json.Marshal(updatePayload)
        req = httptest.NewRequest(http.MethodPut, "/api/v1/todos/"+todoID, bytes.NewBuffer(body))
        req.Header.Set("Content-Type", "application/json")
        
        w = httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusOK, w.Code)
        
        // Delete Todo
        req = httptest.NewRequest(http.MethodDelete, "/api/v1/todos/"+todoID, nil)
        w = httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusNoContent, w.Code)
        
        // Verify deletion
        req = httptest.NewRequest(http.MethodGet, "/api/v1/todos/"+todoID, nil)
        w = httptest.NewRecorder()
        suite.router.ServeHTTP(w, req)
        
        assert.Equal(t, http.StatusNotFound, w.Code)
    })
}
```

## Performance Testing

### Load Testing with Go

#### Performance Test Framework
```go
// test/performance/load_test.go
package performance

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "net/http"
    "sync"
    "testing"
    "time"
    
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

type LoadTestConfig struct {
    BaseURL         string
    Concurrency     int
    RequestsPerUser int
    Duration        time.Duration
    RampUpTime      time.Duration
}

type LoadTestResult struct {
    TotalRequests    int
    SuccessfulReqs   int
    FailedReqs       int
    AverageLatency   time.Duration
    P95Latency       time.Duration
    P99Latency       time.Duration
    RequestsPerSec   float64
    Errors           map[string]int
}

type RequestResult struct {
    StatusCode int
    Latency    time.Duration
    Error      error
}

func RunLoadTest(t *testing.T, config LoadTestConfig, requestFunc func() *RequestResult) *LoadTestResult {
    results := make(chan *RequestResult, config.Concurrency*config.RequestsPerUser)
    var wg sync.WaitGroup
    
    startTime := time.Now()
    
    // Ramp up users gradually
    userInterval := config.RampUpTime / time.Duration(config.Concurrency)
    
    for i := 0; i < config.Concurrency; i++ {
        wg.Add(1)
        
        go func(userID int) {
            defer wg.Done()
            
            // Stagger user start times
            time.Sleep(time.Duration(userID) * userInterval)
            
            for j := 0; j < config.RequestsPerUser; j++ {
                result := requestFunc()
                results <- result
                
                // Small delay between requests from same user
                time.Sleep(100 * time.Millisecond)
            }
        }(i)
    }
    
    // Close results channel when all goroutines complete
    go func() {
        wg.Wait()
        close(results)
    }()
    
    // Collect results
    var allResults []*RequestResult
    errors := make(map[string]int)
    
    for result := range results {
        allResults = append(allResults, result)
        if result.Error != nil {
            errors[result.Error.Error()]++
        }
    }
    
    endTime := time.Now()
    duration := endTime.Sub(startTime)
    
    // Calculate metrics
    return calculateMetrics(allResults, duration, errors)
}

func calculateMetrics(results []*RequestResult, duration time.Duration, errors map[string]int) *LoadTestResult {
    totalReqs := len(results)
    successfulReqs := 0
    var latencies []time.Duration
    
    for _, result := range results {
        if result.Error == nil && result.StatusCode < 400 {
            successfulReqs++
        }
        latencies = append(latencies, result.Latency)
    }
    
    // Sort latencies for percentile calculation
    sort.Slice(latencies, func(i, j int) bool {
        return latencies[i] < latencies[j]
    })
    
    var avgLatency time.Duration
    if len(latencies) > 0 {
        var total time.Duration
        for _, lat := range latencies {
            total += lat
        }
        avgLatency = total / time.Duration(len(latencies))
    }
    
    p95Index := int(float64(len(latencies)) * 0.95)
    p99Index := int(float64(len(latencies)) * 0.99)
    
    var p95Latency, p99Latency time.Duration
    if len(latencies) > 0 {
        if p95Index >= len(latencies) {
            p95Index = len(latencies) - 1
        }
        if p99Index >= len(latencies) {
            p99Index = len(latencies) - 1
        }
        p95Latency = latencies[p95Index]
        p99Latency = latencies[p99Index]
    }
    
    requestsPerSec := float64(totalReqs) / duration.Seconds()
    
    return &LoadTestResult{
        TotalRequests:    totalReqs,
        SuccessfulReqs:   successfulReqs,
        FailedReqs:       totalReqs - successfulReqs,
        AverageLatency:   avgLatency,
        P95Latency:       p95Latency,
        P99Latency:       p99Latency,
        RequestsPerSec:   requestsPerSec,
        Errors:           errors,
    }
}

func TestUserAPI_LoadTest(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping load test in short mode")
    }
    
    config := LoadTestConfig{
        BaseURL:         "http://localhost:8080",
        Concurrency:     50,
        RequestsPerUser: 20,
        Duration:        2 * time.Minute,
        RampUpTime:      30 * time.Second,
    }
    
    requestFunc := func() *RequestResult {
        start := time.Now()
        
        payload := map[string]interface{}{
            "email":    fmt.Sprintf("load-test-%d@example.com", time.Now().UnixNano()),
            "password": "password123",
            "name":     "Load Test User",
        }
        
        body, _ := json.Marshal(payload)
        resp, err := http.Post(config.BaseURL+"/api/v1/users", "application/json", bytes.NewBuffer(body))
        
        latency := time.Since(start)
        
        result := &RequestResult{
            Latency: latency,
            Error:   err,
        }
        
        if resp != nil {
            result.StatusCode = resp.StatusCode
            resp.Body.Close()
        }
        
        return result
    }
    
    result := RunLoadTest(t, config, requestFunc)
    
    // Assert performance requirements
    assert.Greater(t, result.RequestsPerSec, 100.0, "Should handle at least 100 requests per second")
    assert.Less(t, result.AverageLatency, 500*time.Millisecond, "Average latency should be under 500ms")
    assert.Less(t, result.P95Latency, 1*time.Second, "95th percentile latency should be under 1s")
    assert.Less(t, result.P99Latency, 2*time.Second, "99th percentile latency should be under 2s")
    
    successRate := float64(result.SuccessfulReqs) / float64(result.TotalRequests)
    assert.Greater(t, successRate, 0.99, "Success rate should be above 99%")
    
    t.Logf("Load Test Results:")
    t.Logf("Total Requests: %d", result.TotalRequests)
    t.Logf("Successful: %d (%.2f%%)", result.SuccessfulReqs, successRate*100)
    t.Logf("Failed: %d", result.FailedReqs)
    t.Logf("Requests/sec: %.2f", result.RequestsPerSec)
    t.Logf("Average Latency: %v", result.AverageLatency)
    t.Logf("P95 Latency: %v", result.P95Latency)
    t.Logf("P99 Latency: %v", result.P99Latency)
    
    if len(result.Errors) > 0 {
        t.Logf("Errors:")
        for err, count := range result.Errors {
            t.Logf("  %s: %d", err, count)
        }
    }
}
```

## Mock Generation

### Mockgen Configuration

#### Generate Mocks Script
```bash
#!/bin/bash
# scripts/generate-mocks.sh

set -e

echo "Generating mocks..."

# Create mocks directory
mkdir -p internal/mocks

# Generate repository mocks
mockgen -source=internal/domain/user.go -destination=internal/mocks/user_repository.go -package=mocks
mockgen -source=internal/domain/todo.go -destination=internal/mocks/todo_repository.go -package=mocks

# Generate service mocks
mockgen -source=pkg/auth/jwt_service.go -destination=internal/mocks/jwt_service.go -package=mocks
mockgen -source=pkg/auth/password.go -destination=internal/mocks/password_service.go -package=mocks
mockgen -source=pkg/logger/interface.go -destination=internal/mocks/logger.go -package=mocks

echo "Mocks generated successfully!"
```

#### Makefile Integration
```makefile
# Makefile
.PHONY: test test-unit test-integration test-load generate-mocks

# Test commands
test: test-unit test-integration

test-unit:
	@echo "Running unit tests..."
	go test -v -race -coverprofile=coverage.out ./internal/...

test-integration:
	@echo "Running integration tests..."
	go test -v -tags=integration ./test/integration/...

test-load:
	@echo "Running load tests..."
	go test -v -tags=load ./test/performance/...

test-coverage:
	@echo "Generating test coverage report..."
	go tool cover -html=coverage.out -o coverage.html

generate-mocks:
	@echo "Generating mocks..."
	./scripts/generate-mocks.sh

# Test database setup
test-db-up:
	docker-compose -f docker-compose.test.yml up -d

test-db-down:
	docker-compose -f docker-compose.test.yml down

# Benchmark tests
bench:
	go test -bench=. -benchmem ./...
```

## CI/CD Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/test.yml
name: Test

on:
  push:
    branches: [ main, develop ]
  pull_request:
    branches: [ main ]

jobs:
  unit-tests:
    runs-on: ubuntu-latest
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.20'
    
    - name: Cache Go modules
      uses: actions/cache@v3
      with:
        path: ~/go/pkg/mod
        key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
        restore-keys: |
          ${{ runner.os }}-go-
    
    - name: Install dependencies
      run: go mod download
    
    - name: Generate mocks
      run: |
        go install github.com/golang/mock/mockgen@latest
        make generate-mocks
    
    - name: Run unit tests
      run: make test-unit
    
    - name: Upload coverage to Codecov
      uses: codecov/codecov-action@v3
      with:
        file: ./coverage.out
        flags: unittests
        name: codecov-umbrella

  integration-tests:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: testpass
          POSTGRES_USER: testuser
          POSTGRES_DB: testdb
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 5432:5432
      
      redis:
        image: redis:7-alpine
        options: >-
          --health-cmd "redis-cli ping"
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
        ports:
          - 6379:6379
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.20'
    
    - name: Install dependencies
      run: go mod download
    
    - name: Run integration tests
      run: make test-integration
      env:
        TEST_DATABASE_URL: postgres://testuser:testpass@localhost:5432/testdb?sslmode=disable
        TEST_REDIS_URL: redis://localhost:6379/1

  load-tests:
    runs-on: ubuntu-latest
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    
    steps:
    - uses: actions/checkout@v3
    
    - name: Set up Go
      uses: actions/setup-go@v4
      with:
        go-version: '1.20'
    
    - name: Install dependencies
      run: go mod download
    
    - name: Start test environment
      run: |
        docker-compose -f docker-compose.test.yml up -d
        sleep 30  # Wait for services to be ready
    
    - name: Run load tests
      run: make test-load
    
    - name: Stop test environment
      run: docker-compose -f docker-compose.test.yml down
```

## Implementation Timeline

### Phase 1: Unit Testing Framework (Week 1)
- [ ] Set up testing dependencies and configuration
- [ ] Implement domain layer unit tests
- [ ] Create mock generation setup
- [ ] Achieve 85% unit test coverage

### Phase 2: Integration Testing (Week 2)
- [ ] Set up test containers for database testing
- [ ] Implement repository integration tests
- [ ] Create API integration test suite
- [ ] Set up CI/CD pipeline for automated testing

### Phase 3: Performance Testing (Week 3)
- [ ] Implement load testing framework
- [ ] Create performance benchmarks
- [ ] Set up performance monitoring
- [ ] Define performance SLAs

### Phase 4: Test Optimization (Week 4)
- [ ] Optimize test execution time
- [ ] Implement parallel test execution
- [ ] Set up test result reporting
- [ ] Create test maintenance procedures

This comprehensive testing methodology ensures high code quality, reliability, and performance of the Go API backend through systematic unit testing, integration testing, and performance validation.