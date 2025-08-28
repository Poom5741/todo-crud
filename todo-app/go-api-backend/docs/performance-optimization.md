# Performance Optimization Strategy

## Overview
This document outlines comprehensive performance optimization strategies for the Go API backend, including caching, query optimization, concurrency handling, and load balancing.

## 1. Caching Strategy

### 1.1 Multi-Level Caching Architecture

```go
// pkg/cache/cache.go
package cache

import (
    "context"
    "encoding/json"
    "fmt"
    "time"

    "github.com/go-redis/redis/v8"
    "github.com/patrickmn/go-cache"
)

type CacheManager struct {
    redis     *redis.Client
    memory    *cache.Cache
    config    *CacheConfig
}

type CacheConfig struct {
    MemoryTTL    time.Duration
    RedisTTL     time.Duration
    MaxMemoryMB  int
    Compression  bool
}

func NewCacheManager(redisClient *redis.Client, config *CacheConfig) *CacheManager {
    return &CacheManager{
        redis:  redisClient,
        memory: cache.New(config.MemoryTTL, 10*time.Minute),
        config: config,
    }
}

// Get implements L1 (memory) -> L2 (Redis) cache hierarchy
func (cm *CacheManager) Get(ctx context.Context, key string, dest interface{}) error {
    // L1: Check memory cache first
    if data, found := cm.memory.Get(key); found {
        return json.Unmarshal(data.([]byte), dest)
    }

    // L2: Check Redis cache
    data, err := cm.redis.Get(ctx, key).Bytes()
    if err == nil {
        // Store in memory cache for faster access
        cm.memory.Set(key, data, cm.config.MemoryTTL)
        return json.Unmarshal(data, dest)
    }

    return fmt.Errorf("cache miss for key: %s", key)
}

func (cm *CacheManager) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
    data, err := json.Marshal(value)
    if err != nil {
        return err
    }

    // Set in both caches
    cm.memory.Set(key, data, cm.config.MemoryTTL)
    return cm.redis.Set(ctx, key, data, ttl).Err()
}

func (cm *CacheManager) Delete(ctx context.Context, key string) error {
    cm.memory.Delete(key)
    return cm.redis.Del(ctx, key).Err()
}

// Cache warming for frequently accessed data
func (cm *CacheManager) WarmCache(ctx context.Context) error {
    // Warm frequently accessed user data
    activeUsers, err := cm.getActiveUsers(ctx)
    if err != nil {
        return err
    }

    for _, userID := range activeUsers {
        key := fmt.Sprintf("user:%d", userID)
        // Pre-load user data into cache
        // Implementation depends on your user service
    }

    return nil
}
```

### 1.2 Cache Patterns Implementation

```go
// pkg/cache/patterns.go
package cache

import (
    "context"
    "fmt"
    "sync"
    "time"
)

// Cache-Aside Pattern
type CacheAsidePattern struct {
    cache CacheManager
    db    DatabaseInterface
}

func (cap *CacheAsidePattern) GetUser(ctx context.Context, userID int64) (*User, error) {
    key := fmt.Sprintf("user:%d", userID)
    
    var user User
    if err := cap.cache.Get(ctx, key, &user); err == nil {
        return &user, nil
    }

    // Cache miss - fetch from database
    dbUser, err := cap.db.GetUser(ctx, userID)
    if err != nil {
        return nil, err
    }

    // Store in cache for future requests
    cap.cache.Set(ctx, key, dbUser, 1*time.Hour)
    return dbUser, nil
}

// Write-Through Pattern
func (cap *CacheAsidePattern) UpdateUser(ctx context.Context, user *User) error {
    // Update database first
    if err := cap.db.UpdateUser(ctx, user); err != nil {
        return err
    }

    // Update cache
    key := fmt.Sprintf("user:%d", user.ID)
    return cap.cache.Set(ctx, key, user, 1*time.Hour)
}

// Write-Behind Pattern with batching
type WriteBehindCache struct {
    cache       CacheManager
    db          DatabaseInterface
    writeBuffer map[string]interface{}
    mutex       sync.RWMutex
    batchSize   int
    flushTimer  *time.Timer
}

func (wbc *WriteBehindCache) Set(ctx context.Context, key string, value interface{}) error {
    // Immediate cache update
    if err := wbc.cache.Set(ctx, key, value, 1*time.Hour); err != nil {
        return err
    }

    // Buffer for batch write to database
    wbc.mutex.Lock()
    wbc.writeBuffer[key] = value
    
    if len(wbc.writeBuffer) >= wbc.batchSize {
        go wbc.flushBuffer(ctx)
    }
    wbc.mutex.Unlock()

    return nil
}

func (wbc *WriteBehindCache) flushBuffer(ctx context.Context) {
    wbc.mutex.Lock()
    buffer := make(map[string]interface{})
    for k, v := range wbc.writeBuffer {
        buffer[k] = v
    }
    wbc.writeBuffer = make(map[string]interface{})
    wbc.mutex.Unlock()

    // Batch write to database
    for key, value := range buffer {
        // Implement batch database write
        wbc.db.BatchWrite(ctx, key, value)
    }
}
```

## 2. Query Optimization

### 2.1 Database Query Optimization

```go
// pkg/repository/optimized_queries.go
package repository

import (
    "context"
    "database/sql"
    "fmt"
    "strings"

    "github.com/jmoiron/sqlx"
)

type OptimizedUserRepository struct {
    db *sqlx.DB
}

// Optimized pagination with cursor-based approach
func (r *OptimizedUserRepository) GetUsersPaginated(ctx context.Context, cursor string, limit int) ([]*User, string, error) {
    query := `
        SELECT id, email, name, created_at, updated_at
        FROM users 
        WHERE ($1 = '' OR id > $2)
        ORDER BY id ASC 
        LIMIT $3
    `
    
    var cursorID int64
    if cursor != "" {
        // Parse cursor (base64 encoded ID)
        cursorID = parseCursor(cursor)
    }

    var users []*User
    err := r.db.SelectContext(ctx, &users, query, cursor, cursorID, limit+1)
    if err != nil {
        return nil, "", err
    }

    var nextCursor string
    if len(users) > limit {
        nextCursor = encodeCursor(users[limit-1].ID)
        users = users[:limit]
    }

    return users, nextCursor, nil
}

// Optimized search with full-text search and indexes
func (r *OptimizedUserRepository) SearchUsers(ctx context.Context, query string, filters UserFilters) ([]*User, error) {
    var conditions []string
    var args []interface{}
    argIndex := 1

    baseQuery := `
        SELECT u.id, u.email, u.name, u.created_at, u.updated_at,
               ts_rank(to_tsvector('english', u.name || ' ' || u.email), plainto_tsquery('english', $1)) as rank
        FROM users u
        WHERE to_tsvector('english', u.name || ' ' || u.email) @@ plainto_tsquery('english', $1)
    `
    args = append(args, query)
    argIndex++

    // Add filters
    if filters.CreatedAfter != nil {
        conditions = append(conditions, fmt.Sprintf("u.created_at > $%d", argIndex))
        args = append(args, *filters.CreatedAfter)
        argIndex++
    }

    if filters.Status != "" {
        conditions = append(conditions, fmt.Sprintf("u.status = $%d", argIndex))
        args = append(args, filters.Status)
        argIndex++
    }

    if len(conditions) > 0 {
        baseQuery += " AND " + strings.Join(conditions, " AND ")
    }

    baseQuery += " ORDER BY rank DESC, u.created_at DESC LIMIT 50"

    var users []*User
    err := r.db.SelectContext(ctx, &users, baseQuery, args...)
    return users, err
}

// Batch operations for better performance
func (r *OptimizedUserRepository) BatchCreateUsers(ctx context.Context, users []*User) error {
    if len(users) == 0 {
        return nil
    }

    // Use COPY for large batch inserts (PostgreSQL specific)
    if len(users) > 1000 {
        return r.copyInsertUsers(ctx, users)
    }

    // Use multi-value INSERT for smaller batches
    return r.multiValueInsert(ctx, users)
}

func (r *OptimizedUserRepository) multiValueInsert(ctx context.Context, users []*User) error {
    valueStrings := make([]string, 0, len(users))
    valueArgs := make([]interface{}, 0, len(users)*4)
    
    for i, user := range users {
        valueStrings = append(valueStrings, fmt.Sprintf("($%d, $%d, $%d, $%d)", 
            i*4+1, i*4+2, i*4+3, i*4+4))
        valueArgs = append(valueArgs, user.Email, user.Name, user.PasswordHash, user.Status)
    }

    query := fmt.Sprintf(`
        INSERT INTO users (email, name, password_hash, status) 
        VALUES %s
        ON CONFLICT (email) DO NOTHING
    `, strings.Join(valueStrings, ","))

    _, err := r.db.ExecContext(ctx, query, valueArgs...)
    return err
}
```

### 2.2 Connection Pool Optimization

```go
// pkg/database/pool_config.go
package database

import (
    "database/sql"
    "time"

    _ "github.com/lib/pq"
)

type PoolConfig struct {
    MaxOpenConns    int
    MaxIdleConns    int
    ConnMaxLifetime time.Duration
    ConnMaxIdleTime time.Duration
}

func OptimizeConnectionPool(db *sql.DB, config PoolConfig) {
    // Set maximum number of open connections
    db.SetMaxOpenConns(config.MaxOpenConns)
    
    // Set maximum number of idle connections
    db.SetMaxIdleConns(config.MaxIdleConns)
    
    // Set maximum lifetime of connections
    db.SetConnMaxLifetime(config.ConnMaxLifetime)
    
    // Set maximum idle time for connections
    db.SetConnMaxIdleTime(config.ConnMaxIdleTime)
}

// Environment-specific configurations
func GetPoolConfigForEnvironment(env string) PoolConfig {
    switch env {
    case "production":
        return PoolConfig{
            MaxOpenConns:    100,
            MaxIdleConns:    25,
            ConnMaxLifetime: 1 * time.Hour,
            ConnMaxIdleTime: 15 * time.Minute,
        }
    case "staging":
        return PoolConfig{
            MaxOpenConns:    50,
            MaxIdleConns:    10,
            ConnMaxLifetime: 30 * time.Minute,
            ConnMaxIdleTime: 10 * time.Minute,
        }
    default: // development
        return PoolConfig{
            MaxOpenConns:    10,
            MaxIdleConns:    5,
            ConnMaxLifetime: 15 * time.Minute,
            ConnMaxIdleTime: 5 * time.Minute,
        }
    }
}
```

## 3. Concurrency Handling

### 3.1 Worker Pool Pattern

```go
// pkg/worker/pool.go
package worker

import (
    "context"
    "fmt"
    "runtime"
    "sync"
    "time"
)

type Job struct {
    ID      string
    Payload interface{}
    Handler func(context.Context, interface{}) error
}

type Result struct {
    JobID string
    Error error
    Data  interface{}
}

type WorkerPool struct {
    workerCount int
    jobQueue    chan Job
    resultQueue chan Result
    quit        chan bool
    wg          sync.WaitGroup
}

func NewWorkerPool(workerCount int, queueSize int) *WorkerPool {
    if workerCount <= 0 {
        workerCount = runtime.NumCPU()
    }

    return &WorkerPool{
        workerCount: workerCount,
        jobQueue:    make(chan Job, queueSize),
        resultQueue: make(chan Result, queueSize),
        quit:        make(chan bool),
    }
}

func (wp *WorkerPool) Start(ctx context.Context) {
    for i := 0; i < wp.workerCount; i++ {
        wp.wg.Add(1)
        go wp.worker(ctx, i)
    }
}

func (wp *WorkerPool) worker(ctx context.Context, id int) {
    defer wp.wg.Done()
    
    for {
        select {
        case job := <-wp.jobQueue:
            result := Result{
                JobID: job.ID,
                Error: job.Handler(ctx, job.Payload),
            }
            
            select {
            case wp.resultQueue <- result:
            case <-ctx.Done():
                return
            }
            
        case <-wp.quit:
            return
        case <-ctx.Done():
            return
        }
    }
}

func (wp *WorkerPool) Submit(job Job) error {
    select {
    case wp.jobQueue <- job:
        return nil
    default:
        return fmt.Errorf("job queue is full")
    }
}

func (wp *WorkerPool) Results() <-chan Result {
    return wp.resultQueue
}

func (wp *WorkerPool) Stop() {
    close(wp.quit)
    wp.wg.Wait()
    close(wp.jobQueue)
    close(wp.resultQueue)
}
```

### 3.2 Rate Limiting and Circuit Breaker

```go
// pkg/middleware/rate_limiter.go
package middleware

import (
    "context"
    "fmt"
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
    "golang.org/x/time/rate"
)

type RateLimiter struct {
    limiter *rate.Limiter
    burst   int
    rate    rate.Limit
}

func NewRateLimiter(requestsPerSecond float64, burst int) *RateLimiter {
    return &RateLimiter{
        limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burst),
        burst:   burst,
        rate:    rate.Limit(requestsPerSecond),
    }
}

func (rl *RateLimiter) Middleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        if !rl.limiter.Allow() {
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "rate limit exceeded",
                "retry_after": rl.limiter.Reserve().Delay().Seconds(),
            })
            c.Abort()
            return
        }
        c.Next()
    }
}

// Circuit Breaker Pattern
type CircuitBreaker struct {
    maxFailures  int
    resetTimeout time.Duration
    state        CircuitState
    failures     int
    lastFailTime time.Time
    mutex        sync.RWMutex
}

type CircuitState int

const (
    StateClosed CircuitState = iota
    StateOpen
    StateHalfOpen
)

func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration) *CircuitBreaker {
    return &CircuitBreaker{
        maxFailures:  maxFailures,
        resetTimeout: resetTimeout,
        state:        StateClosed,
    }
}

func (cb *CircuitBreaker) Execute(fn func() error) error {
    cb.mutex.Lock()
    defer cb.mutex.Unlock()

    if cb.state == StateOpen {
        if time.Since(cb.lastFailTime) > cb.resetTimeout {
            cb.state = StateHalfOpen
            cb.failures = 0
        } else {
            return fmt.Errorf("circuit breaker is open")
        }
    }

    err := fn()
    if err != nil {
        cb.failures++
        cb.lastFailTime = time.Now()
        
        if cb.failures >= cb.maxFailures {
            cb.state = StateOpen
        }
        return err
    }

    // Success - reset circuit breaker
    cb.failures = 0
    cb.state = StateClosed
    return nil
}
```

## 4. Load Balancing

### 4.1 Application-Level Load Balancing

```go
// pkg/loadbalancer/balancer.go
package loadbalancer

import (
    "context"
    "errors"
    "net/http"
    "net/url"
    "sync"
    "sync/atomic"
    "time"
)

type Backend struct {
    URL          *url.URL
    Alive        bool
    Weight       int
    Connections  int64
    ResponseTime time.Duration
    mutex        sync.RWMutex
}

func (b *Backend) SetAlive(alive bool) {
    b.mutex.Lock()
    b.Alive = alive
    b.mutex.Unlock()
}

func (b *Backend) IsAlive() bool {
    b.mutex.RLock()
    alive := b.Alive
    b.mutex.RUnlock()
    return alive
}

func (b *Backend) AddConnection() {
    atomic.AddInt64(&b.Connections, 1)
}

func (b *Backend) RemoveConnection() {
    atomic.AddInt64(&b.Connections, -1)
}

type LoadBalancer struct {
    backends []*Backend
    current  uint64
    strategy BalancingStrategy
}

type BalancingStrategy int

const (
    RoundRobin BalancingStrategy = iota
    LeastConnections
    WeightedRoundRobin
    ResponseTime
)

func NewLoadBalancer(strategy BalancingStrategy) *LoadBalancer {
    return &LoadBalancer{
        backends: make([]*Backend, 0),
        strategy: strategy,
    }
}

func (lb *LoadBalancer) AddBackend(backend *Backend) {
    lb.backends = append(lb.backends, backend)
}

func (lb *LoadBalancer) NextBackend() (*Backend, error) {
    switch lb.strategy {
    case RoundRobin:
        return lb.roundRobin()
    case LeastConnections:
        return lb.leastConnections()
    case WeightedRoundRobin:
        return lb.weightedRoundRobin()
    case ResponseTime:
        return lb.responseTimeBased()
    default:
        return lb.roundRobin()
    }
}

func (lb *LoadBalancer) roundRobin() (*Backend, error) {
    next := atomic.AddUint64(&lb.current, 1)
    
    for i := 0; i < len(lb.backends); i++ {
        idx := int(next+uint64(i)) % len(lb.backends)
        if lb.backends[idx].IsAlive() {
            return lb.backends[idx], nil
        }
    }
    
    return nil, errors.New("no healthy backends available")
}

func (lb *LoadBalancer) leastConnections() (*Backend, error) {
    var selected *Backend
    minConnections := int64(^uint64(0) >> 1) // Max int64
    
    for _, backend := range lb.backends {
        if backend.IsAlive() && atomic.LoadInt64(&backend.Connections) < minConnections {
            minConnections = atomic.LoadInt64(&backend.Connections)
            selected = backend
        }
    }
    
    if selected == nil {
        return nil, errors.New("no healthy backends available")
    }
    
    return selected, nil
}

func (lb *LoadBalancer) weightedRoundRobin() (*Backend, error) {
    totalWeight := 0
    for _, backend := range lb.backends {
        if backend.IsAlive() {
            totalWeight += backend.Weight
        }
    }
    
    if totalWeight == 0 {
        return nil, errors.New("no healthy backends available")
    }
    
    next := atomic.AddUint64(&lb.current, 1)
    target := int(next) % totalWeight
    
    currentWeight := 0
    for _, backend := range lb.backends {
        if backend.IsAlive() {
            currentWeight += backend.Weight
            if currentWeight > target {
                return backend, nil
            }
        }
    }
    
    return nil, errors.New("no healthy backends available")
}

func (lb *LoadBalancer) responseTimeBased() (*Backend, error) {
    var selected *Backend
    minResponseTime := time.Duration(^uint64(0) >> 1) // Max duration
    
    for _, backend := range lb.backends {
        if backend.IsAlive() && backend.ResponseTime < minResponseTime {
            minResponseTime = backend.ResponseTime
            selected = backend
        }
    }
    
    if selected == nil {
        return nil, errors.New("no healthy backends available")
    }
    
    return selected, nil
}

// Health check for backends
func (lb *LoadBalancer) HealthCheck(ctx context.Context) {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            for _, backend := range lb.backends {
                go lb.checkBackendHealth(backend)
            }
        case <-ctx.Done():
            return
        }
    }
}

func (lb *LoadBalancer) checkBackendHealth(backend *Backend) {
    client := &http.Client{
        Timeout: 5 * time.Second,
    }
    
    start := time.Now()
    resp, err := client.Get(backend.URL.String() + "/health")
    duration := time.Since(start)
    
    if err != nil || resp.StatusCode != http.StatusOK {
        backend.SetAlive(false)
    } else {
        backend.SetAlive(true)
        backend.ResponseTime = duration
    }
    
    if resp != nil {
        resp.Body.Close()
    }
}
```

### 4.2 Nginx Configuration for Load Balancing

```nginx
# /etc/nginx/conf.d/api-loadbalancer.conf
upstream api_backend {
    least_conn;
    
    # Backend servers
    server api-1:8080 weight=3 max_fails=3 fail_timeout=30s;
    server api-2:8080 weight=3 max_fails=3 fail_timeout=30s;
    server api-3:8080 weight=2 max_fails=3 fail_timeout=30s;
    
    # Health check
    keepalive 32;
}

server {
    listen 80;
    server_name api.example.com;
    
    # Rate limiting
    limit_req_zone $binary_remote_addr zone=api_limit:10m rate=10r/s;
    
    location / {
        limit_req zone=api_limit burst=20 nodelay;
        
        proxy_pass http://api_backend;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        
        # Connection settings
        proxy_connect_timeout 5s;
        proxy_send_timeout 60s;
        proxy_read_timeout 60s;
        
        # Buffer settings
        proxy_buffering on;
        proxy_buffer_size 4k;
        proxy_buffers 8 4k;
        
        # Health check
        proxy_next_upstream error timeout invalid_header http_500 http_502 http_503;
    }
    
    location /health {
        access_log off;
        return 200 "healthy\n";
        add_header Content-Type text/plain;
    }
}
```

## 5. Performance Monitoring

### 5.1 Metrics Collection

```go
// pkg/metrics/performance.go
package metrics

import (
    "context"
    "runtime"
    "time"

    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

var (
    // HTTP metrics
    httpRequestDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "http_request_duration_seconds",
            Help: "Duration of HTTP requests in seconds",
            Buckets: []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
        },
        []string{"method", "endpoint", "status_code"},
    )
    
    httpRequestsTotal = promauto.NewCounterVec(
        prometheus.CounterOpts{
            Name: "http_requests_total",
            Help: "Total number of HTTP requests",
        },
        []string{"method", "endpoint", "status_code"},
    )
    
    // Database metrics
    dbConnectionsActive = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "db_connections_active",
            Help: "Number of active database connections",
        },
    )
    
    dbQueryDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "db_query_duration_seconds",
            Help: "Duration of database queries in seconds",
            Buckets: []float64{.001, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
        },
        []string{"query_type", "table"},
    )
    
    // Cache metrics
    cacheHitRatio = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "cache_hit_ratio",
            Help: "Cache hit ratio",
        },
        []string{"cache_type"},
    )
    
    cacheOperationDuration = promauto.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "cache_operation_duration_seconds",
            Help: "Duration of cache operations in seconds",
            Buckets: []float64{.0001, .0005, .001, .005, .01, .025, .05, .1},
        },
        []string{"operation", "cache_type"},
    )
    
    // Application metrics
    goroutinesActive = promauto.NewGauge(
        prometheus.GaugeOpts{
            Name: "goroutines_active",
            Help: "Number of active goroutines",
        },
    )
    
    memoryUsage = promauto.NewGaugeVec(
        prometheus.GaugeOpts{
            Name: "memory_usage_bytes",
            Help: "Memory usage in bytes",
        },
        []string{"type"},
    )
)

// Performance monitoring service
type PerformanceMonitor struct {
    ctx    context.Context
    cancel context.CancelFunc
}

func NewPerformanceMonitor() *PerformanceMonitor {
    ctx, cancel := context.WithCancel(context.Background())
    return &PerformanceMonitor{
        ctx:    ctx,
        cancel: cancel,
    }
}

func (pm *PerformanceMonitor) Start() {
    go pm.collectSystemMetrics()
}

func (pm *PerformanceMonitor) Stop() {
    pm.cancel()
}

func (pm *PerformanceMonitor) collectSystemMetrics() {
    ticker := time.NewTicker(15 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            // Collect goroutine count
            goroutinesActive.Set(float64(runtime.NumGoroutine()))
            
            // Collect memory statistics
            var m runtime.MemStats
            runtime.ReadMemStats(&m)
            
            memoryUsage.WithLabelValues("heap_alloc").Set(float64(m.HeapAlloc))
            memoryUsage.WithLabelValues("heap_sys").Set(float64(m.HeapSys))
            memoryUsage.WithLabelValues("stack_inuse").Set(float64(m.StackInuse))
            
        case <-pm.ctx.Done():
            return
        }
    }
}

// Middleware for HTTP metrics
func HTTPMetricsMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        duration := time.Since(start)
        statusCode := c.Writer.Status()
        
        httpRequestDuration.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
            fmt.Sprintf("%d", statusCode),
        ).Observe(duration.Seconds())
        
        httpRequestsTotal.WithLabelValues(
            c.Request.Method,
            c.FullPath(),
            fmt.Sprintf("%d", statusCode),
        ).Inc()
    }
}
```

## 6. Implementation Timeline

### Phase 1: Foundation (Week 1-2)
- [ ] Implement basic caching layer with Redis
- [ ] Set up connection pool optimization
- [ ] Implement basic rate limiting
- [ ] Set up performance monitoring

### Phase 2: Advanced Caching (Week 3-4)
- [ ] Implement multi-level caching
- [ ] Add cache warming strategies
- [ ] Implement write-behind caching
- [ ] Add cache invalidation patterns

### Phase 3: Concurrency & Load Balancing (Week 5-6)
- [ ] Implement worker pool pattern
- [ ] Add circuit breaker pattern
- [ ] Set up application-level load balancing
- [ ] Configure Nginx load balancing

### Phase 4: Query Optimization (Week 7-8)
- [ ] Implement optimized database queries
- [ ] Add batch operations
- [ ] Implement cursor-based pagination
- [ ] Add full-text search optimization

### Phase 5: Monitoring & Tuning (Week 9-10)
- [ ] Complete metrics collection
- [ ] Set up performance dashboards
- [ ] Implement automated performance testing
- [ ] Fine-tune all optimizations

## 7. Performance Benchmarks

### Target Performance Metrics
- **Response Time**: < 100ms for 95th percentile
- **Throughput**: > 10,000 requests/second
- **Cache Hit Ratio**: > 90% for frequently accessed data
- **Database Connection Utilization**: < 80%
- **Memory Usage**: < 2GB per instance
- **CPU Usage**: < 70% under normal load

### Load Testing Configuration

```yaml
# k6-load-test.js
import http from 'k6/http';
import { check, sleep } from 'k6';

export let options = {
  stages: [
    { duration: '2m', target: 100 },   // Ramp up
    { duration: '5m', target: 100 },   // Stay at 100 users
    { duration: '2m', target: 200 },   // Ramp up to 200 users
    { duration: '5m', target: 200 },   // Stay at 200 users
    { duration: '2m', target: 0 },     // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<100'],  // 95% of requests under 100ms
    http_req_failed: ['rate<0.01'],    // Error rate under 1%
  },
};

export default function() {
  let response = http.get('http://api.example.com/api/v1/users');
  check(response, {
    'status is 200': (r) => r.status === 200,
    'response time < 100ms': (r) => r.timings.duration < 100,
  });
  sleep(1);
}
```

This comprehensive performance optimization strategy provides a solid foundation for building a high-performance Go API backend with excellent scalability and reliability characteristics.