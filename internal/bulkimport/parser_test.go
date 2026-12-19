package bulkimport

import (
	"bytes"
	"embed"
	"io"
	"strings"
	"testing"
)

//go:embed fixtures/*.csv
var fixtures embed.FS

// read returns the embedded fixture as an io.Reader.
func read(t *testing.T, name string) io.Reader {
	t.Helper()
	data, err := fixtures.ReadFile("fixtures/" + name)
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return bytes.NewReader(data)
}

func TestParse_Happy(t *testing.T) {
	res := Parse(read(t, "happy.csv"), StatusPublished)

	if len(res.Errors) != 0 {
		t.Fatalf("expected no errors, got %d: %+v", len(res.Errors), res.Errors)
	}
	if got, want := len(res.Rows), 3; got != want {
		t.Fatalf("expected %d rows, got %d", want, got)
	}
	if got := res.Rows[0].Slug; got != "mit" {
		t.Errorf("row 1 slug: got %q, want %q", got, "mit")
	}
	if got, want := res.Rows[0].TuitionMin, int32(20000); got != want {
		t.Errorf("row 1 tuition_min: got %d, want %d", got, want)
	}
	if got, want := res.Rows[2].Country, "IE"; got != want {
		t.Errorf("row 3 country: got %q, want %q", got, want)
	}
	if got, want := res.Rows[0].DegreeLevelNames[0], "Bachelors"; got != want {
		t.Errorf("row 1 degree_levels[0]: got %q, want %q", got, want)
	}
}

func TestParse_BadNumeric(t *testing.T) {
	res := Parse(read(t, "bad_numeric.csv"), StatusPublished)

	// The parser surfaces the error AND still decodes the rows that didn't
	// error. All-or-nothing happens at the handler/service layer: the
	// handler refuses the upload entirely if res.Errors is non-empty.
	if len(res.Errors) == 0 {
		t.Fatal("expected errors, got none")
	}
	if len(res.Rows) != 2 {
		t.Errorf("expected 2 surviving rows, got %d", len(res.Rows))
	}
	found := false
	for _, e := range res.Errors {
		if e.Row == 2 && e.Column == "tuition_min" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected error on row 2 tuition_min, got %+v", res.Errors)
	}
}

func TestParse_BadEmail(t *testing.T) {
	res := Parse(read(t, "bad_email.csv"), StatusPublished)

	if len(res.Errors) == 0 {
		t.Fatal("expected errors, got none")
	}
	if len(res.Rows) != 2 {
		t.Errorf("expected 2 surviving rows, got %d", len(res.Rows))
	}
	found := false
	for _, e := range res.Errors {
		if e.Row == 2 && e.Column == "contact_email" && e.Value == "not-an-email" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected error on row 2 contact_email with value %q, got %+v", "not-an-email", res.Errors)
	}
}

func TestParse_BadLookups(t *testing.T) {
	// Parse only handles the row-level validation; name resolution is a
	// separate step. So bad_lookups.csv parses cleanly (the names are
	// just strings). Then ResolveNames rejects the unknown name.
	res := Parse(read(t, "bad_lookups.csv"), StatusPublished)
	if len(res.Errors) != 0 {
		t.Fatalf("parse should not error on unknown lookups, got %+v", res.Errors)
	}
	if len(res.Rows) != 2 {
		t.Fatalf("expected 2 parsed rows, got %d", len(res.Rows))
	}

	// ResolveNames: only "Bachelors" exists, "Wizardry" doesn't.
	lookups := map[string]string{
		"bachelors": "uuid-bachelors",
		"math":      "uuid-math",
	}
	lookupErrs := ResolveNames(res.Rows, lookups, lookups, nil)
	if len(lookupErrs) == 0 {
		t.Fatal("expected ResolveNames to flag the unknown name, got none")
	}
	found := false
	for _, e := range lookupErrs {
		if e.Column == "degree_levels" && strings.Contains(e.Message, "Wizardry") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected error naming Wizardry, got %+v", lookupErrs)
	}
}

func TestParse_DuplicateSlug(t *testing.T) {
	res := Parse(read(t, "duplicate_slug.csv"), StatusPublished)

	if len(res.Errors) == 0 {
		t.Fatal("expected duplicate-slug error, got none")
	}
	if len(res.Rows) != 1 {
		t.Errorf("expected 1 surviving row (first wins), got %d", len(res.Rows))
	}
	found := false
	for _, e := range res.Errors {
		if e.Row == 2 && e.Column == "slug" && strings.Contains(e.Message, "row 1") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected duplicate-slug error referencing row 1, got %+v", res.Errors)
	}
}

func TestParse_BOM(t *testing.T) {
	res := Parse(read(t, "bom.csv"), StatusPublished)

	if len(res.Errors) != 0 {
		t.Fatalf("BOM should be stripped transparently, got %+v", res.Errors)
	}
	if len(res.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(res.Rows))
	}
	if res.Rows[0].Slug != "bom-uni" {
		t.Errorf("expected slug=bom-uni, got %q", res.Rows[0].Slug)
	}
}

func TestParse_HeaderTypo(t *testing.T) {
	res := Parse(read(t, "header_typo.csv"), StatusPublished)

	if len(res.Errors) == 0 {
		t.Fatal("expected unknown-column error, got none")
	}
	found := false
	for _, e := range res.Errors {
		if e.Row == 0 && e.Column == "header" && strings.Contains(e.Message, "sulg") {
			found = true
		}
	}
	if !found {
		t.Errorf("expected header error mentioning 'sulg', got %+v", res.Errors)
	}
	if len(res.Rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(res.Rows))
	}
}

func TestParse_HeaderOnly(t *testing.T) {
	res := Parse(read(t, "header_only.csv"), StatusPublished)

	// No data rows = 0 rows, 0 errors (no work to do).
	if len(res.Errors) != 0 {
		t.Errorf("expected no errors for header-only file, got %+v", res.Errors)
	}
	if len(res.Rows) != 0 {
		t.Errorf("expected 0 rows, got %d", len(res.Rows))
	}
}

func TestParse_EmbeddedNewline(t *testing.T) {
	res := Parse(read(t, "embedded_newline.csv"), StatusPublished)

	if len(res.Errors) != 0 {
		t.Fatalf("quoted embedded newline should parse cleanly, got %+v", res.Errors)
	}
	if len(res.Rows) != 1 {
		t.Fatalf("expected 1 row, got %d", len(res.Rows))
	}
	if !strings.Contains(res.Rows[0].Overview, "embedded newline") {
		t.Errorf("expected overview to contain 'embedded newline', got %q", res.Rows[0].Overview)
	}
}

func TestParse_MissingRequired(t *testing.T) {
	res := Parse(read(t, "missing_required.csv"), StatusPublished)

	// Row is missing excerpt, website, overview, ownership, source_urls and
	// last_verified_on — all required when status=published (contact_email
	// is optional since the 2026-12-20 publish rule). The handler refuses the upload if any errors
	// surface; the parser still reports each missing field for the
	// admin's benefit.
	if len(res.Errors) == 0 {
		t.Fatal("expected missing-required errors, got none")
	}
	cols := map[string]bool{}
	for _, e := range res.Errors {
		cols[e.Column] = true
	}
	for _, want := range []string{"excerpt", "website", "overview", "ownership", "source_urls", "last_verified_on"} {
		if !cols[want] {
			t.Errorf("expected error on column %q, got %+v", want, res.Errors)
		}
	}
}

func TestParse_Empty(t *testing.T) {
	res := Parse(strings.NewReader(""), StatusPublished)

	if len(res.Errors) == 0 {
		t.Fatal("expected empty-file error, got none")
	}
	if len(res.Errors) != 1 || res.Errors[0].Column != "file" {
		t.Errorf("expected single file error, got %+v", res.Errors)
	}
}

func TestParse_DraftDoesNotRequirePublishedFields(t *testing.T) {
	// A draft row with only name+slug is valid; the rest can be empty.
	csv := "name,slug\nIncomplete Draft,draft-uni\n"
	res := Parse(strings.NewReader(csv), StatusDraft)

	if len(res.Errors) != 0 {
		t.Fatalf("draft should not require published-only fields, got %+v", res.Errors)
	}
	if len(res.Rows) != 1 {
		t.Errorf("expected 1 row, got %d", len(res.Rows))
	}
}

func TestParse_PublishedAllowsEmptyClassificationFields(t *testing.T) {
	// campus_setting, degree_levels, and majors are optional even on
	// publish — admins may import a row that's still being classified
	// and fill these in via the per-university edit endpoint later.
	// A CSV that includes the columns but leaves them blank must parse
	// without error (same as omitting the columns entirely).
	cases := []struct {
		name string
		csv  string
	}{
		{
			name: "columns omitted",
			csv: "name,slug,excerpt,country,city,institution_type,overview,contact_email,website,source_urls,last_verified_on\n" +
				"Acme U,acme-u,Short.,US,Springfield,Public,A university.,admissions@acme.edu,https://acme.edu,https://acme.edu/facts,2026-12-01\n",
		},
		{
			name: "columns present but blank",
			csv: "name,slug,excerpt,country,city,institution_type,overview,contact_email,website,source_urls,last_verified_on,campus_setting,degree_levels,majors\n" +
				"Acme U,acme-u,Short.,US,Springfield,Public,A university.,admissions@acme.edu,https://acme.edu,https://acme.edu/facts,2026-12-01,,,\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := Parse(strings.NewReader(tc.csv), StatusPublished)
			if len(res.Errors) != 0 {
				t.Fatalf("expected no errors on publish with empty classification fields, got %+v", res.Errors)
			}
			if len(res.Rows) != 1 {
				t.Errorf("expected 1 row, got %d", len(res.Rows))
			}
			row := res.Rows[0]
			if row.CampusSetting != "" {
				t.Errorf("expected empty CampusSetting, got %q", row.CampusSetting)
			}
			if len(row.DegreeLevelNames) != 0 {
				t.Errorf("expected empty DegreeLevelNames, got %v", row.DegreeLevelNames)
			}
			if len(row.MajorNames) != 0 {
				t.Errorf("expected empty MajorNames, got %v", row.MajorNames)
			}
		})
	}
}

func TestParse_DraftStillValidatesFormats(t *testing.T) {
	// Drafts skip required-fields but format rules still fire (cheap,
	// prevents obvious garbage from entering the DB).
	csv := "name,slug,contact_email\nBad Format,bad-format,not-an-email\n"
	res := Parse(strings.NewReader(csv), StatusDraft)

	if len(res.Errors) == 0 {
		t.Fatal("expected email format error on draft, got none")
	}
}

func TestValidateStatus(t *testing.T) {
	cases := []struct {
		in       string
		want     string
		wantErr  bool
	}{
		{"", StatusDraft, false},
		{"draft", StatusDraft, false},
		{"DRAFT", StatusDraft, false},
		{"  draft  ", StatusDraft, false},
		{"published", StatusPublished, false},
		{"PUBLISHED", StatusPublished, false},
		{"bogus", "", true},
	}
	for _, c := range cases {
		got, err := ValidateStatus(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("ValidateStatus(%q) err=%v wantErr=%v", c.in, err, c.wantErr)
		}
		if got != c.want {
			t.Errorf("ValidateStatus(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestSplitPipes(t *testing.T) {
	cases := []struct {
		in   string
		want []string
	}{
		{"", nil},
		{"a", []string{"a"}},
		{"a|b|c", []string{"a", "b", "c"}},
		{" a | b | c ", []string{"a", "b", "c"}},
		{"a||b", []string{"a", "b"}},
		{"a|a|a", []string{"a"}}, // dedupe
	}
	for _, c := range cases {
		got := splitPipes(c.in)
		if !equalSlices(got, c.want) {
			t.Errorf("splitPipes(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func equalSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func TestResolveNames_ReportsEveryUnknownNameWithRow(t *testing.T) {
	rows := []ParsedRow{{LineNumber: 7, DegreeLevelNames: []string{"Bachelor's", "Wizardry"}}}
	got := ResolveNames(rows, map[string]string{"bachelor's": "d1"}, nil, nil)
	if len(got) != 1 || got[0].Row != 7 || got[0].Column != "degree_levels" || got[0].Value != "Wizardry" {
		t.Fatalf("got %+v, want one degree_levels error on row 7 for Wizardry", got)
	}
}
