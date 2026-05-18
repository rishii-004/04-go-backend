package repository

import (
	"04-go-ecommerce-monolith/internal/domain"

	"gorm.io/gorm"
)

type postgresUserRepository struct {
	db *gorm.DB
}

// NewUserRepository injects the GORM database connection into our repository
func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{db: db}
}

// insert a new user into db
func (r *postgresUserRepository) Create(user *domain.User) error {
	return r.db.Create(user).Error
}

func (r *postgresUserRepository) FindByEmail(email string) (*domain.User, error) {
	var user domain.User
	err := r.db.Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
