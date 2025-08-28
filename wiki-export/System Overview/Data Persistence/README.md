# Data Persistence Overview

## Introduction

The Sphere E-learning platform implements a polyglot persistence architecture using multiple database technologies optimized for different data patterns and access requirements. The system combines PostgreSQL for relational data, MongoDB for document storage, and Redis for caching and session management.

## Database Architecture

```mermaid
graph TB
    subgraph "Application Layer"
        BACKEND[Backend API]
        BACKOFFICE[Backoffice API]
        ANALYTICS[Analytics Service]
    end

    subgraph "Data Access Layer"
        REPO[Repository Layer]
        CACHE[Cache Service]
        SESSION[Session Manager]
    end

    subgraph "Data Storage Layer"
        PG[(PostgreSQL<br/>Primary Database)]
        MONGO[(MongoDB<br/>Document Store)]
        REDIS[(Redis<br/>Cache & Sessions)]
    end

    subgraph "Backup & Monitoring"
        BACKUP[Automated Backup]
        MONITORING[Database Monitoring]
    end

    BACKEND --> REPO
    BACKOFFICE --> REPO
    ANALYTICS --> REPO

    REPO --> PG
    REPO --> MONGO
    CACHE --> REDIS
    SESSION --> REDIS

    PG --> BACKUP
    MONGO --> BACKUP
    REDIS --> MONITORING
```

## PostgreSQL - Primary Database

### Schema Design

The PostgreSQL database serves as the primary data store for structured, relational data with ACID compliance requirements.

```sql
-- User management and authentication
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255),
    name VARCHAR(255) NOT NULL,
    roles TEXT[] DEFAULT '{"student"}',
    status user_status DEFAULT 'active',
    profile JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Indexes
    CONSTRAINT valid_email CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$')
);

CREATE INDEX idx_users_email ON users(email) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_roles ON users USING GIN(roles);
CREATE INDEX idx_users_status ON users(status) WHERE deleted_at IS NULL;

-- Course structure and metadata
CREATE TABLE courses (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    slug VARCHAR(255) UNIQUE NOT NULL,
    description TEXT,
    instructor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    category course_category NOT NULL,
    difficulty course_difficulty DEFAULT 'beginner',
    price DECIMAL(10,2) DEFAULT 0,
    currency VARCHAR(3) DEFAULT 'USD',
    status course_status DEFAULT 'draft',
    enrollment_cap INTEGER,
    thumbnail_url TEXT,
    preview_video_url TEXT,
    duration_minutes INTEGER,
    lessons_count INTEGER DEFAULT 0,
    rating DECIMAL(3,2) DEFAULT 0,
    rating_count INTEGER DEFAULT 0,
    enrollment_count INTEGER DEFAULT 0,
    metadata JSONB DEFAULT '{}',
    settings JSONB DEFAULT '{}',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    published_at TIMESTAMP WITH TIME ZONE,
    deleted_at TIMESTAMP WITH TIME ZONE,

    -- Constraints
    CONSTRAINT valid_price CHECK (price >= 0),
    CONSTRAINT valid_rating CHECK (rating >= 0 AND rating <= 5),
    CONSTRAINT valid_enrollment_cap CHECK (enrollment_cap > 0 OR enrollment_cap IS NULL)
);

CREATE INDEX idx_courses_status ON courses(status) WHERE deleted_at IS NULL;
CREATE INDEX idx_courses_category ON courses(category) WHERE deleted_at IS NULL;
CREATE INDEX idx_courses_instructor ON courses(instructor_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_courses_difficulty ON courses(difficulty);
CREATE INDEX idx_courses_price ON courses(price);

-- Enrollment tracking and progress
CREATE TABLE enrollments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    course_id UUID REFERENCES courses(id) ON DELETE CASCADE,
    status enrollment_status DEFAULT 'active',
    payment_id UUID,
    progress_percentage DECIMAL(5,2) DEFAULT 0,
    current_lesson_id UUID,
    time_spent_minutes INTEGER DEFAULT 0,
    completion_rate DECIMAL(5,2) DEFAULT 0,
    enrolled_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    last_accessed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    completed_at TIMESTAMP WITH TIME ZONE,

    -- Constraints
    UNIQUE(user_id, course_id),
    CONSTRAINT valid_progress CHECK (progress_percentage >= 0 AND progress_percentage <= 100),
    CONSTRAINT valid_completion_rate CHECK (completion_rate >= 0 AND completion_rate <= 100)
);

CREATE INDEX idx_enrollments_user ON enrollments(user_id);
CREATE INDEX idx_enrollments_course ON enrollments(course_id);
CREATE INDEX idx_enrollments_status ON enrollments(status);
CREATE INDEX idx_enrollments_progress ON enrollments(progress_percentage);

-- Lesson progress tracking
CREATE TABLE lesson_progress (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    enrollment_id UUID REFERENCES enrollments(id) ON DELETE CASCADE,
    lesson_id UUID NOT NULL,
    status lesson_status DEFAULT 'not_started',
    progress_percentage DECIMAL(5,2) DEFAULT 0,
    time_spent_minutes INTEGER DEFAULT 0,
    started_at TIMESTAMP WITH TIME ZONE,
    completed_at TIMESTAMP WITH TIME ZONE,
    last_accessed_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),

    UNIQUE(enrollment_id, lesson_id),
    CONSTRAINT valid_lesson_progress CHECK (progress_percentage >= 0 AND progress_percentage <= 100)
);

-- Payments and transactions
CREATE TABLE payments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,
    course_id UUID REFERENCES courses(id) ON DELETE SET NULL,
    amount DECIMAL(10,2) NOT NULL,
    currency VARCHAR(3) NOT NULL,
    status payment_status DEFAULT 'pending',
    payment_method VARCHAR(50),
    transaction_id VARCHAR(255),
    gateway_response JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    processed_at TIMESTAMP WITH TIME ZONE,

    CONSTRAINT valid_amount CHECK (amount > 0)
);

CREATE INDEX idx_payments_user ON payments(user_id);
CREATE INDEX idx_payments_status ON payments(status);
CREATE INDEX idx_payments_created ON payments(created_at);
```

### Custom Types and Enums

```sql
-- User status enumeration
CREATE TYPE user_status AS ENUM ('active', 'inactive', 'suspended', 'pending_verification');

-- Course related enums
CREATE TYPE course_category AS ENUM (
    'programming', 'design', 'business', 'marketing',
    'data_science', 'language', 'music', 'photography'
);

CREATE TYPE course_difficulty AS ENUM ('beginner', 'intermediate', 'advanced');
CREATE TYPE course_status AS ENUM ('draft', 'review', 'published', 'archived');

-- Enrollment and progress enums
CREATE TYPE enrollment_status AS ENUM ('active', 'completed', 'cancelled', 'expired');
CREATE TYPE lesson_status AS ENUM ('not_started', 'in_progress', 'completed', 'skipped');
CREATE TYPE payment_status AS ENUM ('pending', 'processing', 'completed', 'failed', 'refunded');
```

## MongoDB - Document Storage

### Document Structure

MongoDB stores flexible, schema-less data including course content, user-generated content, and complex nested structures.

```javascript
// Course content structure
{
  "_id": ObjectId("..."),
  "course_id": "course_123",
  "content_type": "course_curriculum",
  "version": 1,
  "curriculum": {
    "modules": [
      {
        "id": "module_1",
        "title": "Introduction to React",
        "description": "Getting started with React fundamentals",
        "order": 1,
        "lessons": [
          {
            "id": "lesson_1",
            "title": "What is React?",
            "type": "video",
            "content": {
              "video_url": "https://storage.example.com/videos/lesson_1.mp4",
              "duration": 600,
              "transcript": "Welcome to React...",
              "captions": [
                {
                  "start": 0,
                  "end": 3,
                  "text": "Welcome to React"
                }
              ]
            },
            "resources": [
              {
                "type": "pdf",
                "title": "React Basics Cheatsheet",
                "url": "https://storage.example.com/resources/react-basics.pdf"
              }
            ],
            "quiz": {
              "questions": [
                {
                  "id": "q1",
                  "type": "multiple_choice",
                  "question": "What is React?",
                  "options": ["Library", "Framework", "Language", "Tool"],
                  "correct_answer": 0,
                  "explanation": "React is a JavaScript library..."
                }
              ]
            },
            "order": 1,
            "is_free": true
          }
        ]
      }
    ]
  },
  "created_at": ISODate("..."),
  "updated_at": ISODate("...")
}

// User learning analytics
{
  "_id": ObjectId("..."),
  "user_id": "user_456",
  "analytics_type": "learning_path",
  "data": {
    "learning_streak": {
      "current_streak": 7,
      "longest_streak": 15,
      "last_activity": ISODate("...")
    },
    "skill_progress": {
      "javascript": {
        "level": "intermediate",
        "progress": 65,
        "courses_completed": ["course_123", "course_456"],
        "total_time_minutes": 1200
      }
    },
    "weekly_activity": [
      {
        "week": "2024-W03",
        "total_minutes": 180,
        "lessons_completed": 8,
        "courses_accessed": ["course_123"]
      }
    ]
  },
  "updated_at": ISODate("...")
}

// Course reviews and ratings
{
  "_id": ObjectId("..."),
  "course_id": "course_123",
  "user_id": "user_789",
  "rating": 5,
  "review": {
    "title": "Excellent course!",
    "content": "This course provided comprehensive coverage...",
    "pros": ["Clear explanations", "Good examples"],
    "cons": ["Could use more exercises"],
    "recommend": true
  },
  "helpful_votes": 23,
  "created_at": ISODate("..."),
  "updated_at": ISODate("...")
}
```

### Indexes and Performance

```javascript
// Course content indexes
db.course_content.createIndex({ course_id: 1 });
db.course_content.createIndex({ content_type: 1, course_id: 1 });
db.course_content.createIndex({ updated_at: -1 });

// User analytics indexes
db.user_analytics.createIndex(
  { user_id: 1, analytics_type: 1 },
  { unique: true }
);
db.user_analytics.createIndex({ "data.learning_streak.last_activity": -1 });

// Reviews and ratings indexes
db.course_reviews.createIndex({ course_id: 1, rating: -1 });
db.course_reviews.createIndex({ user_id: 1 });
db.course_reviews.createIndex({ created_at: -1 });
```

## Redis - Caching and Sessions

### Cache Patterns

```go
// Cache key patterns and TTL configurations
var CacheKeys = map[string]CacheConfig{
    "user_profile":    {Pattern: "user:profile:%s", TTL: 1 * time.Hour},
    "course_details":  {Pattern: "course:details:%s", TTL: 30 * time.Minute},
    "course_list":     {Pattern: "courses:list:%s", TTL: 15 * time.Minute},
    "user_courses":    {Pattern: "user:courses:%s", TTL: 10 * time.Minute},
    "dashboard_metrics": {Pattern: "dashboard:metrics:%s", TTL: 5 * time.Minute},
}

// Session management
type SessionData struct {
    UserID    string                 `json:"user_id"`
    Email     string                 `json:"email"`
    Roles     []string               `json:"roles"`
    LoginAt   time.Time             `json:"login_at"`
    LastSeen  time.Time             `json:"last_seen"`
    Metadata  map[string]interface{} `json:"metadata"`
}

// Cache implementation
type RedisCache struct {
    client *redis.Client
    config CacheConfig
}

func (c *RedisCache) Get(ctx context.Context, key string) ([]byte, error) {
    result, err := c.client.Get(ctx, key).Bytes()
    if err == redis.Nil {
        return nil, ErrCacheMiss
    }
    return result, err
}

func (c *RedisCache) SetWithTTL(ctx context.Context, key string, value []byte, ttl time.Duration) error {
    return c.client.Set(ctx, key, value, ttl).Err()
}

func (c *RedisCache) Delete(ctx context.Context, key string) error {
    return c.client.Del(ctx, key).Err()
}
```

## Database Connections and Pooling

### Connection Configuration

```go
// PostgreSQL connection pool configuration
type PostgreSQLConfig struct {
    Host               string        `mapstructure:"host"`
    Port               int           `mapstructure:"port"`
    Database           string        `mapstructure:"database"`
    Username           string        `mapstructure:"username"`
    Password           string        `mapstructure:"password"`
    MaxOpenConns       int           `mapstructure:"max_open_conns"`
    MaxIdleConns       int           `mapstructure:"max_idle_conns"`
    ConnMaxLifetime    time.Duration `mapstructure:"conn_max_lifetime"`
    ConnMaxIdleTime    time.Duration `mapstructure:"conn_max_idle_time"`
}

func NewPostgreSQLConnection(cfg PostgreSQLConfig) (*sqlx.DB, error) {
    dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=require",
        cfg.Host, cfg.Port, cfg.Username, cfg.Password, cfg.Database)

    db, err := sqlx.Connect("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to PostgreSQL: %w", err)
    }

    // Connection pool settings
    db.SetMaxOpenConns(cfg.MaxOpenConns)     // Default: 25
    db.SetMaxIdleConns(cfg.MaxIdleConns)     // Default: 5
    db.SetConnMaxLifetime(cfg.ConnMaxLifetime) // Default: 1 hour
    db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime) // Default: 15 minutes

    return db, nil
}

// MongoDB connection configuration
func NewMongoConnection(cfg MongoConfig) (*mongo.Client, error) {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    clientOptions := options.Client().
        ApplyURI(cfg.URI).
        SetMaxPoolSize(cfg.MaxPoolSize).
        SetMaxConnIdleTime(cfg.MaxConnIdleTime)

    client, err := mongo.Connect(ctx, clientOptions)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
    }

    // Ping to verify connection
    if err := client.Ping(ctx, nil); err != nil {
        return nil, fmt.Errorf("MongoDB ping failed: %w", err)
    }

    return client, nil
}
```

## Data Migration and Schema Management

### Migration System

```go
// Migration interface
type Migration interface {
    Up() error
    Down() error
    Version() string
}

// Example migration
type AddUserProfileColumns struct {
    db *sqlx.DB
}

func (m *AddUserProfileColumns) Up() error {
    query := `
        ALTER TABLE users
        ADD COLUMN IF NOT EXISTS avatar_url TEXT,
        ADD COLUMN IF NOT EXISTS timezone VARCHAR(50) DEFAULT 'UTC',
        ADD COLUMN IF NOT EXISTS language VARCHAR(10) DEFAULT 'en';

        CREATE INDEX IF NOT EXISTS idx_users_language ON users(language);
    `
    _, err := m.db.Exec(query)
    return err
}

func (m *AddUserProfileColumns) Down() error {
    query := `
        ALTER TABLE users
        DROP COLUMN IF EXISTS avatar_url,
        DROP COLUMN IF EXISTS timezone,
        DROP COLUMN IF EXISTS language;

        DROP INDEX IF EXISTS idx_users_language;
    `
    _, err := m.db.Exec(query)
    return err
}

func (m *AddUserProfileColumns) Version() string {
    return "20240115_001_add_user_profile_columns"
}
```

## Backup and Recovery

### Automated Backup Strategy

```bash
#!/bin/bash
# Database backup script

# PostgreSQL backup
pg_dump -h $PG_HOST -U $PG_USER -d $PG_DATABASE \
    --clean --if-exists --create \
    --format=custom \
    --file="backup/postgres_$(date +%Y%m%d_%H%M%S).dump"

# MongoDB backup
mongodump --host $MONGO_HOST \
    --db $MONGO_DATABASE \
    --out "backup/mongodb_$(date +%Y%m%d_%H%M%S)"

# Redis backup
redis-cli --rdb "backup/redis_$(date +%Y%m%d_%H%M%S).rdb"

# Upload to cloud storage
aws s3 sync backup/ s3://sphere-elearning-backups/$(date +%Y/%m/%d)/
```

### Recovery Procedures

```bash
#!/bin/bash
# Database recovery script

# PostgreSQL recovery
pg_restore -h $PG_HOST -U $PG_USER -d $PG_DATABASE \
    --clean --if-exists \
    backup/postgres_backup.dump

# MongoDB recovery
mongorestore --host $MONGO_HOST \
    --db $MONGO_DATABASE \
    --drop \
    backup/mongodb_backup/

# Redis recovery
redis-cli --rdb backup/redis_backup.rdb
```

## Performance Monitoring

### Key Metrics

- **PostgreSQL**: Query performance, connection pool utilization, transaction rates
- **MongoDB**: Document read/write rates, index usage, collection sizes
- **Redis**: Memory usage, hit/miss ratios, eviction rates

### Monitoring Queries

```sql
-- PostgreSQL slow query monitoring
SELECT query, calls, total_time, mean_time, rows
FROM pg_stat_statements
ORDER BY total_time DESC
LIMIT 10;

-- Connection pool monitoring
SELECT
    datname,
    numbackends as active_connections,
    xact_commit as transactions_committed,
    xact_rollback as transactions_rolled_back
FROM pg_stat_database
WHERE datname = 'sphere_elearning';
```

This data persistence architecture ensures reliable, scalable, and performant data storage across all system components with comprehensive backup and monitoring capabilities.
