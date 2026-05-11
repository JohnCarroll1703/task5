package service

import (
	"context"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"task5/internal/config"
	"task5/internal/model"
	"task5/internal/repository"
	"task5/internal/schema"
)

type UserService struct {
	repo *repository.Repositories
	cfg  *config.Config
}

func NewUserService(repo *repository.Repositories, cfg *config.Config) *UserService {
	return &UserService{
		repo: repo,
		cfg:  cfg,
	}
}

func (s *UserService) CreateUser(ctx context.Context, user schema.CreateUserRequest) error {
	hashedPassword, err := hashPassword(user.Password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	req := model.User{
		Name:         user.Name,
		Email:        user.Email,
		Role:         user.Role,
		PasswordHash: hashedPassword,
	}

	return s.repo.UserRepo.CreateUser(ctx, &req)
}

func (s *UserService) GetByID(ctx context.Context, id uint) (*model.User, error) {
	return s.repo.UserRepo.GetByID(ctx, id)
}

func (s *UserService) GetAllUsers(ctx context.Context) ([]schema.UserResponse, error) {
	var users []schema.UserResponse
	resp, err := s.repo.UserRepo.GetAllUsers(ctx)
	if err != nil {
		return []schema.UserResponse{}, fmt.Errorf("get all users: %w", err)
	}

	for _, user := range resp {
		users = append(users, schema.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		})
	}

	return users, nil
}

func (s *UserService) UpdateUser(ctx context.Context, id uint, req schema.UpdateUserRequest) (schema.UpdateUserResponse, error) {
	user, err := s.repo.UserRepo.GetByID(ctx, id)
	if err != nil {
		return schema.UpdateUserResponse{}, err
	}

	user.Name = req.Name
	if req.Email != "" {
		user.Email = req.Email
	}

	if err := s.repo.UserRepo.UpdateUser(ctx, user); err != nil {
		return schema.UpdateUserResponse{}, err
	}

	return schema.UpdateUserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}, nil
}

func (s *UserService) DeleteUser(ctx context.Context, id uint) error {
	return s.repo.UserRepo.DeleteUser(ctx, id)
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
