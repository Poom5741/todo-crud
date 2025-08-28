# Todo App - Go API Backend

A robust REST API backend for the Todo CRUD application built with Go, Gin framework, PostgreSQL, and Redis.

## Features

- 🔐 **Authentication & Authorization**: JWT-based auth with role-based access control
- 📝 **Todo Management**: Full CRUD operations for todos with filtering and search
- 👤 **User Management**: User registration, profile management, and account operations
- 🗄️ **Database**: PostgreSQL with GORM for data persistence
- 🚀 **Caching**: Redis for session management and performance optimization
- 🛡️ **Security**: Password hashing, JWT tokens, CORS, rate limiting
- 📊 **Monitoring**: Health checks, logging, and graceful shutdown
- 🐳 **Docker**: Containerized development environment

## Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin Web Framework
- **Database**: PostgreSQL with GORM ORM
- **Cache**: Redis
- **Authentication**: JWT (golang-jwt/jwt)
- **Password Hashing**: bcrypt
- **Validation**: go-playground/validator
- **Environment**: godotenv

## 📋 Implementation Plan

This project follows a detailed implementation plan documented in the parent directory. The `.traerc` configuration file contains the complete roadmap and specifications.

### 📚 Documentation References

All implementation details are documented in the parent directory:

- **[Go Backend Architecture](../go-backend-architecture.md)** - Clean architecture design and package structure
- **[API Design Specifications](../api-design-specifications.md)** - RESTful API endpoints and schemas
- **[Database Integration](../database-integration.md)** - PostgreSQL, Redis, and MongoDB setup
- **[Authentication & Authorization](../authentication-authorization.md)** - JWT/OAuth2 and RBAC implementation
- **[Error Handling & Logging](../error-handling-logging.md)** - Structured error handling and monitoring
- **[Testing Methodology](../testing-methodology.md)** - Unit, integration, and performance testing
- **[Deployment Strategy](../deployment-strategy.md)** - Containerization and CI/CD pipeline
- **[Performance Optimization](../performance-optimization.md)** - Caching and optimization strategies
- **[Comprehensive Documentation](../comprehensive-documentation.md)** - API reference and developer guides
- **[Maintenance Plan](../maintenance-plan.md)** - Monitoring and maintenance procedures

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- PostgreSQL 15+
- Redis 7+
- Git

### Development Setup

1. **Initialize Go Module**
   ```bash
   go mod init go-api-backend
   go mod tidy
   ```

2. **Start Database Services**
   ```bash
   docker-compose up -d postgres redis
   ```

3. **Run Database Migrations**
   ```bash
   go run cmd/migrate/main.go
   ```

4. **Start the Server**
   ```bash
   go run cmd/server/main.go
   ```

5. **Verify Installation**
   ```bash
   curl http://localhost:8080/health
   ```

## 🏗️ Project Structure

```
go-api-backend/
├── cmd/                    # Application entry points
│   ├── server/            # Main server application
│   └── migrate/           # Database migration tool
├── internal/              # Private application code
│   ├── domain/           # Domain entities and business logic
│   ├── usecase/          # Use case implementations
│   ├── repository/       # Data access layer
│   ├── handler/          # HTTP handlers
│   ├── middleware/       # HTTP middleware
│   └── config/           # Configuration management
├── pkg/                   # Public library code
├── migrations/            # Database migration files
├── scripts/              # Build and deployment scripts
├── docs/                 # API documentation
├── tests/                # Test files
├── docker-compose.yml    # Development environment
├── Dockerfile           # Container image
├── Makefile            # Build automation
└── .traerc             # Trae configuration
```

## 🔧 Technology Stack

### Backend
- **Language**: Go 1.21+
- **Framework**: Gin
- **ORM**: GORM
- **Validation**: go-playground/validator
- **Logging**: logrus
- **Testing**: testify, gomock

### Databases
- **Primary**: PostgreSQL 15+
- **Cache**: Redis 7+
- **Document**: MongoDB 6+ (optional)

### Infrastructure
- **Containerization**: Docker
- **Orchestration**: Kubernetes
- **Monitoring**: Prometheus + Grafana
- **CI/CD**: GitHub Actions

## 📊 Implementation Phases

| Phase | Name | Duration | Status |
|-------|------|----------|--------|
| 1 | Foundation Setup | 2 weeks | 🔄 Pending |
| 2 | Core Domain Implementation | 3 weeks | ⏳ Waiting |
| 3 | Authentication & Authorization | 2 weeks | ⏳ Waiting |
| 4 | API Layer | 2 weeks | ⏳ Waiting |
| 5 | Database Integration | 2 weeks | ⏳ Waiting |
| 6 | Testing Implementation | 2 weeks | ⏳ Waiting |
| 7 | Monitoring & Logging | 1 week | ⏳ Waiting |
| 8 | Performance Optimization | 2 weeks | ⏳ Waiting |
| 9 | Deployment Setup | 2 weeks | ⏳ Waiting |
| 10 | Documentation & Maintenance | 2 weeks | ⏳ Waiting |

**Total Duration**: 20 weeks

## 🎯 Performance Targets

- **Response Time P95**: < 200ms
- **Throughput**: > 1000 RPS
- **Error Rate**: < 0.1%
- **Uptime**: > 99.9%
- **Cache Hit Ratio**: > 80%

## 🔒 Security Features

- JWT and OAuth2 authentication
- Role-based access control (RBAC)
- Argon2id password hashing
- SQL injection prevention
- XSS protection
- CORS configuration
- Encrypted data at rest
- Secure data transmission

## 📈 Monitoring & Observability

- Prometheus metrics collection
- Grafana dashboards
- Structured logging with logrus
- Health check endpoints
- Performance monitoring
- Error tracking and alerting

## 🧪 Testing Strategy

- **Unit Tests**: Domain logic and use cases
- **Integration Tests**: Database and API endpoints
- **Performance Tests**: Load and stress testing
- **Security Tests**: Vulnerability scanning
- **End-to-End Tests**: Complete user workflows

## 🚀 Deployment

### Development
```bash
docker-compose up -d
go run cmd/server/main.go
```

### Production
```bash
docker build -t go-api-backend .
docker run -p 8080:8080 go-api-backend
```

### Kubernetes
```bash
kubectl apply -f k8s/
```

## 📝 Environment Variables

### Required
- `DB_HOST` - PostgreSQL host
- `DB_PORT` - PostgreSQL port
- `DB_NAME` - Database name
- `DB_USER` - Database user
- `DB_PASSWORD` - Database password
- `REDIS_URL` - Redis connection URL
- `JWT_SECRET` - JWT signing secret
- `SERVER_PORT` - Server port (default: 8080)

### Optional
- `MONGODB_URL` - MongoDB connection URL
- `OAUTH_GOOGLE_CLIENT_ID` - Google OAuth client ID
- `OAUTH_GOOGLE_CLIENT_SECRET` - Google OAuth client secret
- `OAUTH_GITHUB_CLIENT_ID` - GitHub OAuth client ID
- `OAUTH_GITHUB_CLIENT_SECRET` - GitHub OAuth client secret
- `LOG_LEVEL` - Logging level (debug, info, warn, error)
- `PROMETHEUS_PORT` - Prometheus metrics port

## 🤝 Contributing

1. Follow the implementation phases in order
2. Refer to the detailed documentation for each component
3. Write tests for all new functionality
4. Follow Go best practices and coding standards
5. Update documentation as needed

## 📞 Support

For implementation guidance, refer to the comprehensive documentation in the parent directory. Each document provides detailed implementation instructions, code examples, and best practices.

## 🔗 Related Projects

- **Frontend**: `../todo-app/` - Next.js frontend application
- **Documentation**: `../wiki-export/` - Exported wiki documentation

---

**Next Steps**: Review the `.traerc` configuration and start with Phase 1: Foundation Setup as outlined in the implementation plan.