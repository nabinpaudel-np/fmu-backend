package bulkimport

import (
	"net/mail"
	"strconv"
	"strings"
	"time"

	"fmu-backend/internal/content"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/profilefields"
	"fmu-backend/internal/taxonomy"
)

// ProfileColumns are the CSV columns for the global profile fields added by
// the 2026-12-20 spec. University and college uploads both accept them.
// List cells are pipe-separated, like degree_levels.
var ProfileColumns = []string{
	"also_known_as",            // pipe list
	"ownership",                // public | private_non_profit | private_for_profit | not_stated
	"institution_category",     // university | college | institute_of_technology | ...
	"us_program_length",        // 2_year | 4_year (US only)
	"languages_of_instruction", // pipe list
	"intake_months",            // pipe list of 1-12
	"international_admissions_url",
	"apply_url",
	"application_route", // direct | ucas | common_app | ...
	"housing_status",    // guaranteed_first_year_international | ...
	"accommodation_url",
	"enquiry_email",
	"source_urls",      // pipe list of URLs, stored as sources
	"last_verified_on", // YYYY-MM-DD
}

// ProfileOpts tells ParseProfile which defaults and rules apply.
type ProfileOpts struct {
	Status string
	// DefaultCategory fills institution_category when the cell is empty
	// ("university" or "college").
	DefaultCategory string
	// InstitutionType is the old mixed type column. When ownership is
	// empty it is worked out from it ("Public" → public, and so on),
	// the same way the migration filled existing rows.
	InstitutionType string
}

// ParseProfile reads the profile columns of one row. When the row is
// published it also enforces the parts of the publish rule that live in
// these columns: ownership (universities only), at least one source URL and
// the last verified date.
func ParseProfile(get func(string) string, line int, opts ProfileOpts, requireOwnership bool) (profilefields.Fields, []errs.RowError) {
	var (
		f   profilefields.Fields
		out []errs.RowError
	)
	bad := func(col, val, msg string) {
		out = append(out, errs.RowError{Row: line, Column: col, Value: val, Message: msg})
	}
	cell := func(col string) string { return strings.TrimSpace(get(col)) }
	published := opts.Status == StatusPublished

	if v := cleanSplit(get("also_known_as")); len(v) > 0 {
		f.AlsoKnownAs = &v
	}
	if v := cleanSplit(get("languages_of_instruction")); len(v) > 0 {
		f.LanguagesOfInstruction = &v
	}

	enum := func(col string, allowed []string, dst **string) {
		raw := cell(col)
		if raw == "" {
			return
		}
		v := strings.ToLower(raw)
		for _, a := range allowed {
			if a == v {
				*dst = &v
				return
			}
		}
		bad(col, raw, "must be one of: "+strings.Join(allowed, ", "))
	}
	enum("ownership", taxonomy.Values(taxonomy.Ownership), &f.Ownership)
	enum("institution_category", taxonomy.Values(taxonomy.InstitutionCategory), &f.InstitutionCategory)
	enum("us_program_length", taxonomy.Values(taxonomy.USProgramLength), &f.USProgramLength)
	enum("application_route", taxonomy.Values(taxonomy.ApplicationRoutes), &f.ApplicationRoute)
	enum("housing_status", taxonomy.Values(taxonomy.Housing), &f.HousingStatus)

	if f.Ownership == nil {
		if v := ownershipFromType(opts.InstitutionType); v != "" {
			f.Ownership = &v
		}
	}
	if f.USProgramLength == nil {
		if v := programLengthFromType(opts.InstitutionType); v != "" {
			f.USProgramLength = &v
		}
	}
	if f.InstitutionCategory == nil && opts.DefaultCategory != "" {
		v := opts.DefaultCategory
		f.InstitutionCategory = &v
	}

	if raw := cell("intake_months"); raw != "" {
		var months []int
		for _, p := range splitPipes(raw) {
			m, err := strconv.Atoi(p)
			if err != nil || m < 1 || m > 12 {
				bad("intake_months", p, "must be month numbers 1-12, separated by |")
				continue
			}
			months = append(months, m)
		}
		f.IntakeMonths = &months
	}

	url := func(col string, dst **string) {
		raw := cell(col)
		if raw == "" {
			return
		}
		if msg, ok := validateURL(raw, col); !ok {
			bad(col, raw, msg)
			return
		}
		*dst = &raw
	}
	url("international_admissions_url", &f.InternationalAdmissionsURL)
	url("apply_url", &f.ApplyURL)
	url("accommodation_url", &f.AccommodationURL)

	if raw := cell("enquiry_email"); raw != "" {
		if _, err := mail.ParseAddress(raw); err != nil {
			bad("enquiry_email", raw, "must be a valid email address")
		} else {
			f.EnquiryEmail = &raw
		}
	}

	if raw := cell("source_urls"); raw != "" {
		var sources []content.Source
		for _, p := range splitPipes(raw) {
			if msg, ok := validateURL(p, "source_urls"); !ok {
				bad("source_urls", p, msg)
				continue
			}
			sources = append(sources, content.Source{URL: p})
		}
		f.Sources = &sources
	}

	if raw := cell("last_verified_on"); raw != "" {
		if _, err := time.Parse("2006-01-02", raw); err != nil {
			bad("last_verified_on", raw, "must be a date in YYYY-MM-DD format")
		} else {
			f.LastVerifiedOn = &raw
		}
	}

	if published {
		if requireOwnership && f.Ownership == nil {
			bad("ownership", "", "is required when status=published (or give institution_type Public / Private Non-Profit / Private For-Profit)")
		}
		if f.Sources == nil || len(*f.Sources) == 0 {
			bad("source_urls", "", "at least one source URL is required when status=published")
		}
		if f.LastVerifiedOn == nil {
			bad("last_verified_on", "", "is required when status=published")
		}
	}

	f.Normalize()
	return f, out
}

func ownershipFromType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	switch {
	case t == "public":
		return "public"
	case strings.Contains(t, "non") && strings.Contains(t, "profit"):
		return "private_non_profit"
	case strings.Contains(t, "for") && strings.Contains(t, "profit"):
		return "private_for_profit"
	}
	return ""
}

func programLengthFromType(t string) string {
	t = strings.ToLower(strings.TrimSpace(t))
	switch {
	case strings.HasPrefix(t, "2") && strings.Contains(t, "year"):
		return "2_year"
	case strings.HasPrefix(t, "4") && strings.Contains(t, "year"):
		return "4_year"
	}
	return ""
}
