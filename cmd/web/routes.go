package main

import "net/http"

func routes() *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", home)
	mux.HandleFunc("GET /geography", geography)
	mux.HandleFunc("GET /representation", representation)

	return mux
}
