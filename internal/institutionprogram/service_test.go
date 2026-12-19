package institutionprogram

import (
	"strings"
	"testing"
	"time"

	"fmu-backend/internal/content"
)

func sp(s string) *string { return &s }

func TestQualityBar(t *testing.T) {
	dur := 4.0
	min := 30000.0
	r := row{
		OfficialURL:   sp("https://x.edu/p"),
		DurationValue: &dur, DurationUnit: sp("years"),
		Languages: []string{"English"},
		Status:    "published",
	}
	intakes := []content.Intake{{StartMonth: 2, Deadline: "2027-01-10"}}
	fees := []content.FeeRow{{StudentCategory: "international", AmountMin: &min, Currency: "AUD", Period: "per_year"}}

	q := quality(r, intakes, fees, nil)
	// duration, tuition, intakes, language, deadline = 5 facts
	if len(q.FactsMet) != 5 || !q.MeetsBar || !q.Indexable {
		t.Fatalf("expected 5 facts and indexable, got %+v", q)
	}

	r.Noindex = true
	if q := quality(r, intakes, fees, nil); q.Indexable {
		t.Fatal("noindex must not be indexable")
	}
	r.Noindex = false
	r.OfficialURL = nil
	if q := quality(r, intakes, fees, nil); q.MeetsBar {
		t.Fatal("no official URL must miss the bar")
	}
	r.OfficialURL = sp("https://x.edu/p")
	r.Status = "draft"
	if q := quality(r, intakes, fees, nil); !q.MeetsBar || q.Indexable {
		t.Fatal("draft meets the bar but is not indexable")
	}
	thin := row{OfficialURL: sp("https://x.edu/p"), Status: "published"}
	if q := quality(thin, nil, nil, nil); q.MeetsBar {
		t.Fatalf("thin page should miss the bar: %+v", q)
	}
	long := row{Description: sp("<p>" + strings.Repeat("word ", 80) + "</p>")}
	if q := quality(long, nil, nil, nil); q.FactsMet[0] != FactDescription {
		t.Fatalf("80-word description should count: %+v", q)
	}
}

func TestNextIntake(t *testing.T) {
	now := time.Date(2026, 12, 19, 0, 0, 0, 0, time.UTC)
	got := nextIntake([]content.Intake{{StartMonth: 7}, {StartMonth: 2}, {StartMonth: 12}}, now)
	if got == nil || got.Month != 12 || got.Year != 2026 {
		t.Fatalf("want Dec 2026, got %+v", got)
	}
	got = nextIntake([]content.Intake{{StartMonth: 7}, {StartMonth: 2}}, now)
	if got.Month != 2 || got.Year != 2027 {
		t.Fatalf("want Feb 2027, got %+v", got)
	}
	if nextIntake([]content.Intake{{StartMonth: 2, StartYear: 2025}}, now) != nil {
		t.Fatal("past intake must be skipped")
	}
}

func TestEffectiveInheritance(t *testing.T) {
	uni, col := "u1", "c1"
	lvl, field := "l1", "f1"
	cat := &catalogRow{ID: "cat1", Description: "<p>General.</p>", CareerTags: []string{"Developer"}, DegreeID: lvl, FieldOfStudyID: &field}
	parent := &row{ID: "p1", UniversityID: &uni, CatalogProgramID: sp("cat1"), Credential: sp("BSc"), StudyContent: sp("<p>Curriculum</p>")}
	child := row{ID: "c", CollegeID: &col, ParentProgramID: sp("p1")}
	insts := map[string]*InstitutionRef{"university:u1": {Name: "Tribhuvan University"}}
	levels := map[string]NamedRef{lvl: {ID: lvl, Name: "Bachelor's"}}
	fields := map[string]NamedRef{field: {ID: field, Name: "Computer Science"}}

	e := effective(child, parent, cat, insts, levels, fields)
	if e.Credential != "BSc" || e.CredentialSource != "parent_program" {
		t.Errorf("credential: %+v", e)
	}
	if e.AwardingBody != "Tribhuvan University" || e.AwardingBodySource != "parent_program" {
		t.Errorf("awarding body: %q %q", e.AwardingBody, e.AwardingBodySource)
	}
	if e.DescriptionSource != "catalog" || e.StudyContentSource != "parent_program" {
		t.Errorf("text sources: %q %q", e.DescriptionSource, e.StudyContentSource)
	}
	if e.DegreeLevel == nil || e.DegreeLevelSource != "catalog" || e.FieldOfStudy == nil {
		t.Errorf("level/field: %+v", e)
	}
	if e.CareerTagsSource != "catalog" || e.CareerTags[0] != "Developer" {
		t.Errorf("career tags: %+v", e.CareerTags)
	}

	// The program's own values win.
	child.Description = sp("<p>Our own text</p>")
	child.CareerTags, child.CareerTagsSet = []string{}, true
	e = effective(child, parent, cat, insts, levels, fields)
	if e.DescriptionSource != "program" || e.CareerTagsSource != "program" || len(e.CareerTags) != 0 {
		t.Errorf("own values should win: %+v", e)
	}
}
