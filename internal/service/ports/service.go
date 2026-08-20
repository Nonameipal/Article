package ports

import (
	"Post/internal/domain"
	"context"
)

type ArticleService interface {
	CreateArticle(ctx context.Context, login, title, description, text string, media []domain.Media) (*domain.Article, error)
	GetArticleByID(ctx context.Context, id int64) (*domain.Article, error)
	GetAllArticles(ctx context.Context, limit, offset int) ([]domain.Article, error)
	SearchArticles(ctx context.Context, query string, limit, offset int) ([]domain.Article, error)
	UpdateArticle(ctx context.Context, login string, id int64, title, description, text string, media []domain.Media) (*domain.Article, error)
	DeleteArticle(ctx context.Context, login string, id int64) error
}

type CommentService interface {
	CreateComment(ctx context.Context, login string, articleID int64, parentID *int64, text string) (*domain.Comment, error)
	GetArticleComments(ctx context.Context, articleID int64) ([]domain.Comment, error)
	UpdateComment(ctx context.Context, login string, id int64, text string) (*domain.Comment, error)
	DeleteComment(ctx context.Context, login string, id int64) error
}

type AdminService interface {
	AdminUpdateArticle(ctx context.Context, adminLogin string, id int64, title, description, text string, media []domain.Media) (*domain.Article, error)
	AdminDeleteArticle(ctx context.Context, adminLogin string, id int64) error
	AdminDeleteComment(ctx context.Context, adminLogin string, id int64) error
}

type UserService interface {
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
}
