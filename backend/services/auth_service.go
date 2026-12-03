package services

import (
	"backend/dto"
	"backend/models"
	"backend/repositories"

	"fmt"
)

type AuthService struct {
	// Add any dependencies or configurations needed for the service
	userRepo repositories.UserRepository
	//cache    cache.Cache
	//logger *slog.Logger
}

func NewAuthService(userRepo repositories.UserRepository) *AuthService {
	return &AuthService{
		userRepo: userRepo,
	}
}

func (s *AuthService) Register(req dto.RegisterRequest) error {

	exists, err := s.userRepo.ExistsByEmail(req.Email)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("user with email %s already exists", req.Email)
	}
	return s.userRepo.Create(&models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
}
