package server

import (
	"net/http"

	"korp/estoque-service/internal/config"
	"korp/estoque-service/internal/handlers"
	"korp/estoque-service/internal/httpmiddleware"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

type ProdutoRoutes interface {
	RegisterRoutes(router chi.Router)
}

func NewRouter(cfg config.Config, produtoRoutes ProdutoRoutes) http.Handler {
	router := chi.NewRouter()
	router.Use(chimiddleware.RealIP)
	router.Use(httpmiddleware.RequestID)
	router.Use(httpmiddleware.ErrorResponseTiming(cfg.ErrorResponseMinDuration))
	router.Use(httpmiddleware.Logger(cfg.ServiceName))
	router.Use(chimiddleware.Recoverer)
	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: cfg.AllowedOrigins,
		AllowedMethods: []string{"GET", "POST", "PUT", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "Idempotency-Key"},
		ExposedHeaders: []string{"X-Request-Id"},
		MaxAge:         300,
	}))
	router.Use(httpmiddleware.RateLimit(cfg.RateLimitRequests, cfg.RateLimitWindow))

	router.Get("/api/health", handlers.Health(cfg.ServiceName))
	if produtoRoutes != nil {
		router.Route("/api", produtoRoutes.RegisterRoutes)
	}

	return router
}
