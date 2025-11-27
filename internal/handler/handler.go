package handler

import "net/http"

func HomeGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Homepage (GET)!"))
}

func LoginGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Login page! (GET)"))
}

func LoginPostHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Login page! (POST)"))
}

func AuthorGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Author Page! (GET)"))
}

func AuthorWriteGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Author Write Page! (GET)"))
}

func AuthorWritePostHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Author Write Page! (POST)"))
}

func AuthorEditHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Author Edit Page! (PUT)"))
}

func AuthorDeleteHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Author Delete Page! (DELETE)"))
}

func QueryGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Query Results Page! (GET)"))
}

func ArticleGetHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Welcome! To... Article Details Page! (GET)"))
}
