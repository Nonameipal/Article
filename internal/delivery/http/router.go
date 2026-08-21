package http

import (
	"net/http"

	_ "Post/docs"
	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
)

func (h *Handler) InitRoutes() error {
	r := mux.NewRouter()
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	
	r.HandleFunc("/ping", h.ping).Methods(http.MethodGet)

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/articles", h.GetAllArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/search", h.SearchArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}", h.GetArticleByID).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}/comments", h.GetArticleComments).Methods(http.MethodGet)

	protected := api.NewRoute().Subrouter()
	protected.Use(h.checkUserAuthentication)
	protected.HandleFunc("/me", h.Me).Methods(http.MethodGet)
	protected.HandleFunc("/articles", h.CreateArticle).Methods(http.MethodPost)
	protected.HandleFunc("/articles/{id}", h.UpdateArticle).Methods(http.MethodPut)
	protected.HandleFunc("/articles/{id}/files", h.UpdateFiles).Methods(http.MethodPut)
	protected.HandleFunc("/articles/{id}", h.DeleteArticle).Methods(http.MethodDelete)
	protected.HandleFunc("/articles/{id}/comments", h.CreateComment).Methods(http.MethodPost)
	protected.HandleFunc("/comments/{id}", h.UpdateComment).Methods(http.MethodPut)
	protected.HandleFunc("/comments/{id}", h.DeleteComment).Methods(http.MethodDelete)
	protected.HandleFunc("/upload", h.UploadFiles).Methods(http.MethodPost)

	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))
	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(h.checkAdminAccess)
	admin.HandleFunc("/articles/{id}", h.AdminUpdateArticle).Methods(http.MethodPut)
	admin.HandleFunc("/articles/{id}", h.AdminDeleteArticle).Methods(http.MethodDelete)
	admin.HandleFunc("/comments/{id}", h.AdminDeleteComment).Methods(http.MethodDelete)

	h.router = r
	return nil
}
