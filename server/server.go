// © 2026 Gustavo Calvo <gustavo.calvogutierrez@ucr.ac.cr>
// SPDX-License-Identifier: GPL-3.0-or-later

// Package server runs an HTTP handler with configurable connection limits and graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"sync"
	"syscall"
	"time"
)

// Config holds the HTTP server settings. Timeouts and header limits follow
// net/http.Server conventions. MaxConns <= 0 disables the connection limit.
type Config struct {
	Host                string
	Port                int
	PortExplicit        bool         // fail instead of trying the next port when Port is busy
	Handler             http.Handler // nil uses http.DefaultServeMux
	MaxConns            int
	ReadTimeout         time.Duration
	ReadHeaderTimeout   time.Duration
	WriteTimeout        time.Duration
	IdleTimeout         time.Duration
	MaxHeaderBytes      int
	MaxHeaderValueCount int
}

const shutdownTimeout = 5 * time.Second

// Run starts the HTTP server and blocks until ctx is canceled or Serve fails.
// On cancellation it tries a graceful shutdown.
func Run(ctx context.Context, cfg Config) error {
	srv := &http.Server{
		Handler:             cfg.Handler,
		Addr:                net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		ReadTimeout:         cfg.ReadTimeout,
		ReadHeaderTimeout:   cfg.ReadHeaderTimeout,
		WriteTimeout:        cfg.WriteTimeout,
		IdleTimeout:         cfg.IdleTimeout,
		MaxHeaderBytes:      cfg.MaxHeaderBytes,
		MaxHeaderValueCount: cfg.MaxHeaderValueCount,
	}

	var lc net.ListenConfig
	ln, err := lc.Listen(ctx, "tcp", srv.Addr)
	if !cfg.PortExplicit {
		for port := cfg.Port + 1; port <= 65535 && errors.Is(err, syscall.EADDRINUSE); port++ {
			srv.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(port))
			ln, err = lc.Listen(ctx, "tcp", srv.Addr)
		}
	}
	if err != nil {
		return fmt.Errorf("listen on %s: %w", srv.Addr, err)
	}
	slog.InfoContext(ctx, "server listening", "addr", ln.Addr().String())

	if cfg.MaxConns > 0 {
		ln = &limitedListener{Listener: ln, slots: make(chan struct{}, cfg.MaxConns)}
	}

	errCh := make(chan error, 1)
	go func() { errCh <- srv.Serve(ln) }()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		slog.DebugContext(ctx, "server shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			return errors.Join(fmt.Errorf("shutdown server: %w", err), srv.Close())
		}
		<-errCh // Serve may still be taking ownership of the listener.
		return nil
	}
}

// limitedListener drops new connections while the limit is reached, instead
// of returning an error from Accept (which would stop the whole server).
type limitedListener struct {
	net.Listener
	slots chan struct{}
}

func (l *limitedListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		select {
		case l.slots <- struct{}{}:
			return &limitedConn{Conn: conn, slots: l.slots}, nil
		default:
			conn.Close()
		}
	}
}

type limitedConn struct {
	net.Conn
	slots chan struct{}
	once  sync.Once
}

func (c *limitedConn) Close() error {
	var err error
	c.once.Do(func() {
		err = c.Conn.Close()
		<-c.slots
	})
	return err
}
