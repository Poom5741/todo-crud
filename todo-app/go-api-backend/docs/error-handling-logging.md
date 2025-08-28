# Error Handling & Logging Implementation

## Overview
This document outlines the implementation of structured error handling, comprehensive logging strategy, monitoring integration, and alerting thresholds for the Go-based API backend.

## Error Handling Strategy

### Error Types and Structure

#### Custom Error Types
```go
// pkg/errors/types.go
package errors

import (
    "fmt"
    "net/http"
    "time"
)

// ErrorCode represents application-specific error codes
type ErrorCode string

const (
    // Authentication errors
    ErrCodeUnauthorized     ErrorCode = "UNAUTHORIZED"
    ErrCodeForbidden        ErrorCode = "FORBIDDEN"
    ErrCodeInvalidToken     ErrorCode = "INVALID_TOKEN"
    ErrCodeExpiredToken     ErrorCode = "EXPIRED_TOKEN"
    
    // Validation errors
    ErrCodeValidation       ErrorCode = "VALIDATION_ERROR"
    ErrCodeInvalidInput     ErrorCode = "INVALID_INPUT"
    ErrCodeMissingField     ErrorCode = "MISSING_FIELD"
    
    // Resource errors
    ErrCodeNotFound         ErrorCode = "NOT_FOUND"
    ErrCodeAlreadyExists    ErrorCode = "ALREADY_EXISTS"
    ErrCodeConflict         ErrorCode = "CONFLICT"
    
    // System errors
    ErrCodeInternal         ErrorCode = "INTERNAL_ERROR"
    ErrCodeDatabase         ErrorCode = "DATABASE_ERROR"
    ErrCodeExternal         ErrorCode = "EXTERNAL_SERVICE_ERROR"
    ErrCodeTimeout          ErrorCode = "TIMEOUT"
    ErrCodeRateLimit        ErrorCode = "RATE_LIMIT_EXCEEDED"
)

// AppError represents a structured application error
type AppError struct {
    Code       ErrorCode              `json:"code"`
    Message    string                 `json:"message"`
    Details    map[string]interface{} `json:"details,omitempty"`
    Timestamp  time.Time              `json:"timestamp"`
    RequestID  string                 `json:"request_id,omitempty"`
    UserID     string                 `json:"user_id,omitempty"`
    HTTPStatus int                    `json:"-"`
    Err        error                  `json:"-"`
}

func (e *AppError) Error() string {
    if e.Err != nil {
        return fmt.Sprintf("%s: %s (caused by: %v)", e.Code, e.Message, e.Err)
    }
    return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
    return e.Err
}

// ValidationError represents field validation errors
type ValidationError struct {
    Field   string `json:"field"`
    Value   interface{} `json:"value,omitempty"`
    Message string `json:"message"`
    Code    string `json:"code"`
}

// ErrorResponse represents the API error response format
type ErrorResponse struct {
    Error struct {
        Code       ErrorCode         `json:"code"`
        Message    string            `json:"message"`
        Details    map[string]interface{} `json:"details,omitempty"`
        Timestamp  time.Time         `json:"timestamp"`
        RequestID  string            `json:"request_id,omitempty"`
        Validation []ValidationError `json:"validation,omitempty"`
    } `json:"error"`
}
```

#### Error Factory Functions
```go
// pkg/errors/factory.go
package errors

import (
    "fmt"
    "net/http"
    "time"
)

// NewAppError creates a new application error
func NewAppError(code ErrorCode, message string, err error) *AppError {
    return &AppError{
        Code:      code,
        Message:   message,
        Err:       err,
        Timestamp: time.Now(),
        HTTPStatus: getHTTPStatus(code),
    }
}

// NewValidationError creates a validation error
func NewValidationError(message string, validationErrors []ValidationError) *AppError {
    details := map[string]interface{}{
        "validation_errors": validationErrors,
    }
    
    return &AppError{
        Code:       ErrCodeValidation,
        Message:    message,
        Details:    details,
        Timestamp:  time.Now(),
        HTTPStatus: http.StatusBadRequest,
    }
}

// Predefined error constructors
func NotFound(resource string, id string) *AppError {
    return NewAppError(
        ErrCodeNotFound,
        fmt.Sprintf("%s with id '%s' not found", resource, id),
        nil,
    )
}

func Unauthorized(message string) *AppError {
    if message == "" {
        message = "Authentication required"
    }
    return NewAppError(ErrCodeUnauthorized, message, nil)
}

func Forbidden(message string) *AppError {
    if message == "" {
        message = "Access denied"
    }
    return NewAppError(ErrCodeForbidden, message, nil)
}

func Internal(message string, err error) *AppError {
    if message == "" {
        message = "Internal server error"
    }
    return NewAppError(ErrCodeInternal, message, err)
}

func Database(operation string, err error) *AppError {
    return NewAppError(
        ErrCodeDatabase,
        fmt.Sprintf("Database operation failed: %s", operation),
        err,
    )
}

func getHTTPStatus(code ErrorCode) int {
    switch code {
    case ErrCodeUnauthorized, ErrCodeInvalidToken, ErrCodeExpiredToken:
        return http.StatusUnauthorized
    case ErrCodeForbidden:
        return http.StatusForbidden
    case ErrCodeValidation, ErrCodeInvalidInput, ErrCodeMissingField:
        return http.StatusBadRequest
    case ErrCodeNotFound:
        return http.StatusNotFound
    case ErrCodeAlreadyExists, ErrCodeConflict:
        return http.StatusConflict
    case ErrCodeTimeout:
        return http.StatusRequestTimeout
    case ErrCodeRateLimit:
        return http.StatusTooManyRequests
    default:
        return http.StatusInternalServerError
    }
}
```

### Error Handling Middleware

#### Global Error Handler
```go
// internal/middleware/error.go
package middleware

import (
    "net/http"
    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
    "todo-api/pkg/errors"
    "todo-api/pkg/logger"
)

type ErrorMiddleware struct {
    logger logger.Logger
}

func NewErrorMiddleware(logger logger.Logger) *ErrorMiddleware {
    return &ErrorMiddleware{
        logger: logger,
    }
}

func (m *ErrorMiddleware) Handler() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Add request ID to context
        requestID := c.GetHeader("X-Request-ID")
        if requestID == "" {
            requestID = uuid.New().String()
        }
        c.Set("request_id", requestID)
        c.Header("X-Request-ID", requestID)
        
        // Process request
        c.Next()
        
        // Handle errors
        if len(c.Errors) > 0 {
            err := c.Errors.Last().Err
            m.handleError(c, err, requestID)
        }
    }
}

func (m *ErrorMiddleware) handleError(c *gin.Context, err error, requestID string) {
    var appErr *errors.AppError
    
    // Check if it's already an AppError
    if errors.As(err, &appErr) {
        appErr.RequestID = requestID
        if userID, exists := c.Get("user_id"); exists {
            appErr.UserID = userID.(string)
        }
    } else {
        // Convert unknown errors to internal errors
        appErr = errors.Internal("An unexpected error occurred", err)
        appErr.RequestID = requestID
    }
    
    // Log the error
    m.logError(c, appErr)
    
    // Send error response
    response := m.buildErrorResponse(appErr)
    c.JSON(appErr.HTTPStatus, response)
}

func (m *ErrorMiddleware) logError(c *gin.Context, appErr *errors.AppError) {
    fields := logger.Fields{
        "error_code":    appErr.Code,
        "error_message": appErr.Message,
        "request_id":    appErr.RequestID,
        "user_id":       appErr.UserID,
        "method":        c.Request.Method,
        "path":          c.Request.URL.Path,
        "user_agent":    c.Request.UserAgent(),
        "ip":            c.ClientIP(),
    }
    
    if appErr.Details != nil {
        fields["error_details"] = appErr.Details
    }
    
    // Log level based on error type
    switch appErr.HTTPStatus {
    case http.StatusInternalServerError:
        if appErr.Err != nil {
            fields["underlying_error"] = appErr.Err.Error()
        }
        m.logger.Error("Internal server error", fields)
    case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound:
        m.logger.Warn("Client error", fields)
    default:
        m.logger.Info("Request error", fields)
    }
}

func (m *ErrorMiddleware) buildErrorResponse(appErr *errors.AppError) *errors.ErrorResponse {
    response := &errors.ErrorResponse{}
    response.Error.Code = appErr.Code
    response.Error.Message = appErr.Message
    response.Error.Timestamp = appErr.Timestamp
    response.Error.RequestID = appErr.RequestID
    
    if appErr.Details != nil {
        response.Error.Details = appErr.Details
        
        // Extract validation errors if present
        if validationErrors, ok := appErr.Details["validation_errors"].([]errors.ValidationError); ok {
            response.Error.Validation = validationErrors
        }
    }
    
    return response
}
```

## Logging Strategy

### Logger Interface and Implementation

#### Logger Interface
```go
// pkg/logger/interface.go
package logger

import "context"

type Level string

const (
    LevelDebug Level = "debug"
    LevelInfo  Level = "info"
    LevelWarn  Level = "warn"
    LevelError Level = "error"
    LevelFatal Level = "fatal"
)

type Fields map[string]interface{}

type Logger interface {
    Debug(msg string, fields ...Fields)
    Info(msg string, fields ...Fields)
    Warn(msg string, fields ...Fields)
    Error(msg string, fields ...Fields)
    Fatal(msg string, fields ...Fields)
    
    WithContext(ctx context.Context) Logger
    WithFields(fields Fields) Logger
    WithField(key string, value interface{}) Logger
}

type Config struct {
    Level      Level  `json:"level" yaml:"level"`
    Format     string `json:"format" yaml:"format"` // json, text
    Output     string `json:"output" yaml:"output"` // stdout, stderr, file
    FilePath   string `json:"file_path" yaml:"file_path"`
    MaxSize    int    `json:"max_size" yaml:"max_size"`       // MB
    MaxBackups int    `json:"max_backups" yaml:"max_backups"`
    MaxAge     int    `json:"max_age" yaml:"max_age"`          // days
    Compress   bool   `json:"compress" yaml:"compress"`
}
```

#### Structured Logger Implementation
```go
// pkg/logger/structured.go
package logger

import (
    "context"
    "io"
    "os"
    "path/filepath"
    "time"
    
    "github.com/sirupsen/logrus"
    "gopkg.in/natefinch/lumberjack.v2"
)

type structuredLogger struct {
    logger *logrus.Logger
    entry  *logrus.Entry
}

func NewStructuredLogger(config *Config) Logger {
    logger := logrus.New()
    
    // Set log level
    level, err := logrus.ParseLevel(string(config.Level))
    if err != nil {
        level = logrus.InfoLevel
    }
    logger.SetLevel(level)
    
    // Set formatter
    if config.Format == "json" {
        logger.SetFormatter(&logrus.JSONFormatter{
            TimestampFormat: time.RFC3339,
            FieldMap: logrus.FieldMap{
                logrus.FieldKeyTime:  "timestamp",
                logrus.FieldKeyLevel: "level",
                logrus.FieldKeyMsg:   "message",
            },
        })
    } else {
        logger.SetFormatter(&logrus.TextFormatter{
            TimestampFormat: time.RFC3339,
            FullTimestamp:   true,
        })
    }
    
    // Set output
    logger.SetOutput(getOutput(config))
    
    return &structuredLogger{
        logger: logger,
        entry:  logger.WithFields(logrus.Fields{}),
    }
}

func getOutput(config *Config) io.Writer {
    switch config.Output {
    case "stderr":
        return os.Stderr
    case "file":
        if config.FilePath == "" {
            config.FilePath = "logs/app.log"
        }
        
        // Ensure directory exists
        dir := filepath.Dir(config.FilePath)
        os.MkdirAll(dir, 0755)
        
        return &lumberjack.Logger{
            Filename:   config.FilePath,
            MaxSize:    config.MaxSize,
            MaxBackups: config.MaxBackups,
            MaxAge:     config.MaxAge,
            Compress:   config.Compress,
        }
    default:
        return os.Stdout
    }
}

func (l *structuredLogger) Debug(msg string, fields ...Fields) {
    l.entry.WithFields(l.mergeFields(fields...)).Debug(msg)
}

func (l *structuredLogger) Info(msg string, fields ...Fields) {
    l.entry.WithFields(l.mergeFields(fields...)).Info(msg)
}

func (l *structuredLogger) Warn(msg string, fields ...Fields) {
    l.entry.WithFields(l.mergeFields(fields...)).Warn(msg)
}

func (l *structuredLogger) Error(msg string, fields ...Fields) {
    l.entry.WithFields(l.mergeFields(fields...)).Error(msg)
}

func (l *structuredLogger) Fatal(msg string, fields ...Fields) {
    l.entry.WithFields(l.mergeFields(fields...)).Fatal(msg)
}

func (l *structuredLogger) WithContext(ctx context.Context) Logger {
    fields := logrus.Fields{}
    
    // Extract common context values
    if requestID := ctx.Value("request_id"); requestID != nil {
        fields["request_id"] = requestID
    }
    if userID := ctx.Value("user_id"); userID != nil {
        fields["user_id"] = userID
    }
    if traceID := ctx.Value("trace_id"); traceID != nil {
        fields["trace_id"] = traceID
    }
    
    return &structuredLogger{
        logger: l.logger,
        entry:  l.entry.WithFields(fields),
    }
}

func (l *structuredLogger) WithFields(fields Fields) Logger {
    return &structuredLogger{
        logger: l.logger,
        entry:  l.entry.WithFields(logrus.Fields(fields)),
    }
}

func (l *structuredLogger) WithField(key string, value interface{}) Logger {
    return &structuredLogger{
        logger: l.logger,
        entry:  l.entry.WithField(key, value),
    }
}

func (l *structuredLogger) mergeFields(fields ...Fields) logrus.Fields {
    merged := logrus.Fields{}
    for _, f := range fields {
        for k, v := range f {
            merged[k] = v
        }
    }
    return merged
}
```

### Request Logging Middleware

```go
// internal/middleware/logging.go
package middleware

import (
    "bytes"
    "io"
    "time"
    
    "github.com/gin-gonic/gin"
    "todo-api/pkg/logger"
)

type LoggingMiddleware struct {
    logger logger.Logger
}

func NewLoggingMiddleware(logger logger.Logger) *LoggingMiddleware {
    return &LoggingMiddleware{
        logger: logger,
    }
}

func (m *LoggingMiddleware) Handler() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        // Capture request body for logging (if needed)
        var requestBody []byte
        if c.Request.Body != nil {
            requestBody, _ = io.ReadAll(c.Request.Body)
            c.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
        }
        
        // Create response writer wrapper to capture response
        writer := &responseWriter{
            ResponseWriter: c.Writer,
            body:          &bytes.Buffer{},
        }
        c.Writer = writer
        
        // Process request
        c.Next()
        
        // Calculate duration
        duration := time.Since(start)
        
        // Prepare log fields
        fields := logger.Fields{
            "method":        c.Request.Method,
            "path":          c.Request.URL.Path,
            "query":         c.Request.URL.RawQuery,
            "status":        c.Writer.Status(),
            "duration_ms":   duration.Milliseconds(),
            "user_agent":    c.Request.UserAgent(),
            "ip":            c.ClientIP(),
            "request_size":  c.Request.ContentLength,
            "response_size": writer.body.Len(),
        }
        
        if requestID, exists := c.Get("request_id"); exists {
            fields["request_id"] = requestID
        }
        
        if userID, exists := c.Get("user_id"); exists {
            fields["user_id"] = userID
        }
        
        // Log request body for POST/PUT/PATCH (be careful with sensitive data)
        if len(requestBody) > 0 && shouldLogRequestBody(c.Request.Method, c.Request.URL.Path) {
            fields["request_body"] = string(requestBody)
        }
        
        // Log response body for errors (be careful with sensitive data)
        if c.Writer.Status() >= 400 && shouldLogResponseBody(c.Request.URL.Path) {
            fields["response_body"] = writer.body.String()
        }
        
        // Choose log level based on status code
        status := c.Writer.Status()
        switch {
        case status >= 500:
            m.logger.Error("Server error", fields)
        case status >= 400:
            m.logger.Warn("Client error", fields)
        case status >= 300:
            m.logger.Info("Redirect", fields)
        default:
            m.logger.Info("Request completed", fields)
        }
    }
}

type responseWriter struct {
    gin.ResponseWriter
    body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
    w.body.Write(b)
    return w.ResponseWriter.Write(b)
}

func shouldLogRequestBody(method, path string) bool {
    // Don't log request body for sensitive endpoints
    sensitiveEndpoints := []string{
        "/auth/login",
        "/auth/register",
        "/auth/reset-password",
    }
    
    for _, endpoint := range sensitiveEndpoints {
        if path == endpoint {
            return false
        }
    }
    
    return method == "POST" || method == "PUT" || method == "PATCH"
}

func shouldLogResponseBody(path string) bool {
    // Only log response body for non-sensitive endpoints
    return path != "/auth/login" && path != "/auth/register"
}
```

## Monitoring Integration

### Metrics Collection

#### Prometheus Metrics
```go
// pkg/metrics/prometheus.go
package metrics

import (
    "strconv"
    "time"
    
    "github.com/prometheus/client_golang/prometheus"
    "github.com/prometheus/client_golang/prometheus/promauto"
)

type PrometheusMetrics struct {
    requestsTotal     *prometheus.CounterVec
    requestDuration   *prometheus.HistogramVec
    errorsTotal       *prometheus.CounterVec
    activeConnections prometheus.Gauge
    dbConnections     *prometheus.GaugeVec
}

func NewPrometheusMetrics() *PrometheusMetrics {
    return &PrometheusMetrics{
        requestsTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "http_requests_total",
                Help: "Total number of HTTP requests",
            },
            []string{"method", "path", "status"},
        ),
        requestDuration: promauto.NewHistogramVec(
            prometheus.HistogramOpts{
                Name:    "http_request_duration_seconds",
                Help:    "HTTP request duration in seconds",
                Buckets: prometheus.DefBuckets,
            },
            []string{"method", "path"},
        ),
        errorsTotal: promauto.NewCounterVec(
            prometheus.CounterOpts{
                Name: "errors_total",
                Help: "Total number of errors by type",
            },
            []string{"error_code", "error_type"},
        ),
        activeConnections: promauto.NewGauge(
            prometheus.GaugeOpts{
                Name: "active_connections",
                Help: "Number of active connections",
            },
        ),
        dbConnections: promauto.NewGaugeVec(
            prometheus.GaugeOpts{
                Name: "database_connections",
                Help: "Number of database connections",
            },
            []string{"database", "state"},
        ),
    }
}

func (m *PrometheusMetrics) RecordRequest(method, path string, status int, duration time.Duration) {
    m.requestsTotal.WithLabelValues(method, path, strconv.Itoa(status)).Inc()
    m.requestDuration.WithLabelValues(method, path).Observe(duration.Seconds())
}

func (m *PrometheusMetrics) RecordError(errorCode, errorType string) {
    m.errorsTotal.WithLabelValues(errorCode, errorType).Inc()
}

func (m *PrometheusMetrics) SetActiveConnections(count int) {
    m.activeConnections.Set(float64(count))
}

func (m *PrometheusMetrics) SetDatabaseConnections(database, state string, count int) {
    m.dbConnections.WithLabelValues(database, state).Set(float64(count))
}
```

#### Metrics Middleware
```go
// internal/middleware/metrics.go
package middleware

import (
    "strconv"
    "time"
    
    "github.com/gin-gonic/gin"
    "todo-api/pkg/metrics"
)

type MetricsMiddleware struct {
    metrics *metrics.PrometheusMetrics
}

func NewMetricsMiddleware(metrics *metrics.PrometheusMetrics) *MetricsMiddleware {
    return &MetricsMiddleware{
        metrics: metrics,
    }
}

func (m *MetricsMiddleware) Handler() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()
        
        // Increment active connections
        m.metrics.SetActiveConnections(1) // This would need proper tracking
        
        c.Next()
        
        // Record metrics
        duration := time.Since(start)
        status := c.Writer.Status()
        
        m.metrics.RecordRequest(
            c.Request.Method,
            c.FullPath(), // Use route pattern instead of actual path
            status,
            duration,
        )
        
        // Record errors if any
        if len(c.Errors) > 0 {
            // Extract error information and record
            m.metrics.RecordError("unknown", "application")
        }
    }
}
```

### Health Checks

```go
// pkg/health/checker.go
package health

import (
    "context"
    "database/sql"
    "fmt"
    "time"
    
    "github.com/go-redis/redis/v8"
)

type Status string

const (
    StatusHealthy   Status = "healthy"
    StatusUnhealthy Status = "unhealthy"
    StatusDegraded  Status = "degraded"
)

type CheckResult struct {
    Name      string        `json:"name"`
    Status    Status        `json:"status"`
    Message   string        `json:"message,omitempty"`
    Duration  time.Duration `json:"duration"`
    Timestamp time.Time     `json:"timestamp"`
}

type HealthReport struct {
    Status    Status        `json:"status"`
    Timestamp time.Time     `json:"timestamp"`
    Duration  time.Duration `json:"duration"`
    Checks    []CheckResult `json:"checks"`
}

type Checker interface {
    Check(ctx context.Context) *CheckResult
}

type HealthChecker struct {
    checkers map[string]Checker
}

func NewHealthChecker() *HealthChecker {
    return &HealthChecker{
        checkers: make(map[string]Checker),
    }
}

func (h *HealthChecker) AddChecker(name string, checker Checker) {
    h.checkers[name] = checker
}

func (h *HealthChecker) Check(ctx context.Context) *HealthReport {
    start := time.Now()
    report := &HealthReport{
        Timestamp: start,
        Checks:    make([]CheckResult, 0, len(h.checkers)),
    }
    
    overallStatus := StatusHealthy
    
    for name, checker := range h.checkers {
        result := checker.Check(ctx)
        result.Name = name
        report.Checks = append(report.Checks, *result)
        
        if result.Status == StatusUnhealthy {
            overallStatus = StatusUnhealthy
        } else if result.Status == StatusDegraded && overallStatus == StatusHealthy {
            overallStatus = StatusDegraded
        }
    }
    
    report.Status = overallStatus
    report.Duration = time.Since(start)
    
    return report
}

// Database health checker
type DatabaseChecker struct {
    db *sql.DB
}

func NewDatabaseChecker(db *sql.DB) *DatabaseChecker {
    return &DatabaseChecker{db: db}
}

func (c *DatabaseChecker) Check(ctx context.Context) *CheckResult {
    start := time.Now()
    
    err := c.db.PingContext(ctx)
    duration := time.Since(start)
    
    if err != nil {
        return &CheckResult{
            Status:    StatusUnhealthy,
            Message:   fmt.Sprintf("Database ping failed: %v", err),
            Duration:  duration,
            Timestamp: start,
        }
    }
    
    return &CheckResult{
        Status:    StatusHealthy,
        Message:   "Database is accessible",
        Duration:  duration,
        Timestamp: start,
    }
}

// Redis health checker
type RedisChecker struct {
    client *redis.Client
}

func NewRedisChecker(client *redis.Client) *RedisChecker {
    return &RedisChecker{client: client}
}

func (c *RedisChecker) Check(ctx context.Context) *CheckResult {
    start := time.Now()
    
    _, err := c.client.Ping(ctx).Result()
    duration := time.Since(start)
    
    if err != nil {
        return &CheckResult{
            Status:    StatusUnhealthy,
            Message:   fmt.Sprintf("Redis ping failed: %v", err),
            Duration:  duration,
            Timestamp: start,
        }
    }
    
    return &CheckResult{
        Status:    StatusHealthy,
        Message:   "Redis is accessible",
        Duration:  duration,
        Timestamp: start,
    }
}
```

## Alerting Configuration

### Alert Rules (Prometheus)

```yaml
# alerting/rules.yml
groups:
  - name: api_alerts
    rules:
      # High error rate
      - alert: HighErrorRate
        expr: |
          (
            sum(rate(http_requests_total{status=~"5.."}[5m])) /
            sum(rate(http_requests_total[5m]))
          ) > 0.05
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          description: "Error rate is {{ $value | humanizePercentage }} for the last 5 minutes"
      
      # High response time
      - alert: HighResponseTime
        expr: |
          histogram_quantile(0.95, sum(rate(http_request_duration_seconds_bucket[5m])) by (le)) > 1
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High response time detected"
          description: "95th percentile response time is {{ $value }}s"
      
      # Database connection issues
      - alert: DatabaseConnectionIssues
        expr: database_connections{state="open"} < 1
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Database connection issues"
          description: "No open database connections available"
      
      # High memory usage
      - alert: HighMemoryUsage
        expr: process_resident_memory_bytes / 1024 / 1024 > 512
        for: 5m
        labels:
          severity: warning
        annotations:
          summary: "High memory usage"
          description: "Memory usage is {{ $value }}MB"
      
      # Authentication failures
      - alert: HighAuthFailures
        expr: |
          sum(rate(errors_total{error_code="UNAUTHORIZED"}[5m])) > 10
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High authentication failure rate"
          description: "{{ $value }} authentication failures per second"
```

### Alert Manager Configuration

```yaml
# alerting/alertmanager.yml
global:
  smtp_smarthost: 'localhost:587'
  smtp_from: 'alerts@todo-api.com'

route:
  group_by: ['alertname']
  group_wait: 10s
  group_interval: 10s
  repeat_interval: 1h
  receiver: 'web.hook'
  routes:
    - match:
        severity: critical
      receiver: 'critical-alerts'
    - match:
        severity: warning
      receiver: 'warning-alerts'

receivers:
  - name: 'web.hook'
    webhook_configs:
      - url: 'http://localhost:8080/alerts/webhook'
  
  - name: 'critical-alerts'
    email_configs:
      - to: 'oncall@todo-api.com'
        subject: 'CRITICAL: {{ .GroupLabels.alertname }}'
        body: |
          {{ range .Alerts }}
          Alert: {{ .Annotations.summary }}
          Description: {{ .Annotations.description }}
          {{ end }}
    slack_configs:
      - api_url: 'YOUR_SLACK_WEBHOOK_URL'
        channel: '#alerts'
        title: 'CRITICAL Alert'
        text: '{{ range .Alerts }}{{ .Annotations.summary }}{{ end }}'
  
  - name: 'warning-alerts'
    email_configs:
      - to: 'team@todo-api.com'
        subject: 'WARNING: {{ .GroupLabels.alertname }}'
        body: |
          {{ range .Alerts }}
          Alert: {{ .Annotations.summary }}
          Description: {{ .Annotations.description }}
          {{ end }}
```

## Implementation Timeline

### Phase 1: Core Error Handling (Week 1)
- [ ] Define error types and structures
- [ ] Implement error factory functions
- [ ] Create global error handling middleware
- [ ] Unit tests for error handling

### Phase 2: Structured Logging (Week 2)
- [ ] Implement logger interface and structured logger
- [ ] Create request logging middleware
- [ ] Configure log rotation and retention
- [ ] Integration tests for logging

### Phase 3: Metrics and Monitoring (Week 3)
- [ ] Implement Prometheus metrics
- [ ] Create metrics middleware
- [ ] Set up health check endpoints
- [ ] Configure monitoring dashboards

### Phase 4: Alerting (Week 4)
- [ ] Define alert rules
- [ ] Configure AlertManager
- [ ] Set up notification channels
- [ ] Test alerting scenarios

## Configuration Examples

### Environment Variables
```bash
# Logging Configuration
LOG_LEVEL=info
LOG_FORMAT=json
LOG_OUTPUT=file
LOG_FILE_PATH=logs/app.log
LOG_MAX_SIZE=100
LOG_MAX_BACKUPS=3
LOG_MAX_AGE=28
LOG_COMPRESS=true

# Monitoring Configuration
METRICS_ENABLED=true
METRICS_PORT=9090
HEALTH_CHECK_INTERVAL=30s

# Alerting Configuration
ALERT_WEBHOOK_URL=http://localhost:8080/alerts/webhook
SMTP_HOST=localhost:587
SMTP_FROM=alerts@todo-api.com
```

### Docker Compose for Monitoring Stack
```yaml
# docker-compose.monitoring.yml
version: '3.8'

services:
  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9090:9090"
    volumes:
      - ./monitoring/prometheus.yml:/etc/prometheus/prometheus.yml
      - ./alerting/rules.yml:/etc/prometheus/rules.yml
    command:
      - '--config.file=/etc/prometheus/prometheus.yml'
      - '--storage.tsdb.path=/prometheus'
      - '--web.console.libraries=/etc/prometheus/console_libraries'
      - '--web.console.templates=/etc/prometheus/consoles'
      - '--web.enable-lifecycle'
      - '--web.enable-admin-api'

  alertmanager:
    image: prom/alertmanager:latest
    ports:
      - "9093:9093"
    volumes:
      - ./alerting/alertmanager.yml:/etc/alertmanager/alertmanager.yml

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana-storage:/var/lib/grafana
      - ./monitoring/grafana/dashboards:/etc/grafana/provisioning/dashboards
      - ./monitoring/grafana/datasources:/etc/grafana/provisioning/datasources

volumes:
  grafana-storage:
```

This comprehensive error handling and logging implementation provides robust error management, structured logging, comprehensive monitoring, and proactive alerting for the Go API backend.