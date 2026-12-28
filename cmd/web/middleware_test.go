package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestCommonHeaders(t *testing.T) {
	app, _ := newTestApp(t)

	want := map[string]string{
		"Content-Security-Policy": csp,
		"Referrer-Policy":         "origin-when-cross-origin",
		"X-Content-Type-Options":  "nosniff",
		"X-Frame-Options":         "deny",
	}

	for _, path := range []string{"/", "/static/css/main.css", "/nope"} {
		rr := send(t, app.routes(), http.MethodGet, path)

		for name, value := range want {
			got := rr.Header().Get(name)
			if got != value {
				t.Errorf("%s %s: got %q; want %q", path, name, got, value)
			}
		}
	}
}

func TestLogRequest(t *testing.T) {
	tests := []struct {
		name     string
		handler  http.HandlerFunc
		wantCode int
	}{
		{
			name:     "no WriteHeader means 200",
			handler:  func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("hi")) },
			wantCode: http.StatusOK,
		},
		{
			name:     "records the status the handler sets",
			handler:  func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) },
			wantCode: http.StatusTeapot,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, logs := newTestApp(t)

			rr := send(t, app.logRequest(tt.handler), http.MethodPost, "/somewhere")

			// The browser still gets the handler's status
			if rr.Code != tt.wantCode {
				t.Errorf("got status %d; want %d", rr.Code, tt.wantCode)
			}

			// and the log line records it
			wantStatus := fmt.Sprintf("status=%d", tt.wantCode)
			log := logs.String()
			for _, want := range []string{"msg=request", "method=POST", "path=/somewhere", wantStatus, "duration="} {
				if !strings.Contains(log, want) {
					t.Errorf("log does not contain %q\nlog: %s", want, log)
				}
			}
		})
	}
}

func TestRecoverPanic(t *testing.T) {
	app, logs := newTestApp(t)

	panics := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	rr := send(t, app.recoverPanic(panics), http.MethodGet, "/")

	if rr.Code != http.StatusInternalServerError {
		t.Errorf("got status %d; want %d", rr.Code, http.StatusInternalServerError)
	}

	if got := rr.Header().Get("Connection"); got != "close" {
		t.Errorf("got Connection %q; want \"close\"", got)
	}

	if !strings.Contains(logs.String(), "panic: boom") {
		t.Errorf("log does not contain the panic\nlog: %s", logs.String())
	}
}

func TestRecoverPanicPassesThrough(t *testing.T) {
	app, logs := newTestApp(t)

	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("fine"))
	})

	rr := send(t, app.recoverPanic(ok), http.MethodGet, "/")

	if rr.Code != http.StatusOK || rr.Body.String() != "fine" {
		t.Errorf("got %d %q; want 200 \"fine\"", rr.Code, rr.Body.String())
	}

	if logs.Len() != 0 {
		t.Errorf("nothing should be logged without a panic; got %s", logs.String())
	}
}

// A panic in a page still gets logged as a request, with status=500.
// This is why logRequest wraps recoverPanic and not the other way round.
func TestPanicIsLoggedAsRequest(t *testing.T) {
	app, logs := newTestApp(t)

	panics := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	send(t, app.logRequest(app.recoverPanic(panics)), http.MethodGet, "/crash")

	for _, want := range []string{"panic: boom", "msg=request", "path=/crash", "status=500"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("log does not contain %q\nlog: %s", want, logs.String())
		}
	}
}
