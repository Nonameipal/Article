package database

import (
	"context"
	"fmt"
	"os"

	"Post/internal/configs"
	appLogger "Post/internal/logger"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitConnection(ctx context.Context) (*pgxpool.Pool, error) {
	connectionConfigs := configs.AppSettings.PostgresParams
	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		connectionConfigs.User,
		connectionConfigs.Password,
		connectionConfigs.Host,
		connectionConfigs.Port,
		connectionConfigs.Database,
	)

	pool, err := pgxpool.New(ctx, connStr)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	appLogger.GetLogger().Info().Msg("postgres connection established")

	migrationFiles := []string{
		"migrations/0001_create_users_table.up.sql",
		"migrations/0002_create_articles_table.up.sql",
		"migrations/0003_create_comments_table.up.sql",
		"migrations/0004_create_article_media_table.up.sql",
		"migrations/0005_create_comment_likes.up.sql",
	}
	for _, file := range migrationFiles {
		content, err := os.ReadFile(file)
		if err == nil {
			_, err = pool.Exec(ctx, string(content))
			if err != nil {
				appLogger.GetLogger().Error().Err(err).Msgf("failed to execute migration %s", file)
			}
		}
	}

	return pool, nil
}

func CloseConnection(db *pgxpool.Pool) {
	if db != nil {
		db.Close()
	}
}
