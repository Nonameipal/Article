package repository

import (
	"context"
	"errors"

	"Post/internal/domain"
	"Post/internal/errs"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type commentRepository struct {
	db *pgxpool.Pool
}

func NewCommentRepository(db *pgxpool.Pool) *commentRepository {
	return &commentRepository{db: db}
}

func (r *commentRepository) Create(ctx context.Context, comment *domain.Comment) error {
	return r.db.QueryRow(ctx, `
		INSERT INTO comments (article_id, created_by, parent_id, text)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at`,
		comment.ArticleID, comment.CreatedBy, comment.ParentID, comment.Text,
	).Scan(&comment.ID, &comment.CreatedAt, &comment.UpdatedAt)
}

func (r *commentRepository) GetByID(ctx context.Context, id int64) (*domain.Comment, error) {
	comment := &domain.Comment{}
	err := r.db.QueryRow(ctx, `
		SELECT id, article_id, created_by, updated_by, parent_id, text, created_at, updated_at
		FROM comments
		WHERE id = $1
		  AND deleted_at IS NULL`, id,
	).Scan(
		&comment.ID,
		&comment.ArticleID,
		&comment.CreatedBy,
		&comment.UpdatedBy,
		&comment.ParentID,
		&comment.Text,
		&comment.CreatedAt,
		&comment.UpdatedAt,
		&comment.LikeCount,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.ErrCommentNotFound
	}
	if err != nil {
		return nil, err
	}
	return comment, nil
}

func (r *commentRepository) GetByArticleID(ctx context.Context, articleID int64) ([]domain.Comment, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, article_id, created_by, updated_by, parent_id, text, created_at, updated_at
		FROM comments
		WHERE article_id = $1
		  AND deleted_at IS NULL
		ORDER BY created_at ASC, id ASC`, articleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	comments := make([]domain.Comment, 0)
	for rows.Next() {
		var comment domain.Comment
		if err := rows.Scan(
			&comment.ID,
			&comment.ArticleID,
			&comment.CreatedBy,
			&comment.UpdatedBy,
			&comment.ParentID,
			&comment.Text,
			&comment.CreatedAt,
			&comment.UpdatedAt,
			&comment.LikeCount,
		); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return comments, nil
}

func (r *commentRepository) Update(ctx context.Context, comment *domain.Comment) error {
	commandTag, err := r.db.Exec(ctx, `
		UPDATE comments
		SET text = $1,
			updated_by = $2,
			updated_at = NOW()
		WHERE id = $3
		  AND deleted_at IS NULL`, comment.Text, comment.UpdatedBy, comment.ID)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return errs.ErrCommentNotFound
	}
	return nil
}

func (r *commentRepository) Delete(ctx context.Context, id int64) error {
	commandTag, err := r.db.Exec(ctx, `
		UPDATE comments
		SET deleted_at = NOW()
		WHERE id = $1
		  AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if commandTag.RowsAffected() == 0 {
		return errs.ErrCommentNotFound
	}
	return nil
}
