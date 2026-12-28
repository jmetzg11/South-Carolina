package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServerError(t *testing.T) {
	app, logs := newTestApp(t)

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/some/page", nil)

	app.serverError(rr, r, errors.New("database is on fire"))

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d; want %d", rr.Code, http.StatusInternalServerError)
	}

	// The visitor sees a generic message, never the real error
	body := rr.Body.String()
	if strings.Contains(body, "database is on fire") {
		t.Error("the real error leaked into the response")
	}
	if !strings.Contains(body, "Internal Server Error") {
		t.Errorf("got body %q; want the generic message", body)
	}

	// The real error goes to the log, with the page it happened on
	for _, want := range []string{"level=ERROR", "database is on fire", "path=/some/page"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log does not contain %q\nlog: %s", want, logs.String())
		}
	}
}

func TestNotFound(t *testing.T) {
	app, logs := newTestApp(t)

	rr := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/geography/narnia", nil)

	app.notFound(rr, r)

	if rr.Code != http.StatusNotFound {
		t.Errorf("got status %d; want %d", rr.Code, http.StatusNotFound)
	}

	body := rr.Body.String()
	for _, want := range []string{"Page not found", `href="/"`} {
		if !strings.Contains(body, want) {
			t.Errorf("body does not contain %q", want)
		}
	}

	if logs.Len() != 0 {
		t.Errorf("a normal 404 should not log anything; got %s", logs.String())
	}
}
