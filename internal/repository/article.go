package repository

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type articleRepository struct {
	db *pgxpool.Pool
}

func NewArticleRepository(db *pgxpool.Pool) *articleRepository {
	return &articleRepository{db: db}
}

func (r *articleRepository) Create(ctx context.Context, article *domain.Article) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO articles (created_by, title, description, cover_url, text, status)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at`,
		article.CreatedBy, article.Title, article.Description, article.CoverURL, article.Text, article.Status,
	).Scan(&article.ID, &article.CreatedAt, &article.UpdatedAt)
}

func (r *articleRepository) GetByID(ctx context.Context, id int64) (*domain.Article, error) {
	article := &domain.Article{}
	err := r.db.QueryRow(ctx, `
		SELECT id, created_by, updated_by, title, description, cover_url, text, status, created_at, updated_at
		FROM articles
		WHERE id = $1
		  AND status <> 'deleted'`, id,
	).Scan(
		&article.ID,
		&article.CreatedBy,
		&article.UpdatedBy,
		&article.Title,
		&article.Description,
		&article.CoverURL,
		&article.Text,
		&article.Status,
		&article.CreatedAt,
		&article.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.ErrArticleNotFound
	}
	if err != nil {
		return nil, err
	}
	return article, nil
}

func (r *articleRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.ArticlePreview, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, created_by, updated_by, title, description, cover_url, status, created_at
		FROM articles
		WHERE status <> 'deleted'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]domain.ArticlePreview, 0)
	for rows.Next() {
		var article domain.ArticlePreview
		if err := rows.Scan(
			&article.ID,
			&article.CreatedBy,
			&article.UpdatedBy,
			&article.Title,
			&article.Description,
			&article.CoverURL,
			&article.Status,
			&article.CreatedAt,
		); err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) GetByAuthor(ctx context.Context, login string) ([]domain.ArticlePreview, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, created_by, updated_by, title, description, cover_url, status, created_at
		FROM articles
		WHERE created_by = $1 AND status <> 'deleted'
		ORDER BY created_at DESC`, login)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]domain.ArticlePreview, 0)
	for rows.Next() {
		var article domain.ArticlePreview
		if err := rows.Scan(
			&article.ID,
			&article.CreatedBy,
			&article.UpdatedBy,
			&article.Title,
			&article.Description,
			&article.CoverURL,
			&article.Status,
			&article.CreatedAt,
		); err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Search(ctx context.Context, query string, limit, offset int) ([]domain.ArticlePreview, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, created_by, updated_by, title, description, cover_url, status, created_at
		FROM articles
		WHERE (title ILIKE $1 OR description ILIKE $1)
		  AND status <> 'deleted'
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`, "%"+query+"%", limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]domain.ArticlePreview, 0)
	for rows.Next() {
		var article domain.ArticlePreview
		if err := rows.Scan(
			&article.ID,
			&article.CreatedBy,
			&article.UpdatedBy,
			&article.Title,
			&article.Description,
			&article.CoverURL,
			&article.Status,
			&article.CreatedAt,
		); err != nil {
			return nil, err
		}
		articles = append(articles, article)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Update(ctx context.Context, article *domain.Article) error {
	result, err := r.db.Exec(ctx, `
		UPDATE articles
		SET updated_by = $1, title = $2, description = $3, cover_url = $4, text = $5, status = $6, updated_at = NOW()
		WHERE id = $7`,
		article.UpdatedBy, article.Title, article.Description, article.CoverURL, article.Text, article.Status, article.ID,
	)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errs.ErrArticleNotFound
	}
	return nil
}

func (r *articleRepository) Delete(ctx context.Context, id int64) error {
	commandTag, err := r.db.Exec(ctx, `
		UPDATE articles
		SET status = $1,
			updated_at = NOW()
		WHERE id = $2
		  AND status <> $1`, domain.ArticleStatusDeleted, id)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return errs.ErrArticleNotFound
	}
	return nil
}
func (r *articleRepository) LikeArticle(ctx context.Context, articleID int64, login string) error {

	var exists bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM article_likes WHERE article_id = $1 AND created_by = $2)", articleID, login).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {

		_, err = r.db.Exec(ctx, "DELETE FROM article_likes WHERE article_id = $1 AND created_by = $2", articleID, login)
		return err
	} else {

		_, err = r.db.Exec(ctx, "INSERT INTO article_likes (article_id, created_by) VALUES ($1, $2)", articleID, login)
		return err
	}

}
