package scholarship

import (
	"strings"
	"testing"

	"fmu-backend/internal/validator"
)

func TestDecodeJSON_EmptyDateClears(t *testing.T) {
	var req UpdateScholarshipRequest
	body := `{"course_start_date":"","application_deadline":"2027-01-15T17:00:00Z","application_open_date":null}`
	if d := decodeJSON([]byte(body), &req); d != nil {
		t.Fatalf("decode errors: %+v", d)
	}
	if req.CourseStartDate == nil || req.CourseStartDate.Valid {
		t.Errorf(`"" should mean clear, got %+v`, req.CourseStartDate)
	}
	if req.CourseStartDate.sqlValue() != nil {
		t.Errorf("clear should write NULL")
	}
	if req.ApplicationDeadline == nil || !req.ApplicationDeadline.Valid || req.ApplicationDeadline.Time.Year() != 2027 {
		t.Errorf("deadline not set: %+v", req.ApplicationDeadline)
	}
	if req.ApplicationOpenDate != nil || req.AwardNotificationDate != nil {
		t.Errorf("null and left-out dates should stay untouched")
	}

	var create CreateScholarshipRequest
	if d := decodeJSON([]byte(`{"title":"A","course_start_date":""}`), &create); d != nil {
		t.Fatalf("create decode errors: %+v", d)
	}
	if create.CourseStartDate.Ptr() != nil {
		t.Errorf("create: empty date should be no date")
	}
}

func TestDecodeJSON_NamesTheField(t *testing.T) {
	var req UpdateScholarshipRequest
	body := `{"title":"ok","course_start_date":"next week","number_of_awards":"three","coverage":[{"item":"tuition","status":5}]}`
	d := decodeJSON([]byte(body), &req)
	got := map[string]string{}
	for _, e := range d {
		got[e.Field] = e.Message
	}
	if !strings.Contains(got["course_start_date"], "timestamp") {
		t.Errorf("course_start_date: %q (all: %+v)", got["course_start_date"], d)
	}
	if got["number_of_awards"] != "must be a whole number, not string" {
		t.Errorf("number_of_awards: %q", got["number_of_awards"])
	}
	if got["coverage.status"] == "" {
		t.Errorf("nested field not named: %+v", d)
	}
	if _, ok := got["title"]; ok {
		t.Errorf("valid field reported")
	}

	if d := decodeJSON([]byte(`{"title":`), &req); len(d) != 1 || d[0].Field != "body" {
		t.Errorf("malformed JSON: %+v", d)
	}
}

func TestUpdateValidation_EmptyClearsOptionalFields(t *testing.T) {
	var req UpdateScholarshipRequest
	body := `{"logo":"","application_url":"","contact_email":"","university_id":"","college_id":"",
		"cover_image":"","og_image":"","official_info_url":"","transcript_requirement":"",
		"deadline_type":"","award_currency":"","funding_type":"","nationality_scope":"",
		"application_type":"","application_status_override":"","last_verified_on":"","award_usd_converted_on":""}`
	if d := decodeJSON([]byte(body), &req); d != nil {
		t.Fatalf("decode: %+v", d)
	}
	req.normalize()
	if err := validator.Validate.Struct(&req); err != nil {
		t.Errorf(`"" should be accepted everywhere: %v`, err)
	}

	bad := "not a url"
	if err := validator.Validate.Struct(&UpdateScholarshipRequest{Logo: &bad}); err == nil {
		t.Error("a non-empty bad URL must still fail")
	}
	empty := ""
	if err := validator.Validate.Struct(&UpdateScholarshipRequest{Title: &empty}); err == nil {
		t.Error("title can't be cleared")
	}
}

func TestCreateValidation_OnlyFormatChecks(t *testing.T) {
	if err := validator.Validate.Struct(&CreateScholarshipRequest{}); err != nil {
		t.Errorf("an empty create should pass the tag check (required fields are the service's job): %v", err)
	}
	if got := missingForPublish("T", "t", " ", ""); strings.Join(got, ",") != "description,award_amount" {
		t.Errorf("missingForPublish = %v", got)
	}
}

func TestFixPageState(t *testing.T) {
	st := pageState{
		Coverage:             []CoverageItem{{Item: CoverageTuition, Status: CoverageCovered}},
		FundingType:          FundingFull,
		NationalityScope:     NationalityAll,
		NationalityCountries: []string{"NP"},
	}
	fixes := fixPageState(&st)
	if len(fixes) != 2 {
		t.Fatalf("fixes = %+v", fixes)
	}
	if st.FundingType != FundingTuitionOnly || len(st.NationalityCountries) != 0 {
		t.Errorf("state after fix: %+v", st)
	}
	if fe := validatePageState(st); len(fe) != 0 {
		t.Errorf("fixed state should validate: %+v", fe)
	}

	// Cases without an obvious fix are left for publish.
	st = pageState{Coverage: []CoverageItem{{Item: CoverageOther, Status: CoverageCovered}}, NationalityScope: NationalityOnly}
	if fixes := fixPageState(&st); len(fixes) != 0 {
		t.Errorf("unexpected fixes: %+v", fixes)
	}
	if fe := validatePageState(st); len(fe) != 2 {
		t.Errorf("publish problems = %+v", fe)
	}
}
