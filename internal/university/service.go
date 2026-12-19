package university

import (
	"context"
	"errors"
	"log"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"fmu-backend/internal/auth"
	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/bulkimport"
	"fmu-backend/internal/pagination"
	"fmu-backend/internal/profilefields"
	"fmu-backend/internal/richtext"
	"fmu-backend/internal/taxonomy"
)

type UniversityService interface {
	Create(ctx context.Context, req *CreateUniversityRequest) (*CreateUniversityResponse, error)
	Patch(ctx context.Context, id string, req *PatchUniversityRequest) (*CreateUniversityResponse, error)
	Get(ctx context.Context, q pagination.Query, f Filters) ([]UniversityListItem, int64, error)
	GetByID(ctx context.Context, id string) (*UniversityDetailResponse, error)
	Search(ctx context.Context, q string) ([]UniversitySearchResult, error)
	RepresentedIDs(ctx context.Context, ids []string) (map[string]struct{}, error)
	Stats(ctx context.Context) (*StatsResponse, error)
	Publish(ctx context.Context, id string) (*CreateUniversityResponse, error)
	GetMajors(ctx context.Context) ([]MajorResponse, error)
	GetDegreeLevels(ctx context.Context) ([]DegreeLevelResponse, error)
	GetStudyFormats(ctx context.Context) ([]StudyFormatResponse, error)
	GetSpecialAffiliations(ctx context.Context) ([]SpecialAffiliationResponse, error)
	GetAthletics(ctx context.Context) ([]AthleticResponse, error)
	GetSupportServices(ctx context.Context) ([]SupportServiceResponse, error)
	GetAllLookups(ctx context.Context) (*AllLookupsResponse, error)
	BulkUpload(ctx context.Context, status string, rows []bulkimport.ParsedRow) (*BulkUploadResponse, error)
}

type universityService struct {
	repo UniversityRepository
}

func NewUniversityService(repo UniversityRepository) UniversityService {
	return &universityService{
		repo: repo,
	}
}

func (s *universityService) Create(ctx context.Context, req *CreateUniversityRequest) (*CreateUniversityResponse, error) {
	// When saving as a draft, only `name` and `slug` are required. The
	// CreateUniversityRequest struct has `validate:"required"` on many other
	// fields, so we run a second, narrower validation pass here for drafts.
	if req.Status == "draft" {
		if err := validateDraftUniversity(req); err != nil {
			return nil, err
		}
	}
	req.Overview = richtext.Sanitize(req.Overview)
	req.Fields.Normalize()
	if req.Status != "draft" {
		if missing := requiredForPublish(publishInput{
			Name: req.Name, Slug: req.Slug, Excerpt: req.Excerpt, Overview: req.Overview,
			Country: req.Country, City: req.City, Website: req.Website,
			Ownership: deref(req.Ownership), Category: deref(req.InstitutionCategory),
			Sources: sourcesLen(req.Sources), LastVerified: deref(req.LastVerifiedOn),
		}); len(missing) > 0 {
			return nil, &errs.PublishValidationError{Fields: missing}
		}
	}

	row, err := s.repo.Create(ctx, toCreateUniversityParams(req), lookupIDs{
		DegreeLevelIDs:        req.DegreeLevelIDs,
		MajorIDs:              req.MajorIDs,
		StudyFormatIDs:        req.StudyFormatIDs,
		SpecialAffiliationIDs: req.SpecialAffiliationIDs,
		AthleticIDs:           req.AthleticIDs,
		SupportServiceIDs:     req.SupportServiceIDs,
	}, req.Fields.Sets(suppliedBy(ctx)))
	if err != nil {
		log.Default().Printf("failed to create university: %v", err)
		return nil, err
	}

	return s.withProfile(ctx, toCreateUniversityResponse(row), true)
}

// withProfile loads the profile fields into a response. editor keeps the
// fields only editors see (draft FAQs, internal notes, enquiry email).
func (s *universityService) withProfile(ctx context.Context, res *CreateUniversityResponse, editor bool) (*CreateUniversityResponse, error) {
	view, err := s.repo.Profile(ctx, res.ID)
	if err != nil {
		return nil, err
	}
	if !editor {
		view.Public()
	}
	res.View = view
	return res, nil
}

// isEditor: admins, and the representative of this university.
func isEditor(ctx context.Context, id string) bool {
	c, err := auth.ClaimsFromContext(ctx)
	if err != nil {
		return false
	}
	return c.Role == auth.RoleAdmin || (c.Role == auth.RoleRepresentative && c.RepresentativeUniversityID == id)
}

func suppliedBy(ctx context.Context) string {
	if c, err := auth.ClaimsFromContext(ctx); err == nil && c.Role == auth.RoleRepresentative {
		return "institution_representative"
	}
	return "fmu_research"
}

func sourcesLen[T any](p *[]T) int {
	if p == nil {
		return 0
	}
	return len(*p)
}

// publishInput is what the publish rule looks at.
type publishInput struct {
	Name, Slug, Excerpt, Overview, Country, City, Website string
	Ownership, Category, LastVerified                     string
	Sources                                               int
}

// requiredForPublish is the 2026-12-20 rule: name, slug, excerpt, overview,
// country, city, website, ownership, institution category, at least one
// source and the last verified date. Everything else is optional, and an
// empty field is hidden on the page rather than shown as "N/A".
func requiredForPublish(p publishInput) []string {
	var missing []string
	check := func(field, v string) {
		if strings.TrimSpace(v) == "" {
			missing = append(missing, field)
		}
	}
	check("name", p.Name)
	check("slug", p.Slug)
	check("excerpt", p.Excerpt)
	check("overview", p.Overview)
	check("country", p.Country)
	check("city", p.City)
	check("website", p.Website)
	check("ownership", p.Ownership)
	check("institution_category", p.Category)
	if p.Sources == 0 {
		missing = append(missing, "sources")
	}
	check("last_verified_on", p.LastVerified)
	return missing
}

// validateDraftUniversity rejects drafts that are missing the only two
// fields a draft must carry (name and slug). All other fields may be left
// blank; the publish endpoint re-validates the full required-field set
// before flipping status to "published".
func validateDraftUniversity(req *CreateUniversityRequest) error {
	var missing []string
	if req.Name == "" {
		missing = append(missing, "name")
	}
	if req.Slug == "" {
		missing = append(missing, "slug")
	}
	if len(missing) > 0 {
		return &errs.PublishValidationError{Fields: missing}
	}
	return nil
}

func (s *universityService) Publish(ctx context.Context, id string) (*CreateUniversityResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, errs.ErrNotFound
		}
		log.Default().Printf("get university %s for publish: %v", id, err)
		return nil, err
	}
	view, err := s.repo.Profile(ctx, id)
	if err != nil {
		return nil, err
	}
	if missing := requiredFieldsForPublish(row, view); len(missing) > 0 {
		return nil, &errs.PublishValidationError{Fields: missing}
	}
	published, err := s.repo.Publish(ctx, id)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrNotFound
		}
		log.Default().Printf("publish university %s: %v", id, err)
		return nil, err
	}
	return s.withProfile(ctx, toCreateUniversityResponse(published), true)
}

// requiredFieldsForPublish mirrors the `validate:"required"` tags on
// CreateUniversityRequest. Mirroring (not reusing the validator) keeps the
// publish check robust against future DTO tweaks that drop a required tag —
// the publish check stays tied to "this row must be presentable to the
// public".
func requiredFieldsForPublish(u sqlc.University, v *profilefields.View) []string {
	return requiredForPublish(publishInput{
		Name: u.Name, Slug: u.Slug, Excerpt: deref(u.Excerpt), Overview: deref(u.Overview),
		Country: deref(u.Country), City: deref(u.City), Website: deref(u.Website),
		Ownership: v.Ownership, Category: v.InstitutionCategory,
		Sources: len(v.Sources), LastVerified: deref(v.LastVerifiedOn),
	})
}

func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func (s *universityService) Patch(ctx context.Context, id string, req *PatchUniversityRequest) (*CreateUniversityResponse, error) {
	if claims, err := auth.ClaimsFromContext(ctx); err == nil && claims.Role == auth.RoleRepresentative {
		if req.Name != nil || req.Slug != nil {
			return nil, errs.ErrRepCannotChangeNameOrSlug
		}
		fmuOnly := req.Fields.FMUOnly()
		if req.IsFeatured != nil {
			fmuOnly = append(fmuOnly, "is_featured")
		}
		if req.IsPopular != nil {
			fmuOnly = append(fmuOnly, "is_popular")
		}
		if len(fmuOnly) > 0 {
			return nil, &RepFieldsError{Fields: fmuOnly}
		}
	}
	req.Overview = richtext.SanitizePtr(req.Overview)
	req.Fields.Normalize()
	req.SuppliedBy = suppliedBy(ctx)

	row, err := s.repo.Patch(ctx, id, req)
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, errs.ErrNotFound
		}
		log.Default().Printf("failed to patch university %s: %v", id, err)
		return nil, err
	}

	return s.withProfile(ctx, toCreateUniversityResponse(row), true)
}

// RepFieldsError: a representative sent FMU-only fields.
type RepFieldsError struct {
	Fields []string
}

func (e *RepFieldsError) Error() string {
	return errs.ErrRepFieldNotEditable.Error() + ": " + strings.Join(e.Fields, ", ")
}

func (e *RepFieldsError) Unwrap() error { return errs.ErrRepFieldNotEditable }

func (s *universityService) Get(ctx context.Context, q pagination.Query, f Filters) ([]UniversityListItem, int64, error) {
	rows, total, err := s.repo.Get(ctx, q, f)
	if err != nil {
		log.Default().Printf("failed to list universities: %v", err)
		return nil, 0, err
	}
	items := make([]UniversityListItem, len(rows))
	for i, row := range rows {
		items[i] = toUniversityListItem(row)
	}
	return items, total, nil
}

func (s *universityService) GetByID(ctx context.Context, id string) (*UniversityDetailResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errs.ErrNotFound
		}
		// Bad UUIDs are rejected by the cast before any row scan, so we
		// get 22P02 (invalid_text_representation) instead of ErrNoRows.
		// Treat both as not-found so the handler returns 404.
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return nil, errs.ErrNotFound
		}
		log.Default().Printf("failed to get university %s: %v", id, err)
		return nil, err
	}

	degreeLevels, err := s.repo.GetUniversityDegreeLevels(ctx, id)
	if err != nil {
		return nil, err
	}
	majors, err := s.repo.GetUniversityMajors(ctx, id)
	if err != nil {
		return nil, err
	}
	studyFormats, err := s.repo.GetUniversityStudyFormats(ctx, id)
	if err != nil {
		return nil, err
	}
	specialAffiliations, err := s.repo.GetUniversitySpecialAffiliations(ctx, id)
	if err != nil {
		return nil, err
	}
	athletics, err := s.repo.GetUniversityAthletics(ctx, id)
	if err != nil {
		return nil, err
	}
	supportServices, err := s.repo.GetUniversitySupportServices(ctx, id)
	if err != nil {
		return nil, err
	}

	res := toUniversityDetailResponse(row, degreeLevels, majors, studyFormats, specialAffiliations, athletics, supportServices)
	if _, err := s.withProfile(ctx, &res.CreateUniversityResponse, isEditor(ctx, id)); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *universityService) GetMajors(ctx context.Context) ([]MajorResponse, error) {
	rows, err := s.repo.GetMajors(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]MajorResponse, len(rows))
	for i, row := range rows {
		out[i] = MajorResponse{ID: row.ID, Name: row.Name}
	}
	return out, nil
}

func (s *universityService) GetDegreeLevels(ctx context.Context) ([]DegreeLevelResponse, error) {
	rows, err := s.repo.GetDegreeLevels(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]DegreeLevelResponse, len(rows))
	for i, row := range rows {
		out[i] = DegreeLevelResponse{ID: row.ID, Name: row.Name}
	}
	// The shared level order (foundation first, short courses last), not
	// alphabetical.
	sort.SliceStable(out, func(i, j int) bool {
		return taxonomy.DegreeLevelPosition(out[i].Name) < taxonomy.DegreeLevelPosition(out[j].Name)
	})
	return out, nil
}

func (s *universityService) GetStudyFormats(ctx context.Context) ([]StudyFormatResponse, error) {
	rows, err := s.repo.GetStudyFormats(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]StudyFormatResponse, len(rows))
	for i, row := range rows {
		out[i] = StudyFormatResponse{ID: row.ID, Name: row.Name}
	}
	return out, nil
}

func (s *universityService) GetSpecialAffiliations(ctx context.Context) ([]SpecialAffiliationResponse, error) {
	rows, err := s.repo.GetSpecialAffiliations(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SpecialAffiliationResponse, len(rows))
	for i, row := range rows {
		out[i] = SpecialAffiliationResponse{ID: row.ID, Name: row.Name}
	}
	return out, nil
}

func (s *universityService) GetAthletics(ctx context.Context) ([]AthleticResponse, error) {
	rows, err := s.repo.GetAthletics(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]AthleticResponse, len(rows))
	for i, row := range rows {
		out[i] = AthleticResponse{ID: row.ID, Name: row.Name}
	}
	return out, nil
}

func (s *universityService) GetSupportServices(ctx context.Context) ([]SupportServiceResponse, error) {
	rows, err := s.repo.GetSupportServices(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]SupportServiceResponse, len(rows))
	for i, row := range rows {
		out[i] = SupportServiceResponse{ID: row.ID, Name: row.Name}
	}
	return out, nil
}

func (s *universityService) Search(ctx context.Context, q string) ([]UniversitySearchResult, error) {
	rows, err := s.repo.Search(ctx, q)
	if err != nil {
		log.Default().Printf("search universities q=%q: %v", q, err)
		return nil, err
	}
	items := make([]UniversitySearchResult, len(rows))
	for i, row := range rows {
		items[i] = toUniversitySearchResult(row)
	}
	return items, nil
}

func (s *universityService) RepresentedIDs(ctx context.Context, ids []string) (map[string]struct{}, error) {
	set, err := s.repo.RepresentedIDs(ctx, ids)
	if err != nil {
		log.Default().Printf("failed to list represented university ids: %v", err)
		return nil, err
	}
	return set, nil
}

func (s *universityService) Stats(ctx context.Context) (*StatsResponse, error) {
	stats, err := s.repo.Stats(ctx)
	if err != nil {
		log.Default().Printf("stats universities: %v", err)
		return nil, err
	}
	return &StatsResponse{
		TotalUniversities: stats.TotalUniversities,
		TotalCountries:    stats.TotalCountries,
		TotalFeatured:     stats.TotalFeatured,
		TotalPopular:      stats.TotalPopular,
	}, nil
}

func (s *universityService) GetAllLookups(ctx context.Context) (*AllLookupsResponse, error) {
	majors, err := s.GetMajors(ctx)
	if err != nil {
		return nil, err
	}
	degreeLevels, err := s.GetDegreeLevels(ctx)
	if err != nil {
		return nil, err
	}
	studyFormats, err := s.GetStudyFormats(ctx)
	if err != nil {
		return nil, err
	}
	specialAffiliations, err := s.GetSpecialAffiliations(ctx)
	if err != nil {
		return nil, err
	}
	athletics, err := s.GetAthletics(ctx)
	if err != nil {
		return nil, err
	}
	supportServices, err := s.GetSupportServices(ctx)
	if err != nil {
		return nil, err
	}
	return &AllLookupsResponse{
		Majors:              majors,
		DegreeLevels:        degreeLevels,
		StudyFormats:        studyFormats,
		SpecialAffiliations: specialAffiliations,
		Athletics:           athletics,
		SupportServices:     supportServices,
	}, nil
}

// BulkUpload ingests a stream of already-parsed CSV rows, resolves name
// lookups, drops rows whose slug is already in the DB, and inserts the
// remainder inside a single transaction.
//
// Failure model:
//   - Any row that didn't survive parsing (parse errors) is excluded here —
//     the caller passed them in via errs.BulkValidationError and the handler
//     already returned 400.
//   - Any row whose name lookups fail is excluded and surfaces a new row
//     error — all-or-nothing means we then refuse the whole upload.
//   - Rows whose slug already exists are silently skipped (idempotency for
//     the "append rows and re-upload" admin workflow).
//   - Rows we try to insert but get ON CONFLICT DO NOTHING'd (because
//     another admin wrote the same slug in between our check and our
//     insert) bump the skipped_existing count, not created.
//
// Returns a *BulkUploadResponse describing what actually happened.
func (s *universityService) BulkUpload(ctx context.Context, status string, rows []bulkimport.ParsedRow) (*BulkUploadResponse, error) {
	if len(rows) == 0 {
		return &BulkUploadResponse{Created: 0, SkippedExisting: 0, Errors: []RowError{}}, nil
	}

	// 1) Resolve every pipe-separated name list to UUIDs in one DB round-trip
	//    per lookup table. Unknown names reject the whole upload.
	validDegreeLevels, err := s.nameLookup(ctx, func(ctx context.Context) ([]namedLookup, error) {
		rows, err := s.repo.GetDegreeLevels(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]namedLookup, len(rows))
		for i, r := range rows {
			out[i] = namedLookup{ID: r.ID, Name: r.Name}
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	validMajors, err := s.nameLookup(ctx, func(ctx context.Context) ([]namedLookup, error) {
		rows, err := s.repo.GetMajors(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]namedLookup, len(rows))
		for i, r := range rows {
			out[i] = namedLookup{ID: r.ID, Name: r.Name}
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}
	validStudyFormats, err := s.nameLookup(ctx, func(ctx context.Context) ([]namedLookup, error) {
		rows, err := s.repo.GetStudyFormats(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]namedLookup, len(rows))
		for i, r := range rows {
			out[i] = namedLookup{ID: r.ID, Name: r.Name}
		}
		return out, nil
	})
	if err != nil {
		return nil, err
	}

	if nameErrs := bulkimport.ResolveNames(rows, validDegreeLevels, validMajors, validStudyFormats); len(nameErrs) > 0 {
		return nil, &errs.BulkValidationError{Errors: bulkimport.CapErrorCount(nameErrs)}
	}

	// 2) Idempotency: drop rows whose slug is already in the DB.
	slugs := make([]string, len(rows))
	for i, row := range rows {
		slugs[i] = row.Slug
	}
	existing, err := s.repo.ListExistingSlugs(ctx, slugs)
	if err != nil {
		return nil, err
	}
	existingSet := make(map[string]struct{}, len(existing))
	for _, s := range existing {
		existingSet[s] = struct{}{}
	}

	var (
		toInsert        []bulkimport.ParsedRow
		skippedExisting int
	)
	for _, row := range rows {
		if _, dup := existingSet[row.Slug]; dup {
			skippedExisting++
			continue
		}
		toInsert = append(toInsert, row)
	}

	// 3) Build plans for the repository. The lookup IDs are now UUIDs that
	//    the repository's junction helpers will wire up after each row
	//    lands.
	plans := make([]bulkInsertPlan, 0, len(toInsert))
	for _, row := range toInsert {
		plans = append(plans, bulkInsertPlan{
			params: toCreateUniversityParams(parsedRowToRequest(row)),
			lookupIDs: lookupIDs{
				DegreeLevelIDs: row.DegreeLevelIDs,
				MajorIDs:       row.MajorIDs,
				StudyFormatIDs: row.StudyFormatIDs,
			},
			extra: row.Profile.Sets(suppliedBy(ctx)),
		})
	}

	inserted, err := s.repo.BulkInsertUniversities(ctx, plans)
	if err != nil {
		return nil, err
	}

	// 4) Reconcile: rows we tried to insert but were skipped by ON CONFLICT
	//    (another admin landed the same slug between our SELECT and our
	//    INSERT) bump skipped_existing, not created.
	actuallyInserted := len(inserted)
	raceSkipped := len(plans) - actuallyInserted

	return &BulkUploadResponse{
		Created:         actuallyInserted,
		SkippedExisting: skippedExisting + raceSkipped,
		Errors:          []RowError{},
	}, nil
}

// nameLookup fetches a lookup table and returns a lowercase-name → id map
// for bulkimport.ResolveNames. Centralized so the three calls share one
// place to handle errors / sort / dedupe.
func (s *universityService) nameLookup(
	ctx context.Context,
	fetch func(ctx context.Context) ([]namedLookup, error),
) (map[string]string, error) {
	rows, err := fetch(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[strings.ToLower(r.Name)] = r.ID
	}
	// Names from before the 2026-12-20 renames ("Associate", "Business")
	// keep working in CSV files.
	taxonomy.AddLegacyNames(out)
	return out, nil
}

// namedLookup is the tiny projection nameLookup needs from each sqlc type.
// sqlc.DegreeLevel, sqlc.Major, and sqlc.StudyFormat all have ID + Name
// fields, so they convert directly.
type namedLookup struct {
	ID   string
	Name string
}

// parsedRowToRequest converts a bulkimport.ParsedRow into the
// CreateUniversityRequest the repository expects. Lives here so the bulk
// package doesn't need to import the university DTOs (which would cycle).
func parsedRowToRequest(row bulkimport.ParsedRow) *CreateUniversityRequest {
	return &CreateUniversityRequest{
		Name:                     row.Name,
		Slug:                     row.Slug,
		Overview:                 row.Overview,
		Excerpt:                  row.Excerpt,
		Country:                  row.Country,
		Continent:                row.Continent,
		State:                    row.State,
		City:                     row.City,
		FullLocation:             row.FullLocation,
		Zipcode:                  row.Zipcode,
		CoverImage:               row.CoverImage,
		Logo:                     row.Logo,
		InstitutionType:          row.InstitutionType,
		CampusSetting:            row.CampusSetting,
		InStateTuition:           row.InStateTuition,
		OutOfStateTuition:        row.OutOfStateTuition,
		InternationalTuition:     row.InternationalTuition,
		TuitionMin:               row.TuitionMin,
		TuitionMax:               row.TuitionMax,
		NeedBasedAid:             row.NeedBasedAid,
		MeritScholarships:        row.MeritScholarships,
		WorkStudy:                row.WorkStudy,
		NoApplicationFee:         row.NoApplicationFee,
		AcceptanceRate:           row.AcceptanceRate,
		TestingPolicy:            row.TestingPolicy,
		SatRange:                 row.SatRange,
		ActRange:                 row.ActRange,
		OnCampusHousing:          row.OnCampusHousing,
		FreshmenRequiredOnCampus: row.FreshmenRequiredOnCampus,
		ContactEmail:             row.ContactEmail,
		ContactPhone:             row.ContactPhone,
		Website:                  row.Website,
		AvgHighSchoolGpa:         row.AvgHighSchoolGpa,
		FoundedYear:              row.FoundedYear,
		CampusSize:               row.CampusSize,
		GalleryImages:            row.GalleryImages,
		IsPopular:                row.IsPopular,
		IsFeatured:               row.IsFeatured,
		MapsUrl:                  row.MapsUrl,
		FullAddress:              row.FullAddress,
		EmploymentRate:           row.EmploymentRate,
		ResearchOutput:           row.ResearchOutput,
		HousingType:              row.HousingType,
		SeoTitle:                 row.SeoTitle,
		SeoDescription:           row.SeoDescription,
		Status:                   row.Status,
		DegreeLevelIDs:           row.DegreeLevelIDs,
		MajorIDs:                 row.MajorIDs,
		StudyFormatIDs:           row.StudyFormatIDs,
	}
}
