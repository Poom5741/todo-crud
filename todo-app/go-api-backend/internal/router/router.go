package router

import (
	"os"
	"time"

	"go-api-backend/internal/config"
	"go-api-backend/internal/handler"
	"go-api-backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// Router holds all dependencies for routing
type Router struct {
	userHandler *handler.UserHandler
	todoHandler *handler.TodoHandler
	jwtService  *middleware.JWTService
	rateLimiter *middleware.RateLimiter
}

// NewRouter creates a new router instance
func NewRouter(
	userHandler *handler.UserHandler,
	todoHandler *handler.TodoHandler,
	jwtService *middleware.JWTService,
) *Router {
	return &Router{
		userHandler: userHandler,
		todoHandler: todoHandler,
		jwtService:  jwtService,
		rateLimiter: middleware.NewRateLimiter(100, time.Minute), // 100 requests per minute
	}
}

// SetupRoutes configures all the routes
func (r *Router) SetupRoutes(cfg *config.Config) *gin.Engine {
	// Set Gin mode based on environment
	if os.Getenv("GIN_MODE") == "release" || os.Getenv("ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode)
	}

	router := gin.New()

	// Global middleware
	router.Use(middleware.LoggingMiddleware())
	router.Use(middleware.RecoveryMiddleware())
	router.Use(middleware.CORSMiddleware())
	router.Use(middleware.SecurityHeadersMiddleware())
	router.Use(middleware.RequestIDMiddleware())
	router.Use(r.rateLimiter.Middleware())

	// Health check endpoint (no auth required)
	router.GET("/health", r.healthCheck)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Public routes (no authentication required)
		public := v1.Group("/")
		{
			public.POST("/register", r.userHandler.Register)
			public.POST("/login", r.userHandler.Login)
			public.GET("/ping", r.ping)
		}

		// Protected routes (authentication required)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware(r.jwtService))
		{
			// User routes
			user := protected.Group("/user")
			{
				user.GET("/profile", r.userHandler.GetProfile)
				user.PUT("/profile", r.userHandler.UpdateProfile)
				user.PUT("/password", r.userHandler.ChangePassword)
				user.DELETE("/account", r.userHandler.DeactivateAccount)
			}

			// Todo routes
			todos := protected.Group("/todos")
			{
				todos.POST("/", r.todoHandler.CreateTodo)
				todos.GET("/", r.todoHandler.GetTodos)
				todos.GET("/:id", r.todoHandler.GetTodoByID)
				todos.PUT("/:id", r.todoHandler.UpdateTodo)
				todos.DELETE("/:id", r.todoHandler.DeleteTodo)
				todos.PATCH("/:id/toggle", r.todoHandler.ToggleComplete)
			}
		}

		// Admin routes (admin authentication required)
		admin := v1.Group("/admin")
		admin.Use(middleware.AuthMiddleware(r.jwtService))
		admin.Use(middleware.AdminMiddleware())
		{
			admin.GET("/users/:id", r.userHandler.GetUserByID)
			// Add more admin routes as needed
		}
	}

	return router
}

// healthCheck handles health check requests
func (r *Router) healthCheck(c *gin.Context) {
	c.JSON(200, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Unix(),
		"service":   "todo-api",
		"version":   "1.0.0",
	})
}

// ping handles ping requests
func (r *Router) ping(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
		"timestamp": time.Now().Unix(),
	})
}