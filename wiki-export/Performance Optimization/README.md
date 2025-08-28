# Performance Optimization

## Overview

This document outlines comprehensive performance optimization strategies for the Sphere E-learning platform, covering backend services, frontend applications, database tuning, caching strategies, and monitoring approaches.

## Performance Architecture

```mermaid
graph TB
    subgraph "Frontend Optimization"
        CODE_SPLIT[Code Splitting]
        LAZY_LOAD[Lazy Loading]
        SSR[Server-Side Rendering]
        CDN[CDN Distribution]
    end

    subgraph "Backend Optimization"
        CONN_POOL[Connection Pooling]
        CACHE[Redis Caching]
        ASYNC[Async Processing]
        RATE_LIMIT[Rate Limiting]
    end

    subgraph "Database Optimization"
        INDEXES[Database Indexes]
        QUERY_OPT[Query Optimization]
        READ_REP[Read Replicas]
        PARTITIONING[Table Partitioning]
    end

    subgraph "Infrastructure"
        LB[Load Balancing]
        SCALING[Auto Scaling]
        MONITORING[Performance Monitoring]
    end

    CODE_SPLIT --> CDN
    LAZY_LOAD --> SSR
    CONN_POOL --> CACHE
    ASYNC --> RATE_LIMIT
    INDEXES --> QUERY_OPT
    READ_REP --> PARTITIONING
```

## Backend Performance Optimization

### Connection Pool Tuning

```go
// config/database.go
func ConfigureConnectionPool(db *sql.DB, config DatabaseConfig) {
    // Tune connection pool for optimal performance
    db.SetMaxOpenConns(config.MaxOpenConns)     // Default: 25
    db.SetMaxIdleConns(config.MaxIdleConns)     // Default: 5
    db.SetConnMaxLifetime(config.ConnMaxLifetime) // Default: 5 minutes
    db.SetConnMaxIdleTime(config.ConnMaxIdleTime) // Default: 5 minutes
}

// Optimal configuration example
type DatabaseConfig struct {
    MaxOpenConns     int           `env:"DB_MAX_OPEN_CONNS" envDefault:"25"`
    MaxIdleConns     int           `env:"DB_MAX_IDLE_CONNS" envDefault:"5"`
    ConnMaxLifetime  time.Duration `env:"DB_CONN_MAX_LIFETIME" envDefault:"5m"`
    ConnMaxIdleTime  time.Duration `env:"DB_CONN_MAX_IDLE_TIME" envDefault:"5m"`
}
```

### Caching Strategy

```go
// cache/service.go
type CacheService struct {
    redis  *redis.Client
    local  *ristretto.Cache
}

func (c *CacheService) GetWithFallback(ctx context.Context, key string, fetchFn func() (interface{}, error)) (interface{}, error) {
    // 1. Try local cache first (fastest)
    if value, found := c.local.Get(key); found {
        return value, nil
    }

    // 2. Try Redis cache (fast)
    if cached, err := c.redis.Get(ctx, key).Result(); err == nil {
        var result interface{}
        json.Unmarshal([]byte(cached), &result)

        // Store in local cache for next time
        c.local.Set(key, result, 1)
        return result, nil
    }

    // 3. Fetch from source (slowest)
    result, err := fetchFn()
    if err != nil {
        return nil, err
    }

    // Cache in both layers
    resultJSON, _ := json.Marshal(result)
    c.redis.Set(ctx, key, resultJSON, 10*time.Minute)
    c.local.Set(key, result, 1)

    return result, nil
}

// Usage example
func (s *CourseService) GetPopularCourses(ctx context.Context) ([]*Course, error) {
    result, err := s.cache.GetWithFallback(ctx, "popular_courses", func() (interface{}, error) {
        return s.storage.GetPopularCourses(ctx)
    })

    if err != nil {
        return nil, err
    }

    return result.([]*Course), nil
}
```

### Async Processing

```go
// async/processor.go
type AsyncProcessor struct {
    queue   chan AsyncTask
    workers int
}

type AsyncTask struct {
    Type    string
    Payload interface{}
    Handler func(interface{}) error
}

func (p *AsyncProcessor) Start() {
    for i := 0; i < p.workers; i++ {
        go p.worker()
    }
}

func (p *AsyncProcessor) worker() {
    for task := range p.queue {
        if err := task.Handler(task.Payload); err != nil {
            log.Printf("Task execution failed: %v", err)
            // Implement retry logic here
        }
    }
}

func (p *AsyncProcessor) Enqueue(task AsyncTask) {
    select {
    case p.queue <- task:
        // Task queued successfully
    default:
        // Queue is full, handle overflow
        log.Printf("Queue is full, dropping task: %s", task.Type)
    }
}

// Usage in service
func (s *NotificationService) SendEmailAsync(userID string, template string, data map[string]interface{}) {
    s.asyncProcessor.Enqueue(AsyncTask{
        Type: "send_email",
        Payload: EmailPayload{
            UserID:   userID,
            Template: template,
            Data:     data,
        },
        Handler: func(payload interface{}) error {
            return s.emailService.Send(payload.(EmailPayload))
        },
    })
}
```

### Response Compression

```go
// middleware/compression.go
func CompressionMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Skip compression for small responses
        if c.GetHeader("Content-Length") != "" {
            if length, _ := strconv.Atoi(c.GetHeader("Content-Length")); length < 1024 {
                c.Next()
                return
            }
        }

        // Check if client accepts gzip
        if strings.Contains(c.GetHeader("Accept-Encoding"), "gzip") {
            gz, _ := gzip.NewWriterLevel(c.Writer, gzip.BestSpeed)
            defer gz.Close()

            c.Header("Content-Encoding", "gzip")
            c.Writer = &gzipWriter{Writer: gz, ResponseWriter: c.Writer}
        }

        c.Next()
    }
}
```

## Database Performance Optimization

### Index Strategy

```sql
-- Course search optimization
CREATE INDEX CONCURRENTLY idx_courses_search
ON courses USING gin(to_tsvector('english', title || ' ' || description));

-- Enrollment queries optimization
CREATE INDEX CONCURRENTLY idx_enrollments_user_status
ON enrollments (user_id, status)
WHERE deleted_at IS NULL;

-- Progress tracking optimization
CREATE INDEX CONCURRENTLY idx_lesson_progress_user_course
ON lesson_progress (user_id, course_id, lesson_id);

-- Composite index for analytics
CREATE INDEX CONCURRENTLY idx_user_activities_time_user
ON user_activities (created_at DESC, user_id)
WHERE created_at >= NOW() - INTERVAL '30 days';
```

### Query Optimization

```sql
-- Efficient pagination with cursor-based approach
SELECT id, title, created_at
FROM courses
WHERE created_at < $1  -- cursor
AND status = 'published'
ORDER BY created_at DESC, id DESC
LIMIT $2;

-- Optimized course listing with instructor info
SELECT
    c.id, c.title, c.description, c.price,
    u.name as instructor_name, u.avatar as instructor_avatar,
    COUNT(e.id) as enrollment_count,
    AVG(r.rating) as average_rating
FROM courses c
INNER JOIN users u ON c.instructor_id = u.id
LEFT JOIN enrollments e ON c.id = e.course_id AND e.status = 'active'
LEFT JOIN reviews r ON c.id = r.course_id
WHERE c.status = 'published'
GROUP BY c.id, u.id
ORDER BY enrollment_count DESC, c.created_at DESC
LIMIT $1 OFFSET $2;

-- Efficient user progress calculation
WITH user_progress AS (
    SELECT
        e.course_id,
        COUNT(lp.lesson_id) as completed_lessons,
        c.total_lessons,
        ROUND((COUNT(lp.lesson_id)::decimal / c.total_lessons) * 100, 2) as progress_percentage
    FROM enrollments e
    INNER JOIN courses c ON e.course_id = c.id
    LEFT JOIN lesson_progress lp ON e.id = lp.enrollment_id AND lp.completed = true
    WHERE e.user_id = $1 AND e.status = 'active'
    GROUP BY e.course_id, c.total_lessons
)
SELECT * FROM user_progress;
```

### Database Connection Optimization

```go
// storage/optimizations.go
func (s *Storage) BatchInsertEnrollments(ctx context.Context, enrollments []*Enrollment) error {
    // Use batch insert for better performance
    valueStrings := make([]string, 0, len(enrollments))
    valueArgs := make([]interface{}, 0, len(enrollments)*4)

    for i, enrollment := range enrollments {
        valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d)",
            i*4+1, i*4+2, i*4+3, i*4+4))
        valueArgs = append(valueArgs, enrollment.UserID, enrollment.CourseID,
                          enrollment.Status, enrollment.CreatedAt)
    }

    query := fmt.Sprintf(`
        INSERT INTO enrollments (user_id, course_id, status, created_at)
        VALUES %s ON CONFLICT (user_id, course_id) DO NOTHING`,
        strings.Join(valueStrings, ","))

    _, err := s.db.ExecContext(ctx, query, valueArgs...)
    return err
}

// Prepared statement optimization
func (s *Storage) PrepareStatements() error {
    var err error

    s.getUserStmt, err = s.db.Prepare(`
        SELECT id, email, name, roles, created_at
        FROM users WHERE id = $1 AND deleted_at IS NULL`)
    if err != nil {
        return err
    }

    s.getCourseStmt, err = s.db.Prepare(`
        SELECT id, title, description, instructor_id, price, status
        FROM courses WHERE id = $1 AND deleted_at IS NULL`)

    return err
}
```

## Frontend Performance Optimization

### Code Splitting and Lazy Loading

```typescript
// pages/courses/[id]/index.tsx
import dynamic from "next/dynamic";
import { Suspense } from "react";

// Lazy load heavy components
const CoursePlayer = dynamic(() => import("../../../components/CoursePlayer"), {
  loading: () => <CoursePlayerSkeleton />,
  ssr: false, // Disable SSR for heavy interactive components
});

const CourseComments = dynamic(
  () => import("../../../components/CourseComments"),
  {
    loading: () => <CommentsLoading />,
  }
);

export default function CoursePage({ course }: { course: Course }) {
  return (
    <div>
      <CourseHeader course={course} />

      <Suspense fallback={<CoursePlayerSkeleton />}>
        <CoursePlayer courseId={course.id} />
      </Suspense>

      <Suspense fallback={<CommentsLoading />}>
        <CourseComments courseId={course.id} />
      </Suspense>
    </div>
  );
}

// Bundle analysis optimization
// next.config.js
const withBundleAnalyzer = require("@next/bundle-analyzer")({
  enabled: process.env.ANALYZE === "true",
});

module.exports = withBundleAnalyzer({
  experimental: {
    optimizeCss: true,
  },
  webpack: (config, { isServer }) => {
    if (!isServer) {
      // Split vendor libraries
      config.optimization.splitChunks.cacheGroups = {
        ...config.optimization.splitChunks.cacheGroups,
        vendor: {
          test: /[\\/]node_modules[\\/]/,
          name: "vendors",
          chunks: "all",
        },
      };
    }
    return config;
  },
});
```

### Image Optimization

```typescript
// components/OptimizedImage.tsx
import Image from "next/image";
import { useState } from "react";

interface OptimizedImageProps {
  src: string;
  alt: string;
  width: number;
  height: number;
  priority?: boolean;
  className?: string;
}

export const OptimizedImage: React.FC<OptimizedImageProps> = ({
  src,
  alt,
  width,
  height,
  priority = false,
  className,
}) => {
  const [isLoading, setIsLoading] = useState(true);

  return (
    <div className={`relative overflow-hidden ${className}`}>
      <Image
        src={src}
        alt={alt}
        width={width}
        height={height}
        priority={priority}
        quality={85}
        placeholder="blur"
        blurDataURL="data:image/jpeg;base64,/9j/4AAQSkZJRgABAQAAAQABAAD/2wBDAAYEBQYFBAYGBQYHBwYIChAKCgkJChQODwwQFxQYGBcUFhYaHSUfGhsjHBYWICwgIyYnKSopGR8tMC0oMCUoKSj/2wBDAQcHBwoIChMKChMoGhYaKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCj/wAARCAABAAEDASIAAhEBAxEB/8QAFQABAQAAAAAAAAAAAAAAAAAAAAv/xAAUEAEAAAAAAAAAAAAAAAAAAAAA/8QAFQEBAQAAAAAAAAAAAAAAAAAAAAX/xAAUEQEAAAAAAAAAAAAAAAAAAAAA/9oADAMBAAIRAxEAPwCdABmX/9k="
        onLoadingComplete={() => setIsLoading(false)}
        className={`
          transition-opacity duration-300
          ${isLoading ? "opacity-0" : "opacity-100"}
        `}
      />
      {isLoading && (
        <div className="absolute inset-0 bg-gray-200 animate-pulse" />
      )}
    </div>
  );
};
```

### Virtual Scrolling for Large Lists

```typescript
// components/VirtualCourseList.tsx
import { FixedSizeList as List } from "react-window";
import { useMemo } from "react";

interface VirtualCourseListProps {
  courses: Course[];
  onCourseClick: (course: Course) => void;
}

const CourseItem = ({ index, style, data }: any) => (
  <div style={style}>
    <CourseCard
      course={data.courses[index]}
      onClick={() => data.onCourseClick(data.courses[index])}
    />
  </div>
);

export const VirtualCourseList: React.FC<VirtualCourseListProps> = ({
  courses,
  onCourseClick,
}) => {
  const itemData = useMemo(
    () => ({
      courses,
      onCourseClick,
    }),
    [courses, onCourseClick]
  );

  return (
    <List
      height={600}
      itemCount={courses.length}
      itemSize={200}
      itemData={itemData}
      overscanCount={5}
    >
      {CourseItem}
    </List>
  );
};
```

### React Query Optimization

```typescript
// hooks/useCourses.ts
export const useCourses = (filters: CourseFilters) => {
  return useQuery({
    queryKey: ["courses", filters],
    queryFn: () => courseService.getCourses(filters),
    staleTime: 5 * 60 * 1000, // 5 minutes
    cacheTime: 10 * 60 * 1000, // 10 minutes
    keepPreviousData: true,
    select: useCallback((data) => {
      // Only re-render if the data actually changed
      return data.courses;
    }, []),
  });
};

// Prefetch related data
export const useCourseWithRelated = (courseId: string) => {
  const queryClient = useQueryClient();

  const course = useQuery({
    queryKey: ["course", courseId],
    queryFn: () => courseService.getCourse(courseId),
    onSuccess: (courseData) => {
      // Prefetch related courses
      queryClient.prefetchQuery({
        queryKey: ["courses", { category: courseData.category }],
        queryFn: () =>
          courseService.getCourses({ category: courseData.category }),
        staleTime: 5 * 60 * 1000,
      });
    },
  });

  return course;
};
```

## Caching Strategies

### Multi-Level Caching

```go
// cache/multilevel.go
type MultiLevelCache struct {
    l1 *ristretto.Cache  // In-memory cache (fastest)
    l2 *redis.Client     // Redis cache (fast)
    l3 CacheStorage      // Database/external cache (slowest)
}

func (c *MultiLevelCache) Get(ctx context.Context, key string) (interface{}, error) {
    // Level 1: In-memory
    if value, found := c.l1.Get(key); found {
        return value, nil
    }

    // Level 2: Redis
    if cached, err := c.l2.Get(ctx, key).Result(); err == nil {
        var result interface{}
        json.Unmarshal([]byte(cached), &result)

        // Populate L1 cache
        c.l1.Set(key, result, 1)
        return result, nil
    }

    // Level 3: External storage
    if value, err := c.l3.Get(ctx, key); err == nil {
        // Populate both L1 and L2
        valueJSON, _ := json.Marshal(value)
        c.l2.Set(ctx, key, valueJSON, time.Hour)
        c.l1.Set(key, value, 1)
        return value, nil
    }

    return nil, errors.New("cache miss")
}
```

### CDN Configuration

```javascript
// next.config.js
module.exports = {
  images: {
    domains: ["cdn.sphere-elearning.com"],
    loader: "custom",
    loaderFile: "./image-loader.js",
  },

  async headers() {
    return [
      {
        source: "/_next/static/(.*)",
        headers: [
          {
            key: "Cache-Control",
            value: "public, max-age=31536000, immutable",
          },
        ],
      },
      {
        source: "/images/(.*)",
        headers: [
          {
            key: "Cache-Control",
            value: "public, max-age=86400",
          },
        ],
      },
    ];
  },
};

// image-loader.js
export default function cloudflareLoader({ src, width, quality }) {
  const params = [`w=${width}`, `q=${quality || 75}`, "f=auto"];
  return `https://cdn.sphere-elearning.com/cdn-cgi/image/${params.join(
    ","
  )}/${src}`;
}
```

## Monitoring and Metrics

### Performance Monitoring Setup

```go
// monitoring/metrics.go
var (
    httpDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "Duration of HTTP requests.",
        },
        []string{"path", "method", "status_code"},
    )

    dbConnections = prometheus.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "database_connections",
            Help: "Current database connections.",
        },
        []string{"database", "status"},
    )

    cacheHitRate = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "cache_requests_total",
            Help: "Total cache requests.",
        },
        []string{"cache_name", "result"},
    )
)

func MetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        c.Next()

        duration := time.Since(start).Seconds()
        httpDuration.WithLabelValues(
            c.FullPath(),
            c.Request.Method,
            strconv.Itoa(c.Writer.Status()),
        ).Observe(duration)
    }
}
```

### Performance Alerting

```yaml
# monitoring/alerts.yaml
groups:
  - name: performance
    rules:
      - alert: HighResponseTime
        expr: histogram_quantile(0.95, http_request_duration_seconds_bucket) > 1
        for: 5m
        annotations:
          summary: "High response time detected"
          description: "95th percentile response time is {{ $value }}s"

      - alert: DatabaseConnectionsHigh
        expr: database_connections{status="active"} > 20
        for: 2m
        annotations:
          summary: "High database connection usage"
          description: "Active connections: {{ $value }}"

      - alert: CacheHitRateLow
        expr: rate(cache_requests_total{result="hit"}[5m]) / rate(cache_requests_total[5m]) < 0.8
        for: 10m
        annotations:
          summary: "Low cache hit rate"
          description: "Cache hit rate is {{ $value | humanizePercentage }}"
```

## Load Testing and Benchmarking

### k6 Performance Tests

```javascript
// tests/performance/comprehensive-load-test.js
import http from "k6/http";
import { check, sleep } from "k6";
import { Rate, Trend } from "k6/metrics";

// Custom metrics
export let errorRate = new Rate("errors");
export let courseLoadTime = new Trend("course_load_time");

export let options = {
  stages: [
    { duration: "5m", target: 100 }, // Ramp up
    { duration: "10m", target: 100 }, // Steady state
    { duration: "5m", target: 200 }, // Peak load
    { duration: "10m", target: 200 }, // Sustain peak
    { duration: "5m", target: 0 }, // Ramp down
  ],
  thresholds: {
    http_req_duration: ["p(95)<1000"],
    http_req_failed: ["rate<0.05"],
    course_load_time: ["p(95)<2000"],
  },
};

export function setup() {
  // Authenticate and get token
  const loginRes = http.post(`${BASE_URL}/api/v1/auth/login`, {
    email: "loadtest@example.com",
    password: "password123",
  });

  return { token: loginRes.json("data.access_token") };
}

export default function (data) {
  const headers = {
    Authorization: `Bearer ${data.token}`,
    "Content-Type": "application/json",
  };

  // Test course listing
  let res = http.get(`${BASE_URL}/api/v1/courses`, { headers });
  check(res, {
    "course list loaded": (r) => r.status === 200,
    "response time ok": (r) => r.timings.duration < 1000,
  }) || errorRate.add(1);

  if (res.json("data.0.id")) {
    // Test individual course loading
    const courseId = res.json("data.0.id");
    const courseStart = Date.now();

    res = http.get(`${BASE_URL}/api/v1/courses/${courseId}`, { headers });

    const courseTime = Date.now() - courseStart;
    courseLoadTime.add(courseTime);

    check(res, {
      "course details loaded": (r) => r.status === 200,
    }) || errorRate.add(1);
  }

  sleep(Math.random() * 3 + 1); // 1-4 second pause
}
```

## Performance Best Practices

### Backend Performance

1. **Connection Pooling**: Optimize database connection pools
2. **Caching**: Implement multi-level caching strategies
3. **Async Processing**: Use background jobs for heavy operations
4. **Query Optimization**: Use proper indexes and efficient queries
5. **Compression**: Enable response compression for APIs

### Frontend Performance

1. **Code Splitting**: Split bundles by routes and features
2. **Lazy Loading**: Load components and resources on demand
3. **Image Optimization**: Use Next.js Image component with optimization
4. **Caching**: Implement proper browser and CDN caching
5. **Bundle Analysis**: Regular bundle size monitoring

### Database Performance

1. **Indexing Strategy**: Create appropriate indexes for queries
2. **Query Analysis**: Monitor and optimize slow queries
3. **Connection Management**: Proper connection pooling
4. **Read Replicas**: Use read replicas for read-heavy workloads
5. **Monitoring**: Track query performance and resource usage

---

This performance optimization guide ensures the platform can handle high user loads while maintaining excellent user experience and system reliability.
