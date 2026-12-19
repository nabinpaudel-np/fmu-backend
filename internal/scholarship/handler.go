package scholarship

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"fmu-backend/internal/auth"
	"fmu-backend/internal/bulkimport"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
	"fmu-backend/internal/response"
	"fmu-backend/internal/validator"
)

// favoritesLookup is the minimal favorites dependency the public list/search/
// detail handlers need to stamp `is_favorited`. Defined inline so this package
// only imports what it uses — favorites.Repository satisfies it implicitly.
type favoritesLookup interface {
	FavoritedScholarshipIDs(ctx context.Context, userID string, ids []string) (map[string]struct{}, error)
}

type ScholarshipHandler struct {
	svc       ScholarshipService
	favorites favoritesLookup
}

func NewScholarshipHandler(svc ScholarshipService, favs favoritesLookup) *ScholarshipHandler {
	return &ScholarshipHandler{svc: svc, favorites: favs}
}

// resourceField maps a lookup-table name to the request-DTO field that
// references it, so error messages name the field the client sent.
var resourceField = map[string]string{
	"education_levels": "education_level_ids",
	"majors":           "major_ids",
	"demographics":     "demographic_ids",
	"universities":     "host_university_ids",
	"scholarships":     "related_scholarship_ids",
	"programs":         "related_program_ids",
}

// formatMissingIDs caps the list at 10 IDs so a payload with hundreds of bad
// IDs doesn't bloat the error response.
func formatMissingIDs(ids []string) string {
	const cap = 10
	if len(ids) <= cap {
		return strings.Join(ids, ", ")
	}
	return strings.Join(ids[:cap], ", ") + fmt.Sprintf(" (and %d more)", len(ids)-cap)
}

func isAdmin(ctx context.Context) bool {
	claims, err := auth.ClaimsFromContext(ctx)
	if err != nil {
		return false
	}
	return claims.Role == auth.RoleAdmin
}

// writeMutationError maps service errors shared by Create/Update to HTTP.
func writeMutationError(w http.ResponseWriter, err error) {
	var refErr *errs.InvalidReferencesError
	if errors.As(err, &refErr) {
		details := make([]response.ErrorDetail, 0, len(refErr.References))
		for resource, ids := range refErr.References {
			details = append(details, response.ErrorDetail{
				Field:   resourceField[resource],
				Message: fmt.Sprintf("the following %s do not exist: [%s]", resource, formatMissingIDs(ids)),
			})
		}
		response.ValidationError(w, http.StatusBadRequest, details)
		return
	}
	var pubErr *errs.PublishValidationError
	if errors.As(err, &pubErr) {
		details := make([]response.ErrorDetail, 0, len(pubErr.Fields))
		for _, f := range pubErr.Fields {
			details = append(details, response.ErrorDetail{Field: f, Message: "required"})
		}
		response.ValidationError(w, http.StatusBadRequest, details)
		return
	}
	var fieldErrs FieldErrors
	if errors.As(err, &fieldErrs) {
		details := make([]response.ErrorDetail, 0, len(fieldErrs))
		for _, fe := range fieldErrs {
			details = append(details, response.ErrorDetail{Field: fe.Field, Message: fe.Message})
		}
		response.ValidationError(w, http.StatusBadRequest, details)
		return
	}
	if errors.Is(err, errs.ErrScholarshipSlugTaken) {
		response.Error(w, http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, errs.ErrScholarshipProviderNotFound) {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	if errors.Is(err, errs.ErrNotFound) {
		response.Error(w, http.StatusNotFound, "scholarship not found")
		return
	}
	response.Error(w, http.StatusInternalServerError, "something went wrong")
}

// draftOptionalFields are the `required` create fields a draft may omit (Go
// field names, which is what StructExcept matches on).
var draftOptionalFields = []string{"Title", "Slug", "Description", "AwardAmount"}

func (h *ScholarshipHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateScholarshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.normalize()

	// Drafts skip the full required-field validation — only title + slug are
	// required (enforced in the service). Publish re-validates before going live.
	if req.Status != "draft" {
		if err := validator.Validate.Struct(&req); err != nil {
			response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
			return
		}
	} else if err := validator.Validate.StructExcept(&req, draftOptionalFields...); err != nil {
		// Drafts may leave required fields blank, but anything they do send
		// still has to be valid (bad enum values would otherwise hit a DB CHECK).
		response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
		return
	}

	res, err := h.svc.Create(r.Context(), &req)
	if err != nil {
		writeMutationError(w, err)
		return
	}
	response.Success(w, http.StatusCreated, res)
}

func (h *ScholarshipHandler) Update(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var req UpdateScholarshipRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.normalize()
	if err := validator.Validate.Struct(&req); err != nil {
		response.ValidationError(w, http.StatusBadRequest, validator.GetValidationErrors(err))
		return
	}

	res, err := h.svc.Update(r.Context(), id, &req)
	if err != nil {
		writeMutationError(w, err)
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *ScholarshipHandler) Publish(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	res, err := h.svc.Publish(r.Context(), id)
	if err != nil {
		var pubErr *errs.PublishValidationError
		if errors.As(err, &pubErr) {
			details := make([]response.ErrorDetail, 0, len(pubErr.Fields))
			for _, f := range pubErr.Fields {
				details = append(details, response.ErrorDetail{Field: f, Message: "required to publish"})
			}
			response.ValidationError(w, http.StatusBadRequest, details)
			return
		}
		if errors.Is(err, errs.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "scholarship not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *ScholarshipHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.svc.Delete(r.Context(), id); err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "scholarship not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *ScholarshipHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	// The detail page is /scholarships/[slug], so {id} also accepts a slug.
	var detail *ScholarshipDetailResponse
	var err error
	if _, perr := uuid.Parse(id); perr == nil {
		detail, err = h.svc.GetByID(r.Context(), id)
	} else {
		detail, err = h.svc.GetBySlug(r.Context(), id)
	}
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			response.Error(w, http.StatusNotFound, "scholarship not found")
			return
		}
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	// Non-admin callers see only published scholarships; drafts/archived rows
	// are 404'd so they don't leak existence, and internal_notes is stripped.
	if !isAdmin(r.Context()) {
		if detail.Status != "published" {
			response.Error(w, http.StatusNotFound, "scholarship not found")
			return
		}
		detail.InternalNotes = nil
	}

	if uid, ok := auth.OptionalUserID(r.Context()); ok {
		if set, err := h.favorites.FavoritedScholarshipIDs(r.Context(), uid, []string{detail.ID}); err == nil {
			_, detail.IsFavorited = set[detail.ID]
		}
	}

	response.Success(w, http.StatusOK, detail)
}

func (h *ScholarshipHandler) Get(w http.ResponseWriter, r *http.Request) {
	q := pagination.Parse(r)
	filters := ParseFilters(r.URL.Query())

	// Non-admin callers can only see published rows. Silently narrow the status
	// filter so an attempted ?status=draft returns the public list, not a 403.
	if !isAdmin(r.Context()) {
		filters.Status = "published"
	}

	items, total, err := h.svc.Get(r.Context(), q, filters)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	h.stampFavorited(r.Context(), items)

	response.Success(w, http.StatusOK, pagination.Response[ScholarshipListItem]{
		Items: items,
		Meta:  q.BuildMeta(total),
	})
}

// stampFavorited sets IsFavorited on each item in-place. No-op for anonymous
// requests and on lookup errors — the field defaults to false.
func (h *ScholarshipHandler) stampFavorited(ctx context.Context, items []ScholarshipListItem) {
	uid, ok := auth.OptionalUserID(ctx)
	if !ok || len(items) == 0 {
		return
	}
	ids := make([]string, len(items))
	for i, it := range items {
		ids[i] = it.ID
	}
	set, err := h.favorites.FavoritedScholarshipIDs(ctx, uid, ids)
	if err != nil {
		return
	}
	for i := range items {
		if _, ok := set[items[i].ID]; ok {
			items[i].IsFavorited = true
		}
	}
}

func (h *ScholarshipHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		response.Error(w, http.StatusBadRequest, "query parameter 'q' is required")
		return
	}
	if len(q) > 200 {
		response.Error(w, http.StatusBadRequest, "query too long")
		return
	}

	items, err := h.svc.Search(r.Context(), q)
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	if uid, ok := auth.OptionalUserID(r.Context()); ok && len(items) > 0 {
		ids := make([]string, len(items))
		for i, it := range items {
			ids[i] = it.ID
		}
		if set, err := h.favorites.FavoritedScholarshipIDs(r.Context(), uid, ids); err == nil {
			for i := range items {
				if _, ok := set[items[i].ID]; ok {
					items[i].IsFavorited = true
				}
			}
		}
	}

	response.Success(w, http.StatusOK, pagination.ItemsResponse[ScholarshipSearchResult]{Items: items})
}

func (h *ScholarshipHandler) GetAllLookups(w http.ResponseWriter, r *http.Request) {
	lookups, err := h.svc.GetAllLookups(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, lookups)
}

func (h *ScholarshipHandler) GetEducationLevels(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.GetEducationLevels(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, pagination.ItemsResponse[EducationLevelResponse]{Items: items})
}

func (h *ScholarshipHandler) GetDemographics(w http.ResponseWriter, r *http.Request) {
	items, err := h.svc.GetDemographics(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, pagination.ItemsResponse[DemographicResponse]{Items: items})
}

// BulkUpload handles POST /api/v1/scholarships/bulk: a multipart upload with
// `file` (the CSV) and an optional `status` ("draft" or "published", default
// "draft"). All-or-nothing: any row error returns 400 with every problem by
// row and column, and nothing is inserted. Rows whose slug already exists
// are skipped, not updated.
func (h *ScholarshipHandler) BulkUpload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, bulkimport.MaxCSVBytes)
	if err := r.ParseMultipartForm(bulkimport.MaxCSVBytes); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(w, http.StatusRequestEntityTooLarge, fmt.Sprintf("file exceeds %d bytes", bulkimport.MaxCSVBytes))
			return
		}
		response.Error(w, http.StatusBadRequest, "invalid multipart form")
		return
	}
	// Read status only after the size-capped parse; FormValue on an unparsed
	// request would read the body without the cap.
	status, err := bulkimport.ValidateStatus(r.FormValue("status"))
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		response.Error(w, http.StatusBadRequest, "file is required (multipart field 'file')")
		return
	}
	defer file.Close()
	if header.Size <= 0 {
		response.Error(w, http.StatusBadRequest, "file is empty")
		return
	}

	head := make([]byte, 512)
	n, _ := io.ReadFull(file, head)
	mime := http.DetectContentType(head[:n])
	if !strings.HasPrefix(mime, "text/") && mime != "application/csv" && mime != "application/octet-stream" {
		response.Error(w, http.StatusUnsupportedMediaType, fmt.Sprintf("mime type %s is not allowed (expected CSV)", mime))
		return
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}

	parsed := ParseScholarshipCSV(file, status)
	if len(parsed.Errors) > 0 {
		writeBulkErrors(w, http.StatusBadRequest, bulkimport.CapErrorCount(parsed.Errors))
		return
	}

	res, err := h.svc.BulkUpload(r.Context(), parsed.Rows)
	if err != nil {
		var bulkErr *errs.BulkValidationError
		if errors.As(err, &bulkErr) {
			writeBulkErrors(w, http.StatusBadRequest, bulkErr.Errors)
			return
		}
		var rowErr *bulkRowError
		if errors.As(err, &rowErr) {
			code := http.StatusBadRequest
			msg := rowErr.Err.Error()
			if errors.Is(err, errs.ErrScholarshipSlugTaken) {
				// Another admin created this slug while the upload ran.
				code = http.StatusConflict
				msg = "a scholarship with this slug was created while the upload ran; re-upload to skip it"
			} else if !errors.Is(err, errs.ErrScholarshipProviderNotFound) {
				var refErr *errs.InvalidReferencesError
				if !errors.As(err, &refErr) {
					log.Default().Printf("scholarship bulk upload failed: %v", err)
					response.Error(w, http.StatusInternalServerError, "something went wrong")
					return
				}
			}
			writeBulkErrors(w, code, []errs.RowError{{Row: rowErr.Line, Column: "slug", Message: msg}})
			return
		}
		log.Default().Printf("scholarship bulk upload failed: %v", err)
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, res)
}

// writeBulkErrors writes the {created, skipped_existing, errors[]} envelope
// the university and college bulk endpoints use for failures.
func writeBulkErrors(w http.ResponseWriter, code int, rowErrs []errs.RowError) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(&BulkUploadResponse{Errors: rowErrs})
}
