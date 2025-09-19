package server

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"demo-service/internal/orders"
)

// Server представляет HTTP сервер
type Server struct {
	router     *chi.Mux
	httpServer *http.Server
	repository orders.OrderRepository
}

// Config конфигурация сервера
type Config struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

// NewServer создает новый HTTP сервер
func NewServer(cfg Config, repo orders.OrderRepository) *Server {
	s := &Server{
		repository: repo,
	}

	s.setupRoutes()
	
	s.httpServer = &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      s.router,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	return s
}

// setupRoutes настраивает маршруты
func (s *Server) setupRoutes() {
	r := chi.NewRouter()

	// Middleware
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Heartbeat("/health"))

	// CORS для веб-интерфейса
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization")
			
			if r.Method == "OPTIONS" {
				return
			}
			
			next.ServeHTTP(w, r)
		})
	})

	// Статические файлы
	fileServer := http.FileServer(http.Dir("./static/"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))

	// API маршруты
	r.Route("/order", func(r chi.Router) {
		r.Get("/{order_uid}", s.handleGetOrder)
	})

	// Веб-интерфейс
	r.Get("/", s.handleIndex)

	// Информационные endpoints
	r.Get("/stats", s.handleStats)

	s.router = r
}

// Start запускает сервер
func (s *Server) Start() error {
	fmt.Printf("Starting HTTP server on port %s\n", s.httpServer.Addr)
	
	if err := s.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("failed to start server: %w", err)
	}
	
	return nil
}

// Stop останавливает сервер
func (s *Server) Stop(ctx context.Context) error {
	fmt.Println("Stopping HTTP server...")
	return s.httpServer.Shutdown(ctx)
}