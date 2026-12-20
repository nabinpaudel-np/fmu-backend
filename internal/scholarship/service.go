package scholarship

import (
	"context"
	"errors"
	"log"
	"strings"

	"fmu-backend/internal/bulkimport"
	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
	"fmu-backend/internal/richtext"
)

type ScholarshipService interface {
	Create(ctx context.Context, req *CreateScholarshipRequest) (*ScholarshipResponse, error)
	BulkUpload(ctx context.Context, rows []ParsedScholarshipRow) (*BulkUploadResponse, error)
	Update(ctx context.Context, id string, req *UpdateScholarshipRequest) (*ScholarshipResponse, error)
	Delete(ctx context.Context, id string) error
	Get(ctx context.Context, q pagination.Query, f Filters) ([]ScholarshipListItem, int64, error)
	GetByID(ctx context.Context, id string) (*ScholarshipDetailResponse, error)
	GetBySlug(ctx context.Context, slug string) (*ScholarshipDetailResponse, error)
	Search(ctx context.Context, q string) ([]ScholarshipSearchResult, error)
	Publish(ctx context.Context, id string) (*ScholarshipResponse, error)
	GetAllLookups(ctx context.Context) (*AllScholarshipLookupsResponse, error)
	GetEducationLevels(ctx context.Context) ([]EducationLevelResponse, error)
	GetDemographics(ctx context.Context) ([]DemographicResponse, error)
}

type scholarshipService struct {
	repo ScholarshipRepository
}

func NewScholarshipService(repo ScholarshipRepository) ScholarshipService {
	return &scholarshipService{repo: repo}
}

func (s *scholarshipService) Create(ctx context.Context, req *CreateScholarshipRequest) (*ScholarshipResponse, error) {
	// Any save needs title + slug. Everything else is checked only when the
	// create also publishes (status "published", or no status).
	if err := validateDraftScholarship(req); err != nil {
		return nil, err
	}

	// Rich text editor output is sanitized on the server (overview and FAQ
	// answers).
	req.Overview = richtext.Sanitize(req.Overview)
	req.Faqs = sanitizeFAQs(req.Faqs)

	// Store the derived funding type when the admin doesn't pick one, so the
	// list filter (which reads the column) sees the same value as the page.
	if req.FundingType == "" {
		req.FundingType = deriveFundingType(req.Coverage)
	}

	st := pageState{
		Coverage:             req.Coverage,
		FundingType:          req.FundingType,
		NationalityScope:     req.NationalityScope,
		NationalityCountries: req.NationalityCountries,
		DeadlineTimezone:     req.DeadlineTimezone,
	}
	warnings := fixPageState(&st)
	req.FundingType = st.FundingType
	req.NationalityCountries = st.NationalityCountries

	problems := validatePageState(st)
	if statusOrDefault(req.Status) == "published" {
		var missing FieldErrors
		for _, f := range missingForPublish(req.Title, req.Slug, req.Description, req.AwardAmount) {
			missing = append(missing, FieldError{f, "is required to publish"})
		}
		if all := append(missing, problems...); len(all) > 0 {
			return nil, all
		}
	}
	warnings = append(warnings, beforePublish(problems)...)

	row, err := s.repo.Create(ctx, toCreateScholarshipParams(req), lookupIDs{
		EducationLevelIDs:     req.EducationLevelIDs,
		MajorIDs:              req.MajorIDs,
		DemographicIDs:        req.DemographicIDs,
		HostUniversityIDs:     req.HostUniversityIDs,
		RelatedScholarshipIDs: req.RelatedScholarshipIDs,
		RelatedProgramIDs:     req.RelatedProgramIDs,
	})
	if err != nil {
		log.Default().Printf("failed to create scholarship: %v", err)
		return nil, err
	}
	res := toScholarshipResponse(row)
	res.Warnings = warnings
	return res, nil
}

// beforePublish turns cross-field problems into save warnings.
func beforePublish(problems FieldErrors) []FieldError {
	out := make([]FieldError, len(problems))
	for i, p := range problems {
		out[i] = FieldError{p.Field, p.Message + " (fix before publishing)"}
	}
	return out
}

func validateDraftScholarship(req *CreateScholarshipRequest) error {
	var missing []string
	if req.Title == "" {
		missing = append(missing, "title")
	}
	if req.Slug == "" {
		missing = append(missing, "slug")
	}
	if len(missing) > 0 {
		return &errs.PublishValidationError{Fields: missing}
	}
	return nil
}

func (s *scholarshipService) Update(ctx context.Context, id string, req *UpdateScholarshipRequest) (*ScholarshipResponse, error) {
	if (req.Title != nil && *req.Title == "") || (req.Slug != nil && *req.Slug == "") {
		var missing []string
		if req.Title != nil && *req.Title == "" {
			missing = append(missing, "title")
		}
		if req.Slug != nil && *req.Slug == "" {
			missing = append(missing, "slug")
		}
		return nil, &errs.PublishValidationError{Fields: missing}
	}

	var warnings []FieldError
	if req.touchesPageState() {
		current, err := s.repo.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		syncDerivedFundingType(current, req)
		st := mergePageState(current, req)
		before := st
		warnings = fixPageState(&st)
		if st.FundingType != before.FundingType {
			req.FundingType = &st.FundingType
		}
		if len(st.NationalityCountries) != len(before.NationalityCountries) {
			req.NationalityCountries = &st.NationalityCountries
		}
		warnings = append(warnings, beforePublish(validatePageState(st))...)
	}

	req.Overview = richtext.SanitizePtr(req.Overview)
	if req.Faqs != nil {
		v := sanitizeFAQs(*req.Faqs)
		req.Faqs = &v
	}

	row, err := s.repo.Patch(ctx, id, req)
	if err != nil {
		log.Default().Printf("failed to update scholarship %s: %v", id, err)
		return nil, err
	}
	res := toScholarshipResponse(row)
	res.Warnings = warnings
	return res, nil
}

func (s *scholarshipService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		log.Default().Printf("failed to delete scholarship %s: %v", id, err)
		return err
	}
	return nil
}

func (s *scholarshipService) Get(ctx context.Context, q pagination.Query, f Filters) ([]ScholarshipListItem, int64, error) {
	items, total, err := s.repo.Get(ctx, q, f)
	if err != nil {
		log.Default().Printf("failed to list scholarships: %v", err)
		return nil, 0, err
	}
	return items, total, nil
}

func (s *scholarshipService) GetByID(ctx context.Context, id string) (*ScholarshipDetailResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if !errors.Is(err, errs.ErrNotFound) {
			log.Default().Printf("failed to get scholarship %s: %v", id, err)
		}
		return nil, err
	}
	return s.buildDetail(ctx, row)
}

func (s *scholarshipService) GetBySlug(ctx context.Context, slug string) (*ScholarshipDetailResponse, error) {
	row, err := s.repo.GetBySlug(ctx, slug)
	if err != nil {
		if !errors.Is(err, errs.ErrNotFound) {
			log.Default().Printf("failed to get scholarship by slug %s: %v", slug, err)
		}
		return nil, err
	}
	return s.buildDetail(ctx, row)
}

// relatedLimit caps the auto-matched "Related" block.
const relatedLimit = 4

func (s *scholarshipService) buildDetail(ctx context.Context, row sqlc.Scholarship) (*ScholarshipDetailResponse, error) {
	id := row.ID

	educationLevels, err := s.repo.GetScholarshipEducationLevels(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load scholarship education levels %s: %v", id, err)
		return nil, err
	}
	majors, err := s.repo.GetScholarshipMajors(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load scholarship majors %s: %v", id, err)
		return nil, err
	}
	demographics, err := s.repo.GetScholarshipDemographics(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load scholarship demographics %s: %v", id, err)
		return nil, err
	}

	detail := toScholarshipDetailResponse(row, educationLevels, majors, demographics)

	hosts, err := s.repo.GetScholarshipHostUniversities(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load scholarship host universities %s: %v", id, err)
		return nil, err
	}
	detail.HostUniversities = toLookupItems(hosts, func(h sqlc.GetScholarshipHostUniversitiesRow) HostUniversityResponse {
		return HostUniversityResponse{ID: h.ID, Name: h.Name, Slug: h.Slug, Logo: h.Logo, Country: h.Country}
	})

	related, err := s.repo.GetScholarshipRelatedScholarships(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load related scholarships %s: %v", id, err)
		return nil, err
	}
	if len(related) == 0 {
		// Related items are a nice-to-have: a failed auto-match shouldn't
		// fail the whole page.
		if similar, serr := s.repo.GetSimilarScholarships(ctx, id, relatedLimit); serr == nil {
			related = similar
			detail.RelatedScholarshipsAuto = len(similar) > 0
		} else {
			log.Default().Printf("failed to auto-match related scholarships %s: %v", id, serr)
		}
	}
	if related == nil {
		related = []RelatedScholarshipResponse{}
	}
	detail.RelatedScholarships = related

	programs, err := s.repo.GetScholarshipRelatedPrograms(ctx, id)
	if err != nil {
		log.Default().Printf("failed to load related programs %s: %v", id, err)
		return nil, err
	}
	detail.RelatedPrograms = toLookupItems(programs, func(p sqlc.GetScholarshipRelatedProgramsRow) RelatedProgramResponse {
		return RelatedProgramResponse{ID: p.ID, Title: p.Title}
	})

	return detail, nil
}

// touchesPageState reports whether a PATCH changes any cross-validated field.
func (req *UpdateScholarshipRequest) touchesPageState() bool {
	return req.Coverage != nil || req.FundingType != nil || req.NationalityScope != nil ||
		req.NationalityCountries != nil || req.DeadlineTimezone != nil
}

// syncDerivedFundingType keeps an auto-derived funding type in step with the
// coverage rows. It re-derives when the PATCH clears funding_type, or changes
// coverage while the stored value was itself derived (or empty). A funding
// type the admin picked by hand is left alone (and still validated).
func syncDerivedFundingType(current sqlc.Scholarship, req *UpdateScholarshipRequest) {
	oldCoverage := unmarshalJSONList[CoverageItem](current.Coverage)
	newCoverage := oldCoverage
	if req.Coverage != nil {
		newCoverage = *req.Coverage
	}
	stored := derefString(current.FundingType)

	switch {
	case req.FundingType != nil && *req.FundingType == "":
	case req.FundingType == nil && req.Coverage != nil && (stored == "" || stored == deriveFundingType(oldCoverage)):
	default:
		return
	}
	derived := deriveFundingType(newCoverage)
	req.FundingType = &derived
}

// rowPageState is the cross-validated fields of a stored row.
func rowPageState(row sqlc.Scholarship) pageState {
	return pageState{
		Coverage:             unmarshalJSONList[CoverageItem](row.Coverage),
		FundingType:          derefString(row.FundingType),
		NationalityScope:     derefString(row.NationalityScope),
		NationalityCountries: row.NationalityCountries,
		DeadlineTimezone:     derefString(row.DeadlineTimezone),
	}
}

// mergePageState overlays a PATCH on the stored row.
func mergePageState(current sqlc.Scholarship, req *UpdateScholarshipRequest) pageState {
	st := rowPageState(current)
	if req.Coverage != nil {
		st.Coverage = *req.Coverage
	}
	if req.FundingType != nil {
		st.FundingType = *req.FundingType
	}
	if req.NationalityScope != nil {
		st.NationalityScope = *req.NationalityScope
	}
	if req.NationalityCountries != nil {
		st.NationalityCountries = *req.NationalityCountries
	}
	if req.DeadlineTimezone != nil {
		st.DeadlineTimezone = *req.DeadlineTimezone
	}
	return st
}

func (s *scholarshipService) Search(ctx context.Context, q string) ([]ScholarshipSearchResult, error) {
	rows, err := s.repo.Search(ctx, q)
	if err != nil {
		log.Default().Printf("failed to search scholarships: %v", err)
		return nil, err
	}
	items := make([]ScholarshipSearchResult, len(rows))
	for i, row := range rows {
		items[i] = toScholarshipSearchResult(row)
	}
	return items, nil
}

func (s *scholarshipService) Publish(ctx context.Context, id string) (*ScholarshipResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if missing := requiredFieldsForScholarshipPublish(row); len(missing) > 0 {
		return nil, &errs.PublishValidationError{Fields: missing}
	}
	if fe := validatePageState(rowPageState(row)); len(fe) > 0 {
		return nil, fe
	}
	published, err := s.repo.Publish(ctx, id)
	if err != nil {
		log.Default().Printf("publish scholarship %s: %v", id, err)
		return nil, err
	}
	return toScholarshipResponse(published), nil
}

// requiredFieldsForScholarshipPublish mirrors the `validate:"required"` tags on
// CreateScholarshipRequest: a public scholarship must have title, slug,
// description, and award_amount.
func requiredFieldsForScholarshipPublish(sc sqlc.Scholarship) []string {
	return missingForPublish(sc.Title, sc.Slug, sc.Description, sc.AwardAmount)
}

// missingForPublish lists the fields a public scholarship must have.
func missingForPublish(title, slug, description, awardAmount string) []string {
	var missing []string
	for _, f := range []struct{ name, v string }{
		{"title", title}, {"slug", slug}, {"description", description}, {"award_amount", awardAmount},
	} {
		if strings.TrimSpace(f.v) == "" {
			missing = append(missing, f.name)
		}
	}
	return missing
}

func (s *scholarshipService) GetAllLookups(ctx context.Context) (*AllScholarshipLookupsResponse, error) {
	educationLevels, err := s.repo.GetEducationLevels(ctx)
	if err != nil {
		log.Default().Printf("failed to load education levels: %v", err)
		return nil, err
	}
	demographics, err := s.repo.GetDemographics(ctx)
	if err != nil {
		log.Default().Printf("failed to load demographics: %v", err)
		return nil, err
	}
	majors, err := s.repo.GetMajors(ctx)
	if err != nil {
		log.Default().Printf("failed to load majors: %v", err)
		return nil, err
	}

	return &AllScholarshipLookupsResponse{
		EducationLevels: toLookupItems(educationLevels, func(e sqlc.EducationLevel) EducationLevelResponse {
			return EducationLevelResponse{ID: e.ID, Name: e.Name}
		}),
		Demographics: toLookupItems(demographics, func(d sqlc.Demographic) DemographicResponse {
			return DemographicResponse{ID: d.ID, Name: d.Name}
		}),
		Majors: toLookupItems(majors, func(m sqlc.Major) MajorResponse {
			return MajorResponse{ID: m.ID, Name: m.Name}
		}),
		ProviderTypes:       providerTypes,
		CoverageItems:       coverageItemOptions,
		CoverageStatuses:    coverageStatusOptions,
		FundingTypes:        fundingTypeOptions,
		NationalityScopes:   nationalityScopeOptions,
		DeadlineTypes:       deadlineTypeOptions,
		ApplicationStatuses: applicationStatusOptions,
		ApplicationTypes:    applicationTypeOptions,
		DocumentTypes:       documentTypeOptions,
	}, nil
}

func (s *scholarshipService) GetEducationLevels(ctx context.Context) ([]EducationLevelResponse, error) {
	rows, err := s.repo.GetEducationLevels(ctx)
	if err != nil {
		log.Default().Printf("failed to load education levels: %v", err)
		return nil, err
	}
	return toLookupItems(rows, func(e sqlc.EducationLevel) EducationLevelResponse {
		return EducationLevelResponse{ID: e.ID, Name: e.Name}
	}), nil
}

func (s *scholarshipService) GetDemographics(ctx context.Context) ([]DemographicResponse, error) {
	rows, err := s.repo.GetDemographics(ctx)
	if err != nil {
		log.Default().Printf("failed to load demographics: %v", err)
		return nil, err
	}
	return toLookupItems(rows, func(d sqlc.Demographic) DemographicResponse {
		return DemographicResponse{ID: d.ID, Name: d.Name}
	}), nil
}

// BulkUpload resolves the name and slug columns of parsed CSV rows, skips
// rows whose slug already exists, and inserts the rest in one transaction.
// Unknown names or slugs reject the whole upload with a BulkValidationError.
func (s *scholarshipService) BulkUpload(ctx context.Context, rows []ParsedScholarshipRow) (*BulkUploadResponse, error) {
	res := &BulkUploadResponse{Errors: []errs.RowError{}}
	if len(rows) == 0 {
		return res, nil
	}

	eduRows, err := s.repo.GetEducationLevels(ctx)
	if err != nil {
		return nil, err
	}
	majorRows, err := s.repo.GetMajors(ctx)
	if err != nil {
		return nil, err
	}
	demoRows, err := s.repo.GetDemographics(ctx)
	if err != nil {
		return nil, err
	}
	edu, majors, demos := map[string]string{}, map[string]string{}, map[string]string{}
	for _, r := range eduRows {
		edu[r.Name] = r.ID
	}
	for _, r := range majorRows {
		majors[r.Name] = r.ID
	}
	for _, r := range demoRows {
		demos[r.Name] = r.ID
	}

	var uniSlugs, collegeSlugs, slugs []string
	for _, r := range rows {
		slugs = append(slugs, r.Req.Slug)
		uniSlugs = append(uniSlugs, r.HostUniversitySlugs...)
		if r.ProviderUniversity != "" {
			uniSlugs = append(uniSlugs, r.ProviderUniversity)
		}
		if r.ProviderCollege != "" {
			collegeSlugs = append(collegeSlugs, r.ProviderCollege)
		}
	}
	universities, err := s.repo.ResolveSlugs(ctx, "universities", uniSlugs)
	if err != nil {
		return nil, err
	}
	colleges, err := s.repo.ResolveSlugs(ctx, "colleges", collegeSlugs)
	if err != nil {
		return nil, err
	}

	ids, nameErrs := resolveBulkNames(rows, newNameTable(edu), newNameTable(majors), newNameTable(demos), universities, colleges)
	if len(nameErrs) > 0 {
		return nil, &errs.BulkValidationError{Errors: bulkimport.CapErrorCount(nameErrs)}
	}

	existing, err := s.repo.ResolveSlugs(ctx, "scholarships", slugs)
	if err != nil {
		return nil, err
	}
	plans := make([]bulkPlan, 0, len(rows))
	for i := range rows {
		if _, dup := existing[rows[i].Req.Slug]; dup {
			res.SkippedExisting++
			continue
		}
		plans = append(plans, bulkPlan{line: rows[i].LineNumber, params: toCreateScholarshipParams(&rows[i].Req), ids: ids[i]})
	}

	created, err := s.repo.BulkCreate(ctx, plans)
	if err != nil {
		return nil, err
	}
	res.Created = created
	return res, nil
}

// sanitizeFAQs cleans FAQ answers with the FAQ toolbar allow-list.
func sanitizeFAQs(in []FAQ) []FAQ {
	if in == nil {
		return nil
	}
	out := make([]FAQ, 0, len(in))
	for _, f := range in {
		f.Answer = richtext.SanitizeInline(f.Answer)
		if f.Answer != "" {
			out = append(out, f)
		}
	}
	return out
}
