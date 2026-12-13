package middleware_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/tavocg/go-kick/middleware"
)

// Measure the full handler call, including writing the resulting response.
func BenchmarkHTTP(b *testing.B) {
	debug := slog.New(slog.NewJSONHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelDebug}))
	quiet := slog.New(slog.NewJSONHandler(io.Discard, nil))
	reload := middleware.Reload(context.Background())
	notFound := middleware.NotFound(http.NotFoundHandler())
	for _, tc := range []struct {
		name, contentType string
		size, chunks      int
		useBytes          bool
		stack             []middleware.Middleware
	}{
		{"Base", "text/plain", 1024, 1, false, nil},
		{"SlogDebugOff", "text/plain", 1024, 1, false, []middleware.Middleware{middleware.Slog(quiet)}},
		{"SlogDebugOn", "text/plain", 1024, 1, false, []middleware.Middleware{middleware.Slog(debug)}},
		{"NotFoundPass", "text/plain", 1024, 1, false, []middleware.Middleware{notFound}},
		{"ReloadText", "text/plain", 1024, 1, false, []middleware.Middleware{reload}},
		{"ReloadHTML", "text/html", 8192, 1, false, []middleware.Middleware{reload}},
		{"ReloadChunks", "text/html", 8192, 8, true, []middleware.Middleware{reload}},
		{"StackHTML", "text/html", 8192, 8, false, []middleware.Middleware{reload, middleware.Slog(quiet), notFound}},
	} {
		b.Run(tc.name, func(b *testing.B) {
			body := "<body>" + strings.Repeat("x", tc.size-13) + "</body>"
			raw := []byte(body)
			h := middleware.Stack(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", tc.contentType)
				step := len(body) / tc.chunks
				for start := 0; start < len(body); start += step {
					if tc.useBytes {
						w.Write(raw[start : start+step])
					} else {
						io.WriteString(w, body[start:start+step])
					}
				}
			}), tc.stack...)
			req := httptest.NewRequest("GET", "/", nil)
			b.ReportAllocs()
			for b.Loop() {
				h.ServeHTTP(httptest.NewRecorder(), req)
			}
		})
	}
}

// Include the HTTP server, a keep-alive client, and reading the entire page.
func BenchmarkPageRoundTrip(b *testing.B) {
	chunk := strings.Repeat("x", 1024)
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<body>")
		for range 8 {
			io.WriteString(w, chunk)
		}
		io.WriteString(w, "</body>")
	})
	srv := httptest.NewServer(middleware.Stack(page, middleware.Reload(b.Context()),
		middleware.Slog(), middleware.NotFound(http.NotFoundHandler())))
	defer srv.Close()
	client := srv.Client()
	b.ReportAllocs()
	for b.Loop() {
		resp, err := client.Get(srv.URL)
		if err != nil {
			b.Fatal(err)
		}
		n, err := io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK || n <= 8*1024+13 {
			b.Fatalf("response %d, %d bytes, %v", resp.StatusCode, n, err)
		}
	}
}
