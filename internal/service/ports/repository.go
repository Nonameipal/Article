package ports

import (
	"context"

	"Post/internal/domain"
)

type ArticleRepository interface {
	Create(ctx context.Context, article *domain.Article) error
	GetByID(ctx context.Context, id int64) (*domain.Article, error)
	GetAll(ctx context.Context, limit, offset int) ([]domain.ArticlePreview, error)
	GetByAuthor(ctx context.Context, login string) ([]domain.ArticlePreview, error)
	Search(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, error)
	Update(ctx context.Context, article *domain.Article) error
	Delete(ctx context.Context, id int64) error
	LikeArticle(ctx context.Context, articleID int64, login string) error
}

type MediaRepository interface {
	CreateMany(ctx context.Context, media []domain.Media) ([]domain.Media, error)
	GetByArticleID(ctx context.Context, articleID int64) ([]domain.Media, error)
	DeleteByArticleID(ctx context.Context, articleID int64) error
	DeleteByTypeAndArticleID(ctx context.Context, articleID int64, mediaType string) error
}

type CommentRepository interface {
	Create(ctx context.Context, comment *domain.Comment) error
	GetByID(ctx context.Context, id int64) (*domain.Comment, error)
	GetByArticleID(ctx context.Context, articleID int64) ([]domain.Comment, error)
	Update(ctx context.Context, comment *domain.Comment) error
	Delete(ctx context.Context, id int64) error
}
type LikeRepository interface {
	TurnCommentLike(ctx context.Context, commentID int64, login string) (bool, error)
}

type UserRepository interface {
	GetByLogin(ctx context.Context, login string) (*domain.User, error)
}

type FileStorage interface {
	Save(ctx context.Context, file domain.UploadFile, generatedName string) (string, error)
}
