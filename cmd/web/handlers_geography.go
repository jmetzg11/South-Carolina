package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui/views"
)

func (app *application) geography(w http.ResponseWriter, r *http.Request) {
	err := views.Geography().Render(r.Context(), w)
	if err != nil {
		app.serverError(w, r, err)
	}
}
