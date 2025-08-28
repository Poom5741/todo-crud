# Technology Stack

## Overview

The Sphere E-learning platform is built on a modern, scalable technology stack designed to support enterprise-grade requirements. This document outlines all technologies, frameworks, and tools used across the entire platform.

## Backend Technology Stack

### Core Technologies

**Language & Runtime**

- **Go 1.20+**: Primary backend programming language
- **Gin Framework**: HTTP web framework for REST API development
- **CGO**: Disabled for static binary compilation

**Architecture Pattern**

- **Clean Architecture**: Hexagonal architecture with ports and adapters
- **Dependency Injection**: Manual constructor injection
- **Repository Pattern**: Data access abstraction layer
- **Middleware Pattern**: Request/response processing pipeline

### Backend Dependencies

```go
// Key Go modules used in the project
module github.com/sphere/e-learning

require (
    github.com/gin-gonic/gin v1.9.1
    github.com/golang-jwt/jwt/v4 v4.5.0
    github.com/lib/pq v1.10.9                    // PostgreSQL driver
    go.mongodb.org/mongo-driver v1.12.1         // MongoDB driver
    github.com/go-redis/redis/v8 v8.11.5        // Redis client
    github.com/google/uuid v1.3.0               // UUID generation
    github.com/joho/godotenv v1.4.0             // Environment configuration
    github.com/swaggo/gin-swagger v1.6.0        // Swagger documentation
)
```

### Database Technologies

**PostgreSQL**

- **Version**: 15+
- **Usage**: Primary relational database
- **Features**: ACID compliance, complex queries, referential integrity
- **Extensions**: pg_stat_statements for performance monitoring

**MongoDB**

- **Version**: 6.0+
- **Usage**: Document storage for flexible content
- **Features**: Schema flexibility, JSON-like documents, aggregation pipelines
- **Connection**: MongoDB driver with connection pooling

**Redis**

- **Version**: 7.0+ (Valkey compatible)
- **Usage**: Caching, session storage, rate limiting
- **Features**: In-memory data structure store, pub/sub messaging
- **Configuration**: Password authentication, persistence enabled

### API Documentation

**OpenAPI/Swagger**

- **Version**: OpenAPI 3.0
- **Tools**: Swaggo for Go documentation generation
- **Features**: Interactive API documentation, request/response validation
- **Endpoints**: Comprehensive API documentation for all services

## Frontend Technology Stack

### Core Framework

**React Ecosystem**

- **React**: 18.2+ with concurrent features
- **Next.js**: 13+ with App Router and Server Components
- **TypeScript**: 5.0+ for type safety and developer experience
- **Node.js**: 18+ LTS via NVM for consistent development environment

### Build and Package Management

**Monorepo Management**

- **Turbo**: Incremental builds and caching
- **Package Manager**: npm with workspace support
- **Build Tool**: Next.js built-in bundler with SWC compiler
- **Development**: Hot module replacement and fast refresh

### State Management

**Client State**

- **React Context**: Global application state
- **Custom Hooks**: Reusable state logic
- **Local State**: useState and useReducer for component state

**Server State**

- **TanStack Query**: Server state management and caching
- **Features**: Automatic refetching, optimistic updates, offline support
- **Integration**: React Suspense compatible

### Styling and UI

**CSS Framework**

- **Tailwind CSS**: Utility-first CSS framework
- **Design System**: Custom design tokens and component library
- **Responsive Design**: Mobile-first responsive design system
- **Dark Mode**: Built-in theme switching support

**Component Libraries**

- **Custom Components**: Internally developed component library
- **Icons**: React Icons library for scalable vector icons
- **Forms**: React Hook Form for performant forms with validation

### Frontend Dependencies

```json
{
  "dependencies": {
    "react": "^18.2.0",
    "next": "^13.5.0",
    "@tanstack/react-query": "^4.35.0",
    "tailwindcss": "^3.3.0",
    "typescript": "^5.2.0",
    "react-hook-form": "^7.46.0",
    "react-hot-toast": "^2.4.1",
    "framer-motion": "^10.16.0"
  }
}
```

## Infrastructure Technology Stack

### Containerization

**Docker**

- **Multi-stage Builds**: Optimized container images
- **Base Images**: Chainguard images for security and minimal size
- **Container Registry**: Azure Container Registry (ACR)
- **Local Development**: Docker Compose for service orchestration

**Container Configuration**

```dockerfile
# Example multi-stage build
FROM cgr.dev/chainguard/go:latest AS build
FROM cgr.dev/chainguard/static:latest
```

### Orchestration

**Kubernetes**

- **Platform**: Azure Kubernetes Service (AKS)
- **Configuration Management**: Kustomize with overlays
- **Auto-scaling**: Horizontal Pod Autoscaler (HPA)
- **Ingress**: Azure Application Gateway Ingress Controller

**Kustomize Structure**

- **Base**: Common Kubernetes manifests
- **Overlays**: Environment-specific configurations (dev/prod)
- **Patches**: Strategic merge patches for environment differences

### Infrastructure as Code

**Terraform**

- **Provider**: Azure Resource Manager (azurerm)
- **State Management**: Remote backend with Azure Storage
- **Modules**: Reusable infrastructure components
- **Environments**: Separate state files for dev/prod

**Azure Services**

- **Compute**: Azure Kubernetes Service (AKS)
- **Databases**: PostgreSQL Flexible Server, Cosmos DB for MongoDB
- **Caching**: Azure Cache for Redis
- **Storage**: Azure Blob Storage with CDN
- **Networking**: Application Gateway, Front Door, Web Application Firewall
- **Configuration**: Azure App Configuration, Key Vault for secrets

## Development Tools

### Code Quality

**Pre-commit Hooks**

- **golangci-lint**: Go code linting and static analysis
- **ESLint**: JavaScript/TypeScript linting
- **Prettier**: Code formatting
- **Security**: gosec for Go security analysis

**Testing Frameworks**

- **Backend**: Go's built-in testing framework
- **Frontend**: Jest with React Testing Library
- **E2E**: Playwright for end-to-end testing
- **Load Testing**: k6 for performance testing

### Development Environment

**Environment Management**

- **direnv**: Automatic environment loading
- **Make**: Task automation and build commands
- **Git Hooks**: Automated quality checks
- **NVM**: Node.js version management

**IDE Support**

- **VS Code**: Recommended editor with extensions
- **Go Extension**: Official Go language support
- **TypeScript**: Built-in TypeScript support
- **Debugging**: Integrated debugging support

### Build and Deployment

**CI/CD Pipeline**

- **GitLab CI/CD**: Automated pipeline execution
- **Pipeline Stages**: Test, build, security scan, deploy
- **Artifacts**: Container images and deployment manifests
- **Rollback**: Automated rollback capabilities

**Build Tools**

```makefile
# Key Make targets
setup:        # Install tools and pre-commit hooks
backend:      # Start backend services
frontend:     # Start frontend applications
test:         # Run all tests
deploy:       # Deploy to target environment
```

## Monitoring and Observability

### Application Monitoring

**Logging**

- **Structured Logging**: JSON format with correlation IDs
- **Log Aggregation**: Centralized logging system
- **Log Levels**: Configurable log levels (debug, info, warn, error)
- **Sensitive Data**: Automatic censoring of sensitive information

**Metrics and Tracing**

- **Custom Metrics**: Business and technical metrics
- **Distributed Tracing**: Request tracing across services
- **Health Checks**: Automated health endpoint monitoring
- **Performance**: Application Performance Monitoring (APM)

### Infrastructure Monitoring

**Azure Monitoring**

- **Application Insights**: Application performance monitoring
- **Azure Monitor**: Infrastructure and resource monitoring
- **Log Analytics**: Centralized log analysis
- **Alerts**: Automated alerting and notifications

## Security Technologies

### Authentication and Authorization

**JWT (JSON Web Tokens)**

- **Access Tokens**: Short-lived tokens for API access
- **Refresh Tokens**: Long-lived tokens for token renewal
- **Token Validation**: Middleware-based token validation
- **Security**: Secure token storage and transmission

**Role-Based Access Control (RBAC)**

- **Roles**: Hierarchical role system
- **Permissions**: Granular permission model
- **Middleware**: Authorization middleware for API endpoints
- **Admin Interface**: Role management through backoffice

### Data Security

**Encryption**

- **At Rest**: Database encryption and encrypted storage
- **In Transit**: TLS 1.3 for all communications
- **Application**: Symmetric encryption for sensitive data
- **Key Management**: Azure Key Vault for secrets

**Security Scanning**

- **Container Scanning**: Automated vulnerability scanning
- **Dependency Scanning**: Security audit of dependencies
- **Static Analysis**: Code security analysis
- **Runtime Security**: Runtime protection and monitoring

## Testing Technology Stack

### Unit Testing

**Backend Testing**

- **Framework**: Go's built-in testing package
- **Mocking**: Manual mocks and interfaces
- **Coverage**: Code coverage reporting with go cover
- **Race Detection**: Concurrent code testing

**Frontend Testing**

- **Framework**: Jest with React Testing Library
- **Component Testing**: Isolated component testing
- **Snapshot Testing**: UI regression testing
- **Coverage**: Istanbul for code coverage

### Integration Testing

**Database Testing**

- **Test Containers**: Docker-based test databases
- **Fixtures**: Test data management
- **Cleanup**: Automatic test data cleanup
- **Isolation**: Test isolation and parallel execution

### End-to-End Testing

**Playwright**

- **Browser Testing**: Multi-browser E2E testing
- **API Testing**: REST API testing capabilities
- **Visual Testing**: Screenshot comparison testing
- **Parallel Execution**: Concurrent test execution

**Load Testing**

- **k6**: JavaScript-based load testing
- **Performance**: API performance and stress testing
- **Scenarios**: Complex user journey testing
- **Monitoring**: Real-time performance metrics

## Performance Technologies

### Caching Strategy

**Multi-Level Caching**

- **Redis**: Application-level caching
- **Database**: Query result caching
- **CDN**: Static asset caching
- **Browser**: Client-side caching strategies

### Optimization Tools

**Frontend Optimization**

- **Bundle Analysis**: Webpack bundle analyzer
- **Code Splitting**: Automatic route-based splitting
- **Image Optimization**: Next.js automatic image optimization
- **Web Vitals**: Performance monitoring and optimization

**Backend Optimization**

- **Connection Pooling**: Database connection optimization
- **Query Optimization**: Database query performance
- **Memory Management**: Go garbage collection tuning
- **Profiling**: Built-in Go profiling tools

## Version Requirements

### Minimum Requirements

**Development Environment**

- **Go**: 1.20 or higher
- **Node.js**: 18 LTS or higher
- **Docker**: 20.10 or higher
- **Kubernetes**: 1.25 or higher

**Production Environment**

- **Azure**: Latest stable versions
- **PostgreSQL**: 15 or higher
- **MongoDB**: 6.0 or higher
- **Redis**: 7.0 or higher

### Compatibility Matrix

| Component  | Development | Staging | Production |
| ---------- | ----------- | ------- | ---------- |
| Go         | 1.20+       | 1.21+   | 1.21+      |
| Node.js    | 18 LTS      | 18 LTS  | 18 LTS     |
| PostgreSQL | 15          | 15      | 15         |
| MongoDB    | 6.0         | 6.0     | 6.0        |
| Redis      | 7.0         | 7.0     | 7.0        |
| Kubernetes | 1.25+       | 1.26+   | 1.27+      |

## Migration and Updates

### Technology Evolution

**Planned Updates**

- **Go**: Regular updates to latest stable versions
- **React**: Migration to latest React versions and features
- **Dependencies**: Regular dependency updates and security patches
- **Infrastructure**: Azure service updates and new features

**Migration Strategy**

- **Gradual Migration**: Incremental updates with backward compatibility
- **Testing**: Comprehensive testing before production deployment
- **Rollback**: Automated rollback capabilities for failed migrations
- **Documentation**: Updated documentation for all technology changes

## Conclusion

The technology stack for the Sphere E-learning platform is designed for scalability, maintainability, and security. The combination of modern languages, frameworks, and cloud-native technologies provides a solid foundation for current needs and future growth. Regular updates and monitoring ensure the platform stays current with security patches and performance improvements.
