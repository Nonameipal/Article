package ports

import (
	"Post/internal/domain"
	"context"
)

type ArticleService interface {
	CreateArticle(ctx context.Context, author domain.Author, title, description, coverURL, text string, media []domain.Media) (*domain.Article, error)
	GetArticleByID(ctx context.Context, id int64) (*domain.Article, error)
	GetAllArticles(ctx context.Context, limit, offset int) ([]domain.ArticlePreview, error)
	GetArticlesByAuthor(ctx context.Context, employeeID int64) ([]domain.ArticlePreview, error)
	SearchArticles(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, error)
	UpdateArticle(ctx context.Context, author domain.Author, id int64, title, description, coverURL, text string, media []domain.Media) (*domain.Article, error)
	UpdateArticleFiles(ctx context.Context, author domain.Author, id int64, coverURL string, media []domain.Media) (*domain.Article, error)
	DeleteArticle(ctx context.Context, author domain.Author, id int64) error
}

type CommentService interface {
	CreateComment(ctx context.Context, author domain.Author, articleID int64, parentID *int64, text string) (*domain.Comment, error)
	GetArticleComments(ctx context.Context, articleID int64) ([]domain.Comment, error)
	UpdateComment(ctx context.Context, author domain.Author, id int64, text string) (*domain.Comment, error)
	DeleteComment(ctx context.Context, author domain.Author, id int64) error
}

type AdminService interface {
	AdminUpdateArticle(ctx context.Context, admin domain.Author, id int64, title, description, coverURL, text string, media []domain.Media) (*domain.Article, error)
	AdminDeleteArticle(ctx context.Context, admin domain.Author, id int64) error
	AdminDeleteComment(ctx context.Context, admin domain.Author, id int64) error
}

type UserService interface {
	IsAdmin(ctx context.Context, employeeID int64) (bool, error)
}

type UploadService interface {
	UploadFiles(ctx context.Context, files []domain.UploadFile) ([]domain.Media, error)
}
