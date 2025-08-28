package usecase

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"go-api-backend/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

// userUseCase implements domain.UserUseCase
type userUseCase struct {
	userRepo domain.UserRepository
}

// NewUserUseCase creates a new user use case
func NewUserUseCase(userRepo domain.UserRepository) domain.UserUseCase {
	return &userUseCase{
		userRepo: userRepo,
	}
}

// Register creates a new user account
func (u *userUseCase) Register(email, password, firstName, lastName string) (*domain.User, error) {
	// Validate input
	if err := u.validateEmail(email); err != nil {
		return nil, err
	}
	if err := u.validatePassword(password); err != nil {
		return nil, err
	}
	if strings.TrimSpace(firstName) == "" {
		return nil, domain.ErrMissingRequiredField
	}
	if strings.TrimSpace(lastName) == "" {
		return nil, domain.ErrMissingRequiredField
	}

	// Check if user already exists
	exists, err := u.userRepo.ExistsByEmail(email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, domain.ErrUserAlreadyExists
	}

	// Hash password
	hashedPassword, err := u.hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user := &domain.User{
		Email:     strings.ToLower(strings.TrimSpace(email)),
		Password:  hashedPassword,
		FirstName: strings.TrimSpace(firstName),
		LastName:  strings.TrimSpace(lastName),
		Role:      domain.RoleUser,
		IsActive:  true,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := u.userRepo.Create(user); err != nil {
		return nil, err
	}

	return user, nil
}

// Login authenticates a user
func (u *userUseCase) Login(email, password string) (*domain.User, error) {
	// Validate input
	if strings.TrimSpace(email) == "" {
		return nil, domain.ErrInvalidCredentials
	}
	if strings.TrimSpace(password) == "" {
		return nil, domain.ErrInvalidCredentials
	}

	// Get user by email
	user, err := u.userRepo.GetByEmail(strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		if err == domain.ErrUserNotFound {
			return nil, domain.ErrInvalidCredentials
		}
		return nil, err
	}

	// Check if user is active
	if !user.IsActive {
		return nil, domain.ErrUserNotActive
	}

	// Verify password
	if !user.CheckPassword(password) {
		return nil, domain.ErrInvalidCredentials
	}

	// Update last login
	if err := u.userRepo.UpdateLastLogin(user.ID); err != nil {
		// Log error but don't fail login
		fmt.Printf("Failed to update last login for user %d: %v\n", user.ID, err)
	}

	return user, nil
}

// GetByID retrieves a user by ID
func (u *userUseCase) GetByID(id uint) (*domain.User, error) {
	if id == 0 {
		return nil, domain.ErrInvalidUserID
	}
	return u.userRepo.GetByID(id)
}

// GetByEmail retrieves a user by email
func (u *userUseCase) GetByEmail(email string) (*domain.User, error) {
	if err := u.validateEmail(email); err != nil {
		return nil, err
	}
	return u.userRepo.GetByEmail(strings.ToLower(strings.TrimSpace(email)))
}

// UpdateProfile updates user profile information
func (u *userUseCase) UpdateProfile(id uint, firstName, lastName string) (*domain.User, error) {
	if id == 0 {
		return nil, domain.ErrInvalidUserID
	}
	if strings.TrimSpace(firstName) == "" {
		return nil, domain.ErrMissingRequiredField
	}
	if strings.TrimSpace(lastName) == "" {
		return nil, domain.ErrMissingRequiredField
	}

	// Get existing user
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	user.FirstName = strings.TrimSpace(firstName)
	user.LastName = strings.TrimSpace(lastName)
	user.UpdatedAt = time.Now()

	// Save changes
	if err := u.userRepo.Update(user); err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword changes user password
func (u *userUseCase) ChangePassword(id uint, currentPassword, newPassword string) error {
	if id == 0 {
		return domain.ErrInvalidUserID
	}

	// Get user
	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	// Verify current password
	if !user.CheckPassword(currentPassword) {
		return domain.ErrInvalidCredentials
	}

	// Validate new password
	if err := u.validatePassword(newPassword); err != nil {
		return err
	}

	// Hash new password
	hashedPassword, err := u.hashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}

	// Update password
	user.Password = hashedPassword
	user.UpdatedAt = time.Now()

	return u.userRepo.Update(user)
}

// DeactivateAccount deactivates a user account
func (u *userUseCase) DeactivateAccount(id uint) error {
	if id == 0 {
		return domain.ErrInvalidUserID
	}

	user, err := u.userRepo.GetByID(id)
	if err != nil {
		return err
	}

	user.IsActive = false
	user.UpdatedAt = time.Now()

	return u.userRepo.Update(user)
}

// validateEmail validates email format
func (u *userUseCase) validateEmail(email string) error {
	email = strings.TrimSpace(email)
	if email == "" {
		return domain.ErrInvalidEmail
	}

	// Basic email regex
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return domain.ErrInvalidEmail
	}

	return nil
}

// validatePassword validates password strength
func (u *userUseCase) validatePassword(password string) error {
	if len(password) < 8 {
		return domain.ErrWeakPassword
	}

	// Check for at least one uppercase, one lowercase, and one digit
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)

	if !hasUpper || !hasLower || !hasDigit {
		return domain.ErrWeakPassword
	}

	return nil
}

// hashPassword hashes a password using bcrypt
func (u *userUseCase) hashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}