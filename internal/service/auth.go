package service

import (
	"context"

	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"
)

type authService struct {
	repo ports.AuthRepository
}

func NewAuthService(repo ports.AuthRepository) ports.AuthService {
	return &authService{repo: repo}
}

func (s *authService) CheckUser(ctx context.Context, id int64) (*domain.User, error) {
	if id <= 0 {
		return nil, errs.ErrUserNotAuthenticated
	}
	return s.repo.GetUserByID(ctx, id)
}
