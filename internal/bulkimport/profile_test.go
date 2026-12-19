package bulkimport

import (
	"strings"
	"testing"
)

func TestParse_ProfileColumns(t *testing.T) {
	csv := "name,slug,institution_type,ownership,institution_category,intake_months,languages_of_instruction,also_known_as,source_urls,last_verified_on,application_route\n" +
		"Acme U,acme-u,Public,,,9|1,English|German,Acme|AU,https://acme.edu/a|https://acme.edu/b,2026-12-01,ucas\n"
	res := Parse(strings.NewReader(csv), StatusDraft)
	if len(res.Errors) != 0 {
		t.Fatalf("unexpected errors: %+v", res.Errors)
	}
	p := res.Rows[0].Profile
	if p.Ownership == nil || *p.Ownership != "public" {
		t.Errorf("ownership should come from institution_type, got %v", p.Ownership)
	}
	if p.InstitutionCategory == nil || *p.InstitutionCategory != "university" {
		t.Errorf("category should default to university, got %v", p.InstitutionCategory)
	}
	if p.IntakeMonths == nil || len(*p.IntakeMonths) != 2 {
		t.Errorf("intake months: %v", p.IntakeMonths)
	}
	if p.Sources == nil || len(*p.Sources) != 2 || (*p.Sources)[1].URL != "https://acme.edu/b" {
		t.Errorf("sources: %v", p.Sources)
	}
	if p.LastVerifiedOn == nil || *p.LastVerifiedOn != "2026-12-01" {
		t.Errorf("last verified: %v", p.LastVerifiedOn)
	}
	if p.ApplicationRoute == nil || *p.ApplicationRoute != "ucas" {
		t.Errorf("application route: %v", p.ApplicationRoute)
	}
}

func TestParse_ProfileColumnsInvalid(t *testing.T) {
	csv := "name,slug,ownership,intake_months,last_verified_on,source_urls\n" +
		"Acme U,acme-u,state-run,13,01/12/2026,not a url\n"
	res := Parse(strings.NewReader(csv), StatusDraft)
	cols := map[string]bool{}
	for _, e := range res.Errors {
		cols[e.Column] = true
	}
	for _, want := range []string{"ownership", "intake_months", "last_verified_on", "source_urls"} {
		if !cols[want] {
			t.Errorf("expected error on %q, got %+v", want, res.Errors)
		}
	}
}
