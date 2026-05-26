package routes

import (
	"github.com/go-chi/chi/v5"
)

func SetupRoutes() *chi.Mux {

	r := chi.NewRouter()

	RegisterAuthRoutes(r)

	return r
}