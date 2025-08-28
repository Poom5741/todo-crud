package handler

import (
	"net/http"
	"strconv"
	"time"

	"go-api-backend/internal/domain"
	"go-api-backend/internal/middleware"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// TodoHandler handles todo-related HTTP requests
type TodoHandler struct {
	todoUseCase domain.TodoUseCase
	validator   *validator.Validate
}

// NewTodoHandler creates a new todo handler
func NewTodoHandler(todoUseCase domain.TodoUseCase) *TodoHandler {
	return &TodoHandler{
		todoUseCase: todoUseCase,
		validator:   validator.New(),
	}
}

// CreateTodoRequest represents the create todo request payload
type CreateTodoRequest struct {
	Title       string    `json:"title" validate:"required,min=1,max=255"`
	Description string    `json:"description" validate:"max=1000"`
	Priority    string    `json:"priority" validate:"required,oneof=low medium high"`
	DueDate     *string   `json:"due_date,omitempty"`
}

// UpdateTodoRequest represents the update todo request payload
type UpdateTodoRequest struct {
	Title       string  `json:"title" validate:"required,min=1,max=255"`
	Description string  `json:"description" validate:"max=1000"`
	Priority    string  `json:"priority" validate:"required,oneof=low medium high"`
	DueDate     *string `json:"due_date,omitempty"`
	Completed   bool    `json:"completed"`
}

// TodoResponse represents the todo response payload
type TodoResponse struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    string    `json:"priority"`
	Completed   bool      `json:"completed"`
	DueDate     *string   `json:"due_date,omitempty"`
	UserID      uint      `json:"user_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// TodoListResponse represents the paginated todo list response
type TodoListResponse struct {
	Todos      []TodoResponse `json:"todos"`
	Total      int64          `json:"total"`
	Page       int            `json:"page"`
	Limit      int            `json:"limit"`
	TotalPages int            `json:"total_pages"`
}

// CreateTodo handles creating a new todo
func (h *TodoHandler) CreateTodo(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	var req CreateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request payload",
		})
		return
	}

	if err := h.validator.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validation failed",
			"details": err.Error(),
		})
		return
	}

	// Parse due date if provided
	var dueDate *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02T15:04:05Z07:00", *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid due date format. Use ISO 8601 format",
			})
			return
		}
		dueDate = &parsedDate
	}

	todo, err := h.todoUseCase.CreateTodo(userID, req.Title, req.Description, domain.Priority(req.Priority), dueDate)
	if err != nil {
		switch err {
		case domain.ErrInvalidTodoTitle:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid todo title",
			})
		case domain.ErrTodoTitleTooLong:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Todo title is too long",
			})
		case domain.ErrInvalidPriority:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid priority",
			})
		case domain.ErrInvalidDueDate:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid due date",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to create todo",
			})
		}
		return
	}

	c.JSON(http.StatusCreated, h.toTodoResponse(todo))
}

// GetTodos handles getting user's todos with pagination and filtering
func (h *TodoHandler) GetTodos(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	status := c.Query("status") // "completed", "pending", or empty for all
	priority := c.Query("priority") // "low", "medium", "high", or empty for all
	search := c.Query("search")

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit

	var todos []*domain.Todo
	var total int64

	if search != "" {
		todos, total, err = h.todoUseCase.SearchTodos(userID, search, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to search todos",
			})
			return
		}
	} else if status != "" {
		completed := status == "completed"
		todos, total, err = h.todoUseCase.GetTodosByStatus(userID, completed, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get todos by status",
			})
			return
		}
	} else if priority != "" {
		todos, total, err = h.todoUseCase.GetTodosByPriority(userID, domain.Priority(priority), limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get todos by priority",
			})
			return
		}
	} else {
		todos, total, err = h.todoUseCase.GetUserTodos(userID, limit, offset)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get todos",
			})
			return
		}
	}

	totalPages := int((total + int64(limit) - 1) / int64(limit))

	response := TodoListResponse{
		Todos:      h.toTodoResponses(todos),
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, response)
}

// GetTodoByID handles getting a specific todo by ID
func (h *TodoHandler) GetTodoByID(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	todoIDStr := c.Param("id")
	todoID, err := strconv.ParseUint(todoIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	todo, err := h.todoUseCase.GetTodo(userID, uint(todoID))
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Todo not found",
			})
		case domain.ErrTodoAccessDenied:
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to get todo",
			})
		}
		return
	}

	c.JSON(http.StatusOK, h.toTodoResponse(todo))
}

// UpdateTodo handles updating a todo
func (h *TodoHandler) UpdateTodo(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	todoIDStr := c.Param("id")
	todoID, err := strconv.ParseUint(todoIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	var req UpdateTodoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request payload",
		})
		return
	}

	if err := h.validator.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Validation failed",
			"details": err.Error(),
		})
		return
	}

	// Parse due date if provided
	var dueDate *time.Time
	if req.DueDate != nil && *req.DueDate != "" {
		parsedDate, err := time.Parse("2006-01-02T15:04:05Z07:00", *req.DueDate)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid due date format. Use ISO 8601 format",
			})
			return
		}
		dueDate = &parsedDate
	}

	todo, err := h.todoUseCase.UpdateTodo(userID, uint(todoID), req.Title, req.Description, domain.Priority(req.Priority), dueDate)
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Todo not found",
			})
		case domain.ErrTodoAccessDenied:
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied",
			})
		case domain.ErrInvalidTodoTitle:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid todo title",
			})
		case domain.ErrTodoTitleTooLong:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Todo title is too long",
			})
		case domain.ErrInvalidPriority:
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "Invalid priority",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to update todo",
			})
		}
		return
	}

	// Update completion status if different
	if req.Completed != todo.Completed {
		todo, err = h.todoUseCase.ToggleComplete(userID, uint(todoID))
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to update completion status",
			})
			return
		}
	}

	c.JSON(http.StatusOK, h.toTodoResponse(todo))
}

// DeleteTodo handles deleting a todo
func (h *TodoHandler) DeleteTodo(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	todoIDStr := c.Param("id")
	todoID, err := strconv.ParseUint(todoIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	err = h.todoUseCase.DeleteTodo(userID, uint(todoID))
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Todo not found",
			})
		case domain.ErrTodoAccessDenied:
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to delete todo",
			})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Todo deleted successfully",
	})
}

// ToggleComplete handles toggling todo completion status
func (h *TodoHandler) ToggleComplete(c *gin.Context) {
	userID, err := middleware.GetUserIDFromContext(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Unauthorized",
		})
		return
	}

	todoIDStr := c.Param("id")
	todoID, err := strconv.ParseUint(todoIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid todo ID",
		})
		return
	}

	todo, err := h.todoUseCase.ToggleComplete(userID, uint(todoID))
	if err != nil {
		switch err {
		case domain.ErrTodoNotFound:
			c.JSON(http.StatusNotFound, gin.H{
				"error": "Todo not found",
			})
		case domain.ErrTodoAccessDenied:
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Access denied",
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Failed to toggle completion",
			})
		}
		return
	}

	c.JSON(http.StatusOK, h.toTodoResponse(todo))
}

// toTodoResponse converts domain.Todo to TodoResponse
func (h *TodoHandler) toTodoResponse(todo *domain.Todo) TodoResponse {
	response := TodoResponse{
		ID:          todo.ID,
		Title:       todo.Title,
		Description: todo.Description,
		Priority:    string(todo.Priority),
		Completed:   todo.Completed,
		UserID:      todo.UserID,
		CreatedAt:   todo.CreatedAt,
		UpdatedAt:   todo.UpdatedAt,
	}

	if todo.DueDate != nil {
		dueDateStr := todo.DueDate.Format("2006-01-02T15:04:05Z07:00")
		response.DueDate = &dueDateStr
	}

	return response
}

// toTodoResponses converts slice of domain.Todo to slice of TodoResponse
func (h *TodoHandler) toTodoResponses(todos []*domain.Todo) []TodoResponse {
	responses := make([]TodoResponse, len(todos))
	for i, todo := range todos {
		responses[i] = h.toTodoResponse(todo)
	}
	return responses
}