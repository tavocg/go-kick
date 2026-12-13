// © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
// SPDX-License-Identifier: GPL-3.0-or-later

package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

var instanceID = strconv.FormatInt(time.Now().UnixNano(), 36)

// Reload injects a script before </body> in HTML pages during development.
// A browser reconnecting to a restarted process receives a new ID and reloads.
// Cancel ctx at shutdown to close open event streams. The optional endpoint
// overrides the default path "/__reload".
func Reload(ctx context.Context, endpoint ...string) Middleware {
	path := "/__reload"
	if len(endpoint) > 0 && endpoint[0] != "" {
		path = endpoint[0]
	}
	quotedPath, _ := json.Marshal(path)
	script := []byte(`<script>(()=>{let id;new EventSource(` + string(quotedPath) +
		`).onmessage=e=>{if(id&&e.data!==id)location.reload();id=e.data}})()</script>`)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == path {
				serveReload(ctx, w, r)
				return
			}
			if r.Method == http.MethodHead {
				next.ServeHTTP(w, r)
				return
			}
			iw := &injectWriter{ResponseWriter: w}
			next.ServeHTTP(iw, r)
			iw.finish(script)
		})
	}
}

func serveReload(ctx context.Context, w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	rc := http.NewResponseController(w)
	if err := rc.Flush(); err != nil {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	if _, err := fmt.Fprintf(w, "retry: 250\ndata: %s\n\n", instanceID); err != nil {
		return
	}
	if err := rc.Flush(); err != nil {
		return
	}
	select {
	case <-ctx.Done():
	case <-r.Context().Done():
	}
}

// injectWriter buffers HTML until the handler returns. An explicit flush
// switches to streaming and sends the original response.
type injectWriter struct {
	http.ResponseWriter
	body      *bytes.Buffer
	status    int
	streaming bool
}

func (w *injectWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}
	if status < 200 && status != http.StatusSwitchingProtocols {
		w.ResponseWriter.WriteHeader(status)
		return
	}
	w.status = status
}

var htmlBuffers = sync.Pool{New: func() any { return new(bytes.Buffer) }}

func (w *injectWriter) Write(p []byte) (int, error) {
	if w.body == nil && !w.streaming {
		w.prepare(p, "")
	}
	if w.streaming {
		return w.ResponseWriter.Write(p)
	}
	if len(p) == 0 {
		return 0, nil
	}
	return w.body.Write(p)
}

func (w *injectWriter) WriteString(s string) (int, error) {
	if w.body == nil && !w.streaming {
		w.prepare(nil, s)
	}
	if w.streaming {
		return io.WriteString(w.ResponseWriter, s)
	}
	if len(s) == 0 {
		return 0, nil
	}
	return w.body.WriteString(s)
}

func (w *injectWriter) prepare(data []byte, text string) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	if len(data) == 0 && text == "" {
		return
	}
	h := w.Header()
	contentType := h.Get("Content-Type")
	if _, set := h["Content-Type"]; !set && h.Get("Content-Encoding") == "" {
		if data == nil {
			// DetectContentType inspects at most 512 bytes.
			data = []byte(text[:min(len(text), 512)])
		}
		contentType = http.DetectContentType(data)
		h.Set("Content-Type", contentType)
	}
	mediaType, _, _ := strings.Cut(contentType, ";")
	if !strings.EqualFold(strings.TrimSpace(mediaType), "text/html") ||
		h.Get("Content-Encoding") != "" || w.status == http.StatusPartialContent ||
		w.status < 200 || w.status == http.StatusNoContent || w.status == http.StatusNotModified {
		w.startStreaming()
		return
	}
	w.body = htmlBuffers.Get().(*bytes.Buffer)
}

func (w *injectWriter) releaseBuffer() {
	if w.body.Cap() <= 64<<10 {
		w.body.Reset()
		htmlBuffers.Put(w.body)
	}
	w.body = nil
}

func (w *injectWriter) startStreaming() {
	w.streaming = true
	w.ResponseWriter.WriteHeader(w.status)
}

func (w *injectWriter) FlushError() error {
	if !w.streaming {
		if w.status == 0 {
			w.status = http.StatusOK
		}
		w.startStreaming()
		if w.body != nil {
			_, err := w.body.WriteTo(w.ResponseWriter)
			w.releaseBuffer()
			if err != nil {
				return err
			}
		}
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *injectWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

func (w *injectWriter) finish(script []byte) {
	if w.streaming || w.status == 0 {
		return
	}
	if w.body == nil {
		w.ResponseWriter.WriteHeader(w.status)
		return
	}
	defer w.releaseBuffer()
	body := w.body.Bytes()
	i := bytes.Index(body, []byte("</body>"))
	if i >= 0 && w.Header().Get("Content-Length") != "" {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)+len(script)))
	}
	w.ResponseWriter.WriteHeader(w.status)
	if i >= 0 {
		_, _ = w.ResponseWriter.Write(body[:i])
		_, _ = w.ResponseWriter.Write(script)
		body = body[i:]
	}
	if len(body) > 0 {
		_, _ = w.ResponseWriter.Write(body)
	}
}
