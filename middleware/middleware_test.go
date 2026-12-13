package middleware_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/tavocg/go-kick/middleware"
)

func TestStackCustomLoggerAndNotFound(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, "<body>missing</body>")
	})
	handler := middleware.Stack(http.NewServeMux(), middleware.Slog(logger),
		middleware.Reload(t.Context()), middleware.NotFound(page))
	w := httptest.NewRecorder()
	req := httptest.NewRequest("GET", "/missing?q=1", nil)
	handler.ServeHTTP(w, req)
	body := w.Body.String()
	if w.Code != 404 || !strings.HasPrefix(body, "<body>missing<script>") ||
		!strings.HasSuffix(body, "</script></body>") {
		t.Fatalf("response = %d %q", w.Code, body)
	}
	var entry struct {
		Level, Msg, Method, Path string
		RemoteAddr               string `json:"remote_addr"`
		Status                   int
		Duration                 *int64
	}
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Level != "DEBUG" || entry.Msg != "hit" || entry.Method != "GET" ||
		entry.Path != "/missing" || entry.RemoteAddr != req.RemoteAddr ||
		entry.Status != 404 || entry.Duration == nil {
		t.Errorf("log entry = %+v", entry)
	}
}

func TestSlogDefault(t *testing.T) {
	previous := slog.Default()
	t.Cleanup(func() { slog.SetDefault(previous) })
	for _, mw := range []middleware.Middleware{middleware.Slog(), middleware.Slog(nil)} {
		var logs bytes.Buffer
		slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
		handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusBadGateway)
			w.WriteHeader(http.StatusOK)
		}))
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/", nil))
		var entry struct {
			Level, Msg string
			Status     int
		}
		if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
			t.Fatal(err)
		}
		if entry.Level != "ERROR" || entry.Msg != "request failed" || entry.Status != 502 {
			t.Errorf("log entry = %+v", entry)
		}
	}
}

func TestReloadResponses(t *testing.T) {
	for _, tc := range []struct {
		contentType, encoding, body string
		inject                      bool
	}{
		{"text/html; charset=utf-8", "", "<body>page</body>", true},
		{"", "", "<html><body>page</body></html>", true},
		{"text/html", "", "<p>fragment</p>", false},
		{"text/plain", "", "<body>plain</body>", false},
		{"text/html", "gzip", "encoded</body>", false},
	} {
		t.Run(tc.body, func(t *testing.T) {
			h := middleware.Reload(t.Context(), "/events")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if tc.contentType != "" {
					w.Header().Set("Content-Type", tc.contentType)
				}
				if tc.encoding != "" {
					w.Header().Set("Content-Encoding", tc.encoding)
				}
				w.Header().Set("Content-Length", strconv.Itoa(len(tc.body)))
				w.WriteHeader(http.StatusCreated)
				io.WriteString(w, tc.body)
			}))
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
			body := w.Body.String()
			if tc.inject && !strings.Contains(body, `new EventSource("/events")`) ||
				!tc.inject && body != tc.body {
				t.Errorf("body = %q", body)
			}
			if w.Code != 201 || w.Result().Header.Get("Content-Length") != strconv.Itoa(len(body)) {
				t.Errorf("status = %d, headers = %v", w.Code, w.Result().Header)
			}
		})
	}
}

func TestReloadStream(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	handler := middleware.Stack(http.NotFoundHandler(), middleware.Slog(),
		middleware.NotFound(http.NotFoundHandler()), middleware.Reload(ctx))
	server := httptest.NewServer(handler)
	defer server.Close()
	defer cancel() // Unblock the stream before closing the server on test failure.
	client := server.Client()
	client.Timeout = 5 * time.Second
	resp, err := client.Get(server.URL + "/__reload")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("stream response = %s %v", resp.Status, resp.Header)
	}
	cancel()
	body, err := io.ReadAll(resp.Body)
	if err != nil || !strings.HasPrefix(string(body), "retry: 250\ndata: ") || !strings.HasSuffix(string(body), "\n\n") {
		t.Fatalf("stream body = %q, err = %v", body, err)
	}
}

func TestReloadFlushAndBufferReuse(t *testing.T) {
	h := middleware.Reload(t.Context())(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "")
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<body>")
		w.Write([]byte(r.URL.Path))
		io.WriteString(w, "</body>")
		if r.URL.Path == "/stream" {
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Fatal(err)
			}
			io.WriteString(w, "tail")
		}
	}))
	for _, path := range []string{"/page", "/stream", "/other"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		body := w.Body.String()
		if path == "/stream" {
			if !w.Flushed || body != "<body>/stream</body>tail" {
				t.Fatalf("flushed response = %q", body)
			}
		} else if !strings.HasPrefix(body, "<body>"+path+"<script>") || !strings.HasSuffix(body, "</script></body>") {
			t.Errorf("%s returned %q", path, body)
		}
	}
}
