package scholarship

import (
	"context"
	"strings"
	"testing"
	"time"

	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
)

const bulkHeader = "title,slug,description,award_amount,provider_type,host_countries,coverage_tuition,coverage_living_allowance,coverage_other,coverage_other_note,funding_type,nationality_scope,nationality_countries,application_deadline,deadline_timezone,deadline_type,documents_required,education_levels,demographics,host_university_slugs,sources,is_renewable,award_min,award_max\n"

func parseBulk(t *testing.T, body, status string) ScholarshipParseResult {
	t.Helper()
	return ParseScholarshipCSV(strings.NewReader(body), status)
}

func hasError(res ScholarshipParseResult, row int, column string) bool {
	for _, e := range res.Errors {
		if e.Row == row && e.Column == column {
			return true
		}
	}
	return false
}

func TestParseScholarshipCSV_HappyPath(t *testing.T) {
	body := bulkHeader +
		`Erasmus Mundus Joint Masters,erasmus-mundus,Fully funded joint masters,"€1,400/month",Intergovernmental / EU,"Germany|fr",Covered,covered: €1400/month,contribution: €500,Conference travel,,Only these countries,NP|IN,2027-01-15,Europe/Brussels,Fixed date,CV|motivation_letter,Master's,Women,mit|oxford,https://example.org/a|https://example.org/b,yes,5000,20000` + "\n"
	res := parseBulk(t, body, "published")
	if len(res.Errors) > 0 {
		t.Fatalf("unexpected errors: %+v", res.Errors)
	}
	if len(res.Rows) != 1 {
		t.Fatalf("rows = %d, want 1", len(res.Rows))
	}
	row := res.Rows[0]
	req := row.Req
	if req.Status != "published" || req.Slug != "erasmus-mundus" || req.ProviderType != "Intergovernmental / EU" {
		t.Errorf("basic fields wrong: %+v", req)
	}
	if got := strings.Join(req.HostCountries, ","); got != "DE,FR" {
		t.Errorf("host_countries = %s, want DE,FR", got)
	}
	if req.NationalityScope != "only" || strings.Join(req.NationalityCountries, ",") != "NP,IN" {
		t.Errorf("nationality = %s %v", req.NationalityScope, req.NationalityCountries)
	}
	if req.FundingType != FundingFull {
		t.Errorf("funding_type = %q, want derived full", req.FundingType)
	}
	if len(req.Coverage) != 3 || req.Coverage[1].Amount != "€1400/month" || req.Coverage[2].Note != "Conference travel" {
		t.Errorf("coverage = %+v", req.Coverage)
	}
	if req.DeadlineType != "fixed" || strings.Join(req.DocumentsRequired, ",") != "cv,motivation_letter" {
		t.Errorf("deadline_type %q documents %v", req.DeadlineType, req.DocumentsRequired)
	}
	brussels, _ := time.LoadLocation("Europe/Brussels")
	want := time.Date(2027, 1, 15, 23, 59, 59, 0, brussels)
	if !req.ApplicationDeadline.Valid || !req.ApplicationDeadline.Time.Equal(want) {
		t.Errorf("deadline = %v, want %v", req.ApplicationDeadline, want)
	}
	if !req.IsRenewable || req.AwardMin != 5000 || req.AwardMax != 20000 || len(req.Sources) != 2 {
		t.Errorf("misc fields wrong: %+v", req)
	}
	if strings.Join(row.EducationLevelNames, ",") != "Master's" || strings.Join(row.HostUniversitySlugs, ",") != "mit,oxford" {
		t.Errorf("lookup names = %v %v", row.EducationLevelNames, row.HostUniversitySlugs)
	}
}

func TestParseScholarshipCSV_PublishedNeedsRequiredFields(t *testing.T) {
	body := "title,slug,description,award_amount\nNo details,no-details,,\n"
	res := parseBulk(t, body, "published")
	if !hasError(res, 1, "description") || !hasError(res, 1, "award_amount") {
		t.Fatalf("want description and award_amount errors, got %+v", res.Errors)
	}
	// The same row is fine as a draft.
	if res := parseBulk(t, body, "draft"); len(res.Errors) > 0 {
		t.Fatalf("draft errors: %+v", res.Errors)
	}
}

func TestParseScholarshipCSV_RowErrors(t *testing.T) {
	body := bulkHeader +
		// bad provider type, bad coverage status, other without note, scope without countries
		"A,aa,d,1,Charity,,paid,,covered,,,only,,,,,,,,,,,,\n" +
		// bad country, bad date, bad timezone, bad document, bad boolean, min > max
		"B,bb,d,1,,Narnia,,,,,,,,15/01/2027,Mars/Base,,diploma,,,,,maybe,900,100\n" +
		// "full" funding without the coverage to back it
		"C,cc,d,1,,,covered,,,,full,,,,,,,,,,,,,\n"
	res := parseBulk(t, body, "draft")
	for _, want := range []struct {
		row int
		col string
	}{
		{1, "provider_type"}, {1, "coverage_tuition"}, {1, "coverage_other_note"}, {1, "nationality_countries"},
		{2, "host_countries"}, {2, "application_deadline"}, {2, "deadline_timezone"}, {2, "documents_required"},
		{2, "is_renewable"}, {2, "award_min"},
		{3, "funding_type"},
	} {
		if !hasError(res, want.row, want.col) {
			t.Errorf("missing error row %d column %s; got %+v", want.row, want.col, res.Errors)
		}
	}
	if len(res.Rows) != 0 {
		t.Errorf("rows with errors must be dropped, got %d", len(res.Rows))
	}
}

func TestParseScholarshipCSV_HeaderAndDuplicates(t *testing.T) {
	if res := parseBulk(t, "title,slug,colour\nA,aa,red\n", "draft"); !hasError(res, 0, "header") {
		t.Errorf("unknown column not rejected: %+v", res.Errors)
	}
	if res := parseBulk(t, "title,description\nA,d\n", "draft"); !hasError(res, 0, "header") {
		t.Errorf("missing slug header not rejected: %+v", res.Errors)
	}
	res := parseBulk(t, "\uFEFFTitle,SLUG\nA,dup\n,\nB,DUP\n", "draft")
	if !hasError(res, 3, "slug") || len(res.Rows) != 1 {
		t.Errorf("duplicate slug not caught: rows=%d errs=%+v", len(res.Rows), res.Errors)
	}
}

func TestResolveBulkNames(t *testing.T) {
	rows := []ParsedScholarshipRow{
		{LineNumber: 1, EducationLevelNames: []string{"master's"}, DemographicNames: []string{"Women"},
			HostUniversitySlugs: []string{"mit"}, ProviderUniversity: "mit"},
		{LineNumber: 2, MajorNames: []string{"Astrology"}, ProviderCollege: "nope"},
	}
	edu := newNameTable(map[string]string{"Master's": "e1"})
	majors := newNameTable(map[string]string{"Law": "m1"})
	demos := newNameTable(map[string]string{"Women": "d1"})
	ids, rowErrs := resolveBulkNames(rows, edu, majors, demos, map[string]string{"mit": "u1"}, map[string]string{})

	if ids[0].EducationLevelIDs[0] != "e1" || ids[0].DemographicIDs[0] != "d1" || ids[0].HostUniversityIDs[0] != "u1" || rows[0].Req.UniversityID != "u1" {
		t.Errorf("row 1 not resolved: %+v %+v", ids[0], rows[0].Req.UniversityID)
	}
	if len(rowErrs) != 2 || rowErrs[0].Column != "majors" || rowErrs[1].Column != "provider_college_slug" {
		t.Errorf("errors = %+v", rowErrs)
	}
	if !strings.Contains(rowErrs[0].Message, "Law") {
		t.Errorf("message should list valid values: %s", rowErrs[0].Message)
	}
}

// fakeBulkRepo implements the repository methods BulkUpload uses.
type fakeBulkRepo struct {
	ScholarshipRepository
	slugs   map[string]map[string]string
	created []bulkPlan
}

func (f *fakeBulkRepo) GetEducationLevels(context.Context) ([]sqlc.EducationLevel, error) {
	return []sqlc.EducationLevel{{ID: "e1", Name: "Master's"}}, nil
}
func (f *fakeBulkRepo) GetMajors(context.Context) ([]sqlc.Major, error) { return nil, nil }
func (f *fakeBulkRepo) GetDemographics(context.Context) ([]sqlc.Demographic, error) {
	return nil, nil
}
func (f *fakeBulkRepo) ResolveSlugs(_ context.Context, table string, _ []string) (map[string]string, error) {
	if m, ok := f.slugs[table]; ok {
		return m, nil
	}
	return map[string]string{}, nil
}
func (f *fakeBulkRepo) BulkCreate(_ context.Context, plans []bulkPlan) (int, error) {
	f.created = plans
	return len(plans), nil
}

func TestBulkUpload_SkipsExistingAndRejectsUnknownNames(t *testing.T) {
	repo := &fakeBulkRepo{slugs: map[string]map[string]string{"scholarships": {"old": "s1"}}}
	svc := NewScholarshipService(repo)

	res := parseBulk(t, "title,slug,education_levels\nOld,old,\nNew,new,Master's\n", "draft")
	out, err := svc.BulkUpload(context.Background(), res.Rows)
	if err != nil {
		t.Fatal(err)
	}
	if out.Created != 1 || out.SkippedExisting != 1 || repo.created[0].params.Slug != "new" || repo.created[0].ids.EducationLevelIDs[0] != "e1" {
		t.Errorf("result = %+v, created = %+v", out, repo.created)
	}

	res = parseBulk(t, "title,slug,education_levels\nX,xx,Kindergarten\n", "draft")
	_, err = svc.BulkUpload(context.Background(), res.Rows)
	if _, ok := err.(*errs.BulkValidationError); !ok {
		t.Errorf("want BulkValidationError, got %v", err)
	}
}
