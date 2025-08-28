package main

import (
    "crypto/rand"
    "encoding/hex"
    "errors"
    "fmt"
    "log"
    "net/http"
    "os"
    "strconv"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/golang-jwt/jwt/v5"
    "golang.org/x/crypto/bcrypt"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
)

// Models
type User struct {
    ID        string    `gorm:"primaryKey;size:36" json:"id"`
    Email     string    `gorm:"uniqueIndex;size:255;not null" json:"email"`
    Password  string    `gorm:"size:255;not null" json:"-"`
    FirstName string    `gorm:"size:100;not null" json:"firstName"`
    LastName  string    `gorm:"size:100;not null" json:"lastName"`
    Role      string    `gorm:"size:20;not null;default:user" json:"role"`
    IsActive  bool      `gorm:"not null;default:true" json:"isActive"`
    CreatedAt time.Time `json:"createdAt"`
    UpdatedAt time.Time `json:"updatedAt"`
}

type Todo struct {
    ID          string    `gorm:"primaryKey;size:36" json:"id"`
    Title       string    `gorm:"size:200;not null" json:"title"`
    Description string    `gorm:"size:1000" json:"description"`
    Priority    string    `gorm:"size:20;not null;default:medium" json:"priority"`
    Completed   bool      `gorm:"not null;default:false" json:"completed"`
    UserID      string    `gorm:"size:36;index;not null" json:"userId"`
    CreatedAt   time.Time `json:"createdAt"`
    UpdatedAt   time.Time `json:"updatedAt"`
}

// API types
type ApiResponse[T any] struct {
    Success bool    `json:"success"`
    Data    *T      `json:"data,omitempty"`
    Message string  `json:"message,omitempty"`
    Error   string  `json:"error,omitempty"`
}

type AuthResponse struct {
    User  User   `json:"user"`
    Token string `json:"token"`
}

// Globals
var db *gorm.DB
var jwtSecret []byte

func envOr(key, def string) string {
    v := strings.TrimSpace(os.Getenv(key))
    if v == "" {
        return def
    }
    return v
}

func mustInitDB() *gorm.DB {
    host := envOr("DB_HOST", "localhost")
    port := envOr("DB_PORT", "5432")
    user := envOr("DB_USER", "postgres")
    pass := envOr("DB_PASSWORD", "postgres")
    name := envOr("DB_NAME", "todoapp")
    ssl  := envOr("DB_SSLMODE", "disable")
    tz   := envOr("DB_TIMEZONE", "UTC")
    dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=%s", host, user, pass, name, port, ssl, tz)
    d, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    if err != nil {
        log.Fatalf("failed to connect database: %v", err)
    }
    if err := d.AutoMigrate(&User{}, &Todo{}); err != nil {
        log.Fatalf("failed to migrate: %v", err)
    }
    return d
}

func newID() string {
    b := make([]byte, 16)
    if _, err := rand.Read(b); err != nil {
        panic(err)
    }
    return hex.EncodeToString(b)
}

func hashPassword(pw string) (string, error) {
    b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
    return string(b), err
}

func checkPassword(hash, pw string) bool {
    return bcrypt.CompareHashAndPassword([]byte(hash), []byte(pw)) == nil
}

func makeToken(userID string) (string, error) {
    claims := jwt.MapClaims{
        "sub": userID,
        "iat": time.Now().Unix(),
        "exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtSecret)
}

func parseToken(tokenStr string) (string, error) {
    t, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
        if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, errors.New("invalid signing method")
        }
        return jwtSecret, nil
    })
    if err != nil || !t.Valid {
        return "", errors.New("invalid token")
    }
    claims, ok := t.Claims.(jwt.MapClaims)
    if !ok {
        return "", errors.New("invalid claims")
    }
    sub, _ := claims["sub"].(string)
    if sub == "" {
        return "", errors.New("missing sub")
    }
    return sub, nil
}

// Middleware
func authMiddleware(c *gin.Context) {
    h := c.GetHeader("Authorization")
    if !strings.HasPrefix(h, "Bearer ") {
        c.AbortWithStatusJSON(http.StatusUnauthorized, ApiResponse[any]{Success: false, Error: "unauthorized"})
        return
    }
    token := strings.TrimPrefix(h, "Bearer ")
    uid, err := parseToken(token)
    if err != nil {
        c.AbortWithStatusJSON(http.StatusUnauthorized, ApiResponse[any]{Success: false, Error: "unauthorized"})
        return
    }
    c.Set("userID", uid)
    c.Next()
}

// Helpers
func getUserID(c *gin.Context) string {
    v, _ := c.Get("userID")
    s, _ := v.(string)
    return s
}

func respond[T any](c *gin.Context, status int, data *T, message string) {
    c.JSON(status, ApiResponse[T]{Success: status < 400, Data: data, Message: message})
}

// Handlers
func health(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

type registerReq struct {
    Email     string `json:"email" binding:"required,email"`
    Password  string `json:"password" binding:"required,min=6"`
    FirstName string `json:"firstName" binding:"required"`
    LastName  string `json:"lastName" binding:"required"`
}

func register(c *gin.Context) {
    var req registerReq
    if err := c.ShouldBindJSON(&req); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    var count int64
    db.Model(&User{}).Where("LOWER(email) = ?", strings.ToLower(req.Email)).Count(&count)
    if count > 0 {
        respond[any](c, http.StatusBadRequest, nil, "email already registered")
        return
    }
    hash, _ := hashPassword(req.Password)
    user := User{
        ID:        newID(),
        Email:     strings.ToLower(req.Email),
        Password:  hash,
        FirstName: req.FirstName,
        LastName:  req.LastName,
        Role:      "user",
        IsActive:  true,
        CreatedAt: time.Now().UTC(),
        UpdatedAt: time.Now().UTC(),
    }
    if err := db.Create(&user).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to create user")
        return
    }
    token, _ := makeToken(user.ID)
    data := AuthResponse{User: user, Token: token}
    respond(c, http.StatusOK, &data, "")
}

type loginReq struct {
    Email    string `json:"email" binding:"required,email"`
    Password string `json:"password" binding:"required"`
}

func login(c *gin.Context) {
    var req loginReq
    if err := c.ShouldBindJSON(&req); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    var user User
    if err := db.Where("LOWER(email) = ?", strings.ToLower(req.Email)).First(&user).Error; err != nil {
        respond[any](c, http.StatusUnauthorized, nil, "invalid credentials")
        return
    }
    if !checkPassword(user.Password, req.Password) {
        respond[any](c, http.StatusUnauthorized, nil, "invalid credentials")
        return
    }
    token, _ := makeToken(user.ID)
    data := AuthResponse{User: user, Token: token}
    respond(c, http.StatusOK, &data, "")
}

func getProfile(c *gin.Context) {
    uid := getUserID(c)
    var user User
    if err := db.First(&user, "id = ?", uid).Error; err != nil {
        respond[any](c, http.StatusNotFound, nil, "user not found")
        return
    }
    respond(c, http.StatusOK, &user, "")
}

type updateProfileReq struct {
    FirstName string `json:"firstName" binding:"required"`
    LastName  string `json:"lastName" binding:"required"`
}

func updateProfile(c *gin.Context) {
    uid := getUserID(c)
    var req updateProfileReq
    if err := c.ShouldBindJSON(&req); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    updates := map[string]any{
        "first_name": req.FirstName,
        "last_name":  req.LastName,
        "updated_at": time.Now().UTC(),
    }
    if err := db.Model(&User{}).Where("id = ?", uid).Updates(updates).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to update profile")
        return
    }
    var user User
    _ = db.First(&user, "id = ?", uid).Error
    respond(c, http.StatusOK, &user, "")
}

type changePasswordReq struct {
    CurrentPassword string `json:"currentPassword"`
    NewPassword     string `json:"newPassword" binding:"required,min=6"`
}

func changePassword(c *gin.Context) {
    uid := getUserID(c)
    var req changePasswordReq
    if err := c.ShouldBindJSON(&req); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    var user User
    if err := db.First(&user, "id = ?", uid).Error; err != nil {
        respond[any](c, http.StatusNotFound, nil, "user not found")
        return
    }
    // Optionally verify current password if provided
    if req.CurrentPassword != "" && !checkPassword(user.Password, req.CurrentPassword) {
        respond[any](c, http.StatusBadRequest, nil, "current password incorrect")
        return
    }
    hashed, _ := hashPassword(req.NewPassword)
    if err := db.Model(&User{}).Where("id = ?", uid).Update("password", hashed).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to change password")
        return
    }
    respond[any](c, http.StatusOK, nil, "")
}

func deactivateAccount(c *gin.Context) {
    uid := getUserID(c)
    // Delete todos first due to FK
    _ = db.Where("user_id = ?", uid).Delete(&Todo{}).Error
    if err := db.Where("id = ?", uid).Delete(&User{}).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to deactivate account")
        return
    }
    respond[any](c, http.StatusOK, nil, "")
}

func listTodos(c *gin.Context) {
    uid := getUserID(c)
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    if page < 1 { page = 1 }
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
    if limit < 1 || limit > 100 { limit = 20 }
    status := c.Query("status")
    priority := c.Query("priority")
    search := strings.ToLower(c.Query("search"))

    q := db.Model(&Todo{}).Where("user_id = ?", uid)
    if status == "completed" { q = q.Where("completed = ?", true) }
    if status == "pending" { q = q.Where("completed = ?", false) }
    if priority != "" { q = q.Where("priority = ?", priority) }
    if search != "" {
        like := fmt.Sprintf("%%%s%%", search)
        q = q.Where("LOWER(title) LIKE ? OR LOWER(description) LIKE ?", like, like)
    }
    var total int64
    q.Count(&total)
    var items []Todo
    q.Order("created_at DESC").Limit(limit).Offset((page-1)*limit).Find(&items)
    totalPages := 1
    if total > 0 {
        totalPages = int((total + int64(limit) - 1) / int64(limit))
    }
    type listResp struct {
        Todos      []Todo `json:"todos"`
        Total      int64  `json:"total"`
        Page       int    `json:"page"`
        Limit      int    `json:"limit"`
        TotalPages int    `json:"totalPages"`
    }
    data := listResp{Todos: items, Total: total, Page: page, Limit: limit, TotalPages: totalPages}
    respond(c, http.StatusOK, &data, "")
}

func getTodo(c *gin.Context) {
    uid := getUserID(c)
    id := c.Param("id")
    var t Todo
    if err := db.Where("id = ? AND user_id = ?", id, uid).First(&t).Error; err != nil {
        respond[any](c, http.StatusNotFound, nil, "not found")
        return
    }
    respond(c, http.StatusOK, &t, "")
}

type createTodoReq struct {
    Title       string `json:"title" binding:"required"`
    Description string `json:"description"`
    Priority    string `json:"priority" binding:"required"`
}

func createTodo(c *gin.Context) {
    uid := getUserID(c)
    var req createTodoReq
    if err := c.ShouldBindJSON(&req); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    t := Todo{
        ID:          newID(),
        Title:       req.Title,
        Description: req.Description,
        Priority:    req.Priority,
        Completed:   false,
        UserID:      uid,
        CreatedAt:   time.Now().UTC(),
        UpdatedAt:   time.Now().UTC(),
    }
    if err := db.Create(&t).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to create todo")
        return
    }
    respond(c, http.StatusOK, &t, "")
}

func updateTodo(c *gin.Context) {
    uid := getUserID(c)
    id := c.Param("id")
    var body map[string]any
    if err := c.ShouldBindJSON(&body); err != nil {
        respond[any](c, http.StatusBadRequest, nil, "invalid payload")
        return
    }
    body["updated_at"] = time.Now().UTC()
    if err := db.Model(&Todo{}).Where("id = ? AND user_id = ?", id, uid).Updates(body).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to update todo")
        return
    }
    var t Todo
    _ = db.Where("id = ? AND user_id = ?", id, uid).First(&t).Error
    respond(c, http.StatusOK, &t, "")
}

func deleteTodo(c *gin.Context) {
    uid := getUserID(c)
    id := c.Param("id")
    if err := db.Where("id = ? AND user_id = ?", id, uid).Delete(&Todo{}).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to delete todo")
        return
    }
    respond[any](c, http.StatusOK, nil, "")
}

func toggleTodo(c *gin.Context) {
    uid := getUserID(c)
    id := c.Param("id")
    var t Todo
    if err := db.Where("id = ? AND user_id = ?", id, uid).First(&t).Error; err != nil {
        respond[any](c, http.StatusNotFound, nil, "not found")
        return
    }
    t.Completed = !t.Completed
    t.UpdatedAt = time.Now().UTC()
    if err := db.Save(&t).Error; err != nil {
        respond[any](c, http.StatusInternalServerError, nil, "failed to toggle todo")
        return
    }
    respond(c, http.StatusOK, &t, "")
}

func main() {
    jwtSecret = []byte(envOr("JWT_SECRET", "dev-secret-change-me"))
    db = mustInitDB()

    r := gin.New()
    r.Use(gin.Logger(), gin.Recovery())
    // Simple CORS for local dev
    r.Use(func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", envOr("CORS_ORIGIN", "http://localhost:3000"))
        c.Writer.Header().Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,PATCH,OPTIONS")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        if c.Request.Method == http.MethodOptions {
            c.AbortWithStatus(204)
            return
        }
        c.Next()
    })

    r.GET("/health", health)

    api := r.Group("/api/v1")
    {
        api.POST("/register", register)
        api.POST("/login", login)

        user := api.Group("/user")
        user.Use(authMiddleware)
        user.GET("/profile", getProfile)
        user.PUT("/profile", updateProfile)
        user.PUT("/password", changePassword)
        user.DELETE("/account", deactivateAccount)

        todos := api.Group("/todos")
        todos.Use(authMiddleware)
        todos.GET("", listTodos)
        todos.POST("", createTodo)
        todos.GET(":id", getTodo)
        todos.PUT(":id", updateTodo)
        todos.DELETE(":id", deleteTodo)
        todos.PATCH(":id/toggle", toggleTodo)
    }

    addr := ":8080"
    log.Printf("Server listening on %s", addr)
    if err := r.Run(addr); err != nil {
        log.Fatal(err)
    }
}

