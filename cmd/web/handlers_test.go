package main

import (
	"net/http"
	"strings"
	"testing"
)

func TestRoutes(t *testing.T) {
	app, _ := newTestApp(t)

	tests := []struct {
		name     string
		method   string
		path     string
		want     int
		wantBody string
	}{
		{"home", http.MethodGet, "/", http.StatusOK, `href="/geography"`},
		{"post on home", http.MethodPost, "/", http.StatusNotFound, "Page not found"},
		{"geography", http.MethodGet, "/geography", http.StatusOK, "<h1>Geography</h1>"},
		{"representation", http.MethodGet, "/representation", http.StatusOK, "<h1>Representation</h1>"},
		{"stylesheet", http.MethodGet, "/static/css/main.css", http.StatusOK, "--color-bg"},
		{"missing page", http.MethodGet, "/nope", http.StatusNotFound, "Page not found"},
		{"missing static file", http.MethodGet, "/static/nope.css", http.StatusNotFound, "404 page not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rr := send(t, app.routes(), tt.method, tt.path)

			if rr.Code != tt.want {
				t.Errorf("got status %d; want %d", rr.Code, tt.want)
			}

			if !strings.Contains(rr.Body.String(), tt.wantBody) {
				t.Errorf("body does not contain %q", tt.wantBody)
			}
		})
	}
}

// Every page uses the layout, so each one links the stylesheet and sets a title.
func TestPagesUseLayout(t *testing.T) {
	app, _ := newTestApp(t)

	pages := map[string]string{
		"/":               "<title>Home",
		"/geography":      "<title>Geography",
		"/representation": "<title>Representation",
		"/nope":           "<title>Not found",
	}

	for path, wantTitle := range pages {
		body := send(t, app.routes(), http.MethodGet, path).Body.String()

		if !strings.Contains(body, wantTitle) {
			t.Errorf("%s: body does not contain %q", path, wantTitle)
		}

		if !strings.Contains(body, `href="/static/css/main.css"`) {
			t.Errorf("%s: page does not link the stylesheet", path)
		}
	}
}

func TestStylesheetContentType(t *testing.T) {
	app, _ := newTestApp(t)

	rr := send(t, app.routes(), http.MethodGet, "/static/css/main.css")

	got := rr.Header().Get("Content-Type")
	if !strings.HasPrefix(got, "text/css") {
		t.Errorf("got Content-Type %q; want text/css", got)
	}
}
