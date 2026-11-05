package repository

import (
	"context"

	"Post/internal/service/ports"

	"github.com/jackc/pgx/v5/pgxpool"
)

type likeRepository struct {
	db *pgxpool.Pool
}

func NewLikeRepository(db *pgxpool.Pool) ports.LikeRepository {
	return &likeRepository{db: db}
}

func (r *likeRepository) TurnCommentLike(ctx context.Context, commentID int64, login string) (bool, error) {

	var exists bool
	err := r.db.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM comment_likes WHERE comment_id = $1 AND created_by = $2)", commentID, login).Scan(&exists)
	if err != nil {
		return false, err
	}

	if exists {

		_, err = r.db.Exec(ctx, "DELETE FROM comment_likes WHERE comment_id = $1 AND created_by = $2", commentID, login)
		return false, err
	} else {

		_, err = r.db.Exec(ctx, "INSERT INTO comment_likes (comment_id, created_by) VALUES ($1, $2)", commentID, login)
		return true, err
	}
}
