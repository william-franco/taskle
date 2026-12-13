// Package router monta as rotas HTTP, CORS, log, autenticação e Swagger.
package router

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/william-franco/taskle-backend/internal/auth"
	"github.com/william-franco/taskle-backend/internal/config"
	"github.com/william-franco/taskle-backend/internal/handler"
	"github.com/william-franco/taskle-backend/internal/middleware"

	_ "github.com/william-franco/taskle-backend/docs"
)

// New monta o roteador. Swagger só é registrado com APP_ENV=development, como no .NET.
func New(cfg config.Config, log *slog.Logger, h *handler.Handler, tokens *auth.Tokens) http.Handler {
	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(middleware.CORS(cfg))
	r.Use(middleware.AccessLog(log))
	r.Use(chimw.Recoverer)

	r.Get("/health", h.Health)
	if cfg.IsDevelopment() {
		r.Get("/swagger/*", httpSwagger.WrapHandler)
	}

	r.Route("/api/v1", func(api chi.Router) {
		api.Route("/auth", func(a chi.Router) {
			a.Post("/register", h.Register)
			a.Post("/login", h.Login)
			a.Post("/refresh", h.Refresh)
			a.Post("/logout", h.Logout)
			a.With(middleware.RequireAuth(tokens)).Get("/me", h.Me)
		})

		api.Group(func(p chi.Router) {
			p.Use(middleware.RequireAuth(tokens))

			p.Get("/tasks", h.ListTasks)
			p.Post("/tasks", h.CreateTask)
			p.Get("/tasks/{id}", h.GetTask)
			p.Put("/tasks/{id}", h.UpdateTask)
			p.Delete("/tasks/{id}", h.DeleteTask)
		})
	})

	return r
}
