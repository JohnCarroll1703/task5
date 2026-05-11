package service

import (
	"context"
	"errors"
	"fmt"
	"task5/internal/auth"
	"task5/internal/repository"
)

type AuthService struct {
	repos      *repository.Repositories
	jwtService *auth.JWTService
}

func NewAuthService(repo *repository.Repositories, jwt *auth.JWTService) *AuthService {
	return &AuthService{
		repos:      repo,
		jwtService: jwt,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (string, error) {
	user, err := s.repos.UserRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	if !auth.CheckPassword(password, user.PasswordHash) {
		return "", errors.New("invalid email or password")
	}

	token, err := s.jwtService.GenerateToken(int64(user.ID), user.Email, user.Role)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return token, nil
}
