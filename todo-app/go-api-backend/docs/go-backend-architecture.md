# Go Backend Architecture Implementation

## Overview

This document provides a detailed implementation of the Go backend architecture following clean architecture principles, based on the existing Sphere E-learning platform patterns and the todo application requirements.

## Project Structure Implementation

### Complete Directory Structure

```
todo-api/
├── cmd/
│   └── api/
│       └── main.go                 # Application entry point
├── internal/                       # Private application code
│   ├── domain/                     # Domain entities and interfaces
│   │   ├── user.go
│   │   ├── todo.go
│   │   ├── auth.go
│   │   └── errors.go
│   ├── usecase/                    # Business logic layer
│   │   ├── user/
│   │   │   ├── usecase.go
│   │   │   └── usecase_test.go
│   │   ├── todo/
│   │   │   ├── usecase.go
│   │   │   └── usecase_test.go
│   │   └── auth/
│   │       ├── usecase.go
│   │       └── usecase_test.go
│   ├── repository/                 # Data access layer
│   │   ├── postgres/
│   │   │   ├── user.go
│   │   │   ├── todo.go
│   │   │   └── migrations/
│   │   ├── redis/
│   │   │   ├── session.go
│   │   │   └── cache.go
│   │   └── interfaces.go
│   ├── delivery/                   # Presentation layer
│   │   ├── http/
│   │   │   ├── handler/
│   │   │   │   ├── user.go
│   │   │   │   ├── todo.go
│   │   │   │   ├── auth.go
│   │   │   │   └── health.go
│   │   │   ├── middleware/
│   │   │   │   ├── auth.go
│   │   │   │   ├── cors.go
│   │   │   │   ├── logging.go
│   │   │   │   ├── ratelimit.go
│   │   │   │   └── recovery.go
│   │   │   ├── router/
│   │   │   │   └── router.go
│   │   │   └── dto/
│   │   │       ├── user.go
│   │   │       ├── todo.go
│   │   │       └── auth.go
│   │   └── grpc/                   # Future gRPC support
│   └── infrastructure/             # External concerns
│       ├── database/
│       │   ├── postgres.go
│       │   └── redis.go
│       ├── config/
│       │   └── config.go
│       ├── logger/
│       │   └── logger.go
│       └── validator/
│           └── validator.go
├── pkg/                           # Public packages
│   ├── jwt/
│   │   ├── jwt.go
│   │   └── jwt_test.go
│   ├── password/
│   │   ├── hash.go
│   │   └── hash_test.go
│   ├── response/
│   │   └── response.go
│   └── utils/
│       ├── uuid.go
│       └── time.go
├── migrations/
│   ├── 001_create_users_table.up.sql
│   ├── 001_create_users_table.down.sql
│   ├── 002_create_todos_table.up.sql
│   └── 002_create_todos_table.down.sql
├── docs/
│   ├── swagger.yaml
│   └── api.md
├── scripts/
│   ├── build.sh
│   ├── test.sh
│   ├── migrate.sh
│   └── docker-build.sh
├── deployments/
│   ├── docker/
│   │   ├── Dockerfile
│   │   └── docker-compose.yml
│   └── k8s/
│       ├── deployment.yaml
│       ├── service.yaml
│       └── configmap.yaml
├── tests/
│   ├── integration/
│   │   ├── user_test.go
│   │   └── todo_test.go
│   └── mocks/
│       ├── user_repository.go
│       └── todo_repository.go
├── go.mod
├── go.sum
├── Makefile
├── .env.example
├── .gitignore
└── README.md
```

## Domain Layer Implementation

### Domain Entities

#### User Entity (`internal/domain/user.go`)
```go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type User struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Email     string    `json:"email" db:"email"`
	Name      string    `json:"name" db:"name"`
	Password  string    `json:"-" db:"password_hash"`
	Roles     []string  `json:"roles" db:"roles"`
	Status    string    `json:"status" db:"status"`
	Profile   Profile   `json:"profile" db:"profile"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

type Profile struct {
	Avatar      string                 `json:"avatar,omitempty"`
	Bio         string                 `json:"bio,omitempty"`
	Preferences map[string]interface{} `json:"preferences,omitempty"`
}

type UserFilters struct {
	Email  string
	Status string
	Roles  []string
	Limit  int
	Offset int
}

// UserRepository defines the interface for user data access
type UserRepository interface {
	Create(user *User) error
	GetByID(id uuid.UUID) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id uuid.UUID) error
	List(filters UserFilters) ([]*User, *Pagination, error)
	ExistsByEmail(email string) (bool, error)
}

// UserUseCase defines the interface for user business logic
type UserUseCase interface {
	Register(req RegisterRequest) (*User, error)
	GetProfile(userID uuid.UUID) (*User, error)
	UpdateProfile(userID uuid.UUID, req UpdateProfileRequest) (*User, error)
	DeleteAccount(userID uuid.UUID) error
	ListUsers(filters UserFilters) ([]*User, *Pagination, error)
}
```

#### Todo Entity (`internal/domain/todo.go`)
```go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type Todo struct {
	ID          uuid.UUID  `json:"id" db:"id"`
	UserID      uuid.UUID  `json:"user_id" db:"user_id"`
	Title       string     `json:"title" db:"title"`
	Description string     `json:"description" db:"description"`
	Completed   bool       `json:"completed" db:"completed"`
	Priority    Priority   `json:"priority" db:"priority"`
	Category    string     `json:"category" db:"category"`
	DueDate     *time.Time `json:"due_date,omitempty" db:"due_date"`
	Tags        []string   `json:"tags" db:"tags"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at" db:"updated_at"`
	CompletedAt *time.Time `json:"completed_at,omitempty" db:"completed_at"`
}

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

type TodoFilters struct {
	UserID    uuid.UUID
	Completed *bool
	Priority  Priority
	Category  string
	Tags      []string
	DueBefore *time.Time
	DueAfter  *time.Time
	Limit     int
	Offset    int
	SortBy    string
	SortOrder string
}

type TodoStats struct {
	Total     int `json:"total"`
	Completed int `json:"completed"`
	Pending   int `json:"pending"`
	Overdue   int `json:"overdue"`
}

// TodoRepository defines the interface for todo data access
type TodoRepository interface {
	Create(todo *Todo) error
	GetByID(id uuid.UUID) (*Todo, error)
	GetByUserID(userID uuid.UUID, filters TodoFilters) ([]*Todo, *Pagination, error)
	Update(todo *Todo) error
	Delete(id uuid.UUID) error
	MarkCompleted(id uuid.UUID) error
	MarkIncomplete(id uuid.UUID) error
	GetStats(userID uuid.UUID) (*TodoStats, error)
	DeleteCompleted(userID uuid.UUID) error
}

// TodoUseCase defines the interface for todo business logic
type TodoUseCase interface {
	CreateTodo(userID uuid.UUID, req CreateTodoRequest) (*Todo, error)
	GetTodo(userID uuid.UUID, todoID uuid.UUID) (*Todo, error)
	ListTodos(userID uuid.UUID, filters TodoFilters) ([]*Todo, *Pagination, error)
	UpdateTodo(userID uuid.UUID, todoID uuid.UUID, req UpdateTodoRequest) (*Todo, error)
	DeleteTodo(userID uuid.UUID, todoID uuid.UUID) error
	ToggleTodo(userID uuid.UUID, todoID uuid.UUID) (*Todo, error)
	GetStats(userID uuid.UUID) (*TodoStats, error)
	ClearCompleted(userID uuid.UUID) error
}
```

#### Auth Domain (`internal/domain/auth.go`)
```go
package domain

import (
	"time"
	"github.com/google/uuid"
)

type AuthTokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type TokenClaims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Roles  []string  `json:"roles"`
	Exp    int64     `json:"exp"`
	Iat    int64     `json:"iat"`
}

type Session struct {
	ID           uuid.UUID `json:"id"`
	UserID       uuid.UUID `json:"user_id"`
	RefreshToken string    `json:"refresh_token"`
	UserAgent    string    `json:"user_agent"`
	IPAddress    string    `json:"ip_address"`
	ExpiresAt    time.Time `json:"expires_at"`
	CreatedAt    time.Time `json:"created_at"`
}

// AuthRepository defines the interface for authentication data access
type AuthRepository interface {
	StoreSession(session *Session) error
	GetSession(refreshToken string) (*Session, error)
	DeleteSession(refreshToken string) error
	DeleteUserSessions(userID uuid.UUID) error
	CleanExpiredSessions() error
}

// AuthUseCase defines the interface for authentication business logic
type AuthUseCase interface {
	Login(req LoginRequest) (*AuthTokens, error)
	Logout(refreshToken string) error
	RefreshToken(refreshToken string) (*AuthTokens, error)
	ValidateToken(token string) (*TokenClaims, error)
	RevokeAllSessions(userID uuid.UUID) error
}
```

#### Common Types (`internal/domain/errors.go`)
```go
package domain

import "errors"

// Domain errors
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrForbidden          = errors.New("forbidden")
	ErrTodoNotFound       = errors.New("todo not found")
	ErrInvalidInput       = errors.New("invalid input")
	ErrInternalServer     = errors.New("internal server error")
)

type Pagination struct {
	Page       int  `json:"page"`
	Limit      int  `json:"limit"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// Request/Response DTOs
type RegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Name     string `json:"name" validate:"required,min=2,max=100"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateProfileRequest struct {
	Name    string                 `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Profile map[string]interface{} `json:"profile,omitempty"`
}

type CreateTodoRequest struct {
	Title       string     `json:"title" validate:"required,min=1,max=200"`
	Description string     `json:"description,omitempty" validate:"max=1000"`
	Priority    Priority   `json:"priority,omitempty" validate:"omitempty,oneof=low medium high urgent"`
	Category    string     `json:"category,omitempty" validate:"max=50"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
}

type UpdateTodoRequest struct {
	Title       *string    `json:"title,omitempty" validate:"omitempty,min=1,max=200"`
	Description *string    `json:"description,omitempty" validate:"omitempty,max=1000"`
	Completed   *bool      `json:"completed,omitempty"`
	Priority    *Priority  `json:"priority,omitempty" validate:"omitempty,oneof=low medium high urgent"`
	Category    *string    `json:"category,omitempty" validate:"omitempty,max=50"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
}
```

## Use Case Layer Implementation

### User Use Case (`internal/usecase/user/usecase.go`)
```go
package user

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"todo-api/internal/domain"
	"todo-api/pkg/password"
)

type useCase struct {
	userRepo domain.UserRepository
	logger   Logger
}

type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
}

func NewUserUseCase(userRepo domain.UserRepository, logger Logger) domain.UserUseCase {
	return &useCase{
		userRepo: userRepo,
		logger:   logger,
	}
}

func (uc *useCase) Register(req domain.RegisterRequest) (*domain.User, error) {
	// Check if user already exists
	exists, err := uc.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		uc.logger.Error("failed to check user existence", "email", req.Email, "error", err)
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}

	if exists {
		return nil, domain.ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := password.Hash(req.Password)
	if err != nil {
		uc.logger.Error("failed to hash password", "error", err)
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &domain.User{
		ID:       uuid.New(),
		Email:    req.Email,
		Name:     req.Name,
		Password: hashedPassword,
		Roles:    []string{"user"},
		Status:   "active",
		Profile:  domain.Profile{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = uc.userRepo.Create(user)
	if err != nil {
		uc.logger.Error("failed to create user", "email", req.Email, "error", err)
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	uc.logger.Info("user registered successfully", "user_id", user.ID, "email", user.Email)
	return user, nil
}

func (uc *useCase) GetProfile(userID uuid.UUID) (*domain.User, error) {
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		uc.logger.Error("failed to get user profile", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to get user profile: %w", err)
	}

	return user, nil
}

func (uc *useCase) UpdateProfile(userID uuid.UUID, req domain.UpdateProfileRequest) (*domain.User, error) {
	user, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	// Update fields
	if req.Name != "" {
		user.Name = req.Name
	}

	if req.Profile != nil {
		// Merge profile data
		for key, value := range req.Profile {
			if user.Profile.Preferences == nil {
				user.Profile.Preferences = make(map[string]interface{})
			}
			user.Profile.Preferences[key] = value
		}
	}

	user.UpdatedAt = time.Now()

	err = uc.userRepo.Update(user)
	if err != nil {
		uc.logger.Error("failed to update user profile", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to update user profile: %w", err)
	}

	uc.logger.Info("user profile updated successfully", "user_id", userID)
	return user, nil
}

func (uc *useCase) DeleteAccount(userID uuid.UUID) error {
	err := uc.userRepo.Delete(userID)
	if err != nil {
		uc.logger.Error("failed to delete user account", "user_id", userID, "error", err)
		return fmt.Errorf("failed to delete user account: %w", err)
	}

	uc.logger.Info("user account deleted successfully", "user_id", userID)
	return nil
}

func (uc *useCase) ListUsers(filters domain.UserFilters) ([]*domain.User, *domain.Pagination, error) {
	users, pagination, err := uc.userRepo.List(filters)
	if err != nil {
		uc.logger.Error("failed to list users", "error", err)
		return nil, nil, fmt.Errorf("failed to list users: %w", err)
	}

	return users, pagination, nil
}
```

### Todo Use Case (`internal/usecase/todo/usecase.go`)
```go
package todo

import (
	"fmt"
	"time"

	"github.com/google/uuid"

	"todo-api/internal/domain"
)

type useCase struct {
	todoRepo domain.TodoRepository
	userRepo domain.UserRepository
	logger   Logger
}

type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
}

func NewTodoUseCase(todoRepo domain.TodoRepository, userRepo domain.UserRepository, logger Logger) domain.TodoUseCase {
	return &useCase{
		todoRepo: todoRepo,
		userRepo: userRepo,
		logger:   logger,
	}
}

func (uc *useCase) CreateTodo(userID uuid.UUID, req domain.CreateTodoRequest) (*domain.Todo, error) {
	// Verify user exists
	_, err := uc.userRepo.GetByID(userID)
	if err != nil {
		return nil, domain.ErrUserNotFound
	}

	// Set default priority if not provided
	priority := req.Priority
	if priority == "" {
		priority = domain.PriorityMedium
	}

	todo := &domain.Todo{
		ID:          uuid.New(),
		UserID:      userID,
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
		Priority:    priority,
		Category:    req.Category,
		DueDate:     req.DueDate,
		Tags:        req.Tags,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = uc.todoRepo.Create(todo)
	if err != nil {
		uc.logger.Error("failed to create todo", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}

	uc.logger.Info("todo created successfully", "todo_id", todo.ID, "user_id", userID)
	return todo, nil
}

func (uc *useCase) GetTodo(userID uuid.UUID, todoID uuid.UUID) (*domain.Todo, error) {
	todo, err := uc.todoRepo.GetByID(todoID)
	if err != nil {
		return nil, domain.ErrTodoNotFound
	}

	// Check ownership
	if todo.UserID != userID {
		return nil, domain.ErrForbidden
	}

	return todo, nil
}

func (uc *useCase) ListTodos(userID uuid.UUID, filters domain.TodoFilters) ([]*domain.Todo, *domain.Pagination, error) {
	filters.UserID = userID

	todos, pagination, err := uc.todoRepo.GetByUserID(userID, filters)
	if err != nil {
		uc.logger.Error("failed to list todos", "user_id", userID, "error", err)
		return nil, nil, fmt.Errorf("failed to list todos: %w", err)
	}

	return todos, pagination, nil
}

func (uc *useCase) UpdateTodo(userID uuid.UUID, todoID uuid.UUID, req domain.UpdateTodoRequest) (*domain.Todo, error) {
	todo, err := uc.GetTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Title != nil {
		todo.Title = *req.Title
	}
	if req.Description != nil {
		todo.Description = *req.Description
	}
	if req.Completed != nil {
		todo.Completed = *req.Completed
		if *req.Completed {
			now := time.Now()
			todo.CompletedAt = &now
		} else {
			todo.CompletedAt = nil
		}
	}
	if req.Priority != nil {
		todo.Priority = *req.Priority
	}
	if req.Category != nil {
		todo.Category = *req.Category
	}
	if req.DueDate != nil {
		todo.DueDate = req.DueDate
	}
	if req.Tags != nil {
		todo.Tags = req.Tags
	}

	todo.UpdatedAt = time.Now()

	err = uc.todoRepo.Update(todo)
	if err != nil {
		uc.logger.Error("failed to update todo", "todo_id", todoID, "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}

	uc.logger.Info("todo updated successfully", "todo_id", todoID, "user_id", userID)
	return todo, nil
}

func (uc *useCase) DeleteTodo(userID uuid.UUID, todoID uuid.UUID) error {
	// Verify ownership
	_, err := uc.GetTodo(userID, todoID)
	if err != nil {
		return err
	}

	err = uc.todoRepo.Delete(todoID)
	if err != nil {
		uc.logger.Error("failed to delete todo", "todo_id", todoID, "user_id", userID, "error", err)
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	uc.logger.Info("todo deleted successfully", "todo_id", todoID, "user_id", userID)
	return nil
}

func (uc *useCase) ToggleTodo(userID uuid.UUID, todoID uuid.UUID) (*domain.Todo, error) {
	todo, err := uc.GetTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	todo.Completed = !todo.Completed
	todo.UpdatedAt = time.Now()

	if todo.Completed {
		now := time.Now()
		todo.CompletedAt = &now
	} else {
		todo.CompletedAt = nil
	}

	err = uc.todoRepo.Update(todo)
	if err != nil {
		uc.logger.Error("failed to toggle todo", "todo_id", todoID, "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to toggle todo: %w", err)
	}

	uc.logger.Info("todo toggled successfully", "todo_id", todoID, "user_id", userID, "completed", todo.Completed)
	return todo, nil
}

func (uc *useCase) GetStats(userID uuid.UUID) (*domain.TodoStats, error) {
	stats, err := uc.todoRepo.GetStats(userID)
	if err != nil {
		uc.logger.Error("failed to get todo stats", "user_id", userID, "error", err)
		return nil, fmt.Errorf("failed to get todo stats: %w", err)
	}

	return stats, nil
}

func (uc *useCase) ClearCompleted(userID uuid.UUID) error {
	err := uc.todoRepo.DeleteCompleted(userID)
	if err != nil {
		uc.logger.Error("failed to clear completed todos", "user_id", userID, "error", err)
		return fmt.Errorf("failed to clear completed todos: %w", err)
	}

	uc.logger.Info("completed todos cleared successfully", "user_id", userID)
	return nil
}
```

## Repository Layer Implementation

### Repository Interfaces (`internal/repository/interfaces.go`)
```go
package repository

import "todo-api/internal/domain"

// Repositories aggregates all repository interfaces
type Repositories struct {
	User domain.UserRepository
	Todo domain.TodoRepository
	Auth domain.AuthRepository
}
```

### PostgreSQL User Repository (`internal/repository/postgres/user.go`)
```go
package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"todo-api/internal/domain"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(user *domain.User) error {
	query := `
		INSERT INTO users (id, email, name, password_hash, roles, status, profile, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.Exec(query,
		user.ID, user.Email, user.Name, user.Password,
		pq.Array(user.Roles), user.Status, user.Profile,
		user.CreatedAt, user.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return domain.ErrUserAlreadyExists
			}
		}
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *userRepository) GetByID(id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, email, name, password_hash, roles, status, profile, created_at, updated_at
		FROM users
		WHERE id = $1 AND deleted_at IS NULL
	`

	var user domain.User
	err := r.db.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Name, &user.Password,
		pq.Array(&user.Roles), &user.Status, &user.Profile,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}

	return &user, nil
}

func (r *userRepository) GetByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, name, password_hash, roles, status, profile, created_at, updated_at
		FROM users
		WHERE email = $1 AND deleted_at IS NULL
	`

	var user domain.User
	err := r.db.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Name, &user.Password,
		pq.Array(&user.Roles), &user.Status, &user.Profile,
		&user.CreatedAt, &user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

func (r *userRepository) Update(user *domain.User) error {
	query := `
		UPDATE users
		SET name = $2, roles = $3, status = $4, profile = $5, updated_at = $6
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query,
		user.ID, user.Name, pq.Array(user.Roles),
		user.Status, user.Profile, user.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

func (r *userRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE users
		SET deleted_at = $2
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrUserNotFound
	}

	return nil
}

func (r *userRepository) List(filters domain.UserFilters) ([]*domain.User, *domain.Pagination, error) {
	// Implementation for listing users with filters and pagination
	// This would include building dynamic WHERE clauses based on filters
	// and calculating pagination metadata
	return nil, nil, nil // Placeholder
}

func (r *userRepository) ExistsByEmail(email string) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1 AND deleted_at IS NULL)`

	var exists bool
	err := r.db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}

	return exists, nil
}
```

## Application Entry Point

### Main Application (`cmd/api/main.go`)
```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"todo-api/internal/delivery/http/handler"
	"todo-api/internal/delivery/http/middleware"
	"todo-api/internal/delivery/http/router"
	"todo-api/internal/infrastructure/config"
	"todo-api/internal/infrastructure/database"
	"todo-api/internal/infrastructure/logger"
	"todo-api/internal/repository"
	"todo-api/internal/repository/postgres"
	"todo-api/internal/repository/redis"
	"todo-api/internal/usecase/auth"
	"todo-api/internal/usecase/todo"
	"todo-api/internal/usecase/user"
	"todo-api/pkg/jwt"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger := logger.New(cfg.Logger.Level, cfg.Logger.Format)

	// Initialize databases
	postgresDB, err := database.NewPostgresDB(cfg.Database.Postgres)
	if err != nil {
		logger.Error("Failed to connect to PostgreSQL", "error", err)
		os.Exit(1)
	}
	defer postgresDB.Close()

	redisClient, err := database.NewRedisClient(cfg.Database.Redis)
	if err != nil {
		logger.Error("Failed to connect to Redis", "error", err)
		os.Exit(1)
	}
	defer redisClient.Close()

	// Initialize repositories
	repos := &repository.Repositories{
		User: postgres.NewUserRepository(postgresDB),
		Todo: postgres.NewTodoRepository(postgresDB),
		Auth: redis.NewAuthRepository(redisClient),
	}

	// Initialize JWT service
	jwtService := jwt.NewJWTService(cfg.JWT.SecretKey, cfg.JWT.Issuer, cfg.JWT.Expiration)

	// Initialize use cases
	userUC := user.NewUserUseCase(repos.User, logger)
	todoUC := todo.NewTodoUseCase(repos.Todo, repos.User, logger)
	authUC := auth.NewAuthUseCase(repos.User, repos.Auth, jwtService, logger)

	// Initialize handlers
	handlers := &handler.Handlers{
		User:   handler.NewUserHandler(userUC, logger),
		Todo:   handler.NewTodoHandler(todoUC, logger),
		Auth:   handler.NewAuthHandler(authUC, logger),
		Health: handler.NewHealthHandler(),
	}

	// Initialize middleware
	middlewares := &middleware.Middlewares{
		Auth:      middleware.NewAuthMiddleware(jwtService, logger),
		CORS:      middleware.NewCORSMiddleware(cfg.CORS),
		Logging:   middleware.NewLoggingMiddleware(logger),
		RateLimit: middleware.NewRateLimitMiddleware(cfg.RateLimit),
		Recovery:  middleware.NewRecoveryMiddleware(logger),
	}

	// Setup router
	gin.SetMode(cfg.Server.Mode)
	r := router.SetupRouter(handlers, middlewares)

	// Start server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Server.Port),
		Handler:      r,
		ReadTimeout:  time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:  time.Duration(cfg.Server.IdleTimeout) * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Starting server", "port", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Failed to start server", "error", err)
			os.Exit(1)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", "error", err)
		os.Exit(1)
	}

	logger.Info("Server exited")
}
```

## Configuration Management

### Configuration Structure (`internal/infrastructure/config/config.go`)
```go
package config

import (
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	JWT       JWTConfig       `mapstructure:"jwt"`
	Logger    LoggerConfig    `mapstructure:"logger"`
	CORS      CORSConfig      `mapstructure:"cors"`
	RateLimit RateLimitConfig `mapstructure:"rate_limit"`
}

type ServerConfig struct {
	Port         int    `mapstructure:"port"`
	Mode         string `mapstructure:"mode"`
	ReadTimeout  int    `mapstructure:"read_timeout"`
	WriteTimeout int    `mapstructure:"write_timeout"`
	IdleTimeout  int    `mapstructure:"idle_timeout"`
}

type DatabaseConfig struct {
	Postgres PostgresConfig `mapstructure:"postgres"`
	Redis    RedisConfig    `mapstructure:"redis"`
}

type PostgresConfig struct {
	Host            string `mapstructure:"host"`
	Port            int    `mapstructure:"port"`
	Database        string `mapstructure:"database"`
	Username        string `mapstructure:"username"`
	Password        string `mapstructure:"password"`
	SSLMode         string `mapstructure:"ssl_mode"`
	MaxOpenConns    int    `mapstructure:"max_open_conns"`
	MaxIdleConns    int    `mapstructure:"max_idle_conns"`
	ConnMaxLifetime int    `mapstructure:"conn_max_lifetime"`
}

type RedisConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Password     string `mapstructure:"password"`
	Database     int    `mapstructure:"database"`
	PoolSize     int    `mapstructure:"pool_size"`
	MinIdleConns int    `mapstructure:"min_idle_conns"`
}

type JWTConfig struct {
	SecretKey  string        `mapstructure:"secret_key"`
	Issuer     string        `mapstructure:"issuer"`
	Expiration time.Duration `mapstructure:"expiration"`
}

type LoggerConfig struct {
	Level  string `mapstructure:"level"`
	Format string `mapstructure:"format"`
}

type CORSConfig struct {
	AllowedOrigins []string `mapstructure:"allowed_origins"`
	AllowedMethods []string `mapstructure:"allowed_methods"`
	AllowedHeaders []string `mapstructure:"allowed_headers"`
}

type RateLimitConfig struct {
	Enabled bool `mapstructure:"enabled"`
	RPS     int  `mapstructure:"rps"`
	Burst   int  `mapstructure:"burst"`
}

func Load() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./config")

	// Set defaults
	setDefaults()

	// Read environment variables
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, err
		}
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, err
	}

	return &config, nil
}

func setDefaults() {
	// Server defaults
	viper.SetDefault("server.port", 8080)
	viper.SetDefault("server.mode", "debug")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("server.idle_timeout", 120)

	// Database defaults
	viper.SetDefault("database.postgres.host", "localhost")
	viper.SetDefault("database.postgres.port", 5432)
	viper.SetDefault("database.postgres.ssl_mode", "disable")
	viper.SetDefault("database.postgres.max_open_conns", 25)
	viper.SetDefault("database.postgres.max_idle_conns", 5)
	viper.SetDefault("database.postgres.conn_max_lifetime", 300)

	viper.SetDefault("database.redis.host", "localhost")
	viper.SetDefault("database.redis.port", 6379)
	viper.SetDefault("database.redis.database", 0)
	viper.SetDefault("database.redis.pool_size", 10)
	viper.SetDefault("database.redis.min_idle_conns", 2)

	// JWT defaults
	viper.SetDefault("jwt.issuer", "todo-api")
	viper.SetDefault("jwt.expiration", "24h")

	// Logger defaults
	viper.SetDefault("logger.level", "info")
	viper.SetDefault("logger.format", "json")

	// CORS defaults
	viper.SetDefault("cors.allowed_origins", []string{"*"})
	viper.SetDefault("cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"})
	viper.SetDefault("cors.allowed_headers", []string{"*"})

	// Rate limit defaults
	viper.SetDefault("rate_limit.enabled", true)
	viper.SetDefault("rate_limit.rps", 100)
	viper.SetDefault("rate_limit.burst", 200)
}
```

## Dependency Management

### Go Module Definition (`go.mod`)
```go
module todo-api

go 1.21

require (
	github.com/gin-gonic/gin v1.9.1
	github.com/golang-jwt/jwt/v5 v5.0.0
	github.com/google/uuid v1.3.1
	github.com/lib/pq v1.10.9
	github.com/redis/go-redis/v9 v9.2.1
	github.com/spf13/viper v1.16.0
	github.com/sirupsen/logrus v1.9.3
	github.com/stretchr/testify v1.8.4
	github.com/go-playground/validator/v10 v10.15.5
	golang.org/x/crypto v0.13.0
	github.com/golang-migrate/migrate/v4 v4.16.2
	github.com/swaggo/gin-swagger v1.6.0
	github.com/swaggo/files v1.0.1
	github.com/swaggo/swag v1.16.2
)

require (
	// Indirect dependencies will be listed here
)
```

## Build Automation

### Makefile
```makefile
.PHONY: build test clean run migrate-up migrate-down docker-build docker-run

# Variables
APP_NAME=todo-api
DOCKER_IMAGE=todo-api:latest
MIGRATION_PATH=migrations
DATABASE_URL=postgres://username:password@localhost:5432/todoapp?sslmode=disable

# Build the application
build:
	@echo "Building $(APP_NAME)..."
	go build -o bin/$(APP_NAME) cmd/api/main.go

# Run tests
test:
	@echo "Running tests..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Run tests with coverage
test-coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf bin/
	rm -f coverage.out coverage.html

# Run the application
run:
	@echo "Running $(APP_NAME)..."
	go run cmd/api/main.go

# Run with hot reload (requires air)
dev:
	@echo "Running $(APP_NAME) with hot reload..."
	air

# Database migrations
migrate-up:
	@echo "Running database migrations..."
	migrate -path $(MIGRATION_PATH) -database "$(DATABASE_URL)" up

migrate-down:
	@echo "Rolling back database migrations..."
	migrate -path $(MIGRATION_PATH) -database "$(DATABASE_URL)" down

migrate-create:
	@echo "Creating new migration: $(name)"
	migrate create -ext sql -dir $(MIGRATION_PATH) $(name)

# Docker commands
docker-build:
	@echo "Building Docker image..."
	docker build -t $(DOCKER_IMAGE) .

docker-run:
	@echo "Running Docker container..."
	docker run -p 8080:8080 --env-file .env $(DOCKER_IMAGE)

# Development environment
dev-up:
	@echo "Starting development environment..."
	docker-compose up -d postgres redis

# Linting
lint:
	@echo "Running linter..."
	golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	goimports -w .

# Generate mocks
generate-mocks:
	@echo "Generating mocks..."
	mockgen -source=internal/domain/user.go -destination=tests/mocks/user_repository.go
	mockgen -source=internal/domain/todo.go -destination=tests/mocks/todo_repository.go
	mockgen -source=internal/domain/auth.go -destination=tests/mocks/auth_repository.go

# Generate swagger docs
swagger:
	@echo "Generating Swagger documentation..."
	swag init -g cmd/api/main.go -o docs/

# Install development tools
install-tools:
	@echo "Installing development tools..."
	go install github.com/cosmtrek/air@latest
	go install github.com/golang/mock/mockgen@latest
	go install github.com/swaggo/swag/cmd/swag@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest

# Help
help:
	@echo "Available commands:"
	@echo "  build          - Build the application"
	@echo "  test           - Run tests"
	@echo "  test-coverage  - Run tests with coverage"
	@echo "  clean          - Clean build artifacts"
	@echo "  run            - Run the application"
	@echo "  dev            - Run with hot reload"
	@echo "  migrate-up     - Run database migrations"
	@echo "  migrate-down   - Rollback database migrations"
	@echo "  migrate-create - Create new migration"
	@echo "  docker-build   - Build Docker image"
	@echo "  docker-run     - Run Docker container"
	@echo "  dev-up         - Start development environment"
	@echo "  lint           - Run linter"
	@echo "  fmt            - Format code"
	@echo "  generate-mocks - Generate test mocks"
	@echo "  swagger        - Generate Swagger docs"
	@echo "  install-tools  - Install development tools"
```

## Summary

This Go backend architecture implementation provides:

1. **Clean Architecture**: Clear separation of concerns with domain, use case, repository, and delivery layers
2. **Dependency Injection**: Proper dependency management and inversion of control
3. **Interface-Driven Design**: All major components are defined by interfaces for testability
4. **Configuration Management**: Centralized configuration with environment variable support
5. **Error Handling**: Structured error types and consistent error handling patterns
6. **Logging**: Structured logging with configurable levels and formats
7. **Database Integration**: Support for PostgreSQL and Redis with connection pooling
8. **Testing Support**: Comprehensive testing structure with mocks and integration tests
9. **Build Automation**: Complete Makefile with all necessary development commands
10. **Documentation**: Swagger integration for API documentation

The architecture follows Go best practices and provides a solid foundation for building a scalable, maintainable todo API that integrates seamlessly with the existing Sphere E-learning platform technology stack.