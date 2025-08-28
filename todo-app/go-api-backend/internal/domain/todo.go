package domain

import (
	"time"
)

// Todo represents a todo item in the system
type Todo struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Title       string     `json:"title" gorm:"not null" validate:"required,min=1,max=255"`
	Description string     `json:"description" gorm:"type:text"`
	Completed   bool       `json:"completed" gorm:"default:false"`
	Priority    Priority   `json:"priority" gorm:"default:medium"`
	DueDate     *time.Time `json:"due_date,omitempty"`
	UserID      uint       `json:"user_id" gorm:"not null;index"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Relationships
	User User `json:"user,omitempty" gorm:"foreignKey:UserID"`
}

// Priority represents todo priority levels
type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
)

// TodoRepository defines the interface for todo data operations
type TodoRepository interface {
	Create(todo *Todo) error
	GetByID(id uint) (*Todo, error)
	GetByUserID(userID uint, limit, offset int) ([]*Todo, error)
	Update(todo *Todo) error
	Delete(id uint) error
	MarkCompleted(id uint, completed bool) error
	GetByStatus(userID uint, completed bool, limit, offset int) ([]*Todo, error)
	GetByPriority(userID uint, priority Priority, limit, offset int) ([]*Todo, error)
	Search(userID uint, query string, limit, offset int) ([]*Todo, error)
	Count(userID uint) (int64, error)
	CountByStatus(userID uint, completed bool) (int64, error)
}

// TodoUseCase defines the interface for todo business logic
type TodoUseCase interface {
	CreateTodo(userID uint, title, description string, priority Priority, dueDate *time.Time) (*Todo, error)
	GetTodo(userID, todoID uint) (*Todo, error)
	GetUserTodos(userID uint, limit, offset int) ([]*Todo, int64, error)
	UpdateTodo(userID, todoID uint, title, description string, priority Priority, dueDate *time.Time) (*Todo, error)
	DeleteTodo(userID, todoID uint) error
	ToggleComplete(userID, todoID uint) (*Todo, error)
	GetTodosByStatus(userID uint, completed bool, limit, offset int) ([]*Todo, int64, error)
	GetTodosByPriority(userID uint, priority Priority, limit, offset int) ([]*Todo, int64, error)
	SearchTodos(userID uint, query string, limit, offset int) ([]*Todo, int64, error)
}

// IsOverdue checks if the todo is overdue
func (t *Todo) IsOverdue() bool {
	if t.DueDate == nil || t.Completed {
		return false
	}
	return t.DueDate.Before(time.Now())
}

// GetPriorityWeight returns numeric weight for priority sorting
func (t *Todo) GetPriorityWeight() int {
	switch t.Priority {
	case PriorityHigh:
		return 3
	case PriorityMedium:
		return 2
	case PriorityLow:
		return 1
	default:
		return 2
	}
}

// Validate validates todo fields
func (t *Todo) Validate() error {
	if t.Title == "" {
		return ErrInvalidTodoTitle
	}
	if len(t.Title) > 255 {
		return ErrTodoTitleTooLong
	}
	if t.UserID == 0 {
		return ErrInvalidUserID
	}
	return nil
}