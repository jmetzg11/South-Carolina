package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func newTestApp(t *testing.T) (app *application, logs *bytes.Buffer) {
	t.Helper()

	logs = new(bytes.Buffer)
	app = &application{
		logger: slog.New(slog.NewTextHandler(logs, nil)),
	}

	return app, logs
}

func send(t *testing.T, h http.Handler, method, path string) *httptest.ResponseRecorder {
	t.Helper()

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(method, path, nil)
	h.ServeHTTP(rr, r)

	return rr
}
