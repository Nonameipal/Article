package http

import (
	"net/http"

	"github.com/gorilla/mux"
)

func (h *Handler) InitRoutes() error {
	r := mux.NewRouter()
	r.HandleFunc("/ping", h.ping).Methods(http.MethodGet)

	auth := r.PathPrefix("/auth").Subrouter()
	auth.HandleFunc("/sign-in", h.SignIn).Methods(http.MethodPost)

	api := r.PathPrefix("/api").Subrouter()
	api.HandleFunc("/articles", h.GetAllArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/search", h.SearchArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}", h.GetArticleByID).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}/comments", h.GetArticleComments).Methods(http.MethodGet)

	protected := api.NewRoute().Subrouter()
	protected.Use(h.checkUserAuthentication)
	protected.HandleFunc("/articles", h.CreateArticle).Methods(http.MethodPost)
	protected.HandleFunc("/articles/{id}", h.UpdateArticle).Methods(http.MethodPut)
	protected.HandleFunc("/articles/{id}", h.DeleteArticle).Methods(http.MethodDelete)
	protected.HandleFunc("/articles/{id}", h.CreateComment).Methods(http.MethodPost)
	protected.HandleFunc("/comments/{id}", h.UpdateComment).Methods(http.MethodPut)
	protected.HandleFunc("/comments/{id}", h.DeleteComment).Methods(http.MethodDelete)

	h.router = r
	return nil
}
