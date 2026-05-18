package service

import (
	"04-go-ecommerce-monolith/internal/domain"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type userService struct {
	userRepo domain.UserRepository
}

// NewUserService injects the repository into our service
func NewUserService(repo domain.UserRepository) domain.UserService {
	return &userService{userRepo: repo}
}

func (s *userService) Register(req domain.SignUpRequest) error {

	// 1. hash the password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// 2. crate the domain model
	user := &domain.User{
		Email:    req.Email,
		Password: string(hashedPassword),
	}

	// 3. save via repository layer
	return s.userRepo.Create(user)
}

func (s *userService) Login(email, password string) (string, error) {
	// 1. find user by email
	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 2. compare hashed password
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// 3. TODO: generate and return jwt
	return "mocked-jwt-token-for-now", nil
}
