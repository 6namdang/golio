package main

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/6namdang/golio/internal/repository"
	"github.com/6namdang/golio/internal/service"

	_ "github.com/mattn/go-sqlite3"
)

func handleRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello, world")
}

func main() {
	repo, err := repository.NewSQLiteBlogRepo("db.sqlite")
	if err != nil {
		panic(err)
	}
	blogService := service.NewBlogService(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/blogs", func(w http.ResponseWriter, r *http.Request) { handleGetAllBlogs(blogService, w, r) })
	fmt.Println("server is running on 8080")
	http.ListenAndServe(":8080", mux)
}

func handleGetAllBlogs(blogService *service.BlogService, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	blogs, err := blogService.GetAllBlogs(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonData, err := json.Marshal(blogs)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(jsonData)
}
