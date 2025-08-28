# Testing Strategy

## Overview

The Sphere E-learning platform implements a comprehensive testing strategy with unit tests, integration tests, end-to-end tests, performance tests, and security tests to ensure high code quality and reliability.

## Testing Pyramid

```
graph TB
    E2E[End-to-End Tests<br/>Playwright]
    INT[Integration Tests<br/>Go/Jest]
    UNIT[Unit Tests<br/>Go test/Jest]
    STATIC[Static Analysis<br/>golangci-lint/ESLint]

    STATIC --> UNIT
    UNIT --> INT
    INT --> E2E
```

## Unit Testing

### Backend Unit Tests (Go)

```go
// internal/user/usecase_test.go
func (suite *UserUsecaseTestSuite) TestLoginSuccess() {
    // Arrange
    ctx := context.Background()
    email := "test@example.com"
    password := "password123"

    expectedUser := &User{
        ID:       "user_123",
        Email:    email,
        Password: "$2a$10$hashedpassword",
        Roles:    []string{"student"},
    }

    suite.mockStorage.On("GetUserByEmail", ctx, email).Return(expectedUser, nil)
    suite.mockJWT.On("GenerateTokenPair", expectedUser).Return(&TokenPair{
        AccessToken:  "access_token",
        RefreshToken: "refresh_token",
    }, nil)

    // Act
    result, err := suite.usecase.Login(ctx, &LoginRequest{
        Email:    email,
        Password: password,
    })

    // Assert
    assert.NoError(suite.T(), err)
    assert.NotNil(suite.T(), result)
    assert.Equal(suite.T(), "access_token", result.AccessToken)

    suite.mockStorage.AssertExpectations(suite.T())
}
```

### Frontend Unit Tests (Jest)

```typescript
// components/CourseCard.test.tsx
describe("CourseCard", () => {
  it("renders course information correctly", () => {
    renderWithProviders(<CourseCard course={mockCourse} />);

    expect(screen.getByText("React Fundamentals")).toBeInTheDocument();
    expect(screen.getByText("Learn the basics of React")).toBeInTheDocument();
    expect(screen.getByText("John Doe")).toBeInTheDocument();
  });

  it("calls onEnroll when enroll button is clicked", async () => {
    const onEnroll = jest.fn();
    renderWithProviders(<CourseCard course={mockCourse} onEnroll={onEnroll} />);

    const enrollButton = screen.getByRole("button", { name: /enroll/i });
    fireEvent.click(enrollButton);

    await waitFor(() => {
      expect(onEnroll).toHaveBeenCalledWith(mockCourse.id);
    });
  });
});
```

## Integration Testing

### API Integration Tests

```go
// tests/integration/user_test.go
func (suite *UserIntegrationTestSuite) TestUserRegistrationFlow() {
    // Test user registration
    registerReq := map[string]interface{}{
        "email":    "test@example.com",
        "password": "password123",
        "name":     "Test User",
    }

    registerBody, _ := json.Marshal(registerReq)
    resp, err := http.Post(
        suite.server.URL+"/api/v1/auth/register",
        "application/json",
        bytes.NewBuffer(registerBody),
    )

    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusCreated, resp.StatusCode)

    // Test login with registered credentials
    loginReq := map[string]interface{}{
        "email":    "test@example.com",
        "password": "password123",
    }

    loginBody, _ := json.Marshal(loginReq)
    resp, err = http.Post(
        suite.server.URL+"/api/v1/auth/login",
        "application/json",
        bytes.NewBuffer(loginBody),
    )

    assert.NoError(suite.T(), err)
    assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)
}
```

## End-to-End Testing

### Playwright E2E Tests

```typescript
// tests/e2e/course-enrollment.spec.ts
test.describe("Course Enrollment Flow", () => {
  test.beforeEach(async ({ page }) => {
    await page.goto("/login");
    await page.fill("[data-testid=email-input]", "student@example.com");
    await page.fill("[data-testid=password-input]", "password123");
    await page.click("[data-testid=login-button]");
    await expect(page).toHaveURL("/dashboard");
  });

  test("user can browse and enroll in a course", async ({ page }) => {
    await page.click("[data-testid=courses-nav]");
    await expect(page).toHaveURL("/courses");

    await page.waitForSelector("[data-testid=course-card]");
    const firstCourse = page.locator("[data-testid=course-card]").first();
    await firstCourse.click();

    await expect(page.locator("[data-testid=course-title]")).toBeVisible();
    await page.click("[data-testid=enroll-button]");

    await expect(
      page.locator("[data-testid=enrollment-success]")
    ).toBeVisible();
    await expect(
      page.locator("[data-testid=start-learning-button]")
    ).toBeVisible();
  });
});
```

## Performance Testing

### k6 Load Testing

```javascript
// tests/performance/load-test.js
import http from "k6/http";
import { check, sleep } from "k6";

export let options = {
  stages: [
    { duration: "2m", target: 100 },
    { duration: "5m", target: 100 },
    { duration: "2m", target: 200 },
    { duration: "5m", target: 200 },
    { duration: "2m", target: 0 },
  ],
  thresholds: {
    http_req_duration: ["p(95)<500"],
    http_req_failed: ["rate<0.1"],
  },
};

export default function (data) {
  const headers = { Authorization: `Bearer ${data.token}` };

  let res = http.get(`${BASE_URL}/api/v1/courses`, { headers });
  check(res, {
    "courses list status is 200": (r) => r.status === 200,
    "response time < 500ms": (r) => r.timings.duration < 500,
  });

  sleep(1);
}
```

## Security Testing

### Vulnerability Scanning

```bash
#!/bin/bash
# scripts/security-scan.sh

echo "Running security scans..."

# Go vulnerability check
govulncheck ./...

# Frontend dependency audit
cd front && npm audit --audit-level high

# Docker security scan
docker scout cves sphereregistry.azurecr.io/backend:latest

# OWASP ZAP API security testing
docker run -t owasp/zap2docker-weekly zap-api-scan.py \
  -t https://api.sphere-elearning.com/swagger/doc.json \
  -f openapi -r zap-report.html
```

## Test Configuration

### Jest Configuration

```javascript
// jest.config.js
module.exports = {
  preset: "ts-jest",
  testEnvironment: "jsdom",
  setupFilesAfterEnv: ["<rootDir>/src/test/setup.ts"],
  collectCoverageFrom: [
    "src/**/*.{ts,tsx}",
    "!src/**/*.d.ts",
    "!src/test/**/*",
  ],
  coverageThreshold: {
    global: {
      branches: 80,
      functions: 80,
      lines: 80,
      statements: 80,
    },
  },
};
```

### Playwright Configuration

```typescript
// playwright.config.ts
export default defineConfig({
  testDir: "./tests/e2e",
  fullyParallel: true,
  retries: process.env.CI ? 2 : 0,
  use: {
    baseURL: "http://localhost:3000",
    trace: "on-first-retry",
    screenshot: "only-on-failure",
  },
  projects: [
    { name: "chromium", use: { ...devices["Desktop Chrome"] } },
    { name: "firefox", use: { ...devices["Desktop Firefox"] } },
    { name: "Mobile Chrome", use: { ...devices["Pixel 5"] } },
  ],
});
```

## CI/CD Testing Pipeline

```
# .gitlab-ci.yml
test:unit:backend:
  stage: test
  image: golang:1.20
  script:
    - cd backend
    - go test -race -coverprofile=coverage.out ./...
  coverage: '/total:\s+\(statements\)\s+(\d+.\d+)%/'

test:unit:frontend:
  stage: test
  image: node:18
  script:
    - cd front
    - npm ci
    - npm run test:coverage

test:e2e:
  stage: test
  image: mcr.microsoft.com/playwright:latest
  script:
    - cd front
    - npm ci
    - npx playwright install
    - npx playwright test

test:performance:
  stage: test
  image: grafana/k6:latest
  script:
    - k6 run tests/performance/load-test.js
```

## Testing Best Practices

### Guidelines

1. **Write tests first** (TDD approach when possible)
2. **Test behavior, not implementation**
3. **Keep tests isolated and independent**
4. **Use descriptive test names**
5. **Maintain high test coverage** (>80%)
6. **Mock external dependencies**
7. **Test edge cases and error scenarios**

### Coverage Requirements

- **Unit Tests**: >80% code coverage
- **Integration Tests**: All API endpoints
- **E2E Tests**: Critical user journeys
- **Performance Tests**: Load and stress scenarios
- **Security Tests**: Vulnerability and penetration testing

### Test Data Management

```go
// Test data factories
func CreateTestUser() *User {
    return &User{
        ID:    "test_" + uuid.New().String(),
        Email: "test@example.com",
        Name:  "Test User",
        Roles: []string{"student"},
    }
}

func CreateTestCourse() *Course {
    return &Course{
        ID:          "course_" + uuid.New().String(),
        Title:       "Test Course",
        Description: "Test Description",
        Price:       99.99,
        Status:      "published",
    }
}
```

### Continuous Testing

- Pre-commit hooks run unit tests
- CI pipeline runs full test suite
- Nightly performance testing
- Weekly security scans
- Regular dependency updates and audits

---

This testing strategy ensures comprehensive quality assurance across all system components with automated validation at every stage of development.
