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
	api.HandleFunc("/articles/search", h.SearchArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id:[0-9]+}", h.GetArticleByID).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id:[0-9]+}/comments", h.GetArticleComments).Methods(http.MethodGet)

	api.HandleFunc("/me", h.Me).Methods(http.MethodGet)
	api.Handle("/me/articles/{id:[0-9]+}", withUploadDeadline(h.UpdateMyArticle)).Methods(http.MethodPut)
	api.HandleFunc("/me/articles/{id:[0-9]+}", h.DeleteMyArticle).Methods(http.MethodDelete)
	api.Handle("/articles", withUploadDeadline(h.CreateArticle)).Methods(http.MethodPost)
	api.HandleFunc("/articles/{id:[0-9]+}/comments", h.CreateComment).Methods(http.MethodPost)
	api.HandleFunc("/comments/{id:[0-9]+}", h.UpdateComment).Methods(http.MethodPut)
	api.HandleFunc("/comments/{id:[0-9]+}", h.DeleteComment).Methods(http.MethodDelete)
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(h.checkAdminAccess)
	admin.Handle("/articles/{id:[0-9]+}", withUploadDeadline(h.AdminUpdateArticle)).Methods(http.MethodPut)
	admin.HandleFunc("/articles/{id:[0-9]+}", h.AdminDeleteArticle).Methods(http.MethodDelete)
	admin.HandleFunc("/comments/{id:[0-9]+}", h.AdminDeleteComment).Methods(http.MethodDelete)

	h.router = r
	return nil
}
