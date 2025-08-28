package repository

import (
	"errors"
	"fmt"

	"go-api-backend/internal/domain"

	"gorm.io/gorm"
)

// todoRepository implements domain.TodoRepository
type todoRepository struct {
	db *gorm.DB
}

// NewTodoRepository creates a new todo repository
func NewTodoRepository(db *gorm.DB) domain.TodoRepository {
	return &todoRepository{
		db: db,
	}
}

// Create creates a new todo
func (r *todoRepository) Create(todo *domain.Todo) error {
	if err := r.db.Create(todo).Error; err != nil {
		return fmt.Errorf("failed to create todo: %w", err)
	}
	return nil
}

// GetByID retrieves a todo by ID
func (r *todoRepository) GetByID(id uint) (*domain.Todo, error) {
	var todo domain.Todo
	err := r.db.Preload("User").First(&todo, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrTodoNotFound
		}
		return nil, fmt.Errorf("failed to get todo by ID: %w", err)
	}
	return &todo, nil
}

// GetByUserID retrieves todos by user ID with pagination
func (r *todoRepository) GetByUserID(userID uint, limit, offset int) ([]*domain.Todo, error) {
	var todos []*domain.Todo
	err := r.db.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&todos).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get todos by user ID: %w", err)
	}
	return todos, nil
}

// Update updates a todo
func (r *todoRepository) Update(todo *domain.Todo) error {
	err := r.db.Save(todo).Error
	if err != nil {
		return fmt.Errorf("failed to update todo: %w", err)
	}
	return nil
}

// Delete deletes a todo by ID
func (r *todoRepository) Delete(id uint) error {
	err := r.db.Delete(&domain.Todo{}, id).Error
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	return nil
}

// MarkCompleted marks a todo as completed or not completed
func (r *todoRepository) MarkCompleted(id uint, completed bool) error {
	err := r.db.Model(&domain.Todo{}).Where("id = ?", id).Update("completed", completed).Error
	if err != nil {
		return fmt.Errorf("failed to mark todo as completed: %w", err)
	}
	return nil
}

// GetByStatus retrieves todos by completion status
func (r *todoRepository) GetByStatus(userID uint, completed bool, limit, offset int) ([]*domain.Todo, error) {
	var todos []*domain.Todo
	err := r.db.Where("user_id = ? AND completed = ?", userID, completed).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&todos).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get todos by status: %w", err)
	}
	return todos, nil
}

// GetByPriority retrieves todos by priority
func (r *todoRepository) GetByPriority(userID uint, priority domain.Priority, limit, offset int) ([]*domain.Todo, error) {
	var todos []*domain.Todo
	err := r.db.Where("user_id = ? AND priority = ?", userID, priority).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&todos).Error
	if err != nil {
		return nil, fmt.Errorf("failed to get todos by priority: %w", err)
	}
	return todos, nil
}

// Search searches todos by title and description
func (r *todoRepository) Search(userID uint, query string, limit, offset int) ([]*domain.Todo, error) {
	var todos []*domain.Todo
	searchQuery := "%" + query + "%"
	err := r.db.Where("user_id = ? AND (title ILIKE ? OR description ILIKE ?)", userID, searchQuery, searchQuery).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&todos).Error
	if err != nil {
		return nil, fmt.Errorf("failed to search todos: %w", err)
	}
	return todos, nil
}

// Count returns the total number of todos for a user
func (r *todoRepository) Count(userID uint) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Todo{}).Where("user_id = ?", userID).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to count todos: %w", err)
	}
	return count, nil
}

// CountByStatus returns the count of todos by completion status
func (r *todoRepository) CountByStatus(userID uint, completed bool) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Todo{}).Where("user_id = ? AND completed = ?", userID, completed).Count(&count).Error
	if err != nil {
		return 0, fmt.Errorf("failed to count todos by status: %w", err)
	}
	return count, nil
}