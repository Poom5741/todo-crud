# Security Considerations

## Overview

The Sphere E-learning platform implements comprehensive security measures including authentication, authorization, data protection, input validation, and monitoring to ensure secure operation and protect user data.

## Security Architecture

```mermaid
graph TB
    subgraph "Security Layers"
        WAF[Web Application Firewall]
        LB[Load Balancer + SSL/TLS]
        AUTH[Authentication Layer]
        AUTHZ[Authorization Layer]
        APP[Application Security]
        DATA[Data Protection]
    end

    subgraph "Security Controls"
        CORS[CORS Policy]
        CSP[Content Security Policy]
        RATE[Rate Limiting]
        AUDIT[Audit Logging]
        ENCRYPT[Encryption]
        VAULT[Key Management]
    end

    WAF --> LB
    LB --> AUTH
    AUTH --> AUTHZ
    AUTHZ --> APP
    APP --> DATA

    AUTH -.-> CORS
    AUTH -.-> CSP
    AUTH -.-> RATE
    APP -.-> AUDIT
    DATA -.-> ENCRYPT
    DATA -.-> VAULT
```

## Authentication & Authorization

### JWT Authentication

```go
// auth/jwt.go
type JWTService struct {
    accessSecret  string
    refreshSecret string
    accessExpiry  time.Duration
    refreshExpiry time.Duration
}

type Claims struct {
    UserID string   `json:"user_id"`
    Email  string   `json:"email"`
    Roles  []string `json:"roles"`
    jwt.RegisteredClaims
}

func (j *JWTService) GenerateTokenPair(user *User) (*TokenPair, error) {
    // Access token (short-lived)
    accessClaims := &Claims{
        UserID: user.ID,
        Email:  user.Email,
        Roles:  user.Roles,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.accessExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            NotBefore: jwt.NewNumericDate(time.Now()),
            Issuer:    "sphere-elearning",
            Subject:   user.ID,
        },
    }

    accessToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, accessClaims).
        SignedString([]byte(j.accessSecret))
    if err != nil {
        return nil, err
    }

    // Refresh token (long-lived)
    refreshClaims := &Claims{
        UserID: user.ID,
        RegisteredClaims: jwt.RegisteredClaims{
            ExpiresAt: jwt.NewNumericDate(time.Now().Add(j.refreshExpiry)),
            IssuedAt:  jwt.NewNumericDate(time.Now()),
            Issuer:    "sphere-elearning",
            Subject:   user.ID,
        },
    }

    refreshToken, err := jwt.NewWithClaims(jwt.SigningMethodHS256, refreshClaims).
        SignedString([]byte(j.refreshSecret))
    if err != nil {
        return nil, err
    }

    return &TokenPair{
        AccessToken:  accessToken,
        RefreshToken: refreshToken,
        ExpiresIn:    int64(j.accessExpiry.Seconds()),
    }, nil
}

func (j *JWTService) ValidateToken(tokenString, tokenType string) (*Claims, error) {
    var secret string
    if tokenType == "access" {
        secret = j.accessSecret
    } else {
        secret = j.refreshSecret
    }

    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return []byte(secret), nil
    })

    if err != nil {
        return nil, err
    }

    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        return claims, nil
    }

    return nil, fmt.Errorf("invalid token")
}
```

### Role-Based Access Control (RBAC)

```go
// auth/rbac.go
type Permission struct {
    Resource string   `json:"resource"`
    Actions  []string `json:"actions"`
    Scope    string   `json:"scope"`
}

type Role struct {
    Name        string       `json:"name"`
    Permissions []Permission `json:"permissions"`
}

var RolePermissions = map[string]Role{
    "super_admin": {
        Name: "super_admin",
        Permissions: []Permission{
            {Resource: "*", Actions: []string{"*"}, Scope: "all"},
        },
    },
    "admin": {
        Name: "admin",
        Permissions: []Permission{
            {Resource: "courses", Actions: []string{"create", "read", "update", "delete"}, Scope: "all"},
            {Resource: "users", Actions: []string{"read", "update"}, Scope: "all"},
        },
    },
    "instructor": {
        Name: "instructor",
        Permissions: []Permission{
            {Resource: "courses", Actions: []string{"create", "read", "update"}, Scope: "own"},
            {Resource: "lessons", Actions: []string{"*"}, Scope: "own"},
        },
    },
    "student": {
        Name: "student",
        Permissions: []Permission{
            {Resource: "courses", Actions: []string{"read"}, Scope: "published"},
            {Resource: "enrollments", Actions: []string{"create", "read"}, Scope: "own"},
        },
    },
}

func CheckPermission(userRoles []string, resource, action, scope string) bool {
    for _, roleName := range userRoles {
        role, exists := RolePermissions[roleName]
        if !exists {
            continue
        }

        for _, perm := range role.Permissions {
            if (perm.Resource == "*" || perm.Resource == resource) &&
               (contains(perm.Actions, "*") || contains(perm.Actions, action)) &&
               (perm.Scope == "all" || perm.Scope == scope) {
                return true
            }
        }
    }
    return false
}

// Middleware for RBAC
func RequirePermission(resource, action string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRoles := c.GetStringSlice("user_roles")
        userID := c.GetString("user_id")

        scope := determineScopeFromContext(c, userID)

        if !CheckPermission(userRoles, resource, action, scope) {
            c.JSON(http.StatusForbidden, gin.H{
                "error": "Insufficient permissions",
                "required": fmt.Sprintf("%s:%s:%s", resource, action, scope),
            })
            c.Abort()
            return
        }

        c.Next()
    }
}
```

## Input Validation & Sanitization

### Request Validation

```go
// validation/validator.go
type Validator struct {
    validate *validator.Validate
}

func NewValidator() *Validator {
    v := validator.New()

    // Custom validation rules
    v.RegisterValidation("password_strength", validatePasswordStrength)
    v.RegisterValidation("safe_string", validateSafeString)

    return &Validator{validate: v}
}

func validatePasswordStrength(fl validator.FieldLevel) bool {
    password := fl.Field().String()

    if len(password) < 8 {
        return false
    }

    var hasUpper, hasLower, hasDigit, hasSpecial bool
    for _, char := range password {
        switch {
        case unicode.IsUpper(char):
            hasUpper = true
        case unicode.IsLower(char):
            hasLower = true
        case unicode.IsDigit(char):
            hasDigit = true
        case unicode.IsPunct(char) || unicode.IsSymbol(char):
            hasSpecial = true
        }
    }

    return hasUpper && hasLower && hasDigit && hasSpecial
}

func validateSafeString(fl validator.FieldLevel) bool {
    str := fl.Field().String()

    // Check for potential XSS patterns
    xssPatterns := []string{
        "<script",
        "javascript:",
        "onclick=",
        "onerror=",
        "onload=",
    }

    lowerStr := strings.ToLower(str)
    for _, pattern := range xssPatterns {
        if strings.Contains(lowerStr, pattern) {
            return false
        }
    }

    return true
}

// Request structs with validation
type CreateUserRequest struct {
    Email    string `json:"email" validate:"required,email"`
    Password string `json:"password" validate:"required,password_strength"`
    Name     string `json:"name" validate:"required,min=2,max=100,safe_string"`
}

type CreateCourseRequest struct {
    Title       string  `json:"title" validate:"required,min=3,max=200,safe_string"`
    Description string  `json:"description" validate:"required,min=10,max=2000,safe_string"`
    Price       float64 `json:"price" validate:"min=0,max=10000"`
}
```

### SQL Injection Prevention

```go
// storage/course.go
func (s *CourseStorage) GetCoursesByFilter(ctx context.Context, filter CourseFilter) ([]*Course, error) {
    query := `
        SELECT id, title, description, instructor_id, price, created_at
        FROM courses
        WHERE deleted_at IS NULL
    `

    var args []interface{}
    var conditions []string
    argIndex := 1

    // Safe parameter binding
    if filter.Category != "" {
        conditions = append(conditions, fmt.Sprintf("category = $%d", argIndex))
        args = append(args, filter.Category)
        argIndex++
    }

    if filter.Difficulty != "" {
        conditions = append(conditions, fmt.Sprintf("difficulty = $%d", argIndex))
        args = append(args, filter.Difficulty)
        argIndex++
    }

    if filter.Search != "" {
        // Safe text search with parameterized query
        conditions = append(conditions,
            fmt.Sprintf("(title ILIKE $%d OR description ILIKE $%d)", argIndex, argIndex+1))
        searchTerm := "%" + filter.Search + "%"
        args = append(args, searchTerm, searchTerm)
        argIndex += 2
    }

    if len(conditions) > 0 {
        query += " AND " + strings.Join(conditions, " AND ")
    }

    query += " ORDER BY created_at DESC LIMIT $" + fmt.Sprintf("%d", argIndex)
    args = append(args, filter.Limit)

    rows, err := s.db.QueryContext(ctx, query, args...)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var courses []*Course
    for rows.Next() {
        var course Course
        err := rows.Scan(&course.ID, &course.Title, &course.Description,
                        &course.InstructorID, &course.Price, &course.CreatedAt)
        if err != nil {
            return nil, err
        }
        courses = append(courses, &course)
    }

    return courses, nil
}
```

## Data Protection

### Encryption at Rest

```go
// crypto/encryption.go
type EncryptionService struct {
    key []byte
}

func NewEncryptionService(key string) *EncryptionService {
    // Use 32-byte key for AES-256
    keyBytes := make([]byte, 32)
    copy(keyBytes, []byte(key))

    return &EncryptionService{key: keyBytes}
}

func (e *EncryptionService) Encrypt(plaintext string) (string, error) {
    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func (e *EncryptionService) Decrypt(ciphertext string) (string, error) {
    data, err := base64.StdEncoding.DecodeString(ciphertext)
    if err != nil {
        return "", err
    }

    block, err := aes.NewCipher(e.key)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonceSize := gcm.NonceSize()
    if len(data) < nonceSize {
        return "", errors.New("ciphertext too short")
    }

    nonce, ciphertext := data[:nonceSize], data[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}

// Sensitive data handling
type SensitiveUserData struct {
    Email           string `json:"email"`
    EncryptedPhone  string `json:"encrypted_phone"`
    EncryptedSSN    string `json:"encrypted_ssn,omitempty"`
}

func (s *UserStorage) StoreSensitiveData(ctx context.Context, userID string, data *SensitiveUserData) error {
    encryptedPhone, err := s.encryptor.Encrypt(data.EncryptedPhone)
    if err != nil {
        return err
    }

    var encryptedSSN *string
    if data.EncryptedSSN != "" {
        ssn, err := s.encryptor.Encrypt(data.EncryptedSSN)
        if err != nil {
            return err
        }
        encryptedSSN = &ssn
    }

    query := `
        INSERT INTO sensitive_user_data (user_id, encrypted_phone, encrypted_ssn)
        VALUES ($1, $2, $3)
        ON CONFLICT (user_id)
        DO UPDATE SET encrypted_phone = $2, encrypted_ssn = $3
    `

    _, err = s.db.ExecContext(ctx, query, userID, encryptedPhone, encryptedSSN)
    return err
}
```

### Password Hashing

```go
// crypto/password.go
type PasswordService struct {
    cost int
}

func NewPasswordService() *PasswordService {
    return &PasswordService{cost: 12} // bcrypt cost factor
}

func (p *PasswordService) HashPassword(password string) (string, error) {
    hash, err := bcrypt.GenerateFromPassword([]byte(password), p.cost)
    if err != nil {
        return "", err
    }
    return string(hash), nil
}

func (p *PasswordService) VerifyPassword(hashedPassword, password string) bool {
    err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
    return err == nil
}

// Password policy enforcement
func ValidatePasswordPolicy(password string) error {
    if len(password) < 8 {
        return errors.New("password must be at least 8 characters long")
    }

    if len(password) > 128 {
        return errors.New("password must not exceed 128 characters")
    }

    var hasUpper, hasLower, hasDigit, hasSpecial bool
    for _, char := range password {
        switch {
        case unicode.IsUpper(char):
            hasUpper = true
        case unicode.IsLower(char):
            hasLower = true
        case unicode.IsDigit(char):
            hasDigit = true
        case unicode.IsPunct(char) || unicode.IsSymbol(char):
            hasSpecial = true
        }
    }

    if !hasUpper {
        return errors.New("password must contain at least one uppercase letter")
    }
    if !hasLower {
        return errors.New("password must contain at least one lowercase letter")
    }
    if !hasDigit {
        return errors.New("password must contain at least one digit")
    }
    if !hasSpecial {
        return errors.New("password must contain at least one special character")
    }

    return nil
}
```

## Security Headers & Middleware

### Security Middleware

```go
// middleware/security.go
func SecurityHeaders() gin.HandlerFunc {
    return func(c *gin.Context) {
        // Prevent clickjacking
        c.Header("X-Frame-Options", "DENY")

        // Prevent MIME type sniffing
        c.Header("X-Content-Type-Options", "nosniff")

        // Enable XSS protection
        c.Header("X-XSS-Protection", "1; mode=block")

        // Strict Transport Security
        c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")

        // Referrer Policy
        c.Header("Referrer-Policy", "strict-origin-when-cross-origin")

        // Content Security Policy
        csp := "default-src 'self'; " +
               "script-src 'self' 'unsafe-inline' https://cdn.sphere-elearning.com; " +
               "style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; " +
               "img-src 'self' data: https:; " +
               "font-src 'self' https://fonts.gstatic.com; " +
               "connect-src 'self' https://api.sphere-elearning.com; " +
               "frame-ancestors 'none'"
        c.Header("Content-Security-Policy", csp)

        c.Next()
    }
}

func RateLimiter(config RateLimitConfig) gin.HandlerFunc {
    return func(c *gin.Context) {
        key := c.ClientIP()
        if userID := c.GetString("user_id"); userID != "" {
            key = "user:" + userID
        }

        allowed, err := checkRateLimit(key, config)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Rate limit check failed"})
            c.Abort()
            return
        }

        if !allowed {
            c.Header("Retry-After", "3600")
            c.JSON(http.StatusTooManyRequests, gin.H{
                "error": "Rate limit exceeded",
                "retry_after": 3600,
            })
            c.Abort()
            return
        }

        c.Next()
    }
}
```

### CORS Configuration

```go
// middleware/cors.go
func CORSConfig() cors.Config {
    return cors.Config{
        AllowOrigins: []string{
            "https://sphere-elearning.com",
            "https://admin.sphere-elearning.com",
        },
        AllowMethods: []string{
            "GET", "POST", "PUT", "DELETE", "OPTIONS",
        },
        AllowHeaders: []string{
            "Origin", "Content-Type", "Authorization", "Accept",
        },
        ExposeHeaders: []string{
            "Content-Length", "X-Total-Count",
        },
        AllowCredentials: true,
        MaxAge:          12 * time.Hour,
    }
}
```

## Audit Logging

### Security Event Logging

```go
// audit/logger.go
type SecurityEvent struct {
    EventType   string                 `json:"event_type"`
    UserID      string                 `json:"user_id,omitempty"`
    IPAddress   string                 `json:"ip_address"`
    UserAgent   string                 `json:"user_agent"`
    Resource    string                 `json:"resource,omitempty"`
    Action      string                 `json:"action,omitempty"`
    Success     bool                   `json:"success"`
    ErrorCode   string                 `json:"error_code,omitempty"`
    Details     map[string]interface{} `json:"details,omitempty"`
    Timestamp   time.Time             `json:"timestamp"`
    RequestID   string                 `json:"request_id,omitempty"`
}

func LogSecurityEvent(event *SecurityEvent) {
    event.Timestamp = time.Now()

    eventJSON, _ := json.Marshal(event)
    log.Printf("SECURITY_EVENT: %s", eventJSON)

    // Also send to SIEM system if configured
    if siemEnabled() {
        sendToSIEM(event)
    }
}

// Security event middleware
func SecurityAuditMiddleware() gin.HandlerFunc {
    return func(c *gin.Context) {
        start := time.Now()

        c.Next()

        // Log security-relevant events
        if isSecurityRelevant(c.Request.URL.Path, c.Request.Method) {
            event := &SecurityEvent{
                EventType: "api_access",
                UserID:    c.GetString("user_id"),
                IPAddress: c.ClientIP(),
                UserAgent: c.GetHeader("User-Agent"),
                Resource:  c.Request.URL.Path,
                Action:    c.Request.Method,
                Success:   c.Writer.Status() < 400,
                RequestID: c.GetString("request_id"),
                Details: map[string]interface{}{
                    "status_code": c.Writer.Status(),
                    "duration":    time.Since(start).Milliseconds(),
                },
            }

            if c.Writer.Status() >= 400 {
                event.ErrorCode = fmt.Sprintf("HTTP_%d", c.Writer.Status())
            }

            LogSecurityEvent(event)
        }
    }
}
```

## Vulnerability Management

### Security Scanning

```bash
#!/bin/bash
# scripts/security-scan.sh

set -e

echo "🔒 Running comprehensive security scan..."

# 1. Go vulnerability check
echo "Checking Go dependencies for vulnerabilities..."
govulncheck ./...

# 2. Frontend dependency audit
echo "Auditing frontend dependencies..."
cd front
npm audit --audit-level high
cd ..

# 3. Docker image security scan
echo "Scanning Docker images..."
docker scout cves sphereregistry.azurecr.io/backend:latest
docker scout cves sphereregistry.azurecr.io/frontend:latest

# 4. Static analysis security testing
echo "Running static analysis..."
gosec ./...

# 5. OWASP ZAP dynamic testing
echo "Running OWASP ZAP API security test..."
docker run -t owasp/zap2docker-weekly zap-api-scan.py \
    -t https://api.sphere-elearning.com/swagger/doc.json \
    -f openapi -r security-report.html

echo "✅ Security scan completed!"
```

## Security Monitoring

### Real-time Security Monitoring

```go
// monitoring/security.go
type SecurityMonitor struct {
    alertThresholds SecurityThresholds
    alertChannel    chan SecurityAlert
}

type SecurityAlert struct {
    Level       string    `json:"level"`
    Type        string    `json:"type"`
    Message     string    `json:"message"`
    UserID      string    `json:"user_id,omitempty"`
    IPAddress   string    `json:"ip_address"`
    Timestamp   time.Time `json:"timestamp"`
}

func (m *SecurityMonitor) MonitorFailedLogins(userID, ip string) {
    key := fmt.Sprintf("failed_login:%s:%s", userID, ip)
    count := m.incrementCounter(key, 15*time.Minute)

    if count >= m.alertThresholds.FailedLoginAttempts {
        alert := SecurityAlert{
            Level:     "high",
            Type:      "brute_force_attempt",
            Message:   fmt.Sprintf("Multiple failed login attempts detected for user %s from IP %s", userID, ip),
            UserID:    userID,
            IPAddress: ip,
            Timestamp: time.Now(),
        }

        m.alertChannel <- alert
    }
}

func (m *SecurityMonitor) MonitorSuspiciousActivity(userID, activity string, metadata map[string]interface{}) {
    // Implement anomaly detection logic
    if m.isAnomalousActivity(userID, activity, metadata) {
        alert := SecurityAlert{
            Level:     "medium",
            Type:      "suspicious_activity",
            Message:   fmt.Sprintf("Suspicious activity detected: %s", activity),
            UserID:    userID,
            Timestamp: time.Now(),
        }

        m.alertChannel <- alert
    }
}
```

## Best Practices

### Development Security Guidelines

1. **Authentication & Authorization**

   - Always use strong password policies
   - Implement proper session management
   - Use role-based access control
   - Regular token rotation

2. **Input Validation**

   - Validate all input at boundaries
   - Use parameterized queries
   - Sanitize output for XSS prevention
   - Implement proper error handling

3. **Data Protection**

   - Encrypt sensitive data at rest
   - Use TLS for data in transit
   - Implement proper key management
   - Regular data backup and recovery testing

4. **Security Monitoring**

   - Log all security events
   - Monitor for suspicious patterns
   - Implement real-time alerting
   - Regular security assessments

5. **Infrastructure Security**
   - Keep systems updated
   - Use security scanning tools
   - Implement network segmentation
   - Regular penetration testing

---

This comprehensive security framework ensures robust protection against common and advanced threats while maintaining usability and performance.
