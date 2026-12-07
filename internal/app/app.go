package app

import (
	"context"
	"net/http"
	"time"

	"Post/internal/configs"
	deliveryhttp "Post/internal/delivery/http"
	"Post/internal/infrastructure/database"
	"Post/internal/infrastructure/storage"
	"Post/internal/logger"
	"Post/internal/repository"
	"Post/internal/service"
	auth "github.com/Nonameipal/AO"
)

// @title Articles Service API
// @version 1.0
// @description API для сервиса статей и комментариев
// @host
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите "Bearer <accessToken>" (токен из auth-service /auth/login)

func Run() error {
	log := logger.GetLogger()
	if err := configs.Load(); err != nil {
		return err
	}

	ctx := context.Background()
	authMiddleware, err := auth.NewFromEnv(ctx)
	if err != nil {
		return err
	}

	db, err := database.InitConnection(ctx)
	if err != nil {
		return err
	}
	defer database.CloseConnection(db)

	articleRepo := repository.NewArticleRepository(db)
	mediaRepo := repository.NewMediaRepository(db)
	commentRepo := repository.NewCommentRepository(db)
	userRepo := repository.NewUserRepository(db)
	localStorage := storage.NewLocalStorage(configs.AppSettings.UploadParams.UploadDir)


	articleService := service.NewArticleService(articleRepo, mediaRepo)
	commentService := service.NewCommentService(commentRepo, articleRepo)
	adminService := service.NewAdminService(articleRepo, commentRepo, mediaRepo)
	userService := service.NewUserService(userRepo)
	uploadService := service.NewUploadService(localStorage)

	handler := deliveryhttp.NewHandler(authMiddleware, articleService, commentService, adminService, userService, uploadService)
	if err := handler.InitRoutes(); err != nil {
		return err
	}

	server := &http.Server{
		Addr:              ":" + configs.AppSettings.AppParams.PortRun,
		Handler:           deliveryhttp.CorsMiddleware(handler.GetRouter()),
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
