# middleware

Composable middleware for Go's `net/http`. Import
`github.com/tavocg/go-kick/middleware`.

```go
func handler(ctx context.Context, mux *http.ServeMux, logger *slog.Logger) http.Handler {
	page := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, "<body>Page not found</body>")
	})
	return middleware.Stack(mux,
		middleware.Reload(ctx),
		middleware.Slog(logger),
		middleware.NotFound(page),
	)
}
```

`Stack` runs the first middleware outermost. Use `Slog()` for the current
`slog.Default()`, or `Slog(logger)` for a custom logger. It logs the method,
path, remote address, status and duration at debug level for normal requests
and error level for server errors (5xx).

`NotFound` replaces a handler's 404 response with the supplied page. The page
writes its own status and headers.

Include `Reload(ctx)` during development to reload HTML pages after the server
restarts. Cancel `ctx` before shutting down the server to close active event
streams. Pass a path such as `Reload(ctx, "/events")` to override `/__reload`.
