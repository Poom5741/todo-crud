# Sphere E-learning Platform - Complete Documentation

Enterprise e-learning platform with comprehensive technical documentation and implementation guides.

## 📋 Table of Contents

### 🚀 Getting Started

- [Repository Setup](#repository-setup)
- [Quick Start Guide](#quick-start)
- [Development Workflow](#development-workflow)

### 📚 Technical Documentation

- [System Overview](./System%20Overview/README.md) - Complete system architecture
- [Frontend Architecture](./Frontend%20Architecture/README.md) - React/Next.js implementation
- [Backend Architecture](./Backend%20Architecture/README.md) - Go clean architecture
- [Backoffice Architecture](./Backoffice%20Architecture/README.md) - Administrative system
- [Technology Stack](./Technology%20Stack/README.md) - Complete technology specifications
- [Directory Structure Breakdown](./Directory%20Structure%20Breakdown/README.md) - Project organization

### 🔧 Implementation Guides

- [API Reference](./API%20Reference/README.md) - Comprehensive API documentation
- [Data Flow Between Layers](./Data%20Flow%20Between%20Layers/README.md) - System data flow
- [Environment Configuration](./Environment%20Configuration/README.md) - Setup and configuration
- [Deployment Architecture](./Deployment%20Architecture/README.md) - Infrastructure and DevOps

### 🧪 Quality & Operations

- [Testing Strategy](./Testing%20Strategy/README.md) - Unit, integration, and E2E testing
- [Performance Optimization](./Performance%20Optimization/README.md) - Optimization strategies
- [Security Considerations](./Security%20Considerations/README.md) - Security implementation
- [Troubleshooting Guide](./Troubleshooting%20Guide/README.md) - Problem resolution

### 📖 Additional Resources

- [Developer Onboarding Guide](./Developer%20Onboarding%20Guide/README.md) - New developer setup
- [EXPORT_SUMMARY.md](./EXPORT_SUMMARY.md) - Documentation export details

---

## Repository Setup

### Prerequisites

- Node.js (install via `make nvm`)
- Docker and Docker Compose
- GitLab access token (scope: `read_api`)
- Go 1.20+
- Terraform CLI (for infrastructure)

### Quick Start

```bash
# 1. Initial setup
make setup && make nvm && make sync

# 2. Set your GitLab token
export GITLAB_ACCESS_TOKEN=<your-personal-access-token>

# 3. Generate environment files
make gen-env && direnv allow

# 4. Start all services
make backend frontend
```

### Service URLs

**Backend Services:**

- Backend API: [http://localhost:8080](http://localhost:8080)
- Backoffice API: [http://localhost:8090](http://localhost:8090)

**Frontend Applications:**

- Frontend: [http://localhost:3000](http://localhost:3000)
- Frontoffice: [http://localhost:3030](http://localhost:3030)

### Available Commands

```bash
# Development
make                    # Show all available commands
make setup              # Install tools and pre-commit hooks
make nvm                # Install Node Version Manager
make sync               # Sync dependencies
make gen-env            # Generate environment files

# Services
make backend            # Start backend services
make backend-watch      # Start backend with auto-reload
make backend-debug      # Start backend with debug services
make frontend           # Start frontend applications

# Operations
make down               # Stop all services
make down-volume        # Stop services and remove volumes
make localci            # Run GitLab Runner pipeline locally

# Testing & Quality
make lint               # Run linting
make test               # Run tests
make govulncheck        # Security vulnerability check
```

## Development Workflow

### 1. Setup Development Environment

```bash
# Install all development tools
make setup

# Install Node.js via NVM
make nvm

# Sync all dependencies
make sync

# Set GitLab access token
export GITLAB_ACCESS_TOKEN=<your-token>

# Generate environment configuration
make gen-env && direnv allow
```

### 2. Start Development Services

```bash
# Start backend services (Go APIs)
make backend

# Start frontend applications (React/Next.js)
make frontend
```

### 3. Development Best Practices

- Follow Git Workflow for Documentation for commits
- Use pre-commit hooks for code quality
- Run tests before pushing: `make test`
- Check security vulnerabilities: `make govulncheck`
- Follow Security Considerations for implementation

## Architecture Overview

### Multi-Service Architecture

```mermaid
graph TB
    subgraph "Frontend Layer"
        FE[Frontend App<br/>React/Next.js]
        FO[Frontoffice App<br/>Admin Interface]
    end

    subgraph "API Layer"
        BE[Backend API<br/>Go/Gin]
        BO[Backoffice API<br/>Admin API]
    end

    subgraph "Data Layer"
        PG[(PostgreSQL<br/>Relational Data)]
        MG[(MongoDB<br/>Document Store)]
        RD[(Redis<br/>Cache & Sessions)]
    end

    subgraph "Infrastructure"
        K8S[Kubernetes<br/>Orchestration]
        AZ[Azure Cloud<br/>Infrastructure]
    end

    FE --> BE
    FO --> BO
    BE --> PG
    BE --> MG
    BE --> RD
    BO --> PG
    BO --> MG
    K8S --> AZ
```

### Key Technology Stack

- **Backend**: Go 1.20+, Gin framework, Clean Architecture
- **Frontend**: React, Next.js, TanStack Query, Tailwind CSS
- **Databases**: PostgreSQL (relational), MongoDB (documents), Redis (cache)
- **Infrastructure**: Docker, Kubernetes, Terraform, Azure Cloud
- **Testing**: Go test, Playwright (E2E), k6 (load testing)
- **CI/CD**: GitLab CI/CD, Pre-commit hooks, Makefile automation

## Documentation Navigation

### 🏗️ Architecture Documentation

- **[System Overview](./System%20Overview/README.md)** - Start here for overall architecture understanding
- **[Frontend Architecture](./Frontend%20Architecture/README.md)** - Complete React/Next.js implementation
  - [API Integration](./Frontend%20Architecture/API%20Integration/README.md) - TanStack Query patterns
  - [Component Architecture](./Frontend%20Architecture/Component%20Architecture/README.md) - Design system
  - [State Management](./Frontend%20Architecture/State%20Management/README.md) - Context and hooks
  - [UI Design System](./Frontend%20Architecture/UI%20Design%20System/README.md) - Design tokens
  - [Performance Optimization](./Frontend%20Architecture/Performance%20Optimization/README.md) - Optimization strategies
- **[Backend Architecture](./Backend%20Architecture/README.md)** - Go clean architecture implementation
- **[Backoffice Architecture](./Backoffice%20Architecture/README.md)** - Administrative system design

### 📋 Implementation Guides

- **[API Reference](./API%20Reference/README.md)** - Complete API documentation
- **[Data Flow Between Layers](./Data%20Flow%20Between%20Layers/README.md)** - Request lifecycle and data flow
- **[Environment Configuration](./Environment%20Configuration/README.md)** - Setup and configuration
- **[Deployment Architecture](./Deployment%20Architecture/README.md)** - Infrastructure as code

### 🔧 Operations & Quality

- **[Testing Strategy](./Testing%20Strategy/README.md)** - Comprehensive testing approach
- **[Performance Optimization](./Performance%20Optimization/README.md)** - Performance best practices
- **[Security Considerations](./Security%20Considerations/README.md)** - Security implementation
- **[Troubleshooting Guide](./Troubleshooting%20Guide/README.md)** - Problem diagnosis and resolution

## Contributing

### Code Quality Standards

1. **Pre-commit Hooks**: All commits must pass pre-commit checks
2. **Test Coverage**: Maintain comprehensive test coverage
3. **Documentation**: Update documentation for any architectural changes
4. **Security**: Follow security best practices and run vulnerability scans

### Git Workflow

1. Create feature branch from main
2. Make changes following project specifications
3. Ensure all tests pass: `make test`
4. Run pre-commit checks: `pre-commit run --all-files`
5. Submit pull request with clear description

### Development Standards

- Follow Go best practices for backend development
- Use React/TypeScript patterns for frontend development
- Implement clean architecture principles
- Write comprehensive tests for all functionality
- Document all APIs using OpenAPI/Swagger

## Support & Resources

### Getting Help

- **Technical Issues**: Check [Troubleshooting Guide](./Troubleshooting%20Guide/README.md)
- **Architecture Questions**: Reference [System Overview](./System%20Overview/README.md)
- **API Documentation**: See [API Reference](./API%20Reference/README.md)
- **Security Concerns**: Follow [Security Considerations](./Security%20Considerations/README.md)

### Development Resources

- **Project Setup**: [Developer Onboarding Guide](./Developer%20Onboarding%20Guide/README.md)
- **Technology Stack**: [Technology Stack](./Technology%20Stack/README.md)
- **Directory Structure**: [Directory Structure Breakdown](./Directory%20Structure%20Breakdown/README.md)
- **Performance**: [Performance Optimization](./Performance%20Optimization/README.md)

---

## License

This is an enterprise e-learning platform. All rights reserved.

## Contact

For questions or support, please refer to the appropriate documentation section or contact the development team.
