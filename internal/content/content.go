// Package content holds the structured blocks shared by universities,
// colleges, catalog programs and institution programs: FAQs, sources, fee
// rows, English test requirements, intakes, rankings, accreditation and so
// on. Each block is stored as a JSONB array on its owner's row, so one shape
// serves every content type without five copies of each table.
package content

import (
	"encoding/json"
	"strings"

	"fmu-backend/internal/richtext"
)

// FAQ is one question on a page. Answers are rich text (FAQ toolbar: bold,
// italic, lists, links) and are sanitized on save.
type FAQ struct {
	Question string `json:"question" validate:"required,max=120"`
	Answer   string `json:"answer" validate:"required,max=4000"`
	// SourceURL backs a fact in the answer. Optional, recommended.
	SourceURL string `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
	// Status: draft FAQs are kept for editors and left out of public pages.
	Status         string `json:"status,omitempty" validate:"omitempty,oneof=draft published"`
	LastReviewedOn string `json:"last_reviewed_on,omitempty" validate:"omitempty,datetime=2006-01-02"`
}

// Source is one entry of the source ledger behind a page.
type Source struct {
	// Claim says what the source supports, e.g. "Tuition 2027".
	Claim      string `json:"claim,omitempty" validate:"omitempty,max=255"`
	URL        string `json:"url" validate:"required,url,max=500"`
	AccessedOn string `json:"accessed_on,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Notes      string `json:"notes,omitempty" validate:"omitempty,max=500"`
}

// FeeRow is one tuition line, in the currency the institution publishes.
type FeeRow struct {
	StudentCategory string   `json:"student_category" validate:"required,oneof=international domestic in_state out_of_state"`
	Level           string   `json:"level,omitempty" validate:"omitempty,oneof=undergraduate postgraduate all"`
	AmountMin       *float64 `json:"amount_min,omitempty" validate:"omitempty,gte=0"`
	AmountMax       *float64 `json:"amount_max,omitempty" validate:"omitempty,gte=0"`
	Currency        string   `json:"currency" validate:"required,len=3,alpha"`
	Period          string   `json:"period" validate:"required,oneof=per_year per_semester per_credit whole_program"`
	FeeYear         int      `json:"fee_year,omitempty" validate:"omitempty,gte=2000,lte=2100"`
	SourceURL       string   `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
	Note            string   `json:"note,omitempty" validate:"omitempty,max=255"`
}

// EnglishTest is one accepted English test with its minimum scores.
type EnglishTest struct {
	Test            string   `json:"test" validate:"required,oneof=ielts_academic toefl_ibt pte_academic duolingo cambridge other"`
	TestName        string   `json:"test_name,omitempty" validate:"omitempty,max=100"` // for "other"
	OverallMin      *float64 `json:"overall_min,omitempty" validate:"omitempty,gte=0"`
	SectionMin      *float64 `json:"section_min,omitempty" validate:"omitempty,gte=0"`
	VariesByProgram bool     `json:"varies_by_program,omitempty"`
	Note            string   `json:"note,omitempty" validate:"omitempty,max=255"`
	SourceURL       string   `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
}

// OtherTest is a non-English admission test (GRE, GMAT, SAT, an entrance
// exam).
type OtherTest struct {
	Name    string `json:"name" validate:"required,max=100"`
	Minimum string `json:"minimum,omitempty" validate:"omitempty,max=50"`
	Note    string `json:"note,omitempty" validate:"omitempty,max=255"`
}

// Intake is one start date of an institution program.
type Intake struct {
	StartMonth       int    `json:"start_month" validate:"required,gte=1,lte=12"`
	StartYear        int    `json:"start_year,omitempty" validate:"omitempty,gte=2000,lte=2100"`
	Deadline         string `json:"deadline,omitempty" validate:"omitempty,datetime=2006-01-02"`
	DeadlineTimezone string `json:"deadline_timezone,omitempty" validate:"omitempty,max=64"`
	ForInternational bool   `json:"for_international,omitempty"`
	Rolling          bool   `json:"rolling,omitempty"`
	Note             string `json:"note,omitempty" validate:"omitempty,max=255"`
}

// Accreditation is a recognition or accreditation record (CRICOS code,
// national register entry, ABET, AACSB...). FMU-only.
type Accreditation struct {
	Body           string `json:"body" validate:"required,max=255"`
	RegistrationID string `json:"registration_id,omitempty" validate:"omitempty,max=100"`
	URL            string `json:"url,omitempty" validate:"omitempty,url,max=500"`
}

// Ranking is a published rank, kept structured so it can be updated each
// year. FMU-only.
type Ranking struct {
	Publisher   string `json:"publisher" validate:"required,max=100"`
	EditionYear int    `json:"edition_year" validate:"required,gte=1990,lte=2100"`
	Rank        string `json:"rank" validate:"required,max=20"` // as published, e.g. "=22" or "101-150"
	Subject     string `json:"subject,omitempty" validate:"omitempty,max=100"`
	URL         string `json:"url,omitempty" validate:"omitempty,url,max=500"`
}

type Campus struct {
	Name string `json:"name" validate:"required,max=255"`
	City string `json:"city,omitempty" validate:"omitempty,max=100"`
	Note string `json:"note,omitempty" validate:"omitempty,max=500"` // what's taught there
}

type Faculty struct {
	Name string `json:"name" validate:"required,max=255"`
	URL  string `json:"url,omitempty" validate:"omitempty,url,max=500"`
}

// Money is an amount in a currency.
type ApplicationFee struct {
	NoFee    bool     `json:"no_fee,omitempty"`
	Amount   *float64 `json:"amount,omitempty" validate:"omitempty,gte=0"`
	Currency string   `json:"currency,omitempty" validate:"omitempty,len=3,alpha"`
	Note     string   `json:"note,omitempty" validate:"omitempty,max=255"`
}

type LivingCost struct {
	Amount     *float64 `json:"amount,omitempty" validate:"omitempty,gte=0"`
	Currency   string   `json:"currency,omitempty" validate:"omitempty,len=3,alpha"`
	Period     string   `json:"period,omitempty" validate:"omitempty,oneof=per_month per_year"`
	SourceType string   `json:"source_type,omitempty" validate:"omitempty,oneof=institution_estimate visa_requirement other"`
	SourceURL  string   `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
}

// StatDetails qualifies a published number (employment rate, acceptance
// rate). The number is shown only with a year and a source.
type StatDetails struct {
	Year       int    `json:"year,omitempty" validate:"omitempty,gte=1990,lte=2100"`
	SourceURL  string `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
	Definition string `json:"definition,omitempty" validate:"omitempty,max=255"`
}

type StudentNumbers struct {
	Total                *int     `json:"total,omitempty" validate:"omitempty,gte=0"`
	InternationalPercent *float64 `json:"international_percent,omitempty" validate:"omitempty,gte=0,lte=100"`
	Year                 int      `json:"year,omitempty" validate:"omitempty,gte=1990,lte=2100"`
	SourceURL            string   `json:"source_url,omitempty" validate:"omitempty,url,max=500"`
}

// AffiliationDetails records a college's affiliation or registration.
// FMU-only.
type AffiliationDetails struct {
	Number          string `json:"number,omitempty" validate:"omitempty,max=100"`
	Year            int    `json:"year,omitempty" validate:"omitempty,gte=1800,lte=2100"`
	ApprovalBody    string `json:"approval_body,omitempty" validate:"omitempty,max=255"`
	ApprovalBodyURL string `json:"approval_body_url,omitempty" validate:"omitempty,url,max=500"`
}

// SanitizeFAQs trims questions, sanitizes answers and defaults the status
// to published. FAQs whose answer sanitizes to nothing are dropped.
func SanitizeFAQs(in []FAQ) []FAQ {
	if in == nil {
		return nil
	}
	out := make([]FAQ, 0, len(in))
	for _, f := range in {
		f.Question = strings.TrimSpace(f.Question)
		f.Answer = richtext.SanitizeInline(f.Answer)
		if f.Question == "" || f.Answer == "" {
			continue
		}
		if f.Status == "" {
			f.Status = "published"
		}
		out = append(out, f)
	}
	return out
}

// PublishedFAQs returns the FAQs a public page shows, in order, with the
// answers sanitized again before rendering.
func PublishedFAQs(in []FAQ) []FAQ {
	out := make([]FAQ, 0, len(in))
	for _, f := range in {
		if f.Status == "" || f.Status == "published" {
			f.Answer = richtext.SanitizeInline(f.Answer)
			out = append(out, f)
		}
	}
	return out
}

// Marshal encodes a block for a JSONB column. nil encodes as the empty
// array (or null for single objects passed as pointers).
func Marshal[T any](v []T) []byte {
	if v == nil {
		return []byte("[]")
	}
	b, err := json.Marshal(v)
	if err != nil {
		return []byte("[]")
	}
	return b
}

// MarshalObject encodes a single object; nil becomes SQL NULL.
func MarshalObject[T any](v *T) []byte {
	if v == nil {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return b
}

// Unmarshal decodes a JSONB array. Bad or empty input gives an empty slice
// so responses always carry [] instead of null.
func Unmarshal[T any](b []byte) []T {
	out := []T{}
	if len(b) == 0 {
		return out
	}
	if err := json.Unmarshal(b, &out); err != nil || out == nil {
		return []T{}
	}
	return out
}

// UnmarshalObject decodes a JSONB object; NULL or bad input gives nil.
func UnmarshalObject[T any](b []byte) *T {
	if len(b) == 0 || string(b) == "null" {
		return nil
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return nil
	}
	return &out
}

// CleanStrings trims entries, drops blanks and duplicates. nil stays nil
// (PATCH "leave unchanged").
func CleanStrings(in []string) []string {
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
		k := strings.ToLower(v)
		if _, ok := seen[k]; ok {
			continue
		}
		seen[k] = struct{}{}
		out = append(out, v)
	}
	return out
}
