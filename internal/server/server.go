package server

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Rikitick/hotel-booking-api/internal/handler"
)

type Server struct {
	httpServer *http.Server
}

func NewServer(addr string, pool *pgxpool.Pool) *Server {
	mux := http.NewServeMux()

	healthHandler := handler.NewHealthHandler(pool)

	mux.HandleFunc("GET /api/v1/health", healthHandler.Check)

	return &Server{
		httpServer: &http.Server{
			Addr:              addr,
			Handler:           mux,
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       10 * time.Second,
			WriteTimeout:      10 * time.Second,
			IdleTimeout:       60 * time.Second,
		},
	}
}

func (s *Server) Run() error {
	return s.httpServer.ListenAndServe()
}
