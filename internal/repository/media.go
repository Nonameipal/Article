package repository

import (
	"context"

	"Post/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type mediaRepository struct {
	db *pgxpool.Pool
}

func NewMediaRepository(db *pgxpool.Pool) *mediaRepository {
	return &mediaRepository{db: db}
}

func (r *mediaRepository) CreateMany(ctx context.Context, media []domain.Media) ([]domain.Media, error) {
	if len(media) == 0 {
		return media, nil
	}

	for i, item := range media {
		err := r.db.QueryRow(ctx, `
			INSERT INTO article_media (article_id, type, url, sort_order)
			VALUES ($1, $2, $3, $4)
			RETURNING id, created_at`, item.ArticleID, item.Type, item.URL, item.SortOrder).
			Scan(&media[i].ID, &media[i].CreatedAt)
		if err != nil {
			return nil, err
		}
	}
	return media, nil
}

func (r *mediaRepository) GetByArticleID(ctx context.Context, articleID int64) ([]domain.Media, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, article_id, type, url, sort_order, created_at
		FROM article_media
		WHERE article_id = $1 AND deleted_at IS NULL
		ORDER BY sort_order, id`, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	result := make([]domain.Media, 0)
	for rows.Next() {
		var item domain.Media
		if err := rows.Scan(&item.ID, &item.ArticleID, &item.Type, &item.URL, &item.SortOrder, &item.CreatedAt); err != nil {
			return nil, err
		}
		result = append(result, item)
	}
	return result, rows.Err()
}

func (r *mediaRepository) DeleteByArticleID(ctx context.Context, articleID int64) error {
	_, err := r.db.Exec(ctx, `UPDATE article_media SET deleted_at = NOW() WHERE article_id = $1 AND deleted_at IS NULL`, articleID)
	return err
}

func (r *mediaRepository) DeleteByTypeAndArticleID(ctx context.Context, articleID int64, mediaType string) error {
	_, err := r.db.Exec(ctx, `UPDATE article_media SET deleted_at = NOW() WHERE article_id = $1 AND type = $2 AND deleted_at IS NULL`, articleID, mediaType)
	return err
}
