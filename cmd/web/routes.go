package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(ui.Files))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /geography", app.geography)
	mux.HandleFunc("GET /representation", app.representation)

	mux.HandleFunc("/", app.notFound)

	return app.logRequest(app.recoverPanic(commonHeaders(mux)))
}
