package scholarship

// Page fields from the 2026-12-03 scholarship page spec: coverage breakdown,
// eligible nationalities, destination, deadline type and status, documents
// checklist, trust (last verified + sources), FAQs and related content.

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
	// Deadline time zones are validated with time.LoadLocation; the prod image
	// is alpine without tzdata, so the database is embedded in the binary.
	_ "time/tzdata"

	"fmu-backend/internal/countryalias"
)

// Option is a {value, label} pair served by /lookups so the admin form and
// the public page use the same wording as the API.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// --- Coverage breakdown ---

const (
	CoverageTuition         = "tuition"
	CoverageLivingAllowance = "living_allowance"
	CoverageHousing         = "housing"
	CoverageTravel          = "travel"
	CoverageVisa            = "visa"
	CoverageHealthInsurance = "health_insurance"
	CoverageOther           = "other"

	CoverageCovered      = "covered"
	CoverageContribution = "contribution"
	CoverageNotCovered   = "not_covered"
	CoverageNotStated    = "not_stated"
)

var coverageItemOptions = []Option{
	{CoverageTuition, "Tuition"},
	{CoverageLivingAllowance, "Living allowance"},
	{CoverageHousing, "Housing"},
	{CoverageTravel, "Travel"},
	{CoverageVisa, "Visa"},
	{CoverageHealthInsurance, "Health insurance"},
	{CoverageOther, "Other"},
}

var coverageStatusOptions = []Option{
	{CoverageCovered, "Covered"},
	{CoverageContribution, "Contribution"},
	{CoverageNotCovered, "Not covered"},
	{CoverageNotStated, "Not stated"},
}

// CoverageItem is one row of the "What it covers" table.
type CoverageItem struct {
	Item   string `json:"item" validate:"required,oneof=tuition living_allowance housing travel visa health_insurance other"`
	Status string `json:"status" validate:"required,oneof=covered contribution not_covered not_stated"`
	// Amount is display text in the original currency, e.g. "€992/month".
	Amount string `json:"amount,omitempty" validate:"omitempty,max=100"`
	// Note is a short qualifier, required in practice for item "other".
	Note string `json:"note,omitempty" validate:"omitempty,max=255"`
}

// --- Funding type ---

const (
	FundingFull        = "full"
	FundingPartial     = "partial"
	FundingTuitionOnly = "tuition_only"
	FundingStipendOnly = "stipend_only"
)

var fundingTypeOptions = []Option{
	{FundingFull, "Full funding"},
	{FundingPartial, "Partial funding"},
	{FundingTuitionOnly, "Tuition only"},
	{FundingStipendOnly, "Stipend only"},
}

// deriveFundingType works the funding type out from the coverage rows, so
// "fully funded" only appears when the rows support it. Returns "" when the
// rows say nothing is paid (or there are no rows).
//
//   - full:         tuition and living allowance are both Covered
//   - tuition_only: tuition is Covered and nothing else is Covered/Contribution
//   - stipend_only: living allowance is Covered/Contribution, tuition is not
//     paid, and nothing else is
//   - partial:      anything else that pays something
func deriveFundingType(rows []CoverageItem) string {
	status := map[string]string{}
	pays := func(s string) bool { return s == CoverageCovered || s == CoverageContribution }
	others := false
	for _, r := range rows {
		if r.Item != CoverageOther {
			status[r.Item] = r.Status
		}
		if r.Item != CoverageTuition && r.Item != CoverageLivingAllowance && pays(r.Status) {
			others = true
		}
	}
	tuition, living := status[CoverageTuition], status[CoverageLivingAllowance]

	switch {
	case tuition == CoverageCovered && living == CoverageCovered:
		return FundingFull
	case tuition == CoverageCovered && !pays(living) && !others:
		return FundingTuitionOnly
	case !pays(tuition) && pays(living) && !others:
		return FundingStipendOnly
	case pays(tuition) || pays(living) || others:
		return FundingPartial
	}
	return ""
}

// --- Nationalities ---

const (
	NationalityAll    = "all"
	NationalityOnly   = "only"
	NationalityExcept = "except"
)

var nationalityScopeOptions = []Option{
	{NationalityAll, "All countries"},
	{NationalityOnly, "Only these countries"},
	{NationalityExcept, "All except these countries"},
}

// --- Deadline type & application status ---

const (
	DeadlineFixed        = "fixed"
	DeadlineVaries       = "varies"
	DeadlineRolling      = "rolling"
	DeadlineNotAnnounced = "not_announced"

	StatusOpen         = "open"
	StatusOpensSoon    = "opens_soon"
	StatusClosed       = "closed"
	StatusNotAnnounced = "not_announced"
	StatusVaries       = "varies"
)

var deadlineTypeOptions = []Option{
	{DeadlineFixed, "Fixed date"},
	{DeadlineVaries, "Varies by programme or country"},
	{DeadlineRolling, "Rolling"},
	{DeadlineNotAnnounced, "Not announced yet"},
}

var applicationStatusOptions = []Option{
	{StatusOpen, "Open"},
	{StatusOpensSoon, "Opens soon"},
	{StatusClosed, "Closed"},
	{StatusNotAnnounced, "Not announced"},
	{StatusVaries, "Varies by programme"},
}

// computeApplicationStatus works out the badge shown on the page. A manual
// override wins; otherwise the deadline type decides, and a fixed deadline is
// compared with now. Keep in sync with applicationStatusSQL.
func computeApplicationStatus(override, deadlineType string, openDate, deadline *time.Time, now time.Time) string {
	if override != "" {
		return override
	}
	switch deadlineType {
	case DeadlineVaries:
		return StatusVaries
	case DeadlineRolling:
		return StatusOpen
	case DeadlineNotAnnounced:
		return StatusNotAnnounced
	}
	if openDate != nil && openDate.After(now) {
		return StatusOpensSoon
	}
	if deadline == nil {
		return StatusNotAnnounced
	}
	if deadline.Before(now) {
		return StatusClosed
	}
	return StatusOpen
}

// applicationStatusSQL is computeApplicationStatus as a SQL expression over
// the alias "s", used by the list endpoint (select + filter).
const applicationStatusSQL = `(CASE
    WHEN s.application_status_override IS NOT NULL THEN s.application_status_override
    WHEN s.deadline_type = 'varies' THEN 'varies'
    WHEN s.deadline_type = 'rolling' THEN 'open'
    WHEN s.deadline_type = 'not_announced' THEN 'not_announced'
    WHEN s.application_open_date IS NOT NULL AND s.application_open_date > NOW() THEN 'opens_soon'
    WHEN s.application_deadline IS NULL THEN 'not_announced'
    WHEN s.application_deadline < NOW() THEN 'closed'
    ELSE 'open'
END)`

// --- Application type ---

var applicationTypeOptions = []Option{
	{"automatic", "Automatic with admission"},
	{"separate", "Separate scholarship application"},
	{"both", "Both"},
}

// --- Documents checklist ---

var documentTypeOptions = []Option{
	{"cv", "CV"},
	{"motivation_letter", "Motivation letter / statement of purpose"},
	{"references", "References"},
	{"transcripts", "Transcripts"},
	{"degree_certificate", "Degree certificate"},
	{"language_test", "Language test results"},
	{"passport", "Passport"},
	{"research_proposal", "Research proposal"},
	{"portfolio", "Portfolio"},
	{"other", "Other"},
}

const documentTypesOneOf = "cv motivation_letter references transcripts degree_certificate language_test passport research_proposal portfolio other"

// --- Provider types ---

// providerTypes is the Provider Type dropdown, surfaced by /lookups.
var providerTypes = []string{
	"Government",
	"University",
	"Foundation / Non-profit",
	"Company",
	"Intergovernmental / EU",
}

// --- Trust, FAQs, related content ---

type SourceLink struct {
	Label string `json:"label,omitempty" validate:"omitempty,max=255"`
	URL   string `json:"url" validate:"required,url,max=500"`
}

type FAQ struct {
	Question string `json:"question" validate:"required,max=300"`
	Answer   string `json:"answer" validate:"required,max=3000"`
}

type GuideLink struct {
	Title string `json:"title" validate:"required,max=255"`
	URL   string `json:"url" validate:"required,max=500"`
}

// HostUniversityResponse is a host institution that has an FMU profile.
type HostUniversityResponse struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Logo    string `json:"logo"`
	Country string `json:"country"`
}

// RelatedScholarshipResponse is a card in the "Related" block.
type RelatedScholarshipResponse struct {
	ID                  string     `json:"id"`
	Title               string     `json:"title"`
	Slug                string     `json:"slug"`
	AwardAmount         string     `json:"award_amount"`
	Logo                string     `json:"logo"`
	ProviderName        string     `json:"provider_name"`
	ApplicationDeadline *time.Time `json:"application_deadline"`
}

type RelatedProgramResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// --- normalisation + cross-field validation ---

// FieldError is one cross-field problem, reported with the request field name.
// It doubles as a save warning in ScholarshipResponse.Warnings.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// FieldErrors is returned by the service for rules the struct tags can't
// express (they depend on more than one field, or on the stored row).
type FieldErrors []FieldError

func (e FieldErrors) Error() string {
	parts := make([]string, len(e))
	for i, fe := range e {
		parts[i] = fe.Field + ": " + fe.Message
	}
	return "invalid scholarship: " + strings.Join(parts, "; ")
}

// normalizeCountryCodes upper-cases, trims, de-duplicates, and maps country
// names ("Germany") to ISO codes ("DE") so admins can send either.
func normalizeCountryCodes(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		code := strings.ToUpper(v)
		if len(code) != 2 {
			if c := countryalias.CountryCode(v); c != "" {
				code = c
			}
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out
}

// cleanStrings trims entries and drops blanks. nil stays nil (PATCH "omit").
func cleanStrings(in []string) []string {
	if in == nil {
		return nil
	}
	out := make([]string, 0, len(in))
	seen := map[string]struct{}{}
	for _, v := range in {
		v = strings.TrimSpace(v)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// pageState is the effective value of the cross-validated fields: the stored
// row merged with a PATCH, or the create request on its own.
type pageState struct {
	Coverage             []CoverageItem
	FundingType          string
	NationalityScope     string
	NationalityCountries []string
	DeadlineTimezone     string
}

// fixPageState settles, in place, the cross-field cases that have one obvious
// answer, so a save never fails on them, and says what it changed:
//
//   - nationality_scope "all" drops any listed countries;
//   - funding_type "full" without tuition and living allowance both covered
//     is re-derived from the coverage rows.
func fixPageState(st *pageState) []FieldError {
	var fixes []FieldError
	if st.NationalityScope == NationalityAll && len(st.NationalityCountries) > 0 {
		st.NationalityCountries = []string{}
		fixes = append(fixes, FieldError{"nationality_countries",
			`cleared, because nationality_scope is "all"`})
	}
	if st.FundingType == FundingFull {
		if derived := deriveFundingType(st.Coverage); derived != FundingFull {
			st.FundingType = derived
			msg := `"full" needs tuition and living allowance both covered, so it was cleared`
			if derived != "" {
				msg = fmt.Sprintf(`"full" needs tuition and living allowance both covered, so it was set to %q`, derived)
			}
			fixes = append(fixes, FieldError{"funding_type", msg})
		}
	}
	return fixes
}

// validatePageState checks the rules that span several fields. They block
// publishing only; on a save they come back as warnings, because an admin may
// be halfway through filling the fields in.
func validatePageState(st pageState) FieldErrors {
	var errs FieldErrors

	seen := map[string]bool{}
	for _, c := range st.Coverage {
		if c.Item == CoverageOther {
			if strings.TrimSpace(c.Note) == "" {
				errs = append(errs, FieldError{"coverage", `an "other" coverage row needs a note saying what it is`})
			}
			continue
		}
		if seen[c.Item] {
			errs = append(errs, FieldError{"coverage", fmt.Sprintf("%q appears more than once", c.Item)})
		}
		seen[c.Item] = true
	}

	if st.FundingType == FundingFull && deriveFundingType(st.Coverage) != FundingFull {
		errs = append(errs, FieldError{"funding_type",
			`"full" needs coverage rows marking both tuition and living allowance as covered`})
	}

	switch st.NationalityScope {
	case "":
		if len(st.NationalityCountries) > 0 {
			errs = append(errs, FieldError{"nationality_scope", `set "only" or "except" when listing nationality_countries`})
		}
	case NationalityAll:
		if len(st.NationalityCountries) > 0 {
			errs = append(errs, FieldError{"nationality_countries", `must be empty when nationality_scope is "all"`})
		}
	case NationalityOnly, NationalityExcept:
		if len(st.NationalityCountries) == 0 {
			errs = append(errs, FieldError{"nationality_countries", fmt.Sprintf("list at least one country when nationality_scope is %q", st.NationalityScope)})
		}
	}

	if st.DeadlineTimezone != "" {
		if _, err := time.LoadLocation(st.DeadlineTimezone); err != nil || st.DeadlineTimezone == "Local" {
			errs = append(errs, FieldError{"deadline_timezone", "must be an IANA time zone such as Europe/Brussels or UTC"})
		}
	}
	return errs
}

// --- JSON column helpers ---

// marshalJSONList encodes a slice for a JSONB array column; nil becomes [] so
// the NOT NULL column never receives NULL.
func marshalJSONList[T any](v []T) []byte {
	if v == nil {
		v = []T{}
	}
	b, _ := json.Marshal(v)
	return b
}

// unmarshalJSONList decodes a JSONB array column, returning an empty slice on
// NULL or malformed data so responses always carry [].
func unmarshalJSONList[T any](b []byte) []T {
	out := []T{}
	if len(b) == 0 {
		return out
	}
	if err := json.Unmarshal(b, &out); err != nil || out == nil {
		return []T{}
	}
	return out
}

// nonNil keeps NOT NULL text[] columns from receiving NULL.
func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

// normalize tidies a create body before validation: country names become ISO
// codes, the currency is upper-cased, and list entries are trimmed.
func (req *CreateScholarshipRequest) normalize() {
	req.HostCountries = normalizeCountryCodes(req.HostCountries)
	req.NationalityCountries = normalizeCountryCodes(req.NationalityCountries)
	req.HostInstitutions = cleanStrings(req.HostInstitutions)
	req.HowToApplySteps = cleanStrings(req.HowToApplySteps)
	req.ThingsToKnow = cleanStrings(req.ThingsToKnow)
	req.DocumentsRequired = cleanStrings(req.DocumentsRequired)
	req.AwardCurrency = strings.ToUpper(strings.TrimSpace(req.AwardCurrency))
	req.DeadlineTimezone = strings.TrimSpace(req.DeadlineTimezone)
}

// normalize is the PATCH counterpart; nil fields stay nil ("leave as is").
func (req *UpdateScholarshipRequest) normalize() {
	normList := func(p *[]string, f func([]string) []string) *[]string {
		if p == nil {
			return nil
		}
		v := f(*p)
		if v == nil {
			v = []string{}
		}
		return &v
	}
	req.HostCountries = normList(req.HostCountries, normalizeCountryCodes)
	req.NationalityCountries = normList(req.NationalityCountries, normalizeCountryCodes)
	req.HostInstitutions = normList(req.HostInstitutions, cleanStrings)
	req.HowToApplySteps = normList(req.HowToApplySteps, cleanStrings)
	req.ThingsToKnow = normList(req.ThingsToKnow, cleanStrings)
	req.DocumentsRequired = normList(req.DocumentsRequired, cleanStrings)
	if req.AwardCurrency != nil {
		v := strings.ToUpper(strings.TrimSpace(*req.AwardCurrency))
		req.AwardCurrency = &v
	}
	if req.DeadlineTimezone != nil {
		v := strings.TrimSpace(*req.DeadlineTimezone)
		req.DeadlineTimezone = &v
	}
}
