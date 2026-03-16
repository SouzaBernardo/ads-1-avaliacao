package main

import (
	"fmt"
	"net/http"
	"time"

	"context"

	"github.com/SouzaBernardo/ads-1-avaliacao/data"
	"github.com/SouzaBernardo/ads-1-avaliacao/search"
	"github.com/SouzaBernardo/ads-1-avaliacao/search/binary_search"
	"github.com/SouzaBernardo/ads-1-avaliacao/search/linear_search"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("GET /search/linear/{data}/{id}", agregateHandlers(linear_search.NewLinearSearch()))
	mux.HandleFunc("GET /search/binary/{data}/{id}", agregateHandlers(binary_search.NewBinarySearch()))

	http.ListenAndServe(":8080", mux)
}

func agregateHandlers(search search.Search) http.HandlerFunc {
	return timeMiddleware(prepareSearch(doSearch(search)))
}

func doSearch(search search.Search) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		users := r.Context().Value("users").([]data.User)
		id := r.Context().Value("id").(string)
		result := search.Search(users, id)
		if result == nil {
			http.Error(w, "Usuário não encontrado", http.StatusNotFound)
			return
		}
		fmt.Fprintf(w, "Encontrado usuário: %s\n com ID: %s", result.Nome, id)
	}
}

func prepareSearch(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		dataPath := r.PathValue("data")
		id := r.PathValue("id")
		fullPath := "./data/" + dataPath + ".csv"
		users := data.LoadData(fullPath)

		ctx := context.WithValue(r.Context(), "users", users)
		ctx = context.WithValue(ctx, "id", id)

		next(w, r.WithContext(ctx))
	}
}

func timeMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next(w, r)
		duration := time.Since(start)
		fmt.Printf("Tempo de busca  %s\n", duration)
	}
}
