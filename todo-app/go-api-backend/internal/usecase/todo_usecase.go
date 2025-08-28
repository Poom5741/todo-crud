package usecase

import (
	"strings"
	"time"

	"go-api-backend/internal/domain"
)

// todoUseCase implements domain.TodoUseCase
type todoUseCase struct {
	todoRepo domain.TodoRepository
	userRepo domain.UserRepository
}

// NewTodoUseCase creates a new todo use case
func NewTodoUseCase(todoRepo domain.TodoRepository, userRepo domain.UserRepository) domain.TodoUseCase {
	return &todoUseCase{
		todoRepo: todoRepo,
		userRepo: userRepo,
	}
}

// CreateTodo creates a new todo
func (t *todoUseCase) CreateTodo(userID uint, title, description string, priority domain.Priority, dueDate *time.Time) (*domain.Todo, error) {
	// Validate user exists
	_, err := t.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	// Validate input
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrInvalidTodoTitle
	}
	if len(title) > 255 {
		return nil, domain.ErrTodoTitleTooLong
	}

	// Validate priority
	if !t.isValidPriority(priority) {
		priority = domain.PriorityMedium // Default to medium
	}

	// Validate due date
	if dueDate != nil && dueDate.Before(time.Now()) {
		return nil, domain.ErrInvalidDueDate
	}

	// Create todo
	todo := &domain.Todo{
		Title:       title,
		Description: strings.TrimSpace(description),
		Completed:   false,
		Priority:    priority,
		DueDate:     dueDate,
		UserID:      userID,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := t.todoRepo.Create(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// GetTodo retrieves a todo by ID for a specific user
func (t *todoUseCase) GetTodo(userID, todoID uint) (*domain.Todo, error) {
	if userID == 0 {
		return nil, domain.ErrInvalidUserID
	}
	if todoID == 0 {
		return nil, domain.ErrInvalidTodoID
	}

	todo, err := t.todoRepo.GetByID(todoID)
	if err != nil {
		return nil, err
	}

	// Check if todo belongs to user
	if todo.UserID != userID {
		return nil, domain.ErrTodoAccessDenied
	}

	return todo, nil
}

// GetUserTodos retrieves all todos for a user with pagination
func (t *todoUseCase) GetUserTodos(userID uint, limit, offset int) ([]*domain.Todo, int64, error) {
	if userID == 0 {
		return nil, 0, domain.ErrInvalidUserID
	}

	// Validate user exists
	_, err := t.userRepo.GetByID(userID)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	todos, err := t.todoRepo.GetByUserID(userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := t.todoRepo.Count(userID)
	if err != nil {
		return nil, 0, err
	}

	return todos, count, nil
}

// UpdateTodo updates a todo
func (t *todoUseCase) UpdateTodo(userID, todoID uint, title, description string, priority domain.Priority, dueDate *time.Time) (*domain.Todo, error) {
	if userID == 0 {
		return nil, domain.ErrInvalidUserID
	}
	if todoID == 0 {
		return nil, domain.ErrInvalidTodoID
	}

	// Get existing todo
	todo, err := t.GetTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	// Validate input
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, domain.ErrInvalidTodoTitle
	}
	if len(title) > 255 {
		return nil, domain.ErrTodoTitleTooLong
	}

	// Validate priority
	if !t.isValidPriority(priority) {
		priority = todo.Priority // Keep existing priority
	}

	// Validate due date
	if dueDate != nil && dueDate.Before(time.Now()) {
		return nil, domain.ErrInvalidDueDate
	}

	// Update fields
	todo.Title = title
	todo.Description = strings.TrimSpace(description)
	todo.Priority = priority
	todo.DueDate = dueDate
	todo.UpdatedAt = time.Now()

	if err := t.todoRepo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// DeleteTodo deletes a todo
func (t *todoUseCase) DeleteTodo(userID, todoID uint) error {
	if userID == 0 {
		return domain.ErrInvalidUserID
	}
	if todoID == 0 {
		return domain.ErrInvalidTodoID
	}

	// Verify todo belongs to user
	_, err := t.GetTodo(userID, todoID)
	if err != nil {
		return err
	}

	return t.todoRepo.Delete(todoID)
}

// ToggleComplete toggles the completion status of a todo
func (t *todoUseCase) ToggleComplete(userID, todoID uint) (*domain.Todo, error) {
	if userID == 0 {
		return nil, domain.ErrInvalidUserID
	}
	if todoID == 0 {
		return nil, domain.ErrInvalidTodoID
	}

	// Get existing todo
	todo, err := t.GetTodo(userID, todoID)
	if err != nil {
		return nil, err
	}

	// Toggle completion status
	todo.Completed = !todo.Completed
	todo.UpdatedAt = time.Now()

	if err := t.todoRepo.Update(todo); err != nil {
		return nil, err
	}

	return todo, nil
}

// GetTodosByStatus retrieves todos by completion status
func (t *todoUseCase) GetTodosByStatus(userID uint, completed bool, limit, offset int) ([]*domain.Todo, int64, error) {
	if userID == 0 {
		return nil, 0, domain.ErrInvalidUserID
	}

	// Validate user exists
	_, err := t.userRepo.GetByID(userID)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	todos, err := t.todoRepo.GetByStatus(userID, completed, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := t.todoRepo.CountByStatus(userID, completed)
	if err != nil {
		return nil, 0, err
	}

	return todos, count, nil
}

// GetTodosByPriority retrieves todos by priority
func (t *todoUseCase) GetTodosByPriority(userID uint, priority domain.Priority, limit, offset int) ([]*domain.Todo, int64, error) {
	if userID == 0 {
		return nil, 0, domain.ErrInvalidUserID
	}

	// Validate priority
	if !t.isValidPriority(priority) {
		return nil, 0, domain.ErrInvalidPriority
	}

	// Validate user exists
	_, err := t.userRepo.GetByID(userID)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	todos, err := t.todoRepo.GetByPriority(userID, priority, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := t.todoRepo.Count(userID)
	if err != nil {
		return nil, 0, err
	}

	return todos, count, nil
}

// SearchTodos searches todos by query
func (t *todoUseCase) SearchTodos(userID uint, query string, limit, offset int) ([]*domain.Todo, int64, error) {
	if userID == 0 {
		return nil, 0, domain.ErrInvalidUserID
	}

	query = strings.TrimSpace(query)
	if query == "" {
		return t.GetUserTodos(userID, limit, offset)
	}

	// Validate user exists
	_, err := t.userRepo.GetByID(userID)
	if err != nil {
		return nil, 0, err
	}

	// Set default pagination
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	todos, err := t.todoRepo.Search(userID, query, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	count, err := t.todoRepo.Count(userID)
	if err != nil {
		return nil, 0, err
	}

	return todos, count, nil
}

// isValidPriority checks if priority is valid
func (t *todoUseCase) isValidPriority(priority domain.Priority) bool {
	return priority == domain.PriorityLow ||
		priority == domain.PriorityMedium ||
		priority == domain.PriorityHigh
}