# API Reference

## Overview

This document provides comprehensive API documentation for the Sphere E-learning platform. The platform consists of two main API services: the Backend API (user-facing) and the Backoffice API (administrative), both built using Go with the Gin framework following OpenAPI 3.0 specifications.

## API Services

### Backend API (Port 8080)

- **Base URL**: `http://localhost:8080` (development)
- **Purpose**: User-facing API for learners and instructors
- **Authentication**: JWT Bearer token
- **Documentation**: Available at `/swagger/` endpoint

### Backoffice API (Port 8090)

- **Base URL**: `http://localhost:8090` (development)
- **Purpose**: Administrative API for content management
- **Authentication**: JWT Bearer token with admin roles
- **Documentation**: Available at `/swagger/` endpoint

## Authentication

### JWT Authentication Flow

```mermaid
sequenceDiagram
    participant Client as Frontend Client
    participant Auth as Auth Service
    participant API as Backend API
    participant Azure as Azure AD

    Client->>Azure: Login Request
    Azure-->>Client: Authorization Code
    Client->>Auth: Exchange Code for Token
    Auth->>Azure: Validate Code
    Azure-->>Auth: User Info + Access Token
    Auth-->>Client: JWT Token
    Client->>API: API Request + Bearer Token
    API->>API: Validate JWT
    API-->>Client: Response
```

### Token Format

```http
Authorization: Bearer <JWT_TOKEN>
```

### Token Payload Structure

```json
{
  "sub": "user_id",
  "email": "user@example.com",
  "roles": ["student", "instructor"],
  "exp": 1640995200,
  "iat": 1640908800
}
```

## Core API Endpoints

### Health Check

**GET** `/health`

Returns service health status.

**Response:**

```json
{
  "status": "ok",
  "data": {
    "service": "backend-api",
    "version": "1.0.0",
    "environment": "development",
    "timestamp": "2024-01-15T10:00:00Z"
  },
  "message": "Service is healthy"
}
```

### User Management

#### Get Current User

**GET** `/api/v1/users/me`

**Headers:**

```http
Authorization: Bearer <token>
```

**Response:**

```json
{
  "status": "success",
  "data": {
    "id": "user_123",
    "email": "john@example.com",
    "name": "John Doe",
    "roles": ["student"],
    "profile": {
      "avatar": "https://example.com/avatar.jpg",
      "bio": "Software developer",
      "preferences": {
        "language": "en",
        "theme": "light"
      }
    },
    "created_at": "2024-01-01T00:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  }
}
```

#### Update User Profile

**PUT** `/api/v1/users/me`

**Request Body:**

```json
{
  "name": "John Smith",
  "profile": {
    "bio": "Senior software developer",
    "preferences": {
      "language": "en",
      "theme": "dark"
    }
  }
}
```

### Course Management

#### List Courses

**GET** `/api/v1/courses`

**Query Parameters:**

- `page` (integer): Page number (default: 1)
- `limit` (integer): Items per page (default: 20, max: 100)
- `category` (string): Filter by category
- `difficulty` (string): Filter by difficulty level
- `instructor` (string): Filter by instructor ID
- `search` (string): Search in title and description

**Example Request:**

```http
GET /api/v1/courses?page=1&limit=10&category=programming&difficulty=beginner
```

**Response:**

```json
{
  "status": "success",
  "data": {
    "courses": [
      {
        "id": "course_123",
        "title": "Introduction to React",
        "description": "Learn React fundamentals",
        "category": "programming",
        "difficulty": "beginner",
        "instructor": {
          "id": "instructor_456",
          "name": "Jane Doe",
          "avatar": "https://example.com/instructor.jpg"
        },
        "thumbnail": "https://example.com/course-thumb.jpg",
        "duration": 1200,
        "lessons_count": 12,
        "rating": 4.5,
        "enrollments_count": 1500,
        "price": 99.99,
        "created_at": "2024-01-01T00:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 10,
      "total": 150,
      "total_pages": 15,
      "has_next": true,
      "has_prev": false
    }
  }
}
```

#### Get Course Details

**GET** `/api/v1/courses/{course_id}`

**Response:**

```json
{
  "status": "success",
  "data": {
    "id": "course_123",
    "title": "Introduction to React",
    "description": "Complete React course for beginners",
    "long_description": "This comprehensive course covers...",
    "category": "programming",
    "difficulty": "beginner",
    "instructor": {
      "id": "instructor_456",
      "name": "Jane Doe",
      "bio": "Senior React developer with 8 years of experience",
      "avatar": "https://example.com/instructor.jpg"
    },
    "curriculum": [
      {
        "id": "module_1",
        "title": "Getting Started",
        "lessons": [
          {
            "id": "lesson_1",
            "title": "What is React?",
            "type": "video",
            "duration": 600,
            "is_free": true
          }
        ]
      }
    ],
    "requirements": ["Basic JavaScript knowledge"],
    "learning_outcomes": ["Build React applications", "Understand components"],
    "is_enrolled": false,
    "progress": null
  }
}
```

### Enrollment Management

#### Enroll in Course

**POST** `/api/v1/courses/{course_id}/enroll`

**Response:**

```json
{
  "status": "success",
  "data": {
    "enrollment_id": "enroll_789",
    "course_id": "course_123",
    "user_id": "user_123",
    "enrolled_at": "2024-01-15T10:00:00Z",
    "status": "active"
  }
}
```

#### Get Enrollment Progress

**GET** `/api/v1/enrollments/{enrollment_id}/progress`

**Response:**

```json
{
  "status": "success",
  "data": {
    "enrollment_id": "enroll_789",
    "course_id": "course_123",
    "progress_percentage": 45.5,
    "completed_lessons": 15,
    "total_lessons": 33,
    "time_spent": 5400,
    "last_accessed": "2024-01-15T09:30:00Z",
    "completed_lessons_ids": ["lesson_1", "lesson_2"],
    "current_lesson": {
      "id": "lesson_16",
      "title": "State Management",
      "module": "Advanced Concepts"
    }
  }
}
```

### Learning Progress

#### Update Lesson Progress

**POST** `/api/v1/lessons/{lesson_id}/progress`

**Request Body:**

```json
{
  "progress_percentage": 100,
  "time_spent": 1200,
  "completed": true,
  "notes": "Great lesson on hooks"
}
```

#### Get Learning Analytics

**GET** `/api/v1/users/me/analytics`

**Response:**

```json
{
  "status": "success",
  "data": {
    "total_courses": 5,
    "completed_courses": 2,
    "in_progress_courses": 3,
    "total_time_spent": 45000,
    "certificates_earned": 2,
    "streak_days": 7,
    "weekly_progress": [
      {
        "week": "2024-W02",
        "hours_studied": 8.5,
        "lessons_completed": 12
      }
    ]
  }
}
```

## Backoffice API Endpoints

### Content Management

#### Create Course

**POST** `/api/v1/admin/courses`

**Headers:**

```http
Authorization: Bearer <admin_token>
Content-Type: application/json
```

**Request Body:**

```json
{
  "title": "Advanced React Patterns",
  "description": "Learn advanced React concepts",
  "category": "programming",
  "difficulty": "advanced",
  "instructor_id": "instructor_456",
  "price": 149.99,
  "requirements": ["Intermediate React knowledge"],
  "learning_outcomes": ["Master advanced patterns", "Build scalable apps"]
}
```

#### Upload Course Materials

**POST** `/api/v1/admin/courses/{course_id}/materials`

**Headers:**

```http
Authorization: Bearer <admin_token>
Content-Type: multipart/form-data
```

**Form Data:**

- `type`: video|document|image
- `file`: Binary file data
- `title`: Material title
- `description`: Optional description

### User Administration

#### List Users

**GET** `/api/v1/admin/users`

**Query Parameters:**

- `page`, `limit`: Pagination
- `role`: Filter by role
- `search`: Search by name or email
- `status`: active|inactive|suspended

#### Update User Role

**PUT** `/api/v1/admin/users/{user_id}/role`

**Request Body:**

```json
{
  "roles": ["instructor", "admin"]
}
```

## Error Handling

### Error Response Format

All errors follow a consistent format:

```json
{
  "status": "error",
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Invalid input parameters",
    "details": [
      {
        "field": "email",
        "message": "Invalid email format"
      }
    ]
  },
  "request_id": "req_abc123"
}
```

### Common Error Codes

| HTTP Status | Error Code              | Description                      |
| ----------- | ----------------------- | -------------------------------- |
| 400         | `VALIDATION_ERROR`      | Request validation failed        |
| 401         | `UNAUTHORIZED`          | Authentication required          |
| 403         | `FORBIDDEN`             | Insufficient permissions         |
| 404         | `NOT_FOUND`             | Resource not found               |
| 409         | `CONFLICT`              | Resource already exists          |
| 422         | `UNPROCESSABLE_ENTITY`  | Business logic validation failed |
| 429         | `RATE_LIMIT_EXCEEDED`   | Too many requests                |
| 500         | `INTERNAL_SERVER_ERROR` | Server error                     |

### Rate Limiting

The API implements rate limiting based on IP address and user authentication:

- **Unauthenticated requests**: 100 requests per hour per IP
- **Authenticated requests**: 1000 requests per hour per user
- **Admin requests**: 5000 requests per hour per admin

Rate limit headers are included in responses:

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1640995200
```

## WebSocket API

### Real-time Learning Updates

**Connection Endpoint**: `ws://localhost:8080/ws`

**Authentication**: Include JWT token as query parameter:

```
ws://localhost:8080/ws?token=<jwt_token>
```

### Event Types

#### Progress Update

```json
{
  "type": "progress_update",
  "data": {
    "lesson_id": "lesson_123",
    "progress_percentage": 75,
    "timestamp": "2024-01-15T10:00:00Z"
  }
}
```

#### Notification

```json
{
  "type": "notification",
  "data": {
    "id": "notif_456",
    "title": "New lesson available",
    "message": "A new lesson has been added to your course",
    "type": "info",
    "timestamp": "2024-01-15T10:00:00Z"
  }
}
```

## Data Models

### User Model

```json
{
  "id": "string",
  "email": "string",
  "name": "string",
  "roles": ["string"],
  "profile": {
    "avatar": "string",
    "bio": "string",
    "preferences": {
      "language": "string",
      "theme": "string"
    }
  },
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

### Course Model

```json
{
  "id": "string",
  "title": "string",
  "description": "string",
  "category": "string",
  "difficulty": "beginner|intermediate|advanced",
  "instructor_id": "string",
  "price": "number",
  "duration": "number",
  "lessons_count": "number",
  "rating": "number",
  "status": "draft|published|archived",
  "created_at": "datetime",
  "updated_at": "datetime"
}
```

## API Testing

### Using cURL

```bash
# Health check
curl -X GET http://localhost:8080/health

# Get current user (requires authentication)
curl -X GET http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer <your_jwt_token>"

# List courses with filters
curl -X GET "http://localhost:8080/api/v1/courses?category=programming&limit=5" \
  -H "Authorization: Bearer <your_jwt_token>"
```

### Using HTTP files (VS Code REST Client)

```http
### Health Check
GET http://localhost:8080/health

### Get Current User
GET http://localhost:8080/api/v1/users/me
Authorization: Bearer {{jwt_token}}

### List Courses
GET http://localhost:8080/api/v1/courses?page=1&limit=10
Authorization: Bearer {{jwt_token}}

### Enroll in Course
POST http://localhost:8080/api/v1/courses/course_123/enroll
Authorization: Bearer {{jwt_token}}
Content-Type: application/json
```

## OpenAPI Specification

The complete OpenAPI 3.0 specification is available at:

- **Backend API**: `http://localhost:8080/swagger/`
- **Backoffice API**: `http://localhost:8090/swagger/`

### Generating Client SDKs

Use the OpenAPI specification to generate client SDKs:

```bash
# Generate TypeScript client
npx @openapitools/openapi-generator-cli generate \
  -i http://localhost:8080/swagger/doc.json \
  -g typescript-axios \
  -o ./generated/api-client

# Generate Go client
openapi-generator generate \
  -i http://localhost:8080/swagger/doc.json \
  -g go \
  -o ./generated/go-client
```

## Best Practices

### API Usage Guidelines

1. **Always include proper error handling** for all HTTP status codes
2. **Implement exponential backoff** for retry logic
3. **Use appropriate HTTP methods** (GET, POST, PUT, DELETE)
4. **Include request timeouts** (recommended: 30 seconds)
5. **Validate input data** before sending requests
6. **Cache responses** when appropriate
7. **Use pagination** for list endpoints

### Authentication Best Practices

1. **Store JWT tokens securely** (httpOnly cookies recommended)
2. **Implement token refresh logic** before expiration
3. **Never log sensitive authentication data**
4. **Use HTTPS in production** for all API calls
5. **Implement proper logout** to invalidate tokens

### Performance Optimization

1. **Use appropriate page sizes** (default: 20, max: 100)
2. **Implement request caching** for frequently accessed data
3. **Use conditional requests** with ETags when supported
4. **Compress request/response bodies** with gzip
5. **Monitor API response times** and optimize slow endpoints

## Troubleshooting

### Common Issues

#### 401 Unauthorized

- **Cause**: Missing or invalid JWT token
- **Solution**: Ensure valid Bearer token is included in Authorization header

#### 429 Rate Limit Exceeded

- **Cause**: Too many requests in time window
- **Solution**: Implement proper rate limiting and retry logic

#### 500 Internal Server Error

- **Cause**: Server-side error
- **Solution**: Check API logs, retry with exponential backoff

### Debugging API Calls

1. **Check request format** against OpenAPI specification
2. **Verify authentication tokens** are valid and not expired
3. **Review request/response logs** for detailed error information
4. **Use API testing tools** like Postman or Insomnia
5. **Monitor network connectivity** and DNS resolution

---

For more detailed implementation examples, see the [Frontend API Integration](../Frontend%20Architecture/API%20Integration/README.md) documentation.
