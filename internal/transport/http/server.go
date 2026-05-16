package http

import (
	"context"
	"net/http"
	"time"
)

const defaultTimeout = 10 * time.Second

type HTTPServer struct {
	server *http.Server
	notify chan error
}

func NewHTTPServer(addr string, router http.Handler) *HTTPServer {
	return &HTTPServer{
		server: &http.Server{
			Addr:           addr,
			Handler:        router,
			ReadTimeout:    defaultTimeout,
			WriteTimeout:   defaultTimeout,
			IdleTimeout:    defaultTimeout,
			MaxHeaderBytes: 1 << 20,
		},
		notify: make(chan error, 1),
	}
}

func (s *HTTPServer) Start() {
	go func() {
		defer close(s.notify)
		if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			s.notify <- err
		}
	}()
}

func (s *HTTPServer) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return err
	}
	return nil
}

func (s *HTTPServer) Notify() chan error {
	return s.notify
}
