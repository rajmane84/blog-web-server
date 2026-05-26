package routes

import (
	"github.com/go-chi/chi/v5"
	"github.com/rajmane84/go-blog-web-server/internal/handlers"
)

func RegisterAuthRoutes(r chi.Router) {

	r.Route("/api/v1/auth", func(r chi.Router) {
		r.Get("/login", handlers.LoginHandler)
		r.Post("/register", handlers.RegisterHandler)
	})
}