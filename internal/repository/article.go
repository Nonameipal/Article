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
		INSERT INTO articles (created_by, title, description, text, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`,
		article.CreatedBy, article.Title, article.Description, article.Text, article.Status,
	).Scan(&article.ID, &article.CreatedAt, &article.UpdatedAt)
}

func (r *articleRepository) GetByID(ctx context.Context, id int64) (*domain.Article, error) {
	article := &domain.Article{}
	err := r.db.QueryRow(ctx, `
		SELECT id, created_by, updated_by, title, description, text, status, created_at, updated_at
		FROM articles
		WHERE id = $1
		  AND status <> 'deleted'`, id,
	).Scan(
		&article.ID,
		&article.CreatedBy,
		&article.UpdatedBy,
		&article.Title,
		&article.Description,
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

func (r *articleRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.Article, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, created_by, updated_by, title, description, text, status, created_at, updated_at
		FROM articles
		WHERE status <> 'deleted'
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]domain.Article, 0)
	for rows.Next() {
		var article domain.Article
		if err := rows.Scan(
			&article.ID,
			&article.CreatedBy,
			&article.UpdatedBy,
			&article.Title,
			&article.Description,
			&article.Text,
			&article.Status,
			&article.CreatedAt,
			&article.UpdatedAt,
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

func (r *articleRepository) Search(ctx context.Context, query string, limit, offset int) ([]domain.Article, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, created_by, updated_by, title, description, text, status, created_at, updated_at
		FROM articles
		WHERE status <> 'deleted'
		  AND (
			title ILIKE '%' || $1 || '%'
			OR description ILIKE '%' || $1 || '%'
			OR text ILIKE '%' || $1 || '%'
		  )
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	articles := make([]domain.Article, 0)
	for rows.Next() {
		var article domain.Article
		if err := rows.Scan(
			&article.ID,
			&article.CreatedBy,
			&article.UpdatedBy,
			&article.Title,
			&article.Description,
			&article.Text,
			&article.Status,
			&article.CreatedAt,
			&article.UpdatedAt,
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
	commandTag, err := r.db.Exec(ctx, `
		UPDATE articles
		SET title = $1,
			description = $2,
			text = $3,
			status = $4,
			updated_by = $5,
			updated_at = NOW()
		WHERE id = $6`,
		article.Title, article.Description, article.Text, article.Status, article.UpdatedBy, article.ID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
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
