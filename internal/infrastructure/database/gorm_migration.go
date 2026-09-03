package database

import (
	"Post/internal/domain"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitGormDB(dsn string) (*gorm.DB, error){
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil{
		return nil, err
	}

	err = db.AutoMigrate(
		&domain.Article{},
		&domain.User{},
		&domain.Comment{},
		&domain.Media{},
	)
	if err != nil {
		return nil, err
	}

	return db, nil
}