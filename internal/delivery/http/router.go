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
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	r.HandleFunc("/ping", h.ping).Methods(http.MethodGet)

	api := r.PathPrefix("/api").Subrouter()

	api.HandleFunc("/articles", h.GetAllArticles).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}", h.GetArticleByID).Methods(http.MethodGet)
	api.HandleFunc("/articles/{id}/comments", h.GetArticleComments).Methods(http.MethodGet)

	protected := api.NewRoute().Subrouter()
	protected.Use(h.checkUserAuthentication)
	protected.HandleFunc("/me", h.Me).Methods(http.MethodGet)
	protected.HandleFunc("/me/articles/{id}", h.UpdateMyArticle).Methods(http.MethodPut)
	protected.HandleFunc("/me/articles/{id}", h.DeleteMyArticle).Methods(http.MethodDelete)
	protected.HandleFunc("/me/articles/{id}/files", h.UpdateMyArticleFiles).Methods(http.MethodPut)
	protected.HandleFunc("/articles", h.CreateArticle).Methods(http.MethodPost)
	protected.HandleFunc("/articles/{id}/comments", h.CreateComment).Methods(http.MethodPost)
	protected.HandleFunc("/articles/{id}/like", h.TurnArticleLike).Methods(http.MethodPost)

	protected.HandleFunc("/comments/{id}", h.UpdateComment).Methods(http.MethodPut)
	protected.HandleFunc("/comments/{id}", h.DeleteComment).Methods(http.MethodDelete)
	protected.HandleFunc("/comments/{id}/like", h.TurnCommentLike).Methods(http.MethodPost)

	admin := api.PathPrefix("/admin").Subrouter()
	admin.Use(h.checkAdminAccess)
	admin.HandleFunc("/articles/{id}", h.AdminUpdateArticle).Methods(http.MethodPut)
	admin.HandleFunc("/articles/{id}", h.AdminDeleteArticle).Methods(http.MethodDelete)
	admin.HandleFunc("/comments/{id}", h.AdminDeleteComment).Methods(http.MethodDelete)

	h.router = r
	return nil
}
