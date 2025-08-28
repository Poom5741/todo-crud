# System Overview

## Introduction

The Sphere E-learning platform is an enterprise-grade learning management system designed to provide scalable and secure educational experiences. The system employs a modern multi-service architecture with clear separation between presentation, business logic, and data persistence layers.

## Architecture Overview

The platform follows a clean architecture pattern with distinct service boundaries and well-defined interfaces between components.

```mermaid
graph TB
    subgraph "Presentation Layer"
        FE[Frontend React App]
        FO[Frontoffice Admin App]
        BE_API[Backend REST API]
        BO_API[Backoffice REST API]
    end

    subgraph "Business Logic Layer"
        BE_UC[Backend Use Cases]
        BO_UC[Backoffice Use Cases]
        AUTH[Authentication Service]
        CACHE[Caching Layer]
    end

    subgraph "Data Persistence Layer"
        PG[(PostgreSQL)]
        MG[(MongoDB)]
        RD[(Redis)]
        BLOB[Azure Blob Storage]
    end

    subgraph "Infrastructure Layer"
        K8S[Kubernetes Cluster]
        AGW[Application Gateway]
        WAF[Web Application Firewall]
        AZ[Azure Services]
    end

    FE --> BE_API
    FO --> BO_API
    BE_API --> BE_UC
    BO_API --> BO_UC
    BE_UC --> AUTH
    BO_UC --> AUTH
    BE_UC --> CACHE
    BO_UC --> CACHE
    AUTH --> PG
    BE_UC --> PG
    BE_UC --> MG
    BO_UC --> PG
    BO_UC --> MG
    CACHE --> RD
    BE_UC --> BLOB
    BO_UC --> BLOB

    K8S --> AGW
    AGW --> WAF
    WAF --> AZ
```

## Core System Components

### Frontend Applications

1. **Frontend (React/Next.js)** - Main user-facing application

   - Course browsing and enrollment
   - Interactive classroom experience
   - Assessment and exam taking
   - Progress tracking and achievements
   - User profile management

2. **Frontoffice (React/Next.js)** - Administrative interface
   - Content management and publishing
   - Course creation and editing
   - User administration
   - Assessment configuration
   - Analytics and reporting

### Backend Services

1. **Backend API (Go/Gin)** - Core business logic service

   - User authentication and authorization
   - Course and content delivery
   - Assessment processing
   - Progress tracking
   - Achievement management

2. **Backoffice API (Go/Gin)** - Administrative operations
   - Content management workflows
   - User administration
   - System configuration
   - Analytics and reporting
   - Audit logging

### Data Storage Systems

1. **PostgreSQL** - Primary relational database

   - User accounts and profiles
   - Course structure and metadata
   - Assessment results and progress
   - System configuration

2. **MongoDB** - Document storage

   - Course content and rich media
   - Assessment questions and answers
   - User-generated content
   - Activity logs

3. **Redis** - Caching and session management

   - Session storage
   - API rate limiting
   - Temporary data caching
   - Real-time features

4. **Azure Blob Storage** - File and media storage
   - Video content
   - Documents and presentations
   - User-uploaded files
   - Static assets

## System Features

### Learning Management

- **Course Management**: Create, organize, and deliver structured learning content
- **Assessment System**: Comprehensive exam and quiz functionality with multiple question types
- **Progress Tracking**: Real-time monitoring of learner progress and completion
- **Achievement System**: Badges, certificates, and gamification elements
- **Content Delivery**: Optimized delivery of various content types (video, text, interactive)

### Administrative Capabilities

- **User Management**: Role-based access control and user administration
- **Content Authoring**: Rich content creation and publishing workflows
- **Analytics**: Comprehensive reporting and data visualization
- **System Configuration**: Feature toggles and system-wide settings
- **Audit Trail**: Complete logging of administrative actions

### Technical Features

- **Scalable Architecture**: Microservices design supporting horizontal scaling
- **Multi-tenancy**: Support for multiple organizations and environments
- **API-First Design**: RESTful APIs with comprehensive OpenAPI documentation
- **Real-time Features**: WebSocket support for live interactions
- **Security**: JWT authentication, RBAC, and comprehensive security measures

## Technology Stack

### Backend Technologies

- **Language**: Go 1.20+
- **Framework**: Gin HTTP framework
- **Architecture**: Clean Architecture with dependency injection
- **Databases**: PostgreSQL, MongoDB, Redis
- **Storage**: Azure Blob Storage
- **Authentication**: JWT tokens with refresh mechanism

### Frontend Technologies

- **Framework**: React with Next.js
- **Language**: TypeScript
- **State Management**: React Context + TanStack Query
- **Styling**: Tailwind CSS with design system
- **Build Tool**: Turbo (monorepo management)

### Infrastructure

- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Kubernetes with Azure AKS
- **Infrastructure as Code**: Terraform
- **CI/CD**: GitLab CI/CD with automated testing
- **Monitoring**: Azure Application Insights

## Data Flow Architecture

### Request Processing Flow

```mermaid
sequenceDiagram
    participant Client as Client App
    participant Gateway as API Gateway
    participant Auth as Auth Middleware
    participant Handler as Request Handler
    participant UseCase as Business Logic
    participant Storage as Data Layer
    participant Cache as Redis Cache

    Client->>Gateway: HTTP Request
    Gateway->>Auth: Validate Token
    Auth->>Handler: Authorized Request
    Handler->>UseCase: Process Business Logic
    UseCase->>Cache: Check Cache
    alt Cache Hit
        Cache-->>UseCase: Return Cached Data
    else Cache Miss
        UseCase->>Storage: Query Database
        Storage-->>UseCase: Return Data
        UseCase->>Cache: Update Cache
    end
    UseCase-->>Handler: Return Result
    Handler-->>Gateway: HTTP Response
    Gateway-->>Client: Final Response
```

### Authentication Flow

```mermaid
sequenceDiagram
    participant User as User
    participant Frontend as Frontend App
    participant Auth as Auth Service
    participant DB as User Database

    User->>Frontend: Login Request
    Frontend->>Auth: Credentials
    Auth->>DB: Validate User
    DB-->>Auth: User Data
    Auth->>Auth: Generate JWT
    Auth-->>Frontend: Access + Refresh Tokens
    Frontend->>Frontend: Store Tokens
    Frontend-->>User: Login Success

    Note over Frontend,Auth: For subsequent requests
    Frontend->>Auth: Request + Access Token
    Auth->>Auth: Validate Token
    alt Token Valid
        Auth-->>Frontend: Proceed
    else Token Expired
        Auth-->>Frontend: 401 Unauthorized
        Frontend->>Auth: Refresh Token
        Auth-->>Frontend: New Access Token
    end
```

## Deployment Architecture

### Environment Structure

The system supports multiple deployment environments:

1. **Local Development**

   - Docker Compose orchestration
   - Hot reload for development
   - Local database instances
   - Development configuration

2. **Development/Staging**

   - Azure Kubernetes Service
   - Shared development databases
   - Feature branch deployments
   - Integration testing

3. **Production**
   - Highly available Kubernetes cluster
   - Production-grade databases
   - CDN and caching layers
   - Comprehensive monitoring

### Infrastructure Components

```mermaid
graph TB
    subgraph "Azure Cloud"
        subgraph "Network Layer"
            FD[Azure Front Door]
            AGW[Application Gateway]
            WAF[Web Application Firewall]
        end

        subgraph "Compute Layer"
            AKS[Azure Kubernetes Service]
            ACR[Azure Container Registry]
        end

        subgraph "Data Layer"
            PG[PostgreSQL Flexible Server]
            COSMOS[Cosmos DB MongoDB]
            REDIS[Azure Cache for Redis]
            BLOB[Azure Blob Storage]
        end

        subgraph "Configuration"
            CONFIG[App Configuration]
            KV[Key Vault]
        end
    end

    FD --> AGW
    AGW --> WAF
    WAF --> AKS
    AKS --> ACR
    AKS --> PG
    AKS --> COSMOS
    AKS --> REDIS
    AKS --> BLOB
    AKS --> CONFIG
    CONFIG --> KV
```

## Security Architecture

### Multi-Layer Security

1. **Network Security**

   - Web Application Firewall (WAF)
   - Network segmentation
   - SSL/TLS encryption
   - Rate limiting

2. **Application Security**

   - JWT-based authentication
   - Role-based access control (RBAC)
   - Input validation and sanitization
   - SQL injection prevention

3. **Data Security**

   - Encryption at rest and in transit
   - Secure credential management
   - Audit logging
   - Data privacy compliance

4. **Infrastructure Security**
   - Container security scanning
   - Kubernetes security policies
   - Secret management
   - Regular security updates

## Performance and Scalability

### Performance Optimization

- **Caching Strategy**: Multi-level caching with Redis
- **Database Optimization**: Query optimization and indexing
- **Content Delivery**: CDN for static assets
- **Connection Pooling**: Optimized database connections
- **Load Balancing**: Automatic traffic distribution

### Scalability Features

- **Horizontal Scaling**: Kubernetes auto-scaling
- **Database Scaling**: Read replicas and sharding strategies
- **Microservices**: Independent service scaling
- **Asynchronous Processing**: Background job processing
- **Resource Management**: CPU and memory optimization

## Monitoring and Observability

### Health Monitoring

- **Service Health Checks**: Automated health endpoint monitoring
- **Application Metrics**: Custom business metrics
- **Infrastructure Metrics**: System resource monitoring
- **Alert Management**: Automated alerting and notifications

### Logging and Tracing

- **Centralized Logging**: Structured logging with correlation IDs
- **Distributed Tracing**: Request tracing across services
- **Error Tracking**: Comprehensive error monitoring
- **Audit Trails**: Complete user action logging

## Development Workflow

### Code Quality

- **Pre-commit Hooks**: Automated code quality checks
- **Test Coverage**: Comprehensive unit and integration tests
- **Code Review**: Mandatory peer review process
- **Static Analysis**: Automated security and quality scanning

### CI/CD Pipeline

- **Automated Testing**: Unit, integration, and E2E tests
- **Security Scanning**: Container and dependency scanning
- **Deployment Automation**: GitOps-based deployments
- **Rollback Capability**: Automated rollback on failures

## Conclusion

The Sphere E-learning platform provides a robust, scalable, and secure foundation for enterprise learning management. The clean architecture design ensures maintainability and testability, while the modern technology stack supports current needs and future growth. The comprehensive security model and monitoring capabilities provide confidence in production deployment and operation.
