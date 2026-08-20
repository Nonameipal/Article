package repository

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type authRepository struct {
	db *pgxpool.Pool
}

func NewAuthRepository(db *pgxpool.Pool) *authRepository {
	return &authRepository{db: db}
}

func (r *authRepository) AuthenticateUser(ctx context.Context, login, password string) (*domain.User, error) {
	var user domain.User
	err := r.db.QueryRow(ctx, `
		SELECT id, login, role
		FROM users
		WHERE login = $1
		  AND password = $2`, login, password,
	).Scan(&user.ID, &user.Login, &user.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.ErrIncorrectUsernamePassword
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}
