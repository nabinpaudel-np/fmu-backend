package institutionprogram

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"fmu-backend/internal/content"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
	"fmu-backend/internal/response"
	"fmu-backend/internal/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func writeErr(w http.ResponseWriter, err error) {
	var refErr *errs.InvalidReferencesError
	var fieldErrs content.FieldErrors
	var pubErr *errs.PublishValidationError
	switch {
	case errors.Is(err, errs.ErrNotFound), errors.Is(err, errs.ErrInstitutionNotFound):
		response.Error(w, http.StatusNotFound, "program not found")
	case errors.Is(err, errs.ErrForbidden):
		response.Error(w, http.StatusForbidden, errs.ErrForbidden.Error())
	case errors.Is(err, errs.ErrRepFieldNotEditable):
		response.Error(w, http.StatusForbidden, "published programs are changed by FindMeUniversity editors; contact FMU to request a change")
	case errors.Is(err, errs.ErrInstitutionProgramSlugTaken):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.As(err, &pubErr):
		details := make([]response.ErrorDetail, len(pubErr.Fields))
		for i, f := range pubErr.Fields {
			details[i] = response.ErrorDetail{Field: f, Message: f + " is required to publish"}
		}
		response.ValidationError(w, http.StatusBadRequest, details)
	case errors.As(err, &refErr):
		response.Error(w, http.StatusBadRequest, refErr.Error())
	case errors.As(err, &fieldErrs):
		response.ValidationError(w, http.StatusBadRequest, fieldErrs.Details())
	default:
		response.Error(w, http.StatusInternalServerError, "something went wrong")
	}
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return false
	}
	if err := validator.Validate.Struct(v); err != nil {
		response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
		return false
	}
	return true
}

func (h *Handler) create(ownerType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in Input
		if !decode(w, r, &in) {
			return
		}
		res, err := h.svc.Create(r.Context(), ownerType, chi.URLParam(r, "id"), &in)
		if err != nil {
			writeErr(w, err)
			return
		}
		response.Success(w, http.StatusCreated, res)
	}
}

func (h *Handler) listForInstitution(ownerType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var statuses []string
		if s := r.URL.Query().Get("status"); s != "" && s != "all" {
			statuses = strings.Split(s, ",")
		}
		res, err := h.svc.ListForInstitution(r.Context(), ownerType, chi.URLParam(r, "id"), statuses)
		if err != nil {
			writeErr(w, err)
			return
		}
		response.Success(w, http.StatusOK, res)
	}
}

func (h *Handler) getBySlug(ownerType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		res, err := h.svc.GetBySlug(r.Context(), ownerType, chi.URLParam(r, "id"), chi.URLParam(r, "programSlug"))
		if err != nil {
			writeErr(w, err)
			return
		}
		response.Success(w, http.StatusOK, res)
	}
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Get(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	var in Input
	if !decode(w, r, &in) {
		return
	}
	res, err := h.svc.Update(r.Context(), chi.URLParam(r, "id"), &in)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	if err := h.svc.Delete(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	res, err := h.svc.Publish(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) Reject(w http.ResponseWriter, r *http.Request) {
	var req RejectRequest
	if !decode(w, r, &req) {
		return
	}
	res, err := h.svc.Reject(r.Context(), chi.URLParam(r, "id"), req.Note)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

// filterFromQuery reads the shared list filters.
func filterFromQuery(r *http.Request, q pagination.Query) ListFilter {
	qs := r.URL.Query()
	month, _ := strconv.Atoi(qs.Get("intake_month"))
	f := ListFilter{
		Country:       qs.Get("country"),
		IntakeMonth:   month,
		StudyMode:     qs.Get("study_mode"),
		Format:        qs.Get("format"),
		Language:      qs.Get("language"),
		DegreeLevelID: qs.Get("degree_level_id"),
		Search:        strings.TrimSpace(qs.Get("q")),
		Limit:         q.Limit(),
		Offset:        q.Offset(),
	}
	switch qs.Get("institution_type") {
	case OwnerUniversity, OwnerCollege:
		f.OwnerType = qs.Get("institution_type")
	}
	return f
}

// WhereToStudy serves GET /programs/{id}/institutions: every published
// institution program linked to the catalog program. Filters: country,
// institution_type, intake_month, study_mode, format, language, q.
func (h *Handler) WhereToStudy(w http.ResponseWriter, r *http.Request) {
	q := pagination.Parse(r)
	items, total, err := h.svc.WhereToStudy(r.Context(), chi.URLParam(r, "id"), filterFromQuery(r, q))
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, pagination.Response[Response]{Items: items, Meta: q.BuildMeta(total)})
}

// AdminList serves GET /institution-programs (admins): status (comma list,
// e.g. pending_review), not_in_catalog=true, catalog_program_id, plus the
// shared filters.
func (h *Handler) AdminList(w http.ResponseWriter, r *http.Request) {
	q := pagination.Parse(r)
	f := filterFromQuery(r, q)
	qs := r.URL.Query()
	if s := qs.Get("status"); s != "" && s != "all" {
		f.Statuses = strings.Split(s, ",")
	}
	f.NotInCatalog = qs.Get("not_in_catalog") == "true"
	f.CatalogProgramID = qs.Get("catalog_program_id")
	items, total, err := h.svc.AdminList(r.Context(), f)
	if err != nil {
		writeErr(w, err)
		return
	}
	response.Success(w, http.StatusOK, pagination.Response[Response]{Items: items, Meta: q.BuildMeta(total)})
}
