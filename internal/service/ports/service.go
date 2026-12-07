package ports

import (
	"Post/internal/domain"
	"context"
)

type ArticleService interface {
	CreateArticle(ctx context.Context, author domain.Author, input domain.ArticleInput) (*domain.Article, error)
	GetArticleByID(ctx context.Context, id int64) (*domain.Article, error)
	ListArticles(ctx context.Context, query string, page, pageSize int) ([]domain.ArticlePreview, int64, error)
	GetArticlesByAuthor(ctx context.Context, employeeID int64) ([]domain.ArticlePreview, error)
	UpdateArticle(ctx context.Context, editor domain.Author, id int64, changes domain.ArticleChanges, asAdmin bool) (*domain.Article, error)
	CheckEditable(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error
	DeleteArticle(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error
}

type CommentService interface {
	CreateComment(ctx context.Context, author domain.Author, articleID int64, parentID *int64, text string) (*domain.Comment, error)
	GetArticleComments(ctx context.Context, articleID int64) ([]domain.Comment, error)
	UpdateComment(ctx context.Context, author domain.Author, id int64, text string) (*domain.Comment, error)
	DeleteComment(ctx context.Context, editor domain.Author, id int64, asAdmin bool) error
}

type UploadService interface {
	UploadFiles(ctx context.Context, files []domain.UploadFile) ([]domain.Media, error)
}
