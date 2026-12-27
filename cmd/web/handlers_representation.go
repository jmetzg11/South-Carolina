package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui/views"
)

func (app *application) representation(w http.ResponseWriter, r *http.Request) {
	err := views.Representation().Render(r.Context(), w)
	if err != nil {
		app.serverError(w, r, err)
	}
}
