# Authentication & Authorization Implementation

## Overview
This document outlines the implementation of JWT/OAuth2 authentication with role-based access control (RBAC) for the Go-based API backend.

## Authentication Strategy

### JWT Implementation

#### JWT Configuration
```go
// pkg/auth/jwt.go
package auth

import (
    "crypto/rsa"
    "time"
    "github.com/golang-jwt/jwt/v5"
)

type JWTConfig struct {
    PrivateKey       *rsa.PrivateKey
    PublicKey        *rsa.PublicKey
    AccessTokenTTL   time.Duration
    RefreshTokenTTL  time.Duration
    Issuer          string
    Audience        string
}

type Claims struct {
    UserID   string   `json:"user_id"`
    Email    string   `json:"email"`
    Roles    []string `json:"roles"`
    jwt.RegisteredClaims
}

type TokenPair struct {
    AccessToken  string `json:"access_token"`
    RefreshToken string `json:"refresh_token"`
    ExpiresIn    int64  `json:"expires_in"`
}
```

#### JWT Service Implementation
```go
// pkg/auth/jwt_service.go
package auth

import (
    "context"
    "fmt"
    "time"
    "github.com/golang-jwt/jwt/v5"
    "github.com/google/uuid"
)

type JWTService interface {
    GenerateTokenPair(ctx context.Context, userID, email string, roles []string) (*TokenPair, error)
    ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error)
    ValidateRefreshToken(ctx context.Context, tokenString string) (*Claims, error)
    RefreshTokens(ctx context.Context, refreshToken string) (*TokenPair, error)
    RevokeToken(ctx context.Context, tokenID string) error
}

type jwtService struct {
    config     *JWTConfig
    repository TokenRepository
}

func NewJWTService(config *JWTConfig, repo TokenRepository) JWTService {
    return &jwtService{
        config:     config,
        repository: repo,
    }
}

func (s *jwtService) GenerateTokenPair(ctx context.Context, userID, email string, roles []string) (*TokenPair, error) {
    now := time.Now()
    tokenID := uuid.New().String()
    
    // Access Token
    accessClaims := &Claims{
        UserID: userID,
        Email:  email,
        Roles:  roles,
        RegisteredClaims: jwt.RegisteredClaims{
            ID:        tokenID,
            Subject:   userID,
            Issuer:    s.config.Issuer,
            Audience:  []string{s.config.Audience},
            ExpiresAt: jwt.NewNumericDate(now.Add(s.config.AccessTokenTTL)),
            NotBefore: jwt.NewNumericDate(now),
            IssuedAt:  jwt.NewNumericDate(now),
        },
    }
    
    accessToken := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
    accessTokenString, err := accessToken.SignedString(s.config.PrivateKey)
    if err != nil {
        return nil, fmt.Errorf("failed to sign access token: %w", err)
    }
    
    // Refresh Token
    refreshTokenID := uuid.New().String()
    refreshClaims := &Claims{
        UserID: userID,
        Email:  email,
        RegisteredClaims: jwt.RegisteredClaims{
            ID:        refreshTokenID,
            Subject:   userID,
            Issuer:    s.config.Issuer,
            Audience:  []string{s.config.Audience},
            ExpiresAt: jwt.NewNumericDate(now.Add(s.config.RefreshTokenTTL)),
            NotBefore: jwt.NewNumericDate(now),
            IssuedAt:  jwt.NewNumericDate(now),
        },
    }
    
    refreshToken := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
    refreshTokenString, err := refreshToken.SignedString(s.config.PrivateKey)
    if err != nil {
        return nil, fmt.Errorf("failed to sign refresh token: %w", err)
    }
    
    // Store refresh token in database
    if err := s.repository.StoreRefreshToken(ctx, refreshTokenID, userID, now.Add(s.config.RefreshTokenTTL)); err != nil {
        return nil, fmt.Errorf("failed to store refresh token: %w", err)
    }
    
    return &TokenPair{
        AccessToken:  accessTokenString,
        RefreshToken: refreshTokenString,
        ExpiresIn:    int64(s.config.AccessTokenTTL.Seconds()),
    }, nil
}

func (s *jwtService) ValidateAccessToken(ctx context.Context, tokenString string) (*Claims, error) {
    token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return s.config.PublicKey, nil
    })
    
    if err != nil {
        return nil, fmt.Errorf("failed to parse token: %w", err)
    }
    
    if claims, ok := token.Claims.(*Claims); ok && token.Valid {
        // Check if token is revoked
        if revoked, err := s.repository.IsTokenRevoked(ctx, claims.ID); err != nil {
            return nil, fmt.Errorf("failed to check token revocation: %w", err)
        } else if revoked {
            return nil, fmt.Errorf("token has been revoked")
        }
        
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

### OAuth2 Integration

#### OAuth2 Configuration
```go
// pkg/auth/oauth2.go
package auth

import (
    "context"
    "golang.org/x/oauth2"
    "golang.org/x/oauth2/google"
    "golang.org/x/oauth2/github"
)

type OAuth2Config struct {
    Google *oauth2.Config
    GitHub *oauth2.Config
}

type OAuth2Service interface {
    GetAuthURL(provider, state string) (string, error)
    ExchangeCode(ctx context.Context, provider, code string) (*oauth2.Token, error)
    GetUserInfo(ctx context.Context, provider string, token *oauth2.Token) (*UserInfo, error)
}

type UserInfo struct {
    ID       string `json:"id"`
    Email    string `json:"email"`
    Name     string `json:"name"`
    Picture  string `json:"picture"`
    Provider string `json:"provider"`
}

func NewOAuth2Config() *OAuth2Config {
    return &OAuth2Config{
        Google: &oauth2.Config{
            ClientID:     getEnv("GOOGLE_CLIENT_ID", ""),
            ClientSecret: getEnv("GOOGLE_CLIENT_SECRET", ""),
            RedirectURL:  getEnv("GOOGLE_REDIRECT_URL", ""),
            Scopes:       []string{"openid", "profile", "email"},
            Endpoint:     google.Endpoint,
        },
        GitHub: &oauth2.Config{
            ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
            ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
            RedirectURL:  getEnv("GITHUB_REDIRECT_URL", ""),
            Scopes:       []string{"user:email"},
            Endpoint:     github.Endpoint,
        },
    }
}
```

## Role-Based Access Control (RBAC)

### RBAC Domain Models
```go
// internal/domain/rbac.go
package domain

import (
    "time"
)

type Role struct {
    ID          string    `json:"id" db:"id"`
    Name        string    `json:"name" db:"name"`
    Description string    `json:"description" db:"description"`
    Permissions []string  `json:"permissions" db:"permissions"`
    CreatedAt   time.Time `json:"created_at" db:"created_at"`
    UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

type Permission struct {
    ID          string `json:"id" db:"id"`
    Resource    string `json:"resource" db:"resource"`
    Action      string `json:"action" db:"action"`
    Description string `json:"description" db:"description"`
}

type UserRole struct {
    UserID    string    `json:"user_id" db:"user_id"`
    RoleID    string    `json:"role_id" db:"role_id"`
    GrantedBy string    `json:"granted_by" db:"granted_by"`
    GrantedAt time.Time `json:"granted_at" db:"granted_at"`
    ExpiresAt *time.Time `json:"expires_at" db:"expires_at"`
}

// Predefined roles
const (
    RoleAdmin     = "admin"
    RoleModerator = "moderator"
    RoleUser      = "user"
    RoleGuest     = "guest"
)

// Predefined permissions
const (
    PermissionUserRead   = "user:read"
    PermissionUserWrite  = "user:write"
    PermissionUserDelete = "user:delete"
    PermissionTodoRead   = "todo:read"
    PermissionTodoWrite  = "todo:write"
    PermissionTodoDelete = "todo:delete"
    PermissionAdminPanel = "admin:panel"
)
```

### RBAC Service Implementation
```go
// pkg/auth/rbac_service.go
package auth

import (
    "context"
    "fmt"
    "strings"
)

type RBACService interface {
    HasPermission(ctx context.Context, userID, permission string) (bool, error)
    HasRole(ctx context.Context, userID, role string) (bool, error)
    GrantRole(ctx context.Context, userID, roleID, grantedBy string) error
    RevokeRole(ctx context.Context, userID, roleID string) error
    GetUserRoles(ctx context.Context, userID string) ([]string, error)
    GetUserPermissions(ctx context.Context, userID string) ([]string, error)
}

type rbacService struct {
    repository RBACRepository
}

func NewRBACService(repo RBACRepository) RBACService {
    return &rbacService{
        repository: repo,
    }
}

func (s *rbacService) HasPermission(ctx context.Context, userID, permission string) (bool, error) {
    permissions, err := s.repository.GetUserPermissions(ctx, userID)
    if err != nil {
        return false, fmt.Errorf("failed to get user permissions: %w", err)
    }
    
    for _, p := range permissions {
        if p == permission || s.matchesWildcard(p, permission) {
            return true, nil
        }
    }
    
    return false, nil
}

func (s *rbacService) matchesWildcard(pattern, permission string) bool {
    if strings.HasSuffix(pattern, "*") {
        prefix := strings.TrimSuffix(pattern, "*")
        return strings.HasPrefix(permission, prefix)
    }
    return false
}
```

## Middleware Implementation

### Authentication Middleware
```go
// internal/middleware/auth.go
package middleware

import (
    "context"
    "net/http"
    "strings"
    "github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
    jwtService  auth.JWTService
    rbacService auth.RBACService
}

func NewAuthMiddleware(jwtService auth.JWTService, rbacService auth.RBACService) *AuthMiddleware {
    return &AuthMiddleware{
        jwtService:  jwtService,
        rbacService: rbacService,
    }
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        authHeader := c.GetHeader("Authorization")
        if authHeader == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
            c.Abort()
            return
        }
        
        tokenString := strings.TrimPrefix(authHeader, "Bearer ")
        if tokenString == authHeader {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Bearer token required"})
            c.Abort()
            return
        }
        
        claims, err := m.jwtService.ValidateAccessToken(c.Request.Context(), tokenString)
        if err != nil {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
            c.Abort()
            return
        }
        
        c.Set("user_id", claims.UserID)
        c.Set("user_email", claims.Email)
        c.Set("user_roles", claims.Roles)
        c.Next()
    }
}

func (m *AuthMiddleware) RequirePermission(permission string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userID, exists := c.Get("user_id")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
            c.Abort()
            return
        }
        
        hasPermission, err := m.rbacService.HasPermission(c.Request.Context(), userID.(string), permission)
        if err != nil {
            c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to check permissions"})
            c.Abort()
            return
        }
        
        if !hasPermission {
            c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}

func (m *AuthMiddleware) RequireRole(role string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRoles, exists := c.Get("user_roles")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "User not authenticated"})
            c.Abort()
            return
        }
        
        roles := userRoles.([]string)
        for _, r := range roles {
            if r == role {
                c.Next()
                return
            }
        }
        
        c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient role"})
        c.Abort()
    }
}
```

## Secure Credential Storage

### Password Hashing
```go
// pkg/auth/password.go
package auth

import (
    "crypto/rand"
    "crypto/subtle"
    "encoding/base64"
    "fmt"
    "golang.org/x/crypto/argon2"
)

type PasswordConfig struct {
    Memory      uint32
    Iterations  uint32
    Parallelism uint8
    SaltLength  uint32
    KeyLength   uint32
}

func DefaultPasswordConfig() *PasswordConfig {
    return &PasswordConfig{
        Memory:      64 * 1024, // 64 MB
        Iterations:  3,
        Parallelism: 2,
        SaltLength:  16,
        KeyLength:   32,
    }
}

type PasswordService interface {
    HashPassword(password string) (string, error)
    VerifyPassword(password, hash string) (bool, error)
}

type passwordService struct {
    config *PasswordConfig
}

func NewPasswordService(config *PasswordConfig) PasswordService {
    return &passwordService{config: config}
}

func (s *passwordService) HashPassword(password string) (string, error) {
    salt, err := s.generateSalt()
    if err != nil {
        return "", err
    }
    
    hash := argon2.IDKey(
        []byte(password),
        salt,
        s.config.Iterations,
        s.config.Memory,
        s.config.Parallelism,
        s.config.KeyLength,
    )
    
    b64Salt := base64.RawStdEncoding.EncodeToString(salt)
    b64Hash := base64.RawStdEncoding.EncodeToString(hash)
    
    return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
        argon2.Version,
        s.config.Memory,
        s.config.Iterations,
        s.config.Parallelism,
        b64Salt,
        b64Hash,
    ), nil
}

func (s *passwordService) generateSalt() ([]byte, error) {
    salt := make([]byte, s.config.SaltLength)
    _, err := rand.Read(salt)
    return salt, err
}
```

## Session Management

### Session Store
```go
// pkg/auth/session.go
package auth

import (
    "context"
    "encoding/json"
    "fmt"
    "time"
    "github.com/go-redis/redis/v8"
)

type Session struct {
    ID        string            `json:"id"`
    UserID    string            `json:"user_id"`
    Data      map[string]interface{} `json:"data"`
    CreatedAt time.Time         `json:"created_at"`
    ExpiresAt time.Time         `json:"expires_at"`
}

type SessionStore interface {
    Create(ctx context.Context, session *Session) error
    Get(ctx context.Context, sessionID string) (*Session, error)
    Update(ctx context.Context, session *Session) error
    Delete(ctx context.Context, sessionID string) error
    DeleteByUserID(ctx context.Context, userID string) error
    Cleanup(ctx context.Context) error
}

type redisSessionStore struct {
    client *redis.Client
    prefix string
    ttl    time.Duration
}

func NewRedisSessionStore(client *redis.Client, prefix string, ttl time.Duration) SessionStore {
    return &redisSessionStore{
        client: client,
        prefix: prefix,
        ttl:    ttl,
    }
}

func (s *redisSessionStore) Create(ctx context.Context, session *Session) error {
    key := s.getKey(session.ID)
    data, err := json.Marshal(session)
    if err != nil {
        return fmt.Errorf("failed to marshal session: %w", err)
    }
    
    return s.client.Set(ctx, key, data, s.ttl).Err()
}

func (s *redisSessionStore) Get(ctx context.Context, sessionID string) (*Session, error) {
    key := s.getKey(sessionID)
    data, err := s.client.Get(ctx, key).Result()
    if err != nil {
        if err == redis.Nil {
            return nil, fmt.Errorf("session not found")
        }
        return nil, fmt.Errorf("failed to get session: %w", err)
    }
    
    var session Session
    if err := json.Unmarshal([]byte(data), &session); err != nil {
        return nil, fmt.Errorf("failed to unmarshal session: %w", err)
    }
    
    return &session, nil
}

func (s *redisSessionStore) getKey(sessionID string) string {
    return fmt.Sprintf("%s:session:%s", s.prefix, sessionID)
}
```

## Security Configuration

### Environment Variables
```bash
# JWT Configuration
JWT_PRIVATE_KEY_PATH=/path/to/private.pem
JWT_PUBLIC_KEY_PATH=/path/to/public.pem
JWT_ACCESS_TOKEN_TTL=15m
JWT_REFRESH_TOKEN_TTL=7d
JWT_ISSUER=todo-api
JWT_AUDIENCE=todo-app

# OAuth2 Configuration
GOOGLE_CLIENT_ID=your-google-client-id
GOOGLE_CLIENT_SECRET=your-google-client-secret
GOOGLE_REDIRECT_URL=http://localhost:8080/auth/google/callback

GITHUB_CLIENT_ID=your-github-client-id
GITHUB_CLIENT_SECRET=your-github-client-secret
GITHUB_REDIRECT_URL=http://localhost:8080/auth/github/callback

# Session Configuration
SESSION_SECRET=your-session-secret
SESSION_TTL=24h

# Redis Configuration
REDIS_URL=redis://localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
```

### Key Generation Script
```bash
#!/bin/bash
# scripts/generate-keys.sh

# Generate RSA private key
openssl genrsa -out private.pem 2048

# Extract public key
openssl rsa -in private.pem -pubout -out public.pem

# Set appropriate permissions
chmod 600 private.pem
chmod 644 public.pem

echo "JWT keys generated successfully!"
```

## Implementation Timeline

### Phase 1: Core Authentication (Week 1-2)
- [ ] JWT service implementation
- [ ] Password hashing service
- [ ] Basic authentication middleware
- [ ] User registration/login endpoints
- [ ] Unit tests for core auth components

### Phase 2: RBAC System (Week 3-4)
- [ ] RBAC domain models and database schema
- [ ] RBAC service implementation
- [ ] Permission-based middleware
- [ ] Role management endpoints
- [ ] Integration tests for RBAC

### Phase 3: OAuth2 Integration (Week 5)
- [ ] OAuth2 service implementation
- [ ] Social login endpoints
- [ ] Account linking functionality
- [ ] OAuth2 flow testing

### Phase 4: Session Management (Week 6)
- [ ] Redis session store implementation
- [ ] Session middleware
- [ ] Session cleanup jobs
- [ ] Session security testing

### Phase 5: Security Hardening (Week 7)
- [ ] Rate limiting implementation
- [ ] CSRF protection
- [ ] Security headers middleware
- [ ] Penetration testing

## Security Considerations

### Token Security
- Use RSA-256 for JWT signing
- Implement token rotation
- Store refresh tokens securely
- Implement token blacklisting

### Password Security
- Use Argon2id for password hashing
- Implement password strength requirements
- Add account lockout after failed attempts
- Implement password reset flow

### Session Security
- Use secure, httpOnly cookies
- Implement CSRF protection
- Set appropriate session timeouts
- Clean up expired sessions

### API Security
- Implement rate limiting
- Use HTTPS in production
- Validate all inputs
- Log security events

## Monitoring and Alerting

### Metrics to Track
- Authentication success/failure rates
- Token generation/validation latency
- Failed login attempts per IP
- Session creation/destruction rates
- Permission check performance

### Alert Conditions
- High number of failed logins
- Unusual token validation failures
- Slow authentication response times
- Suspicious permission escalation attempts

## Testing Strategy

### Unit Tests
- JWT service functionality
- Password hashing/verification
- RBAC permission checks
- Session store operations

### Integration Tests
- End-to-end authentication flows
- OAuth2 integration
- Middleware functionality
- Database operations

### Security Tests
- Token manipulation attempts
- Permission bypass attempts
- Session hijacking scenarios
- Brute force protection

This authentication and authorization system provides a robust, secure foundation for the Go API backend with comprehensive JWT/OAuth2 support, fine-grained RBAC, and secure session management.