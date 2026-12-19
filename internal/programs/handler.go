package programs

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"fmu-backend/internal/auth"
	"fmu-backend/internal/content"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
	"fmu-backend/internal/response"
	"fmu-backend/internal/validator"
)

type ProgramHandler struct {
	svc ProgramService
}

func NewProgramHandler(svc ProgramService) *ProgramHandler {
	return &ProgramHandler{svc: svc}
}

func writeErr(w http.ResponseWriter, err error) {
	var refErr *errs.InvalidReferencesError
	var fieldErrs content.FieldErrors
	switch {
	case errors.Is(err, errs.ErrNotFound):
		response.Error(w, http.StatusNotFound, "program not found")
	case errors.Is(err, errs.ErrProgramDegreeNotFound):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, errs.ErrProgramSlugTaken):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.As(err, &refErr):
		response.Error(w, http.StatusBadRequest, refErr.Error())
	case errors.As(err, &fieldErrs):
		response.ValidationError(w, http.StatusBadRequest, fieldErrs.Details())
	default:
		response.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

func (h *ProgramHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := validator.Validate.Struct(&req); err != nil {
		response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
		return
	}
	res, err := h.svc.Create(r.Context(), &req)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusCreated, res)
}

// GetByID serves GET /programs/{id}. {id} may be the program's UUID, its
// slug or an old slug (see redirect_from in the response). Drafts are
// visible to admins only.
func (h *ProgramHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *ProgramHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req UpdateProgramRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := validator.Validate.Struct(&req); err != nil {
		response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
		return
	}
	res, err := h.svc.Update(r.Context(), id, &req)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *ProgramHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// List serves GET /programs. Filters: degree_id, field_of_study_id,
// catalog_type, status (admins only; everyone else sees published).
func (h *ProgramHandler) List(w http.ResponseWriter, r *http.Request) {
	q := pagination.Parse(r)
	qs := r.URL.Query()
	f := Filter{
		DegreeID:       qs.Get("degree_id"),
		FieldOfStudyID: qs.Get("field_of_study_id"),
		CatalogType:    qs.Get("catalog_type"),
		Status:         "published",
	}
	if auth.IsAdmin(r.Context()) {
		f.Status = qs.Get("status")
		if f.Status == "all" {
			f.Status = ""
		}
	}
	items, total, err := h.svc.List(r.Context(), q, f)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, pagination.Response[ProgramResponse]{
		Items: items,
		Meta:  q.BuildMeta(total),
	})
}

// ListAll returns every program (full payload) for the admin program
// management UI and other places that want the whole catalog without
// pagination.
func (h *ProgramHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.ListAllFull(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if !auth.IsAdmin(r.Context()) {
		pub := items[:0]
		for _, it := range items {
			if it.Status == "published" {
				pub = append(pub, it)
			}
		}
		items = pub
	}
	response.Success(w, http.StatusOK, items)
}
