package services

import (
	"errors"
	"mini-backend-api/dto"
	"mini-backend-api/models"
	"mini-backend-api/repository"
	"mini-backend-api/utils"

	"strings"
)

type AuthService struct {
	userRepo *repository.UserRepository
}

func NewAuthService(userRepo *repository.UserRepository) *AuthService {
	return &AuthService{userRepo: userRepo}
}

type AuthTokens struct {
	AccessToken  string
	RefreshToken string
}

func (s *AuthService) Register(input dto.RegisterInput) (models.User, error) {
	email := normalizeEmail(input.Email)

	_, err := s.userRepo.FindByEmail(email)
	if err == nil {
		return models.User{}, errors.New("email already exists")
	}

	hashedPassword, err := utils.HashPassword(input.Password)
	if err != nil {
		return models.User{}, err
	}

	user := &models.User{
		Name:     strings.TrimSpace(input.Name),
		Email:    email,
		Password: hashedPassword,
		Role:     "user",
	}

	createdUser, err := s.userRepo.Create(user)
	if err != nil {
		return models.User{}, err
	}

	return *createdUser, nil
}

func (s *AuthService) Login(input dto.LoginInput) (AuthTokens, models.User, error) {
	email := normalizeEmail(input.Email)

	user, err := s.userRepo.FindByEmail(email)
	if err != nil {
		return AuthTokens{}, models.User{}, errors.New("invalid email or password")
	}

	if err := utils.ComparePassword(user.Password, input.Password); err != nil {
		return AuthTokens{}, models.User{}, errors.New("invalid email or password")
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return AuthTokens{}, models.User{}, err
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email, user.Role)
	if err != nil {
		return AuthTokens{}, models.User{}, err
	}

	return AuthTokens{AccessToken: accessToken, RefreshToken: refreshToken}, *user, nil
}

func (s *AuthService) Refresh(refreshToken string) (AuthTokens, models.User, error) {
	claims, err := utils.ExtractClaims(refreshToken)
	if err != nil {
		return AuthTokens{}, models.User{}, errors.New("invalid refresh token")
	}

	tokenType, ok := claims["token_type"].(string)
	if !ok || tokenType != utils.RefreshTokenType {
		return AuthTokens{}, models.User{}, errors.New("invalid refresh token")
	}

	userIDFloat, ok := claims["user_id"].(float64)
	if !ok {
		return AuthTokens{}, models.User{}, errors.New("invalid refresh token")
	}

	user, err := s.userRepo.FindByID(int(userIDFloat))
	if err != nil {
		return AuthTokens{}, models.User{}, errors.New("user not found")
	}

	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role)
	if err != nil {
		return AuthTokens{}, models.User{}, err
	}

	newRefreshToken, err := utils.GenerateRefreshToken(user.ID, user.Email, user.Role)
	if err != nil {
		return AuthTokens{}, models.User{}, err
	}

	return AuthTokens{AccessToken: accessToken, RefreshToken: newRefreshToken}, *user, nil
}

func (s *AuthService) GetMe(userID int) (models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return models.User{}, err
	}
	return *user, nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}
