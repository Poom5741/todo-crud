# Developer Onboarding Guide

## Welcome to the Sphere E-learning Platform Team!

This guide will help you get up and running with the development environment and familiarize you with our codebase, processes, and tools.

## Prerequisites

### Required Tools

- **Go 1.20+**: Backend development
- **Node.js 18+**: Frontend development (install via `make nvm`)
- **Docker & Docker Compose**: Local development environment
- **Git**: Version control
- **VS Code** (recommended): IDE with extensions
- **Make**: Build automation tool

### Accounts & Access

- [ ] GitLab account with repository access
- [ ] Azure DevOps access (for infrastructure)
- [ ] Slack workspace invitation
- [ ] Development environment access

## Quick Start (30 minutes)

### 1. Repository Setup

```bash
# Clone the repository
git clone https://gitdev.devops.krungthai.com/sphere/e-learning.git
cd e-learning

# Install development tools and pre-commit hooks
make setup

# Install Node.js via NVM
make nvm

# Sync all dependencies
make sync
```

### 2. Environment Configuration

```bash
# Get your GitLab personal access token
# Visit: https://gitdev.devops.krungthai.com/-/user_settings/personal_access_tokens
# Scope: read_api

# Set your GitLab token
export GITLAB_ACCESS_TOKEN=<your-personal-access-token>

# Generate environment files
make gen-env

# Allow direnv to load environment
direnv allow
```

### 3. Start Development Environment

```bash
# Start all backend services
make backend

# In a new terminal, start frontend applications
make frontend
```

### 4. Verify Installation

Open your browser and check:

- **Frontend**: [http://localhost:3000](http://localhost:3000)
- **Frontoffice**: [http://localhost:3030](http://localhost:3030)
- **Backend API**: [http://localhost:8080/health](http://localhost:8080/health)
- **Backoffice API**: [http://localhost:8090/health](http://localhost:8090/health)

## Development Environment

### Local Services

| Service        | URL                   | Purpose               |
| -------------- | --------------------- | --------------------- |
| Frontend       | http://localhost:3000 | Main user application |
| Frontoffice    | http://localhost:3030 | Admin interface       |
| Backend API    | http://localhost:8080 | User API endpoints    |
| Backoffice API | http://localhost:8090 | Admin API endpoints   |
| PostgreSQL     | localhost:5432        | Primary database      |
| MongoDB        | localhost:27017       | Document storage      |
| Redis          | localhost:6379        | Cache and sessions    |

### VS Code Setup

Install recommended extensions:

```bash
# Install VS Code extensions
code --install-extension golang.go
code --install-extension bradlc.vscode-tailwindcss
code --install-extension ms-vscode.vscode-typescript-next
code --install-extension esbenp.prettier-vscode
code --install-extension ms-vscode.vscode-json
code --install-extension redhat.vscode-yaml
```

Recommended VS Code settings (`.vscode/settings.json`):

```json
{
  "go.toolsManagement.checkForUpdates": "local",
  "go.useLanguageServer": true,
  "go.formatTool": "goimports",
  "go.lintTool": "golangci-lint",
  "typescript.preferences.importModuleSpecifier": "relative",
  "editor.formatOnSave": true,
  "editor.codeActionsOnSave": {
    "source.fixAll.eslint": true
  },
  "tailwindCSS.includeLanguages": {
    "typescript": "javascript",
    "typescriptreact": "javascript"
  }
}
```

## Codebase Architecture

### Project Structure Overview

```
e-learning/
├── backend/           # Backend API (Go)
├── backoffice/        # Admin API (Go)
├── front/             # Frontend apps (React/Next.js)
├── tf/                # Infrastructure (Terraform)
├── tests/             # Integration & E2E tests
├── scripts/           # Automation scripts
└── Makefile          # Build commands
```

### Architecture Patterns

#### Backend (Go)

- **Clean Architecture**: Handler → Use Case → Storage
- **Dependency Injection**: Manual DI in main.go
- **Repository Pattern**: Data access abstraction
- **Middleware Stack**: CORS, Auth, Rate Limiting

#### Frontend (React/Next.js)

- **Component Architecture**: UI, Feature, and Layout components
- **State Management**: React Context + TanStack Query
- **API Integration**: Service layer with interceptors
- **Styling**: Tailwind CSS with design system

## Development Workflow

### Branch Strategy

```bash
# Create feature branch
git checkout -b feature/your-feature-name

# Make changes and commit
git add .
git commit -m "feat: implement user authentication"

# Push branch
git push origin feature/your-feature-name

# Create merge request in GitLab
```

### Commit Message Format

We follow conventional commits:

```
type(scope): description

# Examples:
feat(auth): add JWT token validation
fix(ui): resolve button alignment issue
docs(api): update authentication documentation
refactor(db): optimize user query performance
test(auth): add unit tests for login flow
```

### Pre-commit Hooks

Pre-commit hooks automatically run:

- Go linting and formatting
- TypeScript/ESLint checks
- Test execution
- Security scans

If pre-commit fails:

```bash
# Fix linting issues
make lint

# Run tests
make test

# Try commit again
git commit -m "your message"
```

## Development Commands

### Backend Development

```bash
# Start backend services
make backend

# Start with auto-reload (development)
make backend-watch

# Start with debugging tools
make backend-debug

# Run tests
cd backend && go test ./...

# Run linting
cd backend && golangci-lint run

# Database migrations
make migrate
```

### Frontend Development

```bash
# Start frontend applications
make frontend

# Run tests
cd front && npm test

# Run linting
cd front && npm run lint

# Type checking
cd front && npm run type-check

# Build for production
cd front && npm run build
```

### Full Stack Commands

```bash
# Start everything
make backend frontend

# Run all tests
make test

# Run local CI pipeline
make localci

# Stop all services
make down

# Clean restart
make down && make backend frontend
```

## Testing

### Backend Testing

```go
// Example unit test
func TestUserLogin(t *testing.T) {
    // Setup
    mockStorage := &MockUserStorage{}
    usecase := NewUserUsecase(mockStorage)

    // Test data
    user := &User{
        Email:    "test@example.com",
        Password: "hashedPassword",
    }

    // Mock expectations
    mockStorage.On("GetUserByEmail", mock.Anything, user.Email).
        Return(user, nil)

    // Execute
    result, err := usecase.Login(context.Background(), &LoginRequest{
        Email:    user.Email,
        Password: "password",
    })

    // Assert
    assert.NoError(t, err)
    assert.NotNil(t, result)
    mockStorage.AssertExpectations(t)
}
```

### Frontend Testing

```typescript
// Example component test
describe("CourseCard", () => {
  it("should render course information", () => {
    const mockCourse = {
      id: "1",
      title: "React Basics",
      description: "Learn React fundamentals",
    };

    render(<CourseCard course={mockCourse} />);

    expect(screen.getByText("React Basics")).toBeInTheDocument();
    expect(screen.getByText("Learn React fundamentals")).toBeInTheDocument();
  });
});
```

### E2E Testing

```bash
# Run Playwright tests
cd tests/e2e && npx playwright test

# Run specific test
npx playwright test --grep "user login"

# Debug mode
npx playwright test --debug
```

## Debugging

### Backend Debugging

```bash
# Start backend with debugging
make backend-debug

# Attach VS Code debugger to localhost:2345
# Use VS Code "Go: Attach to process" configuration
```

### Frontend Debugging

```bash
# Start with debugging
cd front && npm run dev

# Use VS Code debugger
# Set breakpoints and use "Launch Chrome" configuration
```

### Database Debugging

```bash
# Connect to PostgreSQL
psql $DATABASE_URL

# Connect to MongoDB
mongo $MONGODB_URL

# Connect to Redis
redis-cli -u $REDIS_URL
```

## Common Issues & Solutions

### Issue: Port Already in Use

```bash
# Find process using port
lsof -ti:8080

# Kill process
kill -9 $(lsof -ti:8080)

# Or use different port
export PORT=8081
```

### Issue: Database Connection Failed

```bash
# Check if databases are running
docker-compose ps

# Restart databases
docker-compose restart postgres mongodb redis

# Check database logs
docker-compose logs postgres
```

### Issue: Frontend Won't Start

```bash
# Clear npm cache
cd front && npm cache clean --force

# Remove node_modules and reinstall
rm -rf node_modules package-lock.json
npm install

# Clear Next.js cache
rm -rf .next
```

### Issue: Go Module Issues

```bash
# Clean module cache
go clean -modcache

# Sync dependencies
go mod tidy

# Download dependencies
go mod download
```

## Team Communication

### Slack Channels

- **#sphere-dev**: Development discussions
- **#sphere-deployments**: Deployment notifications
- **#sphere-alerts**: System alerts and monitoring

### Code Review Process

1. **Create Merge Request**: Include description and testing notes
2. **Automated Checks**: Wait for CI pipeline to pass
3. **Peer Review**: At least one approval required
4. **Testing**: Verify changes work in development environment
5. **Merge**: Use "Squash and merge" for clean history

### Daily Standup

Share:

- What you worked on yesterday
- What you're working on today
- Any blockers or help needed

## Learning Resources

### Documentation

- [System Overview](../System%20Overview/README.md)
- [Backend Architecture](../Backend%20Architecture/README.md)
- [Frontend Architecture](../Frontend%20Architecture/README.md)
- [API Reference](../API%20Reference/README.md)

### External Resources

- [Go Documentation](https://golang.org/doc/)
- [Next.js Documentation](https://nextjs.org/docs)
- [React Query Guide](https://tanstack.com/query/latest/docs/react/overview)
- [Tailwind CSS](https://tailwindcss.com/docs)

### Training Videos

- Platform Architecture Overview (30 min)
- Backend Development Patterns (45 min)
- Frontend Best Practices (30 min)
- Testing Strategies (20 min)

## Getting Help

### When You're Stuck

1. **Check Documentation**: Start with this guide and linked docs
2. **Search Codebase**: Use VS Code's search or `grep` commands
3. **Ask Team**: Use Slack channels for quick questions
4. **Pair Programming**: Schedule a session with a team member
5. **Create Issue**: For bugs or improvement suggestions

### Escalation Path

1. **Immediate Help**: Team Slack channels
2. **Technical Issues**: Senior developers or tech lead
3. **Process Questions**: Team lead or project manager
4. **Urgent Production Issues**: On-call rotation

## Security Guidelines

### Code Security

- Never commit secrets or API keys
- Use environment variables for configuration
- Validate all input data
- Follow authentication patterns
- Use HTTPS for all API calls

### Access Control

- Use least privilege principle
- Rotate access tokens regularly
- Don't share credentials
- Use secure password policies
- Enable 2FA on all accounts

## Performance Guidelines

### Backend Performance

- Use connection pooling
- Implement proper caching
- Optimize database queries
- Use async processing for heavy tasks
- Monitor response times

### Frontend Performance

- Implement code splitting
- Use lazy loading
- Optimize images
- Minimize bundle size
- Cache API responses

## Next Steps

### Week 1: Foundation

- [ ] Complete environment setup
- [ ] Review architecture documentation
- [ ] Submit first small PR (documentation or small fix)
- [ ] Attend team meetings

### Week 2: Development

- [ ] Pick up first feature ticket
- [ ] Write comprehensive tests
- [ ] Complete code review process
- [ ] Deploy to development environment

### Week 3: Integration

- [ ] Work on cross-service feature
- [ ] Participate in planning meeting
- [ ] Help with code reviews
- [ ] Contribute to documentation

### Month 1: Full Contribution

- [ ] Lead feature development
- [ ] Mentor new team members
- [ ] Participate in architecture decisions
- [ ] Contribute to process improvements

## Feedback and Improvement

This onboarding guide is continuously improved based on developer feedback. Please share:

- What was confusing or unclear?
- What additional information would be helpful?
- What tools or processes could be improved?
- How can we speed up the onboarding process?

Submit feedback via:

- Slack: #sphere-dev channel
- GitLab: Create issue with "onboarding" label
- Direct message to team lead

---

Welcome to the team! We're excited to have you contributing to the Sphere E-learning platform. Don't hesitate to ask questions and reach out for help as you get started.
