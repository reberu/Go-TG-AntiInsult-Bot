package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go-tg-antiinsult-bot/internal/config"
	"go-tg-antiinsult-bot/pkg/logger"
)

type Server struct {
	cfg    *config.Config
	http   *http.Server
	router http.Handler
	log    logger.Logger
}

func NewServer(log logger.Logger, cfg *config.Config, router http.Handler) *Server {
	httpSrv := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Server{
		cfg:    cfg,
		http:   httpSrv,
		router: router,
		log:    log,
	}
}

// Run запускает HTTP сервер
func (s *Server) Run() error {
	s.log.Infof("starting server on %s", s.http.Addr)
	return s.http.ListenAndServe()
}

// Shutdown останавливает HTTP сервер корректно
func (s *Server) Shutdown(ctx context.Context) error {
	s.log.Infof("shutting down server...")
	return s.http.Shutdown(ctx)
}
