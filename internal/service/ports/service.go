package ports

import (
	"Post/internal/domain"
	"context"
)

type ArticleService interface {
	CreateArticle(ctx context.Context, authorID int64, title, description, text string, media []domain.Media) (*domain.Article, error)
	GetArticleByID(ctx context.Context, id int64) (*domain.Article, error)
	GetAllArticles(ctx context.Context, limit, offset int) ([]domain.Article, error)
	SearchArticles(ctx context.Context, query string, limit, offset int) ([]domain.Article, error)
	UpdateArticle(ctx context.Context, userID, id int64, title, description, text string, media []domain.Media) (*domain.Article, error)
	DeleteArticle(ctx context.Context, userID, id int64) error
}

type CommentService interface {
	CreateComment(ctx context.Context, userID, articleID int64, parentID *int64, text string) (*domain.Comment, error)
	GetArticleComments(ctx context.Context, articleID int64) ([]domain.Comment, error)
	UpdateComment(ctx context.Context, userID, id int64, text string) (*domain.Comment, error)
	DeleteComment(ctx context.Context, userID, id int64) error
}

type AuthService interface {
	SignIn(ctx context.Context, login, password string) (*domain.User, error)
}
