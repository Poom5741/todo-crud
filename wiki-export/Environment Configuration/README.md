# Environment Configuration

## Overview

The Sphere E-learning platform uses a comprehensive environment configuration system supporting multiple deployment environments (development, staging, production) with environment-specific settings, secrets management, and feature toggles.

## Environment Structure

### Environment Types

| Environment | Purpose                | URL                  | Database        | Features               |
| ----------- | ---------------------- | -------------------- | --------------- | ---------------------- |
| Development | Local development      | localhost:3000       | Local databases | All features enabled   |
| Staging     | Pre-production testing | staging.sphere.com   | Shared test DB  | Production-like config |
| Production  | Live system            | sphere-elearning.com | Production DB   | Stable features only   |

## Configuration Management

### Environment Variables Structure

```bash
# Database Configuration
DATABASE_URL=postgresql://user:password@host:5432/sphere_elearning
MONGODB_URL=mongodb://user:password@host:27017/sphere_content
REDIS_URL=redis://host:6379/0

# Application Configuration
PORT=8080
ENVIRONMENT=development
LOG_LEVEL=debug
JWT_ACCESS_SECRET=your_jwt_access_secret
JWT_REFRESH_SECRET=your_jwt_refresh_secret
JWT_ACCESS_EXPIRES=15m
JWT_REFRESH_EXPIRES=7d

# External Services
AZURE_CLIENT_ID=your_azure_client_id
AZURE_CLIENT_SECRET=your_azure_client_secret
AZURE_TENANT_ID=your_azure_tenant_id

# Feature Toggles
FEATURE_ADVANCED_ANALYTICS=true
FEATURE_AI_RECOMMENDATIONS=false
FEATURE_SOCIAL_LEARNING=true

# Rate Limiting
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=1000
RATE_LIMIT_WINDOW=3600

# File Storage
STORAGE_TYPE=azure_blob
AZURE_STORAGE_ACCOUNT=spherestorage
AZURE_STORAGE_CONTAINER=uploads

# Email Configuration
SMTP_HOST=smtp.gmail.com
SMTP_PORT=587
SMTP_USER=noreply@sphere-elearning.com
SMTP_PASSWORD=your_smtp_password

# Monitoring
OTEL_EXPORTER_OTLP_ENDPOINT=http://jaeger:14268/api/traces
PROMETHEUS_ENDPOINT=:9090/metrics
```

### Configuration Loading

```go
// config/config.go
package config

import (
    "os"
    "strconv"
    "time"

    "github.com/joho/godotenv"
)

type Config struct {
    Server     ServerConfig     `json:"server"`
    Database   DatabaseConfig   `json:"database"`
    JWT        JWTConfig        `json:"jwt"`
    Redis      RedisConfig      `json:"redis"`
    Features   FeaturesConfig   `json:"features"`
    RateLimit  RateLimitConfig  `json:"rate_limit"`
    Storage    StorageConfig    `json:"storage"`
    Email      EmailConfig      `json:"email"`
    Monitoring MonitoringConfig `json:"monitoring"`
}

type ServerConfig struct {
    Port        string `json:"port"`
    Environment string `json:"environment"`
    LogLevel    string `json:"log_level"`
}

type DatabaseConfig struct {
    Postgres PostgresConfig `json:"postgres"`
    MongoDB  MongoConfig    `json:"mongodb"`
}

type PostgresConfig struct {
    URL             string        `json:"url"`
    MaxOpenConns    int           `json:"max_open_conns"`
    MaxIdleConns    int           `json:"max_idle_conns"`
    ConnMaxLifetime time.Duration `json:"conn_max_lifetime"`
}

func Load() *Config {
    // Load environment file if exists
    if err := godotenv.Load(); err != nil {
        // Not critical in production
    }

    return &Config{
        Server: ServerConfig{
            Port:        getEnv("PORT", "8080"),
            Environment: getEnv("ENVIRONMENT", "development"),
            LogLevel:    getEnv("LOG_LEVEL", "info"),
        },
        Database: DatabaseConfig{
            Postgres: PostgresConfig{
                URL:             getEnv("DATABASE_URL", ""),
                MaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
                MaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 5),
                ConnMaxLifetime: getEnvDuration("DB_CONN_MAX_LIFETIME", "5m"),
            },
            MongoDB: MongoConfig{
                URL:      getEnv("MONGODB_URL", ""),
                Database: getEnv("MONGODB_DATABASE", "sphere_content"),
                Timeout:  getEnvDuration("MONGODB_TIMEOUT", "10s"),
            },
        },
        JWT: JWTConfig{
            AccessSecret:  getEnv("JWT_ACCESS_SECRET", ""),
            RefreshSecret: getEnv("JWT_REFRESH_SECRET", ""),
            AccessExpires: getEnvDuration("JWT_ACCESS_EXPIRES", "15m"),
            RefreshExpires: getEnvDuration("JWT_REFRESH_EXPIRES", "7d"),
        },
        Features: FeaturesConfig{
            AdvancedAnalytics:  getEnvBool("FEATURE_ADVANCED_ANALYTICS", false),
            AIRecommendations: getEnvBool("FEATURE_AI_RECOMMENDATIONS", false),
            SocialLearning:    getEnvBool("FEATURE_SOCIAL_LEARNING", false),
        },
    }
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
    if value := os.Getenv(key); value != "" {
        if intValue, err := strconv.Atoi(value); err == nil {
            return intValue
        }
    }
    return defaultValue
}
```

### Environment-Specific Files

#### Development Environment (.env.development)

```bash
# Development Configuration
ENVIRONMENT=development
LOG_LEVEL=debug
PORT=8080

# Local Database URLs
DATABASE_URL=postgresql://sphere:sphere@localhost:5432/sphere_dev
MONGODB_URL=mongodb://localhost:27017/sphere_content_dev
REDIS_URL=redis://localhost:6379/0

# Development JWT Secrets (non-production)
JWT_ACCESS_SECRET=dev_access_secret_12345
JWT_REFRESH_SECRET=dev_refresh_secret_67890

# Feature Toggles (all enabled for development)
FEATURE_ADVANCED_ANALYTICS=true
FEATURE_AI_RECOMMENDATIONS=true
FEATURE_SOCIAL_LEARNING=true

# Development Services
SMTP_HOST=localhost
SMTP_PORT=1025  # MailHog for local email testing
STORAGE_TYPE=local
LOCAL_STORAGE_PATH=./uploads

# Monitoring (local)
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:14268/api/traces
PROMETHEUS_ENDPOINT=localhost:9090/metrics

# Rate Limiting (relaxed for development)
RATE_LIMIT_ENABLED=false
```

#### Staging Environment (.env.staging)

```bash
# Staging Configuration
ENVIRONMENT=staging
LOG_LEVEL=info
PORT=8080

# Staging Database URLs
DATABASE_URL=postgresql://sphere_staging:${DB_PASSWORD}@postgres-staging.azure.com/sphere_staging
MONGODB_URL=mongodb://sphere_staging:${MONGO_PASSWORD}@cosmos-staging.azure.com/sphere_content_staging
REDIS_URL=redis://redis-staging.azure.com:6380/0?ssl=true

# Staging JWT Secrets (from Azure Key Vault)
JWT_ACCESS_SECRET=${JWT_ACCESS_SECRET_STAGING}
JWT_REFRESH_SECRET=${JWT_REFRESH_SECRET_STAGING}

# Feature Toggles (production-like)
FEATURE_ADVANCED_ANALYTICS=true
FEATURE_AI_RECOMMENDATIONS=false
FEATURE_SOCIAL_LEARNING=true

# Azure Services
AZURE_STORAGE_ACCOUNT=spherestagingstorage
AZURE_STORAGE_CONTAINER=uploads
STORAGE_TYPE=azure_blob

# Email (SendGrid staging)
SMTP_HOST=smtp.sendgrid.net
SMTP_PORT=587
SMTP_USER=apikey
SMTP_PASSWORD=${SENDGRID_API_KEY_STAGING}

# Monitoring
OTEL_EXPORTER_OTLP_ENDPOINT=https://jaeger-staging.sphere.com/api/traces
APPLICATION_INSIGHTS_INSTRUMENTATION_KEY=${AI_KEY_STAGING}

# Rate Limiting (production-like)
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=500
RATE_LIMIT_WINDOW=3600
```

#### Production Environment (.env.production)

```bash
# Production Configuration
ENVIRONMENT=production
LOG_LEVEL=warn
PORT=8080

# Production Database URLs (from Azure Key Vault)
DATABASE_URL=${PRODUCTION_DATABASE_URL}
MONGODB_URL=${PRODUCTION_MONGODB_URL}
REDIS_URL=${PRODUCTION_REDIS_URL}

# Production JWT Secrets (from Azure Key Vault)
JWT_ACCESS_SECRET=${JWT_ACCESS_SECRET_PROD}
JWT_REFRESH_SECRET=${JWT_REFRESH_SECRET_PROD}
JWT_ACCESS_EXPIRES=15m
JWT_REFRESH_EXPIRES=7d

# Feature Toggles (stable features only)
FEATURE_ADVANCED_ANALYTICS=true
FEATURE_AI_RECOMMENDATIONS=false
FEATURE_SOCIAL_LEARNING=true

# Azure Production Services
AZURE_STORAGE_ACCOUNT=sphereprodstorage
AZURE_STORAGE_CONTAINER=uploads
STORAGE_TYPE=azure_blob

# Email (SendGrid production)
SMTP_HOST=smtp.sendgrid.net
SMTP_PORT=587
SMTP_USER=apikey
SMTP_PASSWORD=${SENDGRID_API_KEY_PROD}

# Monitoring
OTEL_EXPORTER_OTLP_ENDPOINT=https://jaeger.sphere-elearning.com/api/traces
APPLICATION_INSIGHTS_INSTRUMENTATION_KEY=${AI_KEY_PROD}

# Rate Limiting (strict for production)
RATE_LIMIT_ENABLED=true
RATE_LIMIT_REQUESTS=1000
RATE_LIMIT_WINDOW=3600

# Security
CORS_ORIGINS=https://sphere-elearning.com,https://admin.sphere-elearning.com
TRUSTED_PROXIES=10.0.0.0/8,172.16.0.0/12,192.168.0.0/16
```

## Secrets Management

### Azure Key Vault Integration

```go
// config/secrets.go
package config

import (
    "context"
    "fmt"

    "github.com/Azure/azure-sdk-for-go/sdk/keyvault/azsecrets"
    "github.com/Azure/azure-sdk-for-go/sdk/azidentity"
)

type SecretsManager struct {
    client *azsecrets.Client
    vault  string
}

func NewSecretsManager(vaultURL string) (*SecretsManager, error) {
    cred, err := azidentity.NewDefaultAzureCredential(nil)
    if err != nil {
        return nil, err
    }

    client, err := azsecrets.NewClient(vaultURL, cred, nil)
    if err != nil {
        return nil, err
    }

    return &SecretsManager{
        client: client,
        vault:  vaultURL,
    }, nil
}

func (s *SecretsManager) GetSecret(ctx context.Context, name string) (string, error) {
    resp, err := s.client.GetSecret(ctx, name, "", nil)
    if err != nil {
        return "", fmt.Errorf("failed to get secret %s: %w", name, err)
    }

    return *resp.Value, nil
}

// Load secrets from Azure Key Vault
func (c *Config) LoadSecrets(ctx context.Context) error {
    if c.Server.Environment == "development" {
        return nil // Skip in development
    }

    vaultURL := fmt.Sprintf("https://sphere-%s-vault.vault.azure.net/", c.Server.Environment)
    secretsManager, err := NewSecretsManager(vaultURL)
    if err != nil {
        return err
    }

    // Load database secrets
    if dbSecret, err := secretsManager.GetSecret(ctx, "database-url"); err == nil {
        c.Database.Postgres.URL = dbSecret
    }

    // Load JWT secrets
    if accessSecret, err := secretsManager.GetSecret(ctx, "jwt-access-secret"); err == nil {
        c.JWT.AccessSecret = accessSecret
    }

    if refreshSecret, err := secretsManager.GetSecret(ctx, "jwt-refresh-secret"); err == nil {
        c.JWT.RefreshSecret = refreshSecret
    }

    return nil
}
```

### Kubernetes Secrets

```yaml
# k8s/secrets/database-secrets.yaml
apiVersion: v1
kind: Secret
metadata:
  name: database-secrets
  namespace: sphere-prod
type: Opaque
stringData:
  postgres-url: "postgresql://user:password@host:5432/sphere_prod"
  mongodb-url: "mongodb://user:password@host:27017/sphere_content_prod"
  redis-url: "redis://host:6379/0"
---
apiVersion: v1
kind: Secret
metadata:
  name: jwt-secrets
  namespace: sphere-prod
type: Opaque
stringData:
  access-secret: "production_access_secret"
  refresh-secret: "production_refresh_secret"
---
apiVersion: v1
kind: Secret
metadata:
  name: azure-secrets
  namespace: sphere-prod
type: Opaque
stringData:
  client-id: "azure_client_id"
  client-secret: "azure_client_secret"
  tenant-id: "azure_tenant_id"
```

## Feature Flags

### Feature Toggle System

```go
// features/toggles.go
package features

type FeatureToggle struct {
    Name        string `json:"name"`
    Enabled     bool   `json:"enabled"`
    Description string `json:"description"`
    Rollout     int    `json:"rollout"` // Percentage rollout
}

type FeatureManager struct {
    toggles map[string]*FeatureToggle
    config  *config.Config
}

func NewFeatureManager(cfg *config.Config) *FeatureManager {
    fm := &FeatureManager{
        toggles: make(map[string]*FeatureToggle),
        config:  cfg,
    }

    fm.initializeToggles()
    return fm
}

func (fm *FeatureManager) initializeToggles() {
    fm.toggles["advanced_analytics"] = &FeatureToggle{
        Name:        "advanced_analytics",
        Enabled:     fm.config.Features.AdvancedAnalytics,
        Description: "Advanced analytics dashboard",
        Rollout:     100,
    }

    fm.toggles["ai_recommendations"] = &FeatureToggle{
        Name:        "ai_recommendations",
        Enabled:     fm.config.Features.AIRecommendations,
        Description: "AI-powered course recommendations",
        Rollout:     25, // 25% rollout
    }

    fm.toggles["social_learning"] = &FeatureToggle{
        Name:        "social_learning",
        Enabled:     fm.config.Features.SocialLearning,
        Description: "Social learning features",
        Rollout:     100,
    }
}

func (fm *FeatureManager) IsEnabled(featureName string, userID ...string) bool {
    toggle, exists := fm.toggles[featureName]
    if !exists {
        return false
    }

    if !toggle.Enabled {
        return false
    }

    // Rollout percentage check
    if toggle.Rollout < 100 && len(userID) > 0 {
        return fm.isInRollout(userID[0], toggle.Rollout)
    }

    return true
}

func (fm *FeatureManager) isInRollout(userID string, percentage int) bool {
    hash := fnv.New32a()
    hash.Write([]byte(userID))
    return int(hash.Sum32()%100) < percentage
}
```

## Configuration Validation

### Validation Rules

```go
// config/validator.go
package config

import (
    "fmt"
    "net/url"
    "strconv"
)

func (c *Config) Validate() error {
    var errors []string

    // Server validation
    if c.Server.Port == "" {
        errors = append(errors, "PORT is required")
    }

    if _, err := strconv.Atoi(c.Server.Port); err != nil {
        errors = append(errors, "PORT must be a valid number")
    }

    // Database validation
    if c.Database.Postgres.URL == "" {
        errors = append(errors, "DATABASE_URL is required")
    } else {
        if _, err := url.Parse(c.Database.Postgres.URL); err != nil {
            errors = append(errors, "DATABASE_URL must be a valid URL")
        }
    }

    // JWT validation
    if c.JWT.AccessSecret == "" {
        errors = append(errors, "JWT_ACCESS_SECRET is required")
    }

    if len(c.JWT.AccessSecret) < 32 {
        errors = append(errors, "JWT_ACCESS_SECRET must be at least 32 characters")
    }

    if c.JWT.RefreshSecret == "" {
        errors = append(errors, "JWT_REFRESH_SECRET is required")
    }

    // Environment-specific validation
    if c.Server.Environment == "production" {
        if c.Server.LogLevel == "debug" {
            errors = append(errors, "LOG_LEVEL should not be 'debug' in production")
        }

        if !c.RateLimit.Enabled {
            errors = append(errors, "RATE_LIMIT_ENABLED should be true in production")
        }
    }

    if len(errors) > 0 {
        return fmt.Errorf("configuration validation failed: %v", errors)
    }

    return nil
}
```

## Frontend Environment Configuration

### Next.js Configuration

```javascript
// next.config.js
const nextConfig = {
  env: {
    NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL,
    NEXT_PUBLIC_BACKOFFICE_API_URL: process.env.NEXT_PUBLIC_BACKOFFICE_API_URL,
    NEXT_PUBLIC_ENVIRONMENT: process.env.NEXT_PUBLIC_ENVIRONMENT,
    NEXT_PUBLIC_AZURE_CLIENT_ID: process.env.NEXT_PUBLIC_AZURE_CLIENT_ID,
  },

  async headers() {
    return [
      {
        source: "/api/:path*",
        headers: [
          {
            key: "Access-Control-Allow-Origin",
            value:
              process.env.NODE_ENV === "production"
                ? "https://sphere-elearning.com"
                : "*",
          },
        ],
      },
    ];
  },

  async redirects() {
    if (process.env.NODE_ENV === "production") {
      return [
        {
          source: "/admin",
          destination: "https://admin.sphere-elearning.com",
          permanent: true,
        },
      ];
    }
    return [];
  },
};

module.exports = nextConfig;
```

### Environment Variables for Frontend

```bash
# Frontend Environment Variables

# API Endpoints
NEXT_PUBLIC_API_URL=https://api.sphere-elearning.com
NEXT_PUBLIC_BACKOFFICE_API_URL=https://backoffice-api.sphere-elearning.com
NEXT_PUBLIC_WS_URL=wss://ws.sphere-elearning.com

# Application Configuration
NEXT_PUBLIC_ENVIRONMENT=production
NEXT_PUBLIC_APP_NAME="Sphere E-learning"
NEXT_PUBLIC_APP_VERSION=1.0.0

# Authentication
NEXT_PUBLIC_AZURE_CLIENT_ID=your_azure_client_id
NEXT_PUBLIC_AUTH_REDIRECT_URI=https://sphere-elearning.com/auth/callback

# Feature Flags (public)
NEXT_PUBLIC_FEATURE_DARK_MODE=true
NEXT_PUBLIC_FEATURE_PWA=true
NEXT_PUBLIC_FEATURE_OFFLINE_MODE=false

# Analytics
NEXT_PUBLIC_GA_MEASUREMENT_ID=G-XXXXXXXXXX
NEXT_PUBLIC_HOTJAR_ID=1234567

# CDN and Assets
NEXT_PUBLIC_CDN_URL=https://cdn.sphere-elearning.com
NEXT_PUBLIC_IMAGES_DOMAIN=images.sphere-elearning.com
```

## Environment Setup Scripts

### Setup Script

```bash
#!/bin/bash
# scripts/setup-env.sh

set -e

ENVIRONMENT=${1:-development}

echo "Setting up environment: $ENVIRONMENT"

# Create environment directory if it doesn't exist
mkdir -p config/environments

# Copy environment template
if [ "$ENVIRONMENT" = "development" ]; then
    cp .env.example .env
    echo "Created development .env file"
elif [ "$ENVIRONMENT" = "staging" ]; then
    cp config/environments/.env.staging.template .env
    echo "Created staging .env file"
elif [ "$ENVIRONMENT" = "production" ]; then
    echo "Production environment requires manual configuration"
    echo "Please set up Azure Key Vault secrets"
    exit 1
else
    echo "Unknown environment: $ENVIRONMENT"
    exit 1
fi

# Install dependencies
echo "Installing dependencies..."
go mod download
cd front && npm ci && cd ..

# Setup local databases for development
if [ "$ENVIRONMENT" = "development" ]; then
    echo "Starting local databases..."
    docker-compose -f docker-compose.dev.yml up -d postgres mongodb redis

    # Wait for databases to be ready
    sleep 10

    # Run migrations
    make migrate
fi

echo "Environment $ENVIRONMENT setup complete!"
echo "Run 'make backend frontend' to start the application"
```

## Monitoring Configuration

### Health Check Configuration

```go
// health/checker.go
package health

type HealthChecker struct {
    config   *config.Config
    postgres *sql.DB
    mongodb  *mongo.Client
    redis    *redis.Client
}

type HealthStatus struct {
    Status      string                 `json:"status"`
    Environment string                 `json:"environment"`
    Version     string                 `json:"version"`
    Timestamp   time.Time              `json:"timestamp"`
    Services    map[string]ServiceHealth `json:"services"`
}

type ServiceHealth struct {
    Status      string        `json:"status"`
    ResponseTime time.Duration `json:"response_time"`
    Error       string        `json:"error,omitempty"`
}

func (h *HealthChecker) Check(ctx context.Context) *HealthStatus {
    status := &HealthStatus{
        Status:      "healthy",
        Environment: h.config.Server.Environment,
        Version:     h.config.Server.Version,
        Timestamp:   time.Now(),
        Services:    make(map[string]ServiceHealth),
    }

    // Check PostgreSQL
    status.Services["postgres"] = h.checkPostgres(ctx)

    // Check MongoDB
    status.Services["mongodb"] = h.checkMongoDB(ctx)

    // Check Redis
    status.Services["redis"] = h.checkRedis(ctx)

    // Determine overall status
    for _, service := range status.Services {
        if service.Status != "healthy" {
            status.Status = "unhealthy"
            break
        }
    }

    return status
}
```

---

This comprehensive environment configuration ensures proper setup across all deployment environments with security, scalability, and maintainability in mind.
