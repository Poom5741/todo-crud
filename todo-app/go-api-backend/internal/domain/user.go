package domain

import (
	"time"

	"golang.org/x/crypto/bcrypt"
)

// User represents a user in the system
type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"uniqueIndex;not null" validate:"required,email"`
	Password  string    `json:"-" gorm:"not null" validate:"required,min=6"`
	FirstName string    `json:"first_name" gorm:"not null" validate:"required,min=2"`
	LastName  string    `json:"last_name" gorm:"not null" validate:"required,min=2"`
	Role      UserRole  `json:"role" gorm:"default:user"`
	IsActive  bool      `json:"is_active" gorm:"default:true"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	// Relationships
	Todos []Todo `json:"todos,omitempty" gorm:"foreignKey:UserID"`
}

// UserRole represents user roles in the system
type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

// UserRepository defines the interface for user data operations
type UserRepository interface {
	Create(user *User) error
	GetByID(id uint) (*User, error)
	GetByEmail(email string) (*User, error)
	Update(user *User) error
	Delete(id uint) error
	ExistsByEmail(email string) (bool, error)
	List(limit, offset int) ([]*User, error)
	Count() (int64, error)
	UpdateLastLogin(id uint) error
}

// UserUseCase defines the interface for user business logic
type UserUseCase interface {
	Register(email, password, firstName, lastName string) (*User, error)
	Login(email, password string) (*User, error)
	GetByID(id uint) (*User, error)
	GetByEmail(email string) (*User, error)
	UpdateProfile(id uint, firstName, lastName string) (*User, error)
	ChangePassword(id uint, currentPassword, newPassword string) error
	DeactivateAccount(id uint) error
}

// HashPassword hashes the user's password
func (u *User) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword verifies the user's password
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	return err == nil
}

// GetFullName returns the user's full name
func (u *User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

// IsAdmin checks if the user has admin role
func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}

// Sanitize removes sensitive information from user struct
func (u *User) Sanitize() *User {
	u.Password = ""
	return u
}