package database

import (
	"context"
	"fmt"
	"time"

	"Post/internal/configs"
	"Post/internal/domain"
	appLogger "Post/internal/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func InitConnection(ctx context.Context) (*gorm.DB, error) {
	connectionConfigs := configs.AppSettings.PostgresParams
	connStr := fmt.Sprintf(
		"postgresql://%s:%s@%s:%s/%s?sslmode=disable",
		connectionConfigs.User,
		connectionConfigs.Password,
		connectionConfigs.Host,
		connectionConfigs.Port,
		connectionConfigs.Database,
	)

	var db *gorm.DB
	var err error

	for i := 0; i < 15; i++ {
		db, err = gorm.Open(postgres.Open(connStr), &gorm.Config{
			Logger: logger.Default.LogMode(logger.Warn),
		})
		if err == nil {
			sqlDB, errDB := db.DB()
			if errDB == nil {
				err = sqlDB.PingContext(ctx)
				if err == nil {
					break
				}
			} else {
				err = errDB
			}
		}
		appLogger.GetLogger().Warn().Msg("waiting for database to be ready...")
		time.Sleep(2 * time.Second)
	}
	
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	appLogger.GetLogger().Info().Msg("gorm connection established, running AutoMigrate...")
	
	err = db.AutoMigrate(
		&domain.Article{},
		&domain.Comment{},
		&domain.Media{},
	)
	if err != nil {
		appLogger.GetLogger().Error().Err(err).Msg("failed to run AutoMigrate")
		return nil, err
	}

	// Комментарии, удалённые до появления status, помечаются deleted.
	if err := db.Model(&domain.Comment{}).
		Where("deleted_at IS NOT NULL AND status <> ?", domain.CommentStatusDeleted).
		Update("status", domain.CommentStatusDeleted).Error; err != nil {
		return nil, err
	}

	appLogger.GetLogger().Info().Msg("AutoMigrate completed successfully")

	return db, nil
}

func CloseConnection(db *gorm.DB) {
	if db != nil {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}
}
