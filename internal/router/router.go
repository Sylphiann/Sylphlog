package router

import (
	"github.com/Sylphiann/Sylphlog/internal/handler"
	"github.com/gorilla/mux"
)

func NewRouter() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/", handler.HomeGetHandler).Methods("GET")
	r.HandleFunc("/login", handler.LoginGetHandler).Methods("GET")
	r.HandleFunc("/login", handler.LoginPostHandler).Methods("POST")
	r.HandleFunc("/author", handler.AuthorGetHandler).Methods("GET")
	r.HandleFunc("/author/write", handler.AuthorWriteGetHandler).Methods("GET")
	r.HandleFunc("/author/write", handler.AuthorWritePostHandler).Methods("POST")
	r.HandleFunc("/author/edit", handler.AuthorEditHandler).Methods("PUT").Queries("id", "{id}")
	r.HandleFunc("/author/delete", handler.AuthorDeleteHandler).Methods("DELETE").Queries("id", "{id}")
	r.HandleFunc("/query", handler.QueryGetHandler).Methods("GET").Queries("q", "{q}")
	r.HandleFunc("/article", handler.ArticleGetHandler).Methods("GET").Queries("id", "{id}")

	return r
}
