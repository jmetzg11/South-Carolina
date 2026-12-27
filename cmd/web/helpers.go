package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui/views"
)

func (app *application) serverError(w http.ResponseWriter, r *http.Request, err error) {
	app.logger.Error(err.Error(),
		"method", r.Method,
		"path", r.URL.Path,
	)

	http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
}

func (app *application) notFound(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNotFound)

	err := views.NotFound().Render(r.Context(), w)
	if err != nil {
		app.logger.Error(err.Error(), "method", r.Method, "path", r.URL.Path)
	}
}
