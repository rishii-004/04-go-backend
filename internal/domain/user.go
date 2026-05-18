package domain

import "time"

type User struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Email     string    `json:"email" gorm:"unique;not null"`
	Password  string    `json:"-" gorm:"not null"` // "-" hides it from JSON responses
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SignUpRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// UserRepository defines the database operations for a User
type UserRepository interface {
	Create(user *User) error
	FindByEmail(email string) (*User, error)
}

// UserService defines the business logic operations for a User
type UserService interface {
	Register(req SignUpRequest) error
	Login(email, password string) (string, error) // Returns JWT token
}
