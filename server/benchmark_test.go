package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

// Isolate admission and release from the operating system's TCP handshake.
type benchmarkListener struct{ net.Listener }
type benchmarkConn struct{ net.Conn }

func (benchmarkListener) Accept() (net.Conn, error) { return benchmarkConn{}, nil }
func (benchmarkConn) Close() error                  { return nil }

func BenchmarkConnectionLimit(b *testing.B) {
	ln := &limitedListener{Listener: benchmarkListener{}, slots: make(chan struct{}, 128)}
	b.ReportAllocs()
	for b.Loop() {
		c, err := ln.Accept()
		if err != nil {
			b.Fatal(err)
		}
		if err := c.Close(); err != nil {
			b.Fatal(err)
		}
	}
}

// Measure the same limiter with a new TCP connection for every HTTP request.
func BenchmarkHTTPConnection(b *testing.B) {
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	srv.Listener = &limitedListener{Listener: srv.Listener, slots: make(chan struct{}, 128)}
	srv.Start()
	defer srv.Close()
	client := srv.Client()
	client.Transport.(*http.Transport).DisableKeepAlives = true
	for b.Loop() {
		resp, err := client.Get(srv.URL)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusNoContent {
			b.Fatalf("status %d", resp.StatusCode)
		}
	}
}
