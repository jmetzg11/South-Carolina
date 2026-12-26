package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui/views"
)

func (app *application) home(w http.ResponseWriter, r *http.Request) {
	views.Home().Render(r.Context(), w)
}
