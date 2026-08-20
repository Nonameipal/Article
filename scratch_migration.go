package main

import (
	"context"
	"fmt"
	"log"

	"Post/internal/configs"
	"Post/internal/infrastructure/database"
)

func main() {
	if err := configs.Load(); err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	db, err := database.InitConnection(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer database.CloseConnection(db)

	_, err = db.Exec(ctx, `ALTER TABLE article_media ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Added deleted_at column successfully!")
}
