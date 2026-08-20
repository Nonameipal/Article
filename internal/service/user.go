package service

import (
	"context"

	"Post/internal/domain"
	"Post/internal/service/ports"
)

type userService struct {
	repo ports.UserRepository
}

func NewUserService(repo ports.UserRepository) ports.UserService {
	return &userService{repo: repo}
}

func (s *userService) GetByLogin(ctx context.Context, login string) (*domain.User, error) {
	return s.repo.GetByLogin(ctx, login)
}
