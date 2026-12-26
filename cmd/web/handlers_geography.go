package main

import (
	"net/http"

	"github.com/jmetzg11/south-carolina/ui/views"
)

func (app *application) geography(w http.ResponseWriter, r *http.Request) {
	views.Geography().Render(r.Context(), w)
}
