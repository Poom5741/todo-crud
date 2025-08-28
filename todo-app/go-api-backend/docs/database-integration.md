# Database Integration Implementation

## Overview

This document provides a comprehensive implementation guide for integrating PostgreSQL, MongoDB, and Redis databases with the Go backend, following the existing Sphere E-learning platform database schema and patterns.

## Database Architecture

### Polyglot Persistence Strategy

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │     MongoDB     │    │      Redis      │
│                 │    │                 │    │                 │
│ • User Data     │    │ • File Metadata │    │ • Sessions      │
│ • Todo Items    │    │ • Logs          │    │ • Cache         │
│ • Relationships │    │ • Analytics     │    │ • Rate Limiting │
│ • Transactions  │    │ • Documents     │    │ • Pub/Sub       │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## PostgreSQL Integration

### Database Schema Implementation

#### Migration Files

**001_create_users_table.up.sql**
```sql
-- Create custom types
CREATE TYPE user_status AS ENUM ('active', 'inactive', 'suspended', 'pending_verification');
CREATE TYPE user_role AS ENUM ('admin', 'user', 'moderator');

-- Create users table
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    name VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    roles user_role[] DEFAULT ARRAY['user'],
    status user_status DEFAULT 'pending_verification',
    profile JSONB DEFAULT '{}',
    email_verified BOOLEAN DEFAULT FALSE,
    email_verified_at TIMESTAMP WITH TIME ZONE,
    last_login_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Create indexes
CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_status ON users(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_roles ON users USING GIN(roles) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_created_at ON users(created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_deleted_at ON users(deleted_at);

-- Create trigger for updated_at
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
```

**001_create_users_table.down.sql**
```sql
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
DROP FUNCTION IF EXISTS update_updated_at_column();
DROP TABLE IF EXISTS users;
DROP TYPE IF EXISTS user_role;
DROP TYPE IF EXISTS user_status;
```

**002_create_todos_table.up.sql**
```sql
-- Create custom types
CREATE TYPE todo_priority AS ENUM ('low', 'medium', 'high', 'urgent');
CREATE TYPE todo_status AS ENUM ('pending', 'in_progress', 'completed', 'cancelled');

-- Create todos table
CREATE TABLE todos (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(500) NOT NULL,
    description TEXT,
    completed BOOLEAN DEFAULT FALSE,
    priority todo_priority DEFAULT 'medium',
    status todo_status DEFAULT 'pending',
    category VARCHAR(100),
    tags TEXT[] DEFAULT ARRAY[]::TEXT[],
    due_date TIMESTAMP WITH TIME ZONE,
    reminder_at TIMESTAMP WITH TIME ZONE,
    metadata JSONB DEFAULT '{}',
    position INTEGER DEFAULT 0,
    parent_id UUID REFERENCES todos(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE
);

-- Create indexes
CREATE INDEX idx_todos_user_id ON todos(user_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_completed ON todos(completed) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_priority ON todos(priority) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_status ON todos(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_category ON todos(category) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_due_date ON todos(due_date) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_tags ON todos USING GIN(tags) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_created_at ON todos(created_at) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_parent_id ON todos(parent_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_todos_position ON todos(position) WHERE deleted_at IS NULL;

-- Create trigger for updated_at
CREATE TRIGGER update_todos_updated_at
    BEFORE UPDATE ON todos
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Create trigger for completed_at
CREATE OR REPLACE FUNCTION update_completed_at_column()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.completed = TRUE AND OLD.completed = FALSE THEN
        NEW.completed_at = NOW();
    ELSIF NEW.completed = FALSE AND OLD.completed = TRUE THEN
        NEW.completed_at = NULL;
    END IF;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_todos_completed_at
    BEFORE UPDATE ON todos
    FOR EACH ROW
    EXECUTE FUNCTION update_completed_at_column();
```

**002_create_todos_table.down.sql**
```sql
DROP TRIGGER IF EXISTS update_todos_completed_at ON todos;
DROP TRIGGER IF EXISTS update_todos_updated_at ON todos;
DROP FUNCTION IF EXISTS update_completed_at_column();
DROP TABLE IF EXISTS todos;
DROP TYPE IF EXISTS todo_status;
DROP TYPE IF EXISTS todo_priority;
```

**003_create_sessions_table.up.sql**
```sql
-- Create sessions table for authentication
CREATE TABLE sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    refresh_token VARCHAR(255) UNIQUE NOT NULL,
    user_agent TEXT,
    ip_address INET,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_used_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes
CREATE INDEX idx_sessions_user_id ON sessions(user_id);
CREATE INDEX idx_sessions_refresh_token ON sessions(refresh_token);
CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);
CREATE INDEX idx_sessions_created_at ON sessions(created_at);

-- Create trigger for last_used_at
CREATE OR REPLACE FUNCTION update_last_used_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.last_used_at = NOW();
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_sessions_last_used_at
    BEFORE UPDATE ON sessions
    FOR EACH ROW
    EXECUTE FUNCTION update_last_used_at_column();
```

**003_create_sessions_table.down.sql**
```sql
DROP TRIGGER IF EXISTS update_sessions_last_used_at ON sessions;
DROP FUNCTION IF EXISTS update_last_used_at_column();
DROP TABLE IF EXISTS sessions;
```

### PostgreSQL Connection Implementation

**internal/infrastructure/database/postgres.go**
```go
package database

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"todo-api/internal/infrastructure/config"
)

type PostgresDB struct {
	*sql.DB
}

func NewPostgresDB(cfg config.PostgresConfig) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database, cfg.SSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

func RunMigrations(db *sql.DB, migrationsPath string) error {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return fmt.Errorf("failed to create migration driver: %w", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		fmt.Sprintf("file://%s", migrationsPath),
		"postgres",
		driver,
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func GetDatabaseStats(db *sql.DB) sql.DBStats {
	return db.Stats()
}
```

### Advanced PostgreSQL Repository Implementation

**internal/repository/postgres/todo.go**
```go
package postgres

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"

	"todo-api/internal/domain"
)

type todoRepository struct {
	db *sql.DB
}

func NewTodoRepository(db *sql.DB) domain.TodoRepository {
	return &todoRepository{db: db}
}

func (r *todoRepository) Create(todo *domain.Todo) error {
	query := `
		INSERT INTO todos (
			id, user_id, title, description, completed, priority, status,
			category, tags, due_date, reminder_at, metadata, position,
			parent_id, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
		)
	`

	_, err := r.db.Exec(query,
		todo.ID, todo.UserID, todo.Title, todo.Description,
		todo.Completed, todo.Priority, "pending", todo.Category,
		pq.Array(todo.Tags), todo.DueDate, nil, "{}",
		0, nil, todo.CreatedAt, todo.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}

	return nil
}

func (r *todoRepository) GetByID(id uuid.UUID) (*domain.Todo, error) {
	query := `
		SELECT 
			id, user_id, title, description, completed, priority,
			category, tags, due_date, created_at, updated_at, completed_at
		FROM todos
		WHERE id = $1 AND deleted_at IS NULL
	`

	var todo domain.Todo
	err := r.db.QueryRow(query, id).Scan(
		&todo.ID, &todo.UserID, &todo.Title, &todo.Description,
		&todo.Completed, &todo.Priority, &todo.Category,
		pq.Array(&todo.Tags), &todo.DueDate,
		&todo.CreatedAt, &todo.UpdatedAt, &todo.CompletedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, domain.ErrTodoNotFound
		}
		return nil, fmt.Errorf("failed to get todo by ID: %w", err)
	}

	return &todo, nil
}

func (r *todoRepository) GetByUserID(userID uuid.UUID, filters domain.TodoFilters) ([]*domain.Todo, *domain.Pagination, error) {
	// Build dynamic query with filters
	queryBuilder := &strings.Builder{}
	args := []interface{}{userID}
	argIndex := 2

	queryBuilder.WriteString(`
		SELECT 
			id, user_id, title, description, completed, priority,
			category, tags, due_date, created_at, updated_at, completed_at
		FROM todos
		WHERE user_id = $1 AND deleted_at IS NULL
	`)

	// Apply filters
	if filters.Completed != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND completed = $%d", argIndex))
		args = append(args, *filters.Completed)
		argIndex++
	}

	if filters.Priority != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND priority = $%d", argIndex))
		args = append(args, filters.Priority)
		argIndex++
	}

	if filters.Category != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND category = $%d", argIndex))
		args = append(args, filters.Category)
		argIndex++
	}

	if len(filters.Tags) > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" AND tags && $%d", argIndex))
		args = append(args, pq.Array(filters.Tags))
		argIndex++
	}

	if filters.DueBefore != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND due_date <= $%d", argIndex))
		args = append(args, *filters.DueBefore)
		argIndex++
	}

	if filters.DueAfter != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND due_date >= $%d", argIndex))
		args = append(args, *filters.DueAfter)
		argIndex++
	}

	// Add sorting
	sortBy := "created_at"
	sortOrder := "DESC"
	if filters.SortBy != "" {
		sortBy = filters.SortBy
	}
	if filters.SortOrder != "" {
		sortOrder = filters.SortOrder
	}
	queryBuilder.WriteString(fmt.Sprintf(" ORDER BY %s %s", sortBy, sortOrder))

	// Add pagination
	limit := 20
	offset := 0
	if filters.Limit > 0 {
		limit = filters.Limit
	}
	if filters.Offset > 0 {
		offset = filters.Offset
	}

	queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
	args = append(args, limit, offset)

	// Execute query
	rows, err := r.db.Query(queryBuilder.String(), args...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query todos: %w", err)
	}
	defer rows.Close()

	var todos []*domain.Todo
	for rows.Next() {
		var todo domain.Todo
		err := rows.Scan(
			&todo.ID, &todo.UserID, &todo.Title, &todo.Description,
			&todo.Completed, &todo.Priority, &todo.Category,
			pq.Array(&todo.Tags), &todo.DueDate,
			&todo.CreatedAt, &todo.UpdatedAt, &todo.CompletedAt,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan todo: %w", err)
		}
		todos = append(todos, &todo)
	}

	if err = rows.Err(); err != nil {
		return nil, nil, fmt.Errorf("error iterating todos: %w", err)
	}

	// Get total count for pagination
	totalCount, err := r.getTotalCount(userID, filters)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to get total count: %w", err)
	}

	// Calculate pagination
	page := (offset / limit) + 1
	totalPages := (totalCount + limit - 1) / limit
	pagination := &domain.Pagination{
		Page:       page,
		Limit:      limit,
		Total:      totalCount,
		TotalPages: totalPages,
		HasNext:    page < totalPages,
		HasPrev:    page > 1,
	}

	return todos, pagination, nil
}

func (r *todoRepository) getTotalCount(userID uuid.UUID, filters domain.TodoFilters) (int, error) {
	// Build count query with same filters
	queryBuilder := &strings.Builder{}
	args := []interface{}{userID}
	argIndex := 2

	queryBuilder.WriteString("SELECT COUNT(*) FROM todos WHERE user_id = $1 AND deleted_at IS NULL")

	// Apply same filters as main query
	if filters.Completed != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND completed = $%d", argIndex))
		args = append(args, *filters.Completed)
		argIndex++
	}

	if filters.Priority != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND priority = $%d", argIndex))
		args = append(args, filters.Priority)
		argIndex++
	}

	if filters.Category != "" {
		queryBuilder.WriteString(fmt.Sprintf(" AND category = $%d", argIndex))
		args = append(args, filters.Category)
		argIndex++
	}

	if len(filters.Tags) > 0 {
		queryBuilder.WriteString(fmt.Sprintf(" AND tags && $%d", argIndex))
		args = append(args, pq.Array(filters.Tags))
		argIndex++
	}

	if filters.DueBefore != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND due_date <= $%d", argIndex))
		args = append(args, *filters.DueBefore)
		argIndex++
	}

	if filters.DueAfter != nil {
		queryBuilder.WriteString(fmt.Sprintf(" AND due_date >= $%d", argIndex))
		args = append(args, *filters.DueAfter)
		argIndex++
	}

	var count int
	err := r.db.QueryRow(queryBuilder.String(), args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to get count: %w", err)
	}

	return count, nil
}

func (r *todoRepository) Update(todo *domain.Todo) error {
	query := `
		UPDATE todos
		SET title = $2, description = $3, completed = $4, priority = $5,
			category = $6, tags = $7, due_date = $8, updated_at = $9, completed_at = $10
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query,
		todo.ID, todo.Title, todo.Description, todo.Completed,
		todo.Priority, todo.Category, pq.Array(todo.Tags),
		todo.DueDate, todo.UpdatedAt, todo.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

func (r *todoRepository) Delete(id uuid.UUID) error {
	query := `
		UPDATE todos
		SET deleted_at = $2
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

func (r *todoRepository) MarkCompleted(id uuid.UUID) error {
	query := `
		UPDATE todos
		SET completed = TRUE, completed_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to mark todo as completed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

func (r *todoRepository) MarkIncomplete(id uuid.UUID) error {
	query := `
		UPDATE todos
		SET completed = FALSE, completed_at = NULL, updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return fmt.Errorf("failed to mark todo as incomplete: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return domain.ErrTodoNotFound
	}

	return nil
}

func (r *todoRepository) GetStats(userID uuid.UUID) (*domain.TodoStats, error) {
	query := `
		SELECT 
			COUNT(*) as total,
			COUNT(*) FILTER (WHERE completed = TRUE) as completed,
			COUNT(*) FILTER (WHERE completed = FALSE) as pending,
			COUNT(*) FILTER (WHERE due_date < NOW() AND completed = FALSE) as overdue
		FROM todos
		WHERE user_id = $1 AND deleted_at IS NULL
	`

	var stats domain.TodoStats
	err := r.db.QueryRow(query, userID).Scan(
		&stats.Total, &stats.Completed, &stats.Pending, &stats.Overdue,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get todo stats: %w", err)
	}

	return &stats, nil
}

func (r *todoRepository) DeleteCompleted(userID uuid.UUID) error {
	query := `
		UPDATE todos
		SET deleted_at = NOW()
		WHERE user_id = $1 AND completed = TRUE AND deleted_at IS NULL
	`

	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete completed todos: %w", err)
	}

	return nil
}
```

## Redis Integration

### Redis Connection Implementation

**internal/infrastructure/database/redis.go**
```go
package database

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"

	"todo-api/internal/infrastructure/config"
)

func NewRedisClient(cfg config.RedisConfig) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.Database,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolTimeout:  4 * time.Second,
		IdleTimeout:  300 * time.Second,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to ping Redis: %w", err)
	}

	return client, nil
}

func GetRedisStats(client *redis.Client) *redis.PoolStats {
	return client.PoolStats()
}
```

### Redis Repository Implementation

**internal/repository/redis/auth.go**
```go
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"todo-api/internal/domain"
)

type authRepository struct {
	client *redis.Client
}

func NewAuthRepository(client *redis.Client) domain.AuthRepository {
	return &authRepository{client: client}
}

func (r *authRepository) StoreSession(session *domain.Session) error {
	ctx := context.Background()

	// Serialize session
	sessionData, err := json.Marshal(session)
	if err != nil {
		return fmt.Errorf("failed to marshal session: %w", err)
	}

	// Store session with expiration
	key := fmt.Sprintf("session:%s", session.RefreshToken)
	expiration := time.Until(session.ExpiresAt)

	err = r.client.Set(ctx, key, sessionData, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to store session: %w", err)
	}

	// Store user session mapping for cleanup
	userSessionKey := fmt.Sprintf("user_sessions:%s", session.UserID)
	err = r.client.SAdd(ctx, userSessionKey, session.RefreshToken).Err()
	if err != nil {
		return fmt.Errorf("failed to store user session mapping: %w", err)
	}

	// Set expiration for user session mapping
	err = r.client.Expire(ctx, userSessionKey, 30*24*time.Hour).Err()
	if err != nil {
		return fmt.Errorf("failed to set expiration for user session mapping: %w", err)
	}

	return nil
}

func (r *authRepository) GetSession(refreshToken string) (*domain.Session, error) {
	ctx := context.Background()

	key := fmt.Sprintf("session:%s", refreshToken)
	sessionData, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, domain.ErrUnauthorized
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	var session domain.Session
	err = json.Unmarshal([]byte(sessionData), &session)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal session: %w", err)
	}

	// Check if session is expired
	if time.Now().After(session.ExpiresAt) {
		// Clean up expired session
		r.DeleteSession(refreshToken)
		return nil, domain.ErrUnauthorized
	}

	return &session, nil
}

func (r *authRepository) DeleteSession(refreshToken string) error {
	ctx := context.Background()

	// Get session to find user ID
	session, err := r.GetSession(refreshToken)
	if err != nil {
		// Session might already be deleted, continue with cleanup
	}

	// Delete session
	key := fmt.Sprintf("session:%s", refreshToken)
	err = r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	// Remove from user session mapping
	if session != nil {
		userSessionKey := fmt.Sprintf("user_sessions:%s", session.UserID)
		err = r.client.SRem(ctx, userSessionKey, refreshToken).Err()
		if err != nil {
			return fmt.Errorf("failed to remove from user session mapping: %w", err)
		}
	}

	return nil
}

func (r *authRepository) DeleteUserSessions(userID uuid.UUID) error {
	ctx := context.Background()

	// Get all user sessions
	userSessionKey := fmt.Sprintf("user_sessions:%s", userID)
	refreshTokens, err := r.client.SMembers(ctx, userSessionKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil // No sessions to delete
		}
		return fmt.Errorf("failed to get user sessions: %w", err)
	}

	// Delete all sessions
	for _, refreshToken := range refreshTokens {
		sessionKey := fmt.Sprintf("session:%s", refreshToken)
		err = r.client.Del(ctx, sessionKey).Err()
		if err != nil {
			return fmt.Errorf("failed to delete session %s: %w", refreshToken, err)
		}
	}

	// Delete user session mapping
	err = r.client.Del(ctx, userSessionKey).Err()
	if err != nil {
		return fmt.Errorf("failed to delete user session mapping: %w", err)
	}

	return nil
}

func (r *authRepository) CleanExpiredSessions() error {
	ctx := context.Background()

	// This is a background job that should be run periodically
	// For now, we rely on Redis TTL to handle expiration
	// In production, you might want to implement a more sophisticated cleanup

	// Get all session keys
	keys, err := r.client.Keys(ctx, "session:*").Result()
	if err != nil {
		return fmt.Errorf("failed to get session keys: %w", err)
	}

	for _, key := range keys {
		// Check if key exists (TTL might have expired)
		exists, err := r.client.Exists(ctx, key).Result()
		if err != nil {
			continue // Skip this key
		}
		if exists == 0 {
			// Key has expired, no action needed
			continue
		}
	}

	return nil
}
```

**internal/repository/redis/cache.go**
```go
package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type CacheRepository struct {
	client *redis.Client
}

func NewCacheRepository(client *redis.Client) *CacheRepository {
	return &CacheRepository{client: client}
}

func (r *CacheRepository) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()

	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal cache value: %w", err)
	}

	err = r.client.Set(ctx, key, data, expiration).Err()
	if err != nil {
		return fmt.Errorf("failed to set cache: %w", err)
	}

	return nil
}

func (r *CacheRepository) Get(key string, dest interface{}) error {
	ctx := context.Background()

	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return fmt.Errorf("cache miss for key: %s", key)
		}
		return fmt.Errorf("failed to get cache: %w", err)
	}

	err = json.Unmarshal([]byte(data), dest)
	if err != nil {
		return fmt.Errorf("failed to unmarshal cache value: %w", err)
	}

	return nil
}

func (r *CacheRepository) Delete(key string) error {
	ctx := context.Background()

	err := r.client.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to delete cache: %w", err)
	}

	return nil
}

func (r *CacheRepository) Exists(key string) (bool, error) {
	ctx := context.Background()

	result, err := r.client.Exists(ctx, key).Result()
	if err != nil {
		return false, fmt.Errorf("failed to check cache existence: %w", err)
	}

	return result > 0, nil
}

func (r *CacheRepository) SetWithTags(key string, value interface{}, expiration time.Duration, tags []string) error {
	// Set the main cache entry
	err := r.Set(key, value, expiration)
	if err != nil {
		return err
	}

	ctx := context.Background()

	// Add key to tag sets for cache invalidation
	for _, tag := range tags {
		tagKey := fmt.Sprintf("tag:%s", tag)
		err = r.client.SAdd(ctx, tagKey, key).Err()
		if err != nil {
			return fmt.Errorf("failed to add key to tag set: %w", err)
		}
		// Set expiration for tag set (longer than cache entries)
		err = r.client.Expire(ctx, tagKey, expiration+time.Hour).Err()
		if err != nil {
			return fmt.Errorf("failed to set tag expiration: %w", err)
		}
	}

	return nil
}

func (r *CacheRepository) InvalidateByTag(tag string) error {
	ctx := context.Background()

	tagKey := fmt.Sprintf("tag:%s", tag)
	keys, err := r.client.SMembers(ctx, tagKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil // No keys to invalidate
		}
		return fmt.Errorf("failed to get keys for tag: %w", err)
	}

	// Delete all keys associated with the tag
	if len(keys) > 0 {
		err = r.client.Del(ctx, keys...).Err()
		if err != nil {
			return fmt.Errorf("failed to delete tagged keys: %w", err)
		}
	}

	// Delete the tag set
	err = r.client.Del(ctx, tagKey).Err()
	if err != nil {
		return fmt.Errorf("failed to delete tag set: %w", err)
	}

	return nil
}
```

## MongoDB Integration (Optional)

### MongoDB Connection Implementation

**internal/infrastructure/database/mongodb.go**
```go
package database

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"todo-api/internal/infrastructure/config"
)

type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
}

func NewMongoDB(cfg config.MongoConfig) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Build connection URI
	uri := fmt.Sprintf("mongodb://%s:%s@%s:%d/%s",
		cfg.Username, cfg.Password, cfg.Host, cfg.Port, cfg.Database)

	// Set client options
	clientOptions := options.Client().
		ApplyURI(uri).
		SetMaxPoolSize(uint64(cfg.MaxPoolSize)).
		SetMinPoolSize(uint64(cfg.MinPoolSize)).
		SetMaxConnIdleTime(time.Duration(cfg.MaxConnIdleTime) * time.Second)

	// Connect to MongoDB
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}

	// Test connection
	err = client.Ping(ctx, readpref.Primary())
	if err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database)

	return &MongoDB{
		client:   client,
		database: database,
	}, nil
}

func (m *MongoDB) GetCollection(name string) *mongo.Collection {
	return m.database.Collection(name)
}

func (m *MongoDB) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return m.client.Disconnect(ctx)
}

func (m *MongoDB) CreateIndexes() error {
	// Create indexes for collections
	// This would be called during application startup
	return nil
}
```

## Database Health Monitoring

**internal/infrastructure/database/health.go**
```go
package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

type HealthChecker struct {
	postgres *sql.DB
	redis    *redis.Client
}

func NewHealthChecker(postgres *sql.DB, redis *redis.Client) *HealthChecker {
	return &HealthChecker{
		postgres: postgres,
		redis:    redis,
	}
}

type DatabaseHealth struct {
	PostgreSQL PostgreSQLHealth `json:"postgresql"`
	Redis      RedisHealth      `json:"redis"`
}

type PostgreSQLHealth struct {
	Status      string        `json:"status"`
	Connections ConnectionStats `json:"connections"`
	Latency     time.Duration `json:"latency"`
	Error       string        `json:"error,omitempty"`
}

type RedisHealth struct {
	Status      string        `json:"status"`
	Connections PoolStats     `json:"connections"`
	Latency     time.Duration `json:"latency"`
	Error       string        `json:"error,omitempty"`
}

type ConnectionStats struct {
	MaxOpen     int `json:"max_open"`
	Open        int `json:"open"`
	InUse       int `json:"in_use"`
	Idle        int `json:"idle"`
	WaitCount   int `json:"wait_count"`
	WaitDuration time.Duration `json:"wait_duration"`
}

type PoolStats struct {
	Hits     uint32 `json:"hits"`
	Misses   uint32 `json:"misses"`
	Timeouts uint32 `json:"timeouts"`
	TotalConns uint32 `json:"total_conns"`
	IdleConns  uint32 `json:"idle_conns"`
	StaleConns uint32 `json:"stale_conns"`
}

func (h *HealthChecker) CheckHealth() DatabaseHealth {
	return DatabaseHealth{
		PostgreSQL: h.checkPostgreSQL(),
		Redis:      h.checkRedis(),
	}
}

func (h *HealthChecker) checkPostgreSQL() PostgreSQLHealth {
	start := time.Now()

	// Test connection
	err := h.postgres.Ping()
	latency := time.Since(start)

	if err != nil {
		return PostgreSQLHealth{
			Status:  "unhealthy",
			Latency: latency,
			Error:   err.Error(),
		}
	}

	// Get connection stats
	stats := h.postgres.Stats()
	connStats := ConnectionStats{
		MaxOpen:      stats.MaxOpenConnections,
		Open:         stats.OpenConnections,
		InUse:        stats.InUse,
		Idle:         stats.Idle,
		WaitCount:    int(stats.WaitCount),
		WaitDuration: stats.WaitDuration,
	}

	return PostgreSQLHealth{
		Status:      "healthy",
		Connections: connStats,
		Latency:     latency,
	}
}

func (h *HealthChecker) checkRedis() RedisHealth {
	start := time.Now()
	ctx := context.Background()

	// Test connection
	err := h.redis.Ping(ctx).Err()
	latency := time.Since(start)

	if err != nil {
		return RedisHealth{
			Status:  "unhealthy",
			Latency: latency,
			Error:   err.Error(),
		}
	}

	// Get pool stats
	stats := h.redis.PoolStats()
	poolStats := PoolStats{
		Hits:       stats.Hits,
		Misses:     stats.Misses,
		Timeouts:   stats.Timeouts,
		TotalConns: stats.TotalConns,
		IdleConns:  stats.IdleConns,
		StaleConns: stats.StaleConns,
	}

	return RedisHealth{
		Status:      "healthy",
		Connections: poolStats,
		Latency:     latency,
	}
}
```

## Migration Management

**scripts/migrate.sh**
```bash
#!/bin/bash

set -e

# Configuration
DATABASE_URL="${DATABASE_URL:-postgres://username:password@localhost:5432/todoapp?sslmode=disable}"
MIGRATIONS_PATH="${MIGRATIONS_PATH:-./migrations}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Functions
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if migrate tool is installed
if ! command -v migrate &> /dev/null; then
    log_error "migrate tool is not installed. Please install it first:"
    echo "  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest"
    exit 1
fi

# Parse command line arguments
COMMAND="${1:-help}"
VERSION="$2"

case $COMMAND in
    "up")
        log_info "Running all pending migrations..."
        migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" up
        log_info "Migrations completed successfully"
        ;;
    "down")
        if [ -z "$VERSION" ]; then
            log_warn "Rolling back 1 migration..."
            migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" down 1
        else
            log_warn "Rolling back to version $VERSION..."
            migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" down "$VERSION"
        fi
        log_info "Rollback completed successfully"
        ;;
    "goto")
        if [ -z "$VERSION" ]; then
            log_error "Version number is required for goto command"
            exit 1
        fi
        log_info "Migrating to version $VERSION..."
        migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" goto "$VERSION"
        log_info "Migration to version $VERSION completed"
        ;;
    "force")
        if [ -z "$VERSION" ]; then
            log_error "Version number is required for force command"
            exit 1
        fi
        log_warn "Forcing migration state to version $VERSION..."
        migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" force "$VERSION"
        log_info "Migration state forced to version $VERSION"
        ;;
    "version")
        log_info "Current migration version:"
        migrate -path "$MIGRATIONS_PATH" -database "$DATABASE_URL" version
        ;;
    "create")
        if [ -z "$VERSION" ]; then
            log_error "Migration name is required for create command"
            echo "Usage: $0 create <migration_name>"
            exit 1
        fi
        log_info "Creating new migration: $VERSION"
        migrate create -ext sql -dir "$MIGRATIONS_PATH" "$VERSION"
        log_info "Migration files created successfully"
        ;;
    "help")
        echo "Database Migration Tool"
        echo ""
        echo "Usage: $0 <command> [arguments]"
        echo ""
        echo "Commands:"
        echo "  up                    Run all pending migrations"
        echo "  down [N]             Rollback N migrations (default: 1)"
        echo "  goto <version>       Migrate to specific version"
        echo "  force <version>      Force migration state to version"
        echo "  version              Show current migration version"
        echo "  create <name>        Create new migration files"
        echo "  help                 Show this help message"
        echo ""
        echo "Environment Variables:"
        echo "  DATABASE_URL         Database connection string"
        echo "  MIGRATIONS_PATH      Path to migration files (default: ./migrations)"
        ;;
    *)
        log_error "Unknown command: $COMMAND"
        echo "Use '$0 help' for usage information"
        exit 1
        ;;
esac
```

## Database Configuration

**config.yaml**
```yaml
server:
  port: 8080
  mode: debug
  read_timeout: 30
  write_timeout: 30
  idle_timeout: 120

database:
  postgres:
    host: localhost
    port: 5432
    database: todoapp
    username: todouser
    password: todopass
    ssl_mode: disable
    max_open_conns: 25
    max_idle_conns: 5
    conn_max_lifetime: 300
  
  redis:
    host: localhost
    port: 6379
    password: ""
    database: 0
    pool_size: 10
    min_idle_conns: 2
  
  mongodb:
    host: localhost
    port: 27017
    database: todoapp
    username: todouser
    password: todopass
    max_pool_size: 10
    min_pool_size: 2
    max_conn_idle_time: 300

jwt:
  secret_key: "your-super-secret-jwt-key-change-in-production"
  issuer: "todo-api"
  expiration: "24h"

logger:
  level: "info"
  format: "json"

cors:
  allowed_origins:
    - "http://localhost:3000"
    - "http://localhost:3001"
  allowed_methods:
    - "GET"
    - "POST"
    - "PUT"
    - "DELETE"
    - "OPTIONS"
  allowed_headers:
    - "*"

rate_limit:
  enabled: true
  rps: 100
  burst: 200
```

## Docker Compose for Development

**docker-compose.yml**
```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15-alpine
    container_name: todo-postgres
    environment:
      POSTGRES_DB: todoapp
      POSTGRES_USER: todouser
      POSTGRES_PASSWORD: todopass
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/init-db.sql:/docker-entrypoint-initdb.d/init-db.sql
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U todouser -d todoapp"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    container_name: todo-redis
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 10s
      timeout: 5s
      retries: 5

  mongodb:
    image: mongo:6
    container_name: todo-mongodb
    environment:
      MONGO_INITDB_ROOT_USERNAME: todouser
      MONGO_INITDB_ROOT_PASSWORD: todopass
      MONGO_INITDB_DATABASE: todoapp
    ports:
      - "27017:27017"
    volumes:
      - mongodb_data:/data/db
    healthcheck:
      test: echo 'db.runCommand("ping").ok' | mongosh localhost:27017/todoapp --quiet
      interval: 10s
      timeout: 5s
      retries: 5

volumes:
  postgres_data:
  redis_data:
  mongodb_data:
```

4. **Health Monitoring**: Comprehensive database health checking and metrics collection
5. **Migration Management**: Automated database schema versioning and deployment
6. **Development Environment**: Docker Compose setup for local development

## Performance Optimization

### Connection Pooling Best Practices

**PostgreSQL Connection Pool Configuration**
```go
// Recommended settings for production
db.SetMaxOpenConns(25)        // Maximum number of open connections
db.SetMaxIdleConns(5)         // Maximum number of idle connections
db.SetConnMaxLifetime(300 * time.Second) // Connection lifetime

// Monitor connection pool usage
stats := db.Stats()
if stats.WaitCount > 0 {
    // Consider increasing MaxOpenConns if wait count is high
    log.Warn("Database connection pool experiencing waits", 
        "wait_count", stats.WaitCount,
        "wait_duration", stats.WaitDuration)
}
```

**Redis Connection Pool Configuration**
```go
// Recommended settings for production
client := redis.NewClient(&redis.Options{
    PoolSize:     10,              // Maximum number of socket connections
    MinIdleConns: 2,               // Minimum number of idle connections
    DialTimeout:  5 * time.Second, // Timeout for establishing new connections
    ReadTimeout:  3 * time.Second, // Timeout for socket reads
    WriteTimeout: 3 * time.Second, // Timeout for socket writes
    PoolTimeout:  4 * time.Second, // Amount of time client waits for connection
    IdleTimeout:  300 * time.Second, // Amount of time after which client closes idle connections
})
```

### Query Optimization

**PostgreSQL Query Optimization**
```sql
-- Use proper indexes for common queries
CREATE INDEX CONCURRENTLY idx_todos_user_completed 
    ON todos(user_id, completed) 
    WHERE deleted_at IS NULL;

-- Use partial indexes for filtered queries
CREATE INDEX CONCURRENTLY idx_todos_due_soon 
    ON todos(due_date) 
    WHERE completed = FALSE AND deleted_at IS NULL;

-- Use composite indexes for multi-column queries
CREATE INDEX CONCURRENTLY idx_todos_user_priority_created 
    ON todos(user_id, priority, created_at DESC) 
    WHERE deleted_at IS NULL;
```

**Query Performance Monitoring**
```go
// Add query timing middleware
func (r *todoRepository) GetByUserIDWithTiming(userID uuid.UUID, filters domain.TodoFilters) ([]*domain.Todo, *domain.Pagination, error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        if duration > 100*time.Millisecond {
            log.Warn("Slow query detected", 
                "duration", duration,
                "query", "GetByUserID",
                "user_id", userID)
        }
    }()
    
    return r.GetByUserID(userID, filters)
}
```

### Caching Strategy

**Multi-Level Caching Implementation**
```go
package cache

import (
    "fmt"
    "time"
    
    "github.com/google/uuid"
    "todo-api/internal/domain"
)

type TodoCacheService struct {
    cache *CacheRepository
}

func NewTodoCacheService(cache *CacheRepository) *TodoCacheService {
    return &TodoCacheService{cache: cache}
}

func (s *TodoCacheService) GetUserTodos(userID uuid.UUID, filters domain.TodoFilters) ([]*domain.Todo, bool) {
    key := s.buildCacheKey(userID, filters)
    
    var todos []*domain.Todo
    err := s.cache.Get(key, &todos)
    if err != nil {
        return nil, false // Cache miss
    }
    
    return todos, true // Cache hit
}

func (s *TodoCacheService) SetUserTodos(userID uuid.UUID, filters domain.TodoFilters, todos []*domain.Todo) error {
    key := s.buildCacheKey(userID, filters)
    tags := []string{
        fmt.Sprintf("user:%s", userID),
        "todos",
    }
    
    return s.cache.SetWithTags(key, todos, 15*time.Minute, tags)
}

func (s *TodoCacheService) InvalidateUserCache(userID uuid.UUID) error {
    tag := fmt.Sprintf("user:%s", userID)
    return s.cache.InvalidateByTag(tag)
}

func (s *TodoCacheService) buildCacheKey(userID uuid.UUID, filters domain.TodoFilters) string {
    return fmt.Sprintf("todos:user:%s:filters:%s", userID, filters.Hash())
}
```

## Database Monitoring and Alerting

### Metrics Collection

**Database Metrics Service**
```go
package monitoring

import (
    "context"
    "database/sql"
    "time"
    
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
    "github.com/redis/go-redis/v9"
)

var (
    dbConnections = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "database_connections",
            Help: "Current database connections",
        },
        []string{"database", "state"},
    )
    
    dbQueryDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "database_query_duration_seconds",
            Help: "Database query duration",
            Buckets: prometheus.DefBuckets,
        },
        []string{"database", "operation"},
    )
    
    dbQueryErrors = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "database_query_errors_total",
            Help: "Total database query errors",
        },
        []string{"database", "operation", "error_type"},
    )
)

type DatabaseMonitor struct {
    postgres *sql.DB
    redis    *redis.Client
}

func NewDatabaseMonitor(postgres *sql.DB, redis *redis.Client) *DatabaseMonitor {
    return &DatabaseMonitor{
        postgres: postgres,
        redis:    redis,
    }
}

func (m *DatabaseMonitor) StartMetricsCollection(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ctx.Done():
            return
        case <-ticker.C:
            m.collectPostgreSQLMetrics()
            m.collectRedisMetrics()
        }
    }
}

func (m *DatabaseMonitor) collectPostgreSQLMetrics() {
    stats := m.postgres.Stats()
    
    dbConnections.WithLabelValues("postgresql", "open").Set(float64(stats.OpenConnections))
    dbConnections.WithLabelValues("postgresql", "in_use").Set(float64(stats.InUse))
    dbConnections.WithLabelValues("postgresql", "idle").Set(float64(stats.Idle))
}

func (m *DatabaseMonitor) collectRedisMetrics() {
    stats := m.redis.PoolStats()
    
    dbConnections.WithLabelValues("redis", "total").Set(float64(stats.TotalConns))
    dbConnections.WithLabelValues("redis", "idle").Set(float64(stats.IdleConns))
    dbConnections.WithLabelValues("redis", "stale").Set(float64(stats.StaleConns))
}

func (m *DatabaseMonitor) RecordQueryDuration(database, operation string, duration time.Duration) {
    dbQueryDuration.WithLabelValues(database, operation).Observe(duration.Seconds())
}

func (m *DatabaseMonitor) RecordQueryError(database, operation, errorType string) {
    dbQueryErrors.WithLabelValues(database, operation, errorType).Inc()
}
```

### Alerting Rules

**Prometheus Alerting Rules (alerts.yml)**
```yaml
groups:
  - name: database.rules
    rules:
      - alert: PostgreSQLHighConnections
        expr: database_connections{database="postgresql",state="open"} > 20
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "PostgreSQL connection count is high"
          description: "PostgreSQL has {{ $value }} open connections"
      
      - alert: PostgreSQLSlowQueries
        expr: histogram_quantile(0.95, database_query_duration_seconds{database="postgresql"}) > 1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "PostgreSQL queries are slow"
          description: "95th percentile query time is {{ $value }}s"
      
      - alert: RedisHighMemoryUsage
        expr: redis_memory_used_bytes / redis_memory_max_bytes > 0.8
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "Redis memory usage is high"
          description: "Redis memory usage is {{ $value | humanizePercentage }}"
      
      - alert: DatabaseConnectionFailures
        expr: increase(database_query_errors_total[5m]) > 10
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "High database error rate"
          description: "{{ $value }} database errors in the last 5 minutes"
```

## Implementation Timeline

### Phase 1: Core Database Setup (Week 1)
- [ ] Set up PostgreSQL with basic schema
- [ ] Implement user and todo repositories
- [ ] Create migration system
- [ ] Set up Redis for sessions
- [ ] Basic health checks

### Phase 2: Advanced Features (Week 2)
- [ ] Implement advanced querying with filters
- [ ] Add caching layer with Redis
- [ ] Set up connection pooling optimization
- [ ] Implement soft deletes and audit trails
- [ ] Add database monitoring

### Phase 3: Production Readiness (Week 3)
- [ ] Performance optimization and indexing
- [ ] Comprehensive error handling
- [ ] Monitoring and alerting setup
- [ ] Load testing and optimization
- [ ] Documentation and deployment guides

## Security Considerations

### Database Security

1. **Connection Security**
   - Use SSL/TLS for all database connections
   - Implement connection string encryption
   - Use database-specific authentication methods

2. **Access Control**
   - Implement least privilege access
   - Use separate database users for different services
   - Regular credential rotation

3. **Data Protection**
   - Encrypt sensitive data at rest
   - Implement proper backup encryption
   - Use parameterized queries to prevent SQL injection

### Implementation Example

**Secure Database Configuration**
```go
type SecureDBConfig struct {
    Host            string `json:"host"`
    Port            int    `json:"port"`
    Database        string `json:"database"`
    Username        string `json:"username"`
    PasswordFile    string `json:"password_file"` // Read from file
    SSLMode         string `json:"ssl_mode"`
    SSLCert         string `json:"ssl_cert"`
    SSLKey          string `json:"ssl_key"`
    SSLRootCert     string `json:"ssl_root_cert"`
    MaxOpenConns    int    `json:"max_open_conns"`
    MaxIdleConns    int    `json:"max_idle_conns"`
    ConnMaxLifetime int    `json:"conn_max_lifetime"`
}

func (c *SecureDBConfig) GetPassword() (string, error) {
    if c.PasswordFile == "" {
        return "", fmt.Errorf("password file not specified")
    }
    
    password, err := os.ReadFile(c.PasswordFile)
    if err != nil {
        return "", fmt.Errorf("failed to read password file: %w", err)
    }
    
    return strings.TrimSpace(string(password)), nil
}
```

## Conclusion

This comprehensive database integration implementation provides a robust, scalable, and secure foundation for the Go API backend. It includes:

- **Multi-database support** with PostgreSQL, Redis, and MongoDB
- **Advanced querying capabilities** with filtering, pagination, and sorting
- **Performance optimization** through connection pooling and caching
- **Comprehensive monitoring** with metrics and alerting
- **Security best practices** for production deployment
- **Migration management** for schema evolution
- **Health monitoring** for operational visibility

The implementation follows Go best practices and integrates seamlessly with the existing Sphere E-learning platform architecture while providing the flexibility to scale and evolve with future requirements.