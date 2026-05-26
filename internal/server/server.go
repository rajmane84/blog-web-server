package server

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/rajmane84/go-blog-web-server/internal/config"
	"github.com/rajmane84/go-blog-web-server/internal/routes"
)

type Server struct {
	httpServer *http.Server
}

func New(cfg *config.Config) *Server {

	// Initialize router
	router := routes.SetupRoutes()

	// Configure HTTP server
	httpServer := &http.Server{
		Addr:         ":" + cfg.PORT,
		Handler:      router,
		ReadTimeout:  time.Duration(cfg.READ_TIMEOUT) * time.Second,
		WriteTimeout: time.Duration(cfg.WRITE_TIMEOUT) * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
	}
}

func (s *Server) Start() error {
	log.Printf("Server running on port %s", s.httpServer.Addr)

	return s.httpServer.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("Shutting down server...")

	return s.httpServer.Shutdown(ctx)
}