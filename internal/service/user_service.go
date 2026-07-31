package service

import (
	"github.com/google/uuid"
	"github.com/osto-assignment/internal/models"
	"github.com/osto-assignment/internal/repository"
)

type UserService interface {
	GetByID(id uuid.UUID) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
}

type userService struct {
	userRepo repository.UserRepository
}

func NewUserService(userRepo repository.UserRepository) UserService {
	return &userService{userRepo: userRepo}
}

func (s *userService) GetByID(id uuid.UUID) (*models.User, error) {
	return s.userRepo.FindByID(id)
}

func (s *userService) GetByUsername(username string) (*models.User, error) {
	return s.userRepo.FindByUsername(username)
}
