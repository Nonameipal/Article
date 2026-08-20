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
		INSERT INTO articles (author_id, title, description, text, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at`,
		article.AuthorID, article.Title, article.Description, article.Text, article.Status,
	).Scan(&article.ID, &article.CreatedAt, &article.UpdatedAt)
}

func (r *articleRepository) GetByID(ctx context.Context, id int64) (*domain.Article, error) {
	article := &domain.Article{}
	err := r.db.QueryRow(ctx, `
		SELECT a.id, a.author_id, u.login, a.title, a.description, a.text, a.status, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		WHERE a.id = $1
		  AND a.status <> 'deleted'`, id,
	).Scan(
		&article.ID,
		&article.AuthorID,
		&article.CreatedBy.Login,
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
	article.CreatedBy.ID = article.AuthorID
	return article, nil
}

func (r *articleRepository) GetAll(ctx context.Context, limit, offset int) ([]domain.Article, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.author_id, u.login, a.title, a.description, a.text, a.status, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		WHERE a.status <> 'deleted'
		ORDER BY a.created_at DESC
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
			&article.AuthorID,
			&article.CreatedBy.Login,
			&article.Title,
			&article.Description,
			&article.Text,
			&article.Status,
			&article.CreatedAt,
			&article.UpdatedAt,
		); err != nil {
			return nil, err
		}
		article.CreatedBy.ID = article.AuthorID
		articles = append(articles, article)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return articles, nil
}

func (r *articleRepository) Search(ctx context.Context, query string, limit, offset int) ([]domain.Article, error) {
	rows, err := r.db.Query(ctx, `
		SELECT a.id, a.author_id, u.login, a.title, a.description, a.text, a.status, a.created_at, a.updated_at
		FROM articles a
		JOIN users u ON u.id = a.author_id
		WHERE a.status <> 'deleted'
		  AND (
			a.title ILIKE '%' || $1 || '%'
			OR a.description ILIKE '%' || $1 || '%'
			OR a.text ILIKE '%' || $1 || '%'
		  )
		ORDER BY a.created_at DESC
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
			&article.AuthorID,
			&article.CreatedBy.Login,
			&article.Title,
			&article.Description,
			&article.Text,
			&article.Status,
			&article.CreatedAt,
			&article.UpdatedAt,
		); err != nil {
			return nil, err
		}
		article.CreatedBy.ID = article.AuthorID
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
			updated_at = NOW()
		WHERE id = $5`,
		article.Title, article.Description, article.Text, article.Status, article.ID)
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
