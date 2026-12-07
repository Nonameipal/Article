package service

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"
	"Post/internal/service/ports"
)

type userService struct {
	repo ports.UserRepository
}

func NewUserService(repo ports.UserRepository) ports.UserService {
	return &userService{repo: repo}
}

func (s *userService) IsAdmin(ctx context.Context, employeeID int64) (bool, error) {
	user, err := s.repo.GetByEmployeeID(ctx, employeeID)
	if errors.Is(err, errs.ErrUserNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return user.Role == domain.UserRoleAdmin, nil
}
