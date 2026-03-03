package api

import (
	httpSwagger "github.com/swaggo/http-swagger/v2"
	"net/http"

	"github.com/go-chi/chi/v5"
	_ "test_irt/docs"
	"test_irt/internal/infrastructure/http/handlers"
	"test_irt/internal/infrastructure/http/middleware"
)

func NewRouter(h *handlers.Handler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.SentryRecovery())
	r.Use(middleware.Tracing())

	r.Post("/register", h.Register)
	r.Post("/oauth/token", h.Token)
	r.With(h.AuthMiddleware).Post("/orders", h.CreateOrder)

	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("/docs/swagger.json")))
	r.Get("/docs/swagger.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/swagger.json")
	})
	r.Get("/docs/swagger.yaml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "docs/swagger.yaml")
	})

	return r
}
