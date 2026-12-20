package scholarship

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/validator"
)

func TestDeriveFundingType(t *testing.T) {
	row := func(item, status string) CoverageItem { return CoverageItem{Item: item, Status: status} }
	cases := []struct {
		name string
		rows []CoverageItem
		want string
	}{
		{"empty", nil, ""},
		{"nothing paid", []CoverageItem{row("tuition", "not_covered"), row("travel", "not_stated")}, ""},
		{"full", []CoverageItem{row("tuition", "covered"), row("living_allowance", "covered"), row("travel", "contribution")}, FundingFull},
		{"tuition only", []CoverageItem{row("tuition", "covered"), row("living_allowance", "not_covered")}, FundingTuitionOnly},
		{"stipend only", []CoverageItem{row("tuition", "not_covered"), row("living_allowance", "covered")}, FundingStipendOnly},
		// Erasmus Mundus: participation costs covered, living is a contribution.
		{"erasmus mundus", []CoverageItem{
			row("tuition", "covered"), row("travel", "contribution"), row("visa", "contribution"),
			row("living_allowance", "contribution"), row("health_insurance", "not_stated"), row("housing", "not_stated"),
		}, FundingPartial},
		{"tuition plus travel", []CoverageItem{row("tuition", "covered"), row("travel", "covered")}, FundingPartial},
	}
	for _, c := range cases {
		if got := deriveFundingType(c.rows); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestComputeApplicationStatus(t *testing.T) {
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	past := now.Add(-48 * time.Hour)
	future := now.Add(48 * time.Hour)
	cases := []struct {
		name             string
		override, dlType string
		open, deadline   *time.Time
		want             string
	}{
		{"override wins", "closed", DeadlineRolling, nil, nil, StatusClosed},
		{"varies", "", DeadlineVaries, nil, &past, StatusVaries},
		{"rolling", "", DeadlineRolling, nil, nil, StatusOpen},
		{"not announced type", "", DeadlineNotAnnounced, nil, &future, StatusNotAnnounced},
		{"fixed, no dates", "", DeadlineFixed, nil, nil, StatusNotAnnounced},
		{"fixed, opens later", "", DeadlineFixed, &future, nil, StatusOpensSoon},
		{"fixed, open", "", DeadlineFixed, &past, &future, StatusOpen},
		{"fixed, closed", "", DeadlineFixed, &past, &past, StatusClosed},
		{"empty type acts as fixed", "", "", nil, &future, StatusOpen},
	}
	for _, c := range cases {
		if got := computeApplicationStatus(c.override, c.dlType, c.open, c.deadline, now); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestValidatePageState(t *testing.T) {
	fields := func(fe FieldErrors) string {
		var out []string
		for _, e := range fe {
			out = append(out, e.Field)
		}
		return strings.Join(out, ",")
	}
	cases := []struct {
		name string
		st   pageState
		want string
	}{
		{"empty is fine", pageState{}, ""},
		{"full without coverage", pageState{FundingType: FundingFull}, "funding_type"},
		{"full with coverage", pageState{FundingType: FundingFull, Coverage: []CoverageItem{
			{Item: "tuition", Status: "covered"}, {Item: "living_allowance", Status: "covered"},
		}}, ""},
		{"duplicate rows", pageState{Coverage: []CoverageItem{
			{Item: "tuition", Status: "covered"}, {Item: "tuition", Status: "not_covered"},
		}}, "coverage"},
		{"other needs a note", pageState{Coverage: []CoverageItem{{Item: "other", Status: "covered"}}}, "coverage"},
		{"two others with notes", pageState{Coverage: []CoverageItem{
			{Item: "other", Status: "covered", Note: "Books"}, {Item: "other", Status: "covered", Note: "Laptop"},
		}}, ""},
		{"all with countries", pageState{NationalityScope: "all", NationalityCountries: []string{"NP"}}, "nationality_countries"},
		{"only without countries", pageState{NationalityScope: "only"}, "nationality_countries"},
		{"countries without scope", pageState{NationalityCountries: []string{"NP"}}, "nationality_scope"},
		{"except with countries", pageState{NationalityScope: "except", NationalityCountries: []string{"US"}}, ""},
		{"bad tz", pageState{DeadlineTimezone: "Mars/Olympus"}, "deadline_timezone"},
		{"good tz", pageState{DeadlineTimezone: "Europe/Brussels"}, ""},
	}
	for _, c := range cases {
		if got := fields(validatePageState(c.st)); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCreateRequestValidation(t *testing.T) {
	base := func() CreateScholarshipRequest {
		return CreateScholarshipRequest{Title: "T", Slug: "t", Description: "d", AwardAmount: "a"}
	}

	r := base()
	r.HostCountries = []string{"germany", "de", " FR "}
	r.NationalityCountries = []string{"Nepal"}
	r.AwardCurrency = " eur "
	r.normalize()
	if strings.Join(r.HostCountries, ",") != "DE,FR" || strings.Join(r.NationalityCountries, ",") != "NP" || r.AwardCurrency != "EUR" {
		t.Fatalf("normalize: got %v %v %q", r.HostCountries, r.NationalityCountries, r.AwardCurrency)
	}
	if err := validator.Validate.Struct(&r); err != nil {
		t.Fatalf("valid request rejected: %v", err)
	}

	bad := []func(*CreateScholarshipRequest){
		func(r *CreateScholarshipRequest) { r.HostCountries = []string{"XX"} },
		func(r *CreateScholarshipRequest) { r.AwardCurrency = "EURO" },
		func(r *CreateScholarshipRequest) { r.Coverage = []CoverageItem{{Item: "food", Status: "covered"}} },
		func(r *CreateScholarshipRequest) { r.Coverage = []CoverageItem{{Item: "tuition", Status: "maybe"}} },
		func(r *CreateScholarshipRequest) { r.DocumentsRequired = []string{"essay"} },
		func(r *CreateScholarshipRequest) { r.DeadlineType = "soon" },
		func(r *CreateScholarshipRequest) { r.LastVerifiedOn = "03/12/2026" },
		func(r *CreateScholarshipRequest) { r.Sources = []SourceLink{{Label: "x", URL: "not a url"}} },
		func(r *CreateScholarshipRequest) { r.Faqs = []FAQ{{Question: "q"}} },
	}
	for i, mutate := range bad {
		r := base()
		mutate(&r)
		if err := validator.Validate.Struct(&r); err == nil {
			t.Errorf("bad case %d accepted", i)
		}
	}
}

func TestUpdateRequestAllowsClearing(t *testing.T) {
	empty := ""
	r := UpdateScholarshipRequest{FundingType: &empty, NationalityScope: &empty, LastVerifiedOn: &empty, AwardCurrency: &empty}
	if err := validator.Validate.Struct(&r); err != nil {
		t.Fatalf("clearing rejected: %v", err)
	}
}

func TestParseFiltersPageFields(t *testing.T) {
	q, _ := url.ParseQuery("nationality=nepal&host_countries=de,France&funding_type=full,bogus&application_status=open,opens_soon&covers=tuition,food&education_levels=graduate&provider_type=ngo")
	f := ParseFilters(q)
	if f.Nationality != "NP" {
		t.Errorf("nationality: %q", f.Nationality)
	}
	if strings.Join(f.HostCountries, ",") != "DE,FR" {
		t.Errorf("host countries: %v", f.HostCountries)
	}
	if strings.Join(f.FundingTypes, ",") != "full" {
		t.Errorf("funding types: %v", f.FundingTypes)
	}
	if strings.Join(f.ApplicationStatuses, ",") != "open,opens_soon" {
		t.Errorf("statuses: %v", f.ApplicationStatuses)
	}
	if strings.Join(f.Covers, ",") != "tuition" {
		t.Errorf("covers: %v", f.Covers)
	}
	if strings.Join(f.EducationLevels, ",") != "Master's" {
		t.Errorf("old graduate slug: %v", f.EducationLevels)
	}
	if f.ProviderType != "Foundation / Non-profit" {
		t.Errorf("old ngo slug: %q", f.ProviderType)
	}
	if f.Empty() {
		t.Error("filters reported empty")
	}
}

func TestSyncDerivedFundingType(t *testing.T) {
	tuitionOnly := marshalJSONList([]CoverageItem{{Item: "tuition", Status: "covered"}})
	full := []CoverageItem{{Item: "tuition", Status: "covered"}, {Item: "living_allowance", Status: "covered"}}
	str := func(s string) *string { return &s }
	cases := []struct {
		name    string
		stored  *string
		req     UpdateScholarshipRequest
		wantNil bool
		want    string
	}{
		{"auto value follows coverage", str(FundingTuitionOnly), UpdateScholarshipRequest{Coverage: &full}, false, FundingFull},
		{"empty stored follows coverage", nil, UpdateScholarshipRequest{Coverage: &full}, false, FundingFull},
		{"hand-picked stays", str(FundingPartial), UpdateScholarshipRequest{Coverage: &full}, true, ""},
		{"explicit clear re-derives", str(FundingPartial), UpdateScholarshipRequest{FundingType: str("")}, false, FundingTuitionOnly},
		{"no coverage change", str(FundingTuitionOnly), UpdateScholarshipRequest{}, true, ""},
	}
	for _, c := range cases {
		cur := sqlcScholarshipWith(tuitionOnly, c.stored)
		req := c.req
		syncDerivedFundingType(cur, &req)
		if c.wantNil {
			if req.FundingType != nil {
				t.Errorf("%s: expected untouched, got %q", c.name, *req.FundingType)
			}
			continue
		}
		if req.FundingType == nil || *req.FundingType != c.want {
			t.Errorf("%s: got %v, want %q", c.name, req.FundingType, c.want)
		}
	}
}

func sqlcScholarshipWith(coverage []byte, fundingType *string) sqlc.Scholarship {
	return sqlc.Scholarship{Coverage: coverage, FundingType: fundingType}
}

func TestParseSort(t *testing.T) {
	cases := map[string]string{
		"deadline_asc":   "s.application_deadline ASC NULLS LAST, s.created_at DESC",
		" Deadline_Desc": "s.application_deadline DESC NULLS LAST, s.created_at DESC",
		"":               "s.created_at DESC",
		"title; DROP":    "s.created_at DESC",
	}
	for in, want := range cases {
		f := ParseFilters(url.Values{"sort": {in}})
		if got := f.orderBy(); got != want {
			t.Errorf("sort=%q: got %q, want %q", in, got, want)
		}
		if !f.Empty() {
			t.Errorf("sort=%q made the filters non-empty", in)
		}
	}
}
