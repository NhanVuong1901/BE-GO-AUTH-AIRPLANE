package services

import (
	"mini-backend-api/dto"
	"mini-backend-api/models"
	"mini-backend-api/repository"

	"strings"
)

type UserService struct {
	userRepo *repository.UserRepository
}

func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

func (s *UserService) UpdateProfile(
	userID int, input dto.UpdateProfileInput) (
	models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return models.User{}, err
	}

	if strings.TrimSpace(input.Name) != "" {
		user.Name = strings.TrimSpace(input.Name)
	}

	if strings.TrimSpace(input.Phone) != "" {
		user.Phone = strings.TrimSpace(input.Phone)
	}

	if strings.TrimSpace(input.AvatarURL) != "" {
		user.AvatarURL = strings.TrimSpace(input.AvatarURL)
	}

	updatedUser, err := s.userRepo.Update(user)
	if err != nil {
		return models.User{}, err
	}

	return *updatedUser, nil
}
