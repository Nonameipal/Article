package http

import (
	"net/http"

	_ "Post/docs"
	"Post/internal/configs"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (h *Handler) InitRoutes() error {
	r := mux.NewRouter()
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	uploadDir := configs.AppSettings.UploadParams.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir(uploadDir))))

	r.HandleFunc("/ping", h.ping).Methods(http.MethodGet)
	api := r.PathPrefix("/api").Subrouter()
	api.Use(h.authMiddleware.RequireAuth)

	api.HandleFunc("/articles", h.GetAllArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}", h.GetArticleByID).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}/comments", h.GetArticleComments).Methods(http.MethodGet)

	api.HandleFunc("/me", h.Me).Methods(http.MethodGet)
	api.HandleFunc("/me/articles/{id}", h.UpdateMyArticle).Methods(http.MethodPut)
	api.HandleFunc("/me/articles/{id}", h.DeleteMyArticle).Methods(http.MethodDelete)
	api.HandleFunc("/me/articles/{id}/files", h.UpdateMyArticleFiles).Methods(http.MethodPut)
	api.HandleFunc("/articles", h.CreateArticle).Methods(http.MethodPost)
	api.HandleFunc("/articles/{id}/comments", h.CreateComment).Methods(http.MethodPost)
	api.HandleFunc("/comments/{id}", h.UpdateComment).Methods(http.MethodPut)
	api.HandleFunc("/comments/{id}", h.DeleteComment).Methods(http.MethodDelete)
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(h.checkAdminAccess)
	admin.HandleFunc("/articles/{id}", h.AdminUpdateArticle).Methods(http.MethodPut)
	admin.HandleFunc("/articles/{id}", h.AdminDeleteArticle).Methods(http.MethodDelete)
	admin.HandleFunc("/comments/{id}", h.AdminDeleteComment).Methods(http.MethodDelete)

	h.router = r
	return nil
}
