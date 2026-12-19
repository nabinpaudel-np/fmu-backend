package institutionprogram

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"fmu-backend/internal/auth"
)

func RegisterRoutes(
	r chi.Router,
	h *Handler,
	authMW func(http.Handler) http.Handler,
	adminMW func(http.Handler) http.Handler,
	optionalAuthMW func(http.Handler) http.Handler,
) {
	// Programs tab + "Add program". {id} on the GETs may be the
	// institution's id or slug. Creating is open to admins and the
	// institution's own representative.
	r.With(optionalAuthMW).Get("/api/v1/universities/{id}/programs", h.listForInstitution(OwnerUniversity))
	r.With(optionalAuthMW).Get("/api/v1/colleges/{id}/programs", h.listForInstitution(OwnerCollege))
	r.With(authMW, auth.RequireUniversityEditor("id")).Post("/api/v1/universities/{id}/programs", h.create(OwnerUniversity))
	r.With(authMW, auth.RequireCollegeEditor("id")).Post("/api/v1/colleges/{id}/programs", h.create(OwnerCollege))

	// Program pages.
	r.With(optionalAuthMW).Get("/api/v1/universities/{id}/programs/{programSlug}", h.getBySlug(OwnerUniversity))
	r.With(optionalAuthMW).Get("/api/v1/colleges/{id}/programs/{programSlug}", h.getBySlug(OwnerCollege))

	// "Where you can study this" on the catalog page. {id} = catalog id or slug.
	r.With(optionalAuthMW).Get("/api/v1/programs/{id}/institutions", h.WhereToStudy)

	// Editing by id. The service checks that a representative only touches
	// their own institution's programs.
	r.With(authMW, adminMW).Get("/api/v1/institution-programs", h.AdminList)
	r.With(optionalAuthMW).Get("/api/v1/institution-programs/{id}", h.Get)
	r.With(authMW).Patch("/api/v1/institution-programs/{id}", h.Update)
	r.With(authMW, adminMW).Delete("/api/v1/institution-programs/{id}", h.Delete)
	r.With(authMW, adminMW).Post("/api/v1/institution-programs/{id}/publish", h.Publish)
	r.With(authMW, adminMW).Post("/api/v1/institution-programs/{id}/reject", h.Reject)
}
