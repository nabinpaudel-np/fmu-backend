package programs

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(
	r chi.Router,
	h *ProgramHandler,
	authMW func(http.Handler) http.Handler,
	adminMW func(http.Handler) http.Handler,
	optionalAuthMW func(http.Handler) http.Handler,
) {
	// Create, update, and delete are admin-only — catalog programs are
	// content FMU curates. Reads are public; admins also see drafts.
	r.With(authMW, adminMW).Post("/api/v1/programs", h.Create)
	r.With(authMW, adminMW).Put("/api/v1/programs/{id}", h.Update)
	r.With(authMW, adminMW).Delete("/api/v1/programs/{id}", h.Delete)

	r.With(optionalAuthMW).Get("/api/v1/programs", h.List)
	r.With(optionalAuthMW).Get("/api/v1/programs/all", h.ListAll)
	r.With(optionalAuthMW).Get("/api/v1/programs/{id}", h.GetByID)
}
