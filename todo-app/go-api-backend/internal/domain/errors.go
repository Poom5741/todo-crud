package domain

import "errors"

// User related errors
var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidUserID     = errors.New("invalid user ID")
	ErrUserNotActive     = errors.New("user account is not active")
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrWeakPassword      = errors.New("password is too weak")
	ErrPasswordMismatch  = errors.New("password confirmation does not match")
	ErrUnauthorized      = errors.New("unauthorized access")
	ErrForbidden         = errors.New("forbidden access")
)

// Todo related errors
var (
	ErrTodoNotFound       = errors.New("todo not found")
	ErrInvalidTodoTitle   = errors.New("todo title is required")
	ErrTodoTitleTooLong   = errors.New("todo title is too long")
	ErrInvalidTodoID      = errors.New("invalid todo ID")
	ErrTodoAccessDenied   = errors.New("access denied to todo")
	ErrInvalidPriority    = errors.New("invalid priority value")
	ErrInvalidDueDate     = errors.New("invalid due date")
)

// Authentication related errors
var (
	ErrInvalidToken     = errors.New("invalid token")
	ErrTokenExpired     = errors.New("token has expired")
	ErrTokenMalformed   = errors.New("token is malformed")
	ErrMissingToken     = errors.New("authorization token is missing")
	ErrInvalidTokenType = errors.New("invalid token type")
)

// Database related errors
var (
	ErrDatabaseConnection = errors.New("database connection failed")
	ErrDatabaseQuery      = errors.New("database query failed")
	ErrDuplicateEntry     = errors.New("duplicate entry")
	ErrRecordNotFound     = errors.New("record not found")
	ErrConstraintViolation = errors.New("constraint violation")
)

// Validation related errors
var (
	ErrValidationFailed   = errors.New("validation failed")
	ErrInvalidInput       = errors.New("invalid input")
	ErrMissingRequiredField = errors.New("missing required field")
	ErrInvalidFormat      = errors.New("invalid format")
	ErrValueOutOfRange    = errors.New("value out of range")
)

// Cache related errors
var (
	ErrCacheConnection = errors.New("cache connection failed")
	ErrCacheKeyNotFound = errors.New("cache key not found")
	ErrCacheSetFailed  = errors.New("failed to set cache")
	ErrCacheGetFailed  = errors.New("failed to get from cache")
)

// General application errors
var (
	ErrInternalServer    = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service unavailable")
	ErrTimeout           = errors.New("operation timeout")
	ErrRateLimitExceeded = errors.New("rate limit exceeded")
	ErrInvalidRequest    = errors.New("invalid request")
)