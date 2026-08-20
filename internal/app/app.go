package app

import (
	"context"
	"net/http"
	"time"

	"Post/internal/configs"
	deliveryhttp "Post/internal/delivery/http"
	"Post/internal/infrastructure/database"
	"Post/internal/logger"
	"Post/internal/repository"
	"Post/internal/service"
)

func Run() error {
	log := logger.GetLogger()
	if err := configs.Load(); err != nil {
		return err
	}

	ctx := context.Background()
	db, err := database.InitConnection(ctx)
	if err != nil {
		return err
	}
	defer database.CloseConnection(db)

	if err := database.RunMigrations(ctx, db, "migrations"); err != nil {
		return err
	}

	articleRepo := repository.NewArticleRepository(db)
	mediaRepo := repository.NewMediaRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	authRepo := repository.NewAuthRepository(db)

	articleService := service.NewArticleService(articleRepo, mediaRepo)
	commentService := service.NewCommentService(commentRepo, articleRepo)
	authService := service.NewAuthService(authRepo)

	handler := deliveryhttp.NewHandler(articleService, commentService, authService)
	if err := handler.InitRoutes(); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + configs.AppSettings.AppParams.PortRun,
		Handler:           handler.GetRouter(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Info().Str("address", server.Addr).Msg("server listening")
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
