# Directory Structure Breakdown

## Overview

This document provides a comprehensive breakdown of the Sphere E-learning platform directory structure, explaining the organization, purpose, and relationships between different components of the codebase.

## Project Root Structure

```
e-learning/
├── backend/                    # Backend API service (Go)
├── backoffice/                # Backoffice API service (Go)
├── front/                     # Frontend applications (React/Next.js)
├── tf/                       # Terraform infrastructure code
├── k6/                       # Performance testing scripts
├── tests/                    # Integration and E2E tests
├── scripts/                  # Build and deployment scripts
├── .gitlab-ci.yml           # GitLab CI/CD configuration
├── docker-compose.yml       # Local development setup
├── Makefile                 # Build automation
├── README.md                # Project overview and setup
└── .pre-commit-config.yaml  # Pre-commit hooks configuration
```

## Backend Service Structure

```
backend/
├── cmd/
│   └── api/
│       └── main.go          # Application entry point
├── internal/                # Private application code
│   ├── auth/               # Authentication logic
│   │   ├── handler.go      # HTTP handlers
│   │   ├── usecase.go      # Business logic
│   │   └── storage.go      # Data access
│   ├── user/               # User management
│   ├── course/             # Course management
│   ├── enrollment/         # Enrollment logic
│   └── common/             # Shared components
├── pkg/                    # Public packages (reusable)
│   ├── database/           # Database connections
│   ├── jwt/               # JWT utilities
│   ├── middleware/        # HTTP middleware
│   └── config/            # Configuration management
├── migrations/             # Database migration files
├── docs/                  # API documentation
├── Dockerfile             # Container definition
├── go.mod                 # Go module definition
├── go.sum                 # Dependency checksums
└── README.md              # Backend-specific documentation
```

### Backend Clean Architecture Layers

#### Handler Layer (`internal/*/handler.go`)

- HTTP request/response handling
- Input validation and sanitization
- Error response formatting
- Route definitions

#### Use Case Layer (`internal/*/usecase.go`)

- Business logic implementation
- Orchestration between services
- Transaction management
- Domain rule enforcement

#### Storage Layer (`internal/*/storage.go`)

- Database interactions
- Query implementations
- Data mapping and transformation
- Repository pattern implementation

## Frontend Applications Structure

```
front/
├── apps/                   # Multiple frontend applications
│   ├── frontend/           # Main user-facing application
│   │   ├── src/
│   │   │   ├── app/        # Next.js App Router pages
│   │   │   │   ├── (auth)/ # Route groups
│   │   │   │   ├── courses/
│   │   │   │   ├── dashboard/
│   │   │   │   └── layout.tsx
│   │   │   ├── components/ # React components
│   │   │   │   ├── ui/     # Reusable UI components
│   │   │   │   ├── forms/  # Form components
│   │   │   │   └── layout/ # Layout components
│   │   │   ├── hooks/      # Custom React hooks
│   │   │   ├── services/   # API service layer
│   │   │   ├── types/      # TypeScript type definitions
│   │   │   ├── utils/      # Utility functions
│   │   │   └── styles/     # CSS and styling
│   │   ├── public/         # Static assets
│   │   ├── package.json    # Dependencies and scripts
│   │   ├── next.config.js  # Next.js configuration
│   │   └── tailwind.config.js # Tailwind CSS config
│   └── frontoffice/        # Administrative interface
│       └── src/            # Similar structure to frontend
├── packages/               # Shared packages (future)
├── package.json           # Workspace configuration
└── turbo.json            # Turbo monorepo configuration
```

## Infrastructure Code Structure

```
tf/
├── environments/           # Environment-specific configurations
│   ├── dev/
│   │   ├── main.tf
│   │   ├── variables.tf
│   │   └── terraform.tfvars
│   ├── staging/
│   └── prod/
├── modules/               # Reusable Terraform modules
│   ├── aks/              # Azure Kubernetes Service
│   ├── database/         # Database configurations
│   ├── storage/          # Storage account setup
│   └── monitoring/       # Monitoring and logging
├── kustomize/            # Kubernetes customizations
│   ├── base/             # Base Kubernetes manifests
│   └── overlays/         # Environment-specific overlays
│       ├── dev/
│       ├── staging/
│       └── prod/
├── scripts/              # Deployment and utility scripts
│   ├── deploybe.sh       # Backend deployment
│   ├── deployfe.sh       # Frontend deployment
│   └── setup.sh          # Environment setup
└── README.md             # Infrastructure documentation
```

## Testing Structure

```
tests/
├── integration/           # Integration tests
│   ├── api/              # API integration tests
│   ├── database/         # Database integration tests
│   └── auth/             # Authentication flow tests
├── e2e/                  # End-to-end tests
│   ├── user-flows/       # User journey tests
│   ├── admin-flows/      # Admin functionality tests
│   └── fixtures/         # Test data and fixtures
├── performance/          # Performance testing
│   ├── load-tests/       # k6 load test scripts
│   ├── stress-tests/     # Stress testing scenarios
│   └── reports/          # Performance test reports
└── security/             # Security testing
    ├── vulnerability/    # Vulnerability scans
    └── penetration/      # Penetration test scripts
```

## Key Files and Their Purpose

### Root Level Files

| File                      | Purpose                                 |
| ------------------------- | --------------------------------------- |
| `Makefile`                | Build automation and common tasks       |
| `docker-compose.yml`      | Local development environment           |
| `.gitlab-ci.yml`          | CI/CD pipeline configuration            |
| `.pre-commit-config.yaml` | Code quality and formatting rules       |
| `README.md`               | Project overview and setup instructions |

### Backend Files

| File              | Purpose                                          |
| ----------------- | ------------------------------------------------ |
| `cmd/api/main.go` | Application entry point and dependency injection |
| `go.mod`          | Go module definition and dependencies            |
| `Dockerfile`      | Container image definition                       |
| `migrations/`     | Database schema evolution                        |

### Frontend Files

| File                 | Purpose                                     |
| -------------------- | ------------------------------------------- |
| `package.json`       | Dependencies, scripts, and project metadata |
| `next.config.js`     | Next.js framework configuration             |
| `tailwind.config.js` | CSS framework configuration                 |
| `tsconfig.json`      | TypeScript compiler configuration           |

## File Naming Conventions

### Backend (Go)

- **Files**: `snake_case.go` (e.g., `user_handler.go`)
- **Packages**: `lowercase` (e.g., `user`, `auth`)
- **Interfaces**: `PascalCase` ending with `-er` (e.g., `UserStorage`)
- **Structs**: `PascalCase` (e.g., `User`, `Course`)

### Frontend (TypeScript/React)

- **Components**: `PascalCase.tsx` (e.g., `CourseCard.tsx`)
- **Hooks**: `camelCase.ts` starting with `use` (e.g., `useCourses.ts`)
- **Utilities**: `camelCase.ts` (e.g., `apiClient.ts`)
- **Types**: `camelCase.ts` (e.g., `userTypes.ts`)

### Configuration Files

- **Environment**: `.env.{environment}` (e.g., `.env.development`)
- **Scripts**: `kebab-case.sh` (e.g., `deploy-backend.sh`)
- **Documentation**: `SCREAMING_SNAKE_CASE.md` or `PascalCase.md`

## Module Dependencies

```mermaid
graph TB
    subgraph "Backend Modules"
        MAIN[main.go] --> AUTH[auth module]
        MAIN --> USER[user module]
        MAIN --> COURSE[course module]

        AUTH --> JWT[jwt package]
        USER --> DB[database package]
        COURSE --> DB
    end

    subgraph "Frontend Apps"
        FE[Frontend App] --> UI[UI Components]
        FE --> HOOKS[Custom Hooks]
        FE --> SERVICES[API Services]

        ADMIN[Admin App] --> UI
        ADMIN --> HOOKS
        ADMIN --> SERVICES
    end
```

## Best Practices for Directory Organization

### 1. Separation of Concerns

- **Backend**: Clean architecture with clear layer separation
- **Frontend**: Component-based organization with feature grouping
- **Infrastructure**: Environment-specific configuration separation

### 2. Naming Consistency

- Use consistent naming patterns across the project
- Follow language-specific conventions (Go, TypeScript)
- Use descriptive names that indicate purpose

### 3. Documentation Placement

- Keep documentation close to the code it describes
- Use README.md files in each major directory
- Maintain up-to-date API documentation

### 4. Configuration Management

- Separate configuration from code
- Use environment-specific configuration files
- Keep secrets out of version control

### 5. Testing Organization

- Mirror source structure in test directories
- Group tests by type (unit, integration, e2e)
- Keep test data and fixtures organized

---

This directory structure supports scalable development, clear separation of concerns, and efficient team collaboration across the entire e-learning platform.
