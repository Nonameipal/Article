package ports

import (
	"context"

	"Post/internal/domain"
)

type ArticleRepository interface {
	Create(ctx context.Context, article *domain.Article) error
	GetByID(ctx context.Context, id int64) (*domain.Article, error)
	GetAll(ctx context.Context, limit, offset int) ([]domain.Article, error)
	Search(ctx context.Context, query string, limit, offset int) ([]domain.Article, error)
	Update(ctx context.Context, article *domain.Article) error
	Delete(ctx context.Context, id int64) error
}

type MediaRepository interface {
	CreateMany(ctx context.Context, media []domain.Media) error
	GetByArticleID(ctx context.Context, articleID int64) ([]domain.Media, error)
	DeleteByArticleID(ctx context.Context, articleID int64) error
}

type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id int64) (*domain.Comment, error)
	GetByArticleID(ctx context.Context, articleID int64) ([]domain.Comment, error)
	Update(ctx context.Context, comment *domain.Comment) error
	Delete(ctx context.Context, id int64) error
}

type AuthRepository interface {
	AuthenticateUser(ctx context.Context, login, password string) (*domain.User, error)
}
