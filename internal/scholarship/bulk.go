package scholarship

// CSV parsing and validation for the admin bulk upload
// (POST /api/v1/scholarships/bulk). It follows the university and college
// imports: one header row, snake_case column names, "|" between values in a
// multi-value cell, all-or-nothing on any row error, and rows whose slug is
// already in the database are skipped rather than updated.
//
// Each row is decoded into a CreateScholarshipRequest and then goes through
// the same checks as POST /scholarships (struct tags, draft rules, page-field
// cross checks), so a CSV row can't store anything the JSON API would refuse.

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"

	govalidator "github.com/go-playground/validator/v10"

	"fmu-backend/internal/bulkimport"
	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/taxonomy"
	"fmu-backend/internal/validator"
)

// BulkUploadResponse is the body of POST /api/v1/scholarships/bulk, the same
// shape as the university and college bulk responses.
type BulkUploadResponse struct {
	Created         int             `json:"created"`
	SkippedExisting int             `json:"skipped_existing"`
	Errors          []errs.RowError `json:"errors"`
}

// ParsedScholarshipRow is one CSV row that passed parsing. Req is ready for
// insertion once the name and slug columns below are resolved to IDs.
type ParsedScholarshipRow struct {
	LineNumber int
	Req        CreateScholarshipRequest

	EducationLevelNames []string
	MajorNames          []string
	DemographicNames    []string
	HostUniversitySlugs []string
	ProviderUniversity  string
	ProviderCollege     string
}

// ScholarshipParseResult holds every good row plus every row error.
type ScholarshipParseResult struct {
	Rows   []ParsedScholarshipRow
	Errors []errs.RowError
}

// bulkPlan is one row ready for the repository.
type bulkPlan struct {
	line   int
	params sqlc.CreateScholarshipParams
	ids    lookupIDs
}

// bulkRowError ties a database failure to the CSV line that caused it.
type bulkRowError struct {
	Line int
	Err  error
}

func (e *bulkRowError) Error() string { return fmt.Sprintf("row %d: %v", e.Line, e.Err) }
func (e *bulkRowError) Unwrap() error { return e.Err }

// coverageColumns maps each coverage column to its coverage item.
var coverageColumns = []struct{ column, item string }{
	{"coverage_tuition", CoverageTuition},
	{"coverage_living_allowance", CoverageLivingAllowance},
	{"coverage_housing", CoverageHousing},
	{"coverage_travel", CoverageTravel},
	{"coverage_visa", CoverageVisa},
	{"coverage_health_insurance", CoverageHealthInsurance},
	{"coverage_other", CoverageOther},
}

// scholarshipColumns is every header the parser accepts, in template order.
// Unknown headers reject the file so a typo never drops data silently.
var scholarshipColumns = []string{
	// basics
	"title", "slug", "description", "overview", "logo", "cover_image", "cover_image_alt", "og_image",
	// provider
	"provider_type", "provider_name", "provider_university_slug", "provider_college_slug",
	"contact_email", "contact_phone", "official_info_url", "application_url",
	// where you study
	"host_countries", "host_institutions", "host_university_slugs", "country", "state", "city",
	// award
	"award_amount", "award_min", "award_max", "award_currency", "award_original_min", "award_original_max",
	"award_usd_converted_on", "number_of_awards", "is_renewable", "duration",
	"coverage_tuition", "coverage_living_allowance", "coverage_housing", "coverage_travel",
	"coverage_visa", "coverage_health_insurance", "coverage_other", "coverage_other_note", "funding_type",
	// eligibility
	"education_levels", "majors", "open_to_all_fields", "demographics",
	"nationality_scope", "nationality_countries", "min_gpa", "requires_financial_need",
	"academic_requirement", "language_requirement", "other_requirements",
	// application
	"application_open_date", "application_deadline", "deadline_type", "deadline_timezone", "deadline_note",
	"application_status_override", "award_notification_date", "intake", "course_start_date",
	"application_type", "how_to_apply_steps", "documents_required", "documents_vary", "documents_note",
	"essay_required", "essay_prompt", "recommendation_letters_required", "transcript_requirement",
	"portfolio_required", "things_to_know",
	// trust, SEO, admin
	"last_verified_on", "sources", "seo_title", "seo_description", "is_popular", "is_featured", "internal_notes",
}

var scholarshipColumnSet = func() map[string]bool {
	m := make(map[string]bool, len(scholarshipColumns))
	for _, c := range scholarshipColumns {
		m[c] = true
	}
	return m
}()

// jsonFieldToColumn maps request JSON names that differ from the CSV column.
var jsonFieldToColumn = map[string]string{
	"coverage": "coverage_tuition",
}

var transcriptOptions = []Option{
	{"none", "None"},
	{"official", "Official"},
	{"unofficial", "Unofficial"},
}

// ParseScholarshipCSV reads and validates a scholarship CSV. status is
// "draft" or "published" and applies to every row.
func ParseScholarshipCSV(r io.Reader, status string) ScholarshipParseResult {
	if status != bulkimport.StatusPublished {
		status = bulkimport.StatusDraft
	}
	out := ScholarshipParseResult{}

	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	records, err := cr.ReadAll()
	if err != nil {
		out.Errors = append(out.Errors, errs.RowError{Column: "file", Message: "file is not valid CSV: " + err.Error()})
		return out
	}
	if len(records) == 0 {
		out.Errors = append(out.Errors, errs.RowError{Column: "file", Message: "file is empty"})
		return out
	}

	idx, hdrErr := scholarshipHeaderIndex(records[0])
	if hdrErr != nil {
		out.Errors = append(out.Errors, *hdrErr)
		return out
	}

	seen := map[string]int{}
	for i, record := range records[1:] {
		line := i + 1
		if allBlank(record) {
			continue
		}
		row, rowErrs := decodeScholarshipRow(record, idx, line, status)
		if len(rowErrs) > 0 {
			out.Errors = append(out.Errors, rowErrs...)
		} else if first, dup := seen[row.Req.Slug]; dup {
			out.Errors = append(out.Errors, errs.RowError{
				Row: line, Column: "slug", Value: row.Req.Slug,
				Message: fmt.Sprintf("duplicate slug within CSV; first occurrence was row %d", first),
			})
		} else {
			seen[row.Req.Slug] = line
			out.Rows = append(out.Rows, row)
		}
		if len(out.Errors) >= 200 {
			out.Errors = append(out.Errors, errs.RowError{
				Column:  "file",
				Message: fmt.Sprintf("validation aborted after %d row errors; fix and resubmit", len(out.Errors)),
			})
			return out
		}
	}
	return out
}

func scholarshipHeaderIndex(header []string) (map[string]int, *errs.RowError) {
	if len(header) > 0 {
		header[0] = strings.TrimPrefix(header[0], "\uFEFF")
	}
	if allBlank(header) {
		return nil, &errs.RowError{Column: "header", Message: "header row is empty; expected at least one column"}
	}
	idx := make(map[string]int, len(header))
	for i, raw := range header {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		if _, dup := idx[name]; dup {
			return nil, &errs.RowError{Column: "header", Value: name, Message: fmt.Sprintf("duplicate header column %q", name)}
		}
		if !scholarshipColumnSet[name] {
			return nil, &errs.RowError{
				Column: "header", Value: name,
				Message: fmt.Sprintf("unknown column %q; valid columns: %s", name, strings.Join(scholarshipColumns, ", ")),
			}
		}
		idx[name] = i
	}
	for _, req := range []string{"title", "slug"} {
		if _, ok := idx[req]; !ok {
			return nil, &errs.RowError{Column: "header", Message: fmt.Sprintf("missing required header %q", req)}
		}
	}
	return idx, nil
}

func allBlank(cells []string) bool {
	for _, c := range cells {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// rowDecoder collects the errors for one row while its cells are read.
type rowDecoder struct {
	record []string
	idx    map[string]int
	line   int
	errs   []errs.RowError
}

func (d *rowDecoder) get(col string) string {
	i, ok := d.idx[col]
	if !ok || i >= len(d.record) {
		return ""
	}
	return strings.TrimSpace(d.record[i])
}

func (d *rowDecoder) fail(col, value, msg string) {
	d.errs = append(d.errs, errs.RowError{Row: d.line, Column: col, Value: value, Message: msg})
}

func (d *rowDecoder) bool(col string) bool {
	raw := d.get(col)
	switch strings.ToLower(raw) {
	case "":
		return false
	case "true", "t", "y", "yes", "1":
		return true
	case "false", "f", "n", "no", "0":
		return false
	}
	d.fail(col, raw, "must be true/false, 1/0, yes/no")
	return false
}

func (d *rowDecoder) float(col string) float64 {
	raw := d.get(col)
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseFloat(strings.ReplaceAll(raw, ",", ""), 64)
	if err != nil {
		d.fail(col, raw, "must be a number (no currency symbols)")
		return 0
	}
	return v
}

func (d *rowDecoder) int(col string) int32 {
	raw := d.get(col)
	if raw == "" {
		return 0
	}
	v, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		d.fail(col, raw, "must be a whole number")
		return 0
	}
	return int32(v)
}

func (d *rowDecoder) list(col string) []string {
	raw := d.get(col)
	if raw == "" {
		return nil
	}
	return cleanStrings(strings.Split(raw, "|"))
}

// option matches a cell against an option list by value or label, ignoring
// case, and returns the stored value.
func (d *rowDecoder) option(col, raw string, opts []Option) string {
	if raw == "" {
		return ""
	}
	if v, ok := matchOption(raw, opts); ok {
		return v
	}
	d.fail(col, raw, "must be one of: "+optionValues(opts))
	return ""
}

func matchOption(raw string, opts []Option) (string, bool) {
	key := strings.ToLower(strings.TrimSpace(raw))
	for _, o := range opts {
		if key == strings.ToLower(o.Value) || key == strings.ToLower(o.Label) {
			return o.Value, true
		}
	}
	return "", false
}

func optionValues(opts []Option) string {
	vals := make([]string, len(opts))
	for i, o := range opts {
		vals[i] = o.Value
	}
	return strings.Join(vals, ", ")
}

// date reads YYYY-MM-DD or an RFC 3339 timestamp. A bare date is taken in
// loc, at the start of the day, or at 23:59:59 when endOfDay is set (used
// for the deadline, so "2027-01-15" means until the end of that day).
func (d *rowDecoder) date(col string, loc *time.Location, endOfDay bool) *time.Time {
	raw := d.get(col)
	if raw == "" {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, raw); err == nil {
		return &t
	}
	t, err := time.ParseInLocation("2006-01-02", raw, loc)
	if err != nil {
		d.fail(col, raw, "must be a date as YYYY-MM-DD (or a full timestamp like 2027-01-15T17:00:00+01:00)")
		return nil
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Second)
	}
	return &t
}

// dateString checks a YYYY-MM-DD cell for the DATE columns.
func (d *rowDecoder) dateString(col string) string {
	raw := d.get(col)
	if raw == "" {
		return ""
	}
	if _, err := time.Parse("2006-01-02", raw); err != nil {
		d.fail(col, raw, "must be a date as YYYY-MM-DD")
		return ""
	}
	return raw
}

func decodeScholarshipRow(record []string, idx map[string]int, line int, status string) (ParsedScholarshipRow, []errs.RowError) {
	d := &rowDecoder{record: record, idx: idx, line: line}
	row := ParsedScholarshipRow{LineNumber: line}
	req := &row.Req
	req.Status = status

	req.Title = d.get("title")
	req.Slug = strings.ToLower(d.get("slug"))
	if req.Slug != "" && (len(req.Slug) < 2 || len(req.Slug) > 255) {
		d.fail("slug", req.Slug, "must be between 2 and 255 characters")
	}
	req.Description = d.get("description")
	req.Overview = d.get("overview")
	req.Logo = d.get("logo")
	req.CoverImage = d.get("cover_image")
	req.CoverImageAlt = d.get("cover_image_alt")
	req.OgImage = d.get("og_image")

	if raw := d.get("provider_type"); raw != "" {
		found := false
		for _, p := range providerTypes {
			if strings.EqualFold(raw, p) {
				req.ProviderType, found = p, true
				break
			}
		}
		if !found {
			d.fail("provider_type", raw, "must be one of: "+strings.Join(providerTypes, ", "))
		}
	}
	req.ProviderName = d.get("provider_name")
	row.ProviderUniversity = strings.ToLower(d.get("provider_university_slug"))
	row.ProviderCollege = strings.ToLower(d.get("provider_college_slug"))
	if row.ProviderUniversity != "" && row.ProviderCollege != "" {
		d.fail("provider_college_slug", row.ProviderCollege, "fill in provider_university_slug or provider_college_slug, not both")
	}
	req.ContactEmail = d.get("contact_email")
	req.ContactPhone = d.get("contact_phone")
	req.OfficialInfoUrl = d.get("official_info_url")
	req.ApplicationUrl = d.get("application_url")

	req.HostCountries = d.list("host_countries")
	req.HostInstitutions = d.list("host_institutions")
	for _, s := range d.list("host_university_slugs") {
		row.HostUniversitySlugs = append(row.HostUniversitySlugs, strings.ToLower(s))
	}
	req.Country = d.get("country")
	req.State = d.get("state")
	req.City = d.get("city")

	req.AwardAmount = d.get("award_amount")
	req.AwardMin = d.float("award_min")
	req.AwardMax = d.float("award_max")
	if req.AwardMin > 0 && req.AwardMax > 0 && req.AwardMin > req.AwardMax {
		d.fail("award_min", d.get("award_min"), "must be ≤ award_max")
	}
	req.AwardCurrency = d.get("award_currency")
	req.AwardOriginalMin = d.float("award_original_min")
	req.AwardOriginalMax = d.float("award_original_max")
	req.AwardUsdConvertedOn = d.dateString("award_usd_converted_on")
	req.NumberOfAwards = d.int("number_of_awards")
	req.IsRenewable = d.bool("is_renewable")
	req.Duration = d.get("duration")

	for _, cc := range coverageColumns {
		raw := d.get(cc.column)
		if raw == "" {
			continue
		}
		statusPart, amount, _ := strings.Cut(raw, ":")
		st := d.option(cc.column, strings.TrimSpace(statusPart), coverageStatusOptions)
		if st == "" {
			continue
		}
		item := CoverageItem{Item: cc.item, Status: st, Amount: strings.TrimSpace(amount)}
		if len([]rune(item.Amount)) > 100 {
			d.fail(cc.column, raw, "amount after the colon must not exceed 100 characters")
		}
		if cc.item == CoverageOther {
			item.Note = d.get("coverage_other_note")
			if item.Note == "" {
				d.fail("coverage_other_note", "", `is required when coverage_other is filled in`)
			} else if len([]rune(item.Note)) > 255 {
				d.fail("coverage_other_note", item.Note, "must not exceed 255 characters")
			}
		}
		req.Coverage = append(req.Coverage, item)
	}
	req.FundingType = d.option("funding_type", d.get("funding_type"), fundingTypeOptions)

	row.EducationLevelNames = d.list("education_levels")
	row.MajorNames = d.list("majors")
	req.OpenToAllFields = d.bool("open_to_all_fields")
	row.DemographicNames = d.list("demographics")
	req.NationalityScope = d.option("nationality_scope", d.get("nationality_scope"), nationalityScopeOptions)
	req.NationalityCountries = d.list("nationality_countries")
	req.MinGpa = d.float("min_gpa")
	req.RequiresFinancialNeed = d.bool("requires_financial_need")
	req.AcademicRequirement = d.get("academic_requirement")
	req.LanguageRequirement = d.get("language_requirement")
	req.OtherRequirements = d.get("other_requirements")

	// Bare dates are read in the deadline's time zone when one is given.
	req.DeadlineTimezone = d.get("deadline_timezone")
	loc := time.UTC
	if req.DeadlineTimezone != "" {
		if l, err := time.LoadLocation(req.DeadlineTimezone); err == nil && req.DeadlineTimezone != "Local" {
			loc = l
		}
	}
	req.ApplicationOpenDate = nullableTimeOf(d.date("application_open_date", loc, false))
	req.ApplicationDeadline = nullableTimeOf(d.date("application_deadline", loc, true))
	req.AwardNotificationDate = nullableTimeOf(d.date("award_notification_date", loc, false))
	req.CourseStartDate = nullableTimeOf(d.date("course_start_date", loc, false))
	req.DeadlineType = d.option("deadline_type", d.get("deadline_type"), deadlineTypeOptions)
	req.DeadlineNote = d.get("deadline_note")
	req.ApplicationStatusOverride = d.option("application_status_override", d.get("application_status_override"), applicationStatusOptions)
	req.Intake = d.get("intake")
	req.ApplicationType = d.option("application_type", d.get("application_type"), applicationTypeOptions)
	req.HowToApplySteps = d.list("how_to_apply_steps")
	for _, doc := range d.list("documents_required") {
		if v := d.option("documents_required", doc, documentTypeOptions); v != "" {
			req.DocumentsRequired = append(req.DocumentsRequired, v)
		}
	}
	req.DocumentsVary = d.bool("documents_vary")
	req.DocumentsNote = d.get("documents_note")
	req.EssayRequired = d.bool("essay_required")
	req.EssayPrompt = d.get("essay_prompt")
	req.RecommendationLettersRequired = d.int("recommendation_letters_required")
	req.TranscriptRequirement = d.option("transcript_requirement", d.get("transcript_requirement"), transcriptOptions)
	req.PortfolioRequired = d.bool("portfolio_required")
	req.ThingsToKnow = d.list("things_to_know")

	req.LastVerifiedOn = d.dateString("last_verified_on")
	for _, u := range d.list("sources") {
		req.Sources = append(req.Sources, SourceLink{URL: u})
	}
	req.SeoTitle = d.get("seo_title")
	req.SeoDescription = d.get("seo_description")
	req.IsPopular = d.bool("is_popular")
	req.IsFeatured = d.bool("is_featured")
	req.InternalNotes = d.get("internal_notes")

	// Same checks as POST /scholarships.
	req.normalize()
	verr := validator.Validate.Struct(req)
	if req.Title == "" {
		d.fail("title", "", "is required")
	}
	if req.Slug == "" {
		d.fail("slug", "", "is required")
	}
	if status != bulkimport.StatusDraft {
		for _, f := range missingForPublish(req.Title, req.Slug, req.Description, req.AwardAmount) {
			if f != "title" && f != "slug" {
				d.fail(f, "", "is required when status=published")
			}
		}
	}
	var ves govalidator.ValidationErrors
	if errors.As(verr, &ves) {
		for _, fe := range ves {
			d.fail(fieldColumn(fe.Namespace()), fmt.Sprint(fe.Value()), validationMessage(fe))
		}
	} else if verr != nil {
		d.fail("file", "", verr.Error())
	}

	if req.FundingType == "" {
		req.FundingType = deriveFundingType(req.Coverage)
	}
	// A CSV row has no form to come back to, so the cross-field rules stay
	// strict here, drafts included.
	for _, fe := range validatePageState(pageState{
		Coverage:             req.Coverage,
		FundingType:          req.FundingType,
		NationalityScope:     req.NationalityScope,
		NationalityCountries: req.NationalityCountries,
		DeadlineTimezone:     req.DeadlineTimezone,
	}) {
		col := fe.Field
		if c, ok := jsonFieldToColumn[col]; ok {
			col = c
		}
		d.fail(col, "", fe.Message)
	}

	if len(d.errs) > 0 {
		return ParsedScholarshipRow{}, dedupeRowErrors(d.errs)
	}
	return row, nil
}

// fieldColumn turns a validator namespace such as
// "CreateScholarshipRequest.sources[0].url" into the CSV column "sources".
func fieldColumn(ns string) string {
	if i := strings.Index(ns, "."); i >= 0 {
		ns = ns[i+1:]
	}
	if i := strings.IndexAny(ns, "[."); i >= 0 {
		ns = ns[:i]
	}
	if c, ok := jsonFieldToColumn[ns]; ok {
		return c
	}
	return ns
}

func validationMessage(fe govalidator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required when status=published"
	case "max":
		if fe.Kind().String() == "slice" {
			return "has too many values (max " + fe.Param() + ")"
		}
		return "must not exceed " + fe.Param() + " characters"
	case "gte":
		return "must be at least " + fe.Param()
	case "lte":
		return "must be at most " + fe.Param()
	case "url":
		return "must be a valid URL starting with http:// or https://"
	case "email":
		return "must be a valid email address"
	case "iso3166_1_alpha2":
		return "must be a 2-letter ISO country code (or a country name)"
	case "iso4217":
		return "must be a 3-letter ISO currency code such as USD or EUR"
	case "datetime":
		return "must be a date as YYYY-MM-DD"
	case "oneof":
		return "must be one of: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	}
	return "is invalid"
}

func dedupeRowErrors(in []errs.RowError) []errs.RowError {
	seen := map[string]bool{}
	out := in[:0]
	for _, e := range in {
		k := e.Column + "\x00" + e.Message + "\x00" + e.Value
		if seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, e)
	}
	return out
}

// nameTable maps lower-cased lookup names to IDs and keeps the display names
// for error messages.
type nameTable struct {
	ids   map[string]string
	names []string
}

func newNameTable(pairs map[string]string) nameTable {
	t := nameTable{ids: make(map[string]string, len(pairs))}
	for name, id := range pairs {
		t.ids[strings.ToLower(strings.TrimSpace(name))] = id
		t.names = append(t.names, name)
	}
	sort.Strings(t.names)
	// Names from before the 2026-12-20 renames ("Business") keep working.
	taxonomy.AddLegacyNames(t.ids)
	return t
}

// resolveBulkNames turns the name and slug columns into IDs, filling in the
// provider IDs on the rows. Lookup names match case-insensitively; slug maps
// are keyed by lower-case slug. Unknown names or slugs come back as errors.
func resolveBulkNames(rows []ParsedScholarshipRow, eduLevels, majors, demographics nameTable, universities, colleges map[string]string) ([]lookupIDs, []errs.RowError) {
	ids := make([]lookupIDs, len(rows))
	var out []errs.RowError
	for i := range rows {
		row := &rows[i]
		byName := func(column string, names []string, t nameTable) []string {
			var got []string
			for _, n := range names {
				id, ok := t.ids[strings.ToLower(n)]
				if !ok {
					out = append(out, errs.RowError{Row: row.LineNumber, Column: column, Value: n,
						Message: fmt.Sprintf("unknown value %q; valid values: %s", n, strings.Join(t.names, ", "))})
					continue
				}
				got = append(got, id)
			}
			return got
		}
		bySlug := func(column string, slugs []string, m map[string]string) []string {
			var got []string
			for _, s := range slugs {
				id, ok := m[s]
				if !ok {
					out = append(out, errs.RowError{Row: row.LineNumber, Column: column, Value: s,
						Message: fmt.Sprintf("no record with slug %q", s)})
					continue
				}
				got = append(got, id)
			}
			return got
		}
		ids[i] = lookupIDs{
			EducationLevelIDs: byName("education_levels", row.EducationLevelNames, eduLevels),
			MajorIDs:          byName("majors", row.MajorNames, majors),
			DemographicIDs:    byName("demographics", row.DemographicNames, demographics),
			HostUniversityIDs: bySlug("host_university_slugs", row.HostUniversitySlugs, universities),
		}
		if row.ProviderUniversity != "" {
			if got := bySlug("provider_university_slug", []string{row.ProviderUniversity}, universities); len(got) == 1 {
				row.Req.UniversityID = got[0]
			}
		}
		if row.ProviderCollege != "" {
			if got := bySlug("provider_college_slug", []string{row.ProviderCollege}, colleges); len(got) == 1 {
				row.Req.CollegeID = got[0]
			}
		}
	}
	return ids, out
}
