// Package profilefields holds the university and college profile fields
// added for a global directory (spec 2026-12-20, section 4): aliases,
// ownership and category, campuses, languages, intakes, fee rows in the
// published currency, English tests, application route and fee, living
// costs, rankings and recognition, FAQs, sources and "last verified".
//
// The columns live on the universities and colleges tables. They are read
// and written here with plain SQL so the sqlc row types the existing
// queries scan into stay unchanged.
package profilefields

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"fmu-backend/internal/content"
	"fmu-backend/internal/richtext"
)

// Fields is embedded in the university and college create / patch
// requests. nil = not sent (PATCH: leave unchanged).
type Fields struct {
	AlsoKnownAs         *[]string `json:"also_known_as,omitempty" validate:"omitempty,max=20,dive,max=255"`
	Ownership           *string   `json:"ownership,omitempty" validate:"omitempty,oneof=public private_non_profit private_for_profit not_stated"`
	InstitutionCategory *string   `json:"institution_category,omitempty" validate:"omitempty,oneof=university college institute_of_technology university_of_applied_sciences community_college other"`
	// USProgramLength is the old 2-Year / 4-Year type. US only.
	USProgramLength *string `json:"us_program_length,omitempty" validate:"omitempty,oneof=2_year 4_year"`

	CoverImageAlt             *string   `json:"cover_image_alt,omitempty" validate:"omitempty,max=255"`
	CoverImageRightsConfirmed *bool     `json:"cover_image_rights_confirmed,omitempty"`
	GalleryImageAlts          *[]string `json:"gallery_image_alts,omitempty" validate:"omitempty,max=10,dive,max=255"`
	OgImage                   *string   `json:"og_image,omitempty" validate:"omitempty,url,max=500"`

	Campuses                   *[]content.Campus `json:"campuses,omitempty" validate:"omitempty,max=30,dive"`
	InternationalAdmissionsURL *string           `json:"international_admissions_url,omitempty" validate:"omitempty,url,max=500"`
	// EnquiryEmail routes enquiries for claimed profiles. Not shown publicly.
	EnquiryEmail *string `json:"enquiry_email,omitempty" validate:"omitempty,email,max=255"`

	LanguagesOfInstruction *[]string          `json:"languages_of_instruction,omitempty" validate:"omitempty,max=10,dive,max=50"`
	Faculties              *[]content.Faculty `json:"faculties,omitempty" validate:"omitempty,max=50,dive"`
	IntakeMonths           *[]int             `json:"intake_months,omitempty" validate:"omitempty,max=12,dive,gte=1,lte=12"`
	IntakesVary            *bool              `json:"intakes_vary,omitempty"`

	// FMU-only.
	Accreditations *[]content.Accreditation `json:"accreditations,omitempty" validate:"omitempty,max=20,dive"`
	Rankings       *[]content.Ranking       `json:"rankings,omitempty" validate:"omitempty,max=30,dive"`

	Fees             *[]content.FeeRow       `json:"fees,omitempty" validate:"omitempty,max=20,dive"`
	EnglishTests     *[]content.EnglishTest  `json:"english_tests,omitempty" validate:"omitempty,max=10,dive"`
	ApplicationRoute *string                 `json:"application_route,omitempty" validate:"omitempty,oneof=direct ucas common_app uni_assist national_portal agent_only varies"`
	ApplyURL         *string                 `json:"apply_url,omitempty" validate:"omitempty,url,max=500"`
	ApplicationFee   *content.ApplicationFee `json:"application_fee,omitempty"`
	LivingCost       *content.LivingCost     `json:"living_cost,omitempty"`

	EmploymentRateDetails        *content.StatDetails `json:"employment_rate_details,omitempty"`
	AcceptanceRateDetails        *content.StatDetails `json:"acceptance_rate_details,omitempty"`
	NeedBlindInternational       *string              `json:"need_blind_international,omitempty" validate:"omitempty,oneof=yes no not_stated"`
	ScholarshipsForInternational *string              `json:"scholarships_for_international,omitempty" validate:"omitempty,oneof=yes no not_stated"`

	HousingStatus    *string                 `json:"housing_status,omitempty" validate:"omitempty,oneof=guaranteed_first_year_international available_not_guaranteed none not_stated"`
	AccommodationURL *string                 `json:"accommodation_url,omitempty" validate:"omitempty,url,max=500"`
	UniversityGroups *[]string               `json:"university_groups,omitempty" validate:"omitempty,max=10,dive,max=100"`
	StudentNumbers   *content.StudentNumbers `json:"student_numbers,omitempty"`

	Faqs    *[]content.FAQ    `json:"faqs,omitempty" validate:"omitempty,max=20,dive"`
	Sources *[]content.Source `json:"sources,omitempty" validate:"omitempty,max=50,dive"`
	// FMU-only.
	LastVerifiedOn *string `json:"last_verified_on,omitempty" validate:"omitempty,datetime=2006-01-02"`
	Noindex        *bool   `json:"noindex,omitempty"`
	InternalNotes  *string `json:"internal_notes,omitempty" validate:"omitempty,max=5000"`
}

// CollegeFields are the college-only additions.
type CollegeFields struct {
	RelationshipToUniversity *string `json:"relationship_to_university,omitempty" validate:"omitempty,oneof=affiliated constituent pathway_partner independent"`
	DegreeAwardedBy          *string `json:"degree_awarded_by,omitempty" validate:"omitempty,max=255"`
	AwardingUniversityID     *string `json:"awarding_university_id,omitempty" validate:"omitempty,uuid"`
	// FMU-only.
	AffiliationDetails *content.AffiliationDetails `json:"affiliation_details,omitempty"`
	SupportServiceIDs  *[]string                   `json:"support_service_ids,omitempty" validate:"omitempty,dive,uuid"`
}

// View is the read shape, embedded in the university and college
// responses.
type View struct {
	// OverviewHTML is the overview sanitized, with plain text upgraded to
	// paragraphs. Render this instead of overview.
	OverviewHTML string `json:"overview_html"`

	AlsoKnownAs               []string `json:"also_known_as"`
	Ownership                 string   `json:"ownership"`
	InstitutionCategory       string   `json:"institution_category"`
	USProgramLength           string   `json:"us_program_length"`
	CoverImageAlt             string   `json:"cover_image_alt"`
	CoverImageRightsConfirmed bool     `json:"cover_image_rights_confirmed"`
	GalleryImageAlts          []string `json:"gallery_image_alts"`
	OgImage                   string   `json:"og_image"`

	Campuses                   []content.Campus `json:"campuses"`
	InternationalAdmissionsURL string           `json:"international_admissions_url"`
	EnquiryEmail               string           `json:"enquiry_email,omitempty"`

	LanguagesOfInstruction []string          `json:"languages_of_instruction"`
	Faculties              []content.Faculty `json:"faculties"`
	IntakeMonths           []int             `json:"intake_months"`
	IntakesVary            bool              `json:"intakes_vary"`

	Accreditations []content.Accreditation `json:"accreditations"`
	Rankings       []content.Ranking       `json:"rankings"`

	Fees             []content.FeeRow        `json:"fees"`
	EnglishTests     []content.EnglishTest   `json:"english_tests"`
	ApplicationRoute string                  `json:"application_route"`
	ApplyURL         string                  `json:"apply_url"`
	ApplicationFee   *content.ApplicationFee `json:"application_fee"`
	LivingCost       *content.LivingCost     `json:"living_cost"`

	EmploymentRateDetails        *content.StatDetails `json:"employment_rate_details"`
	AcceptanceRateDetails        *content.StatDetails `json:"acceptance_rate_details"`
	NeedBlindInternational       string               `json:"need_blind_international"`
	ScholarshipsForInternational string               `json:"scholarships_for_international"`

	HousingStatus    string                  `json:"housing_status"`
	AccommodationURL string                  `json:"accommodation_url"`
	UniversityGroups []string                `json:"university_groups"`
	StudentNumbers   *content.StudentNumbers `json:"student_numbers"`

	Faqs           []content.FAQ    `json:"faqs"`
	Sources        []content.Source `json:"sources"`
	LastVerifiedOn *string          `json:"last_verified_on"`
	SuppliedBy     string           `json:"supplied_by"`
	Noindex        bool             `json:"noindex"`
	InternalNotes  string           `json:"internal_notes,omitempty"`

	// IsUS tells the page to show the US-only fields.
	IsUS bool `json:"is_us"`
}

// CollegeView adds the college-only fields.
type CollegeView struct {
	RelationshipToUniversity string                      `json:"relationship_to_university"`
	DegreeAwardedBy          string                      `json:"degree_awarded_by"`
	AwardingUniversityID     *string                     `json:"awarding_university_id"`
	AffiliationDetails       *content.AffiliationDetails `json:"affiliation_details"`
	SupportServices          []NamedRef                  `json:"support_services"`
}

type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Set is one column assignment.
type Set struct {
	Col string
	Val any
}

// Normalize cleans lists, sanitizes FAQ answers and upper-cases currencies.
func (f *Fields) Normalize() {
	for _, p := range []**[]string{&f.AlsoKnownAs, &f.LanguagesOfInstruction, &f.UniversityGroups} {
		if *p != nil {
			v := content.CleanStrings(**p)
			*p = &v
		}
	}
	if f.Faqs != nil {
		v := content.SanitizeFAQs(*f.Faqs)
		f.Faqs = &v
	}
	if f.Fees != nil {
		for i := range *f.Fees {
			(*f.Fees)[i].Currency = strings.ToUpper((*f.Fees)[i].Currency)
		}
	}
	upper := func(s *string) {
		if s != nil {
			*s = strings.ToUpper(*s)
		}
	}
	if f.ApplicationFee != nil {
		upper(&f.ApplicationFee.Currency)
	}
	if f.LivingCost != nil {
		upper(&f.LivingCost.Currency)
	}
}

// FMUOnly lists the FMU-only fields present in the request.
func (f *Fields) FMUOnly() []string {
	var out []string
	if f.Accreditations != nil {
		out = append(out, "accreditations")
	}
	if f.Rankings != nil {
		out = append(out, "rankings")
	}
	if f.LastVerifiedOn != nil {
		out = append(out, "last_verified_on")
	}
	if f.Noindex != nil {
		out = append(out, "noindex")
	}
	if f.InternalNotes != nil {
		out = append(out, "internal_notes")
	}
	return out
}

func (c *CollegeFields) FMUOnly() []string {
	if c.AffiliationDetails != nil {
		return []string{"affiliation_details"}
	}
	return nil
}

func strVal(v string) any {
	if v == "" {
		return nil
	}
	return v
}

// Sets returns the column assignments for the sent fields. suppliedBy is
// recorded on every write that changes something.
func (f *Fields) Sets(suppliedBy string) []Set {
	var out []Set
	s := func(col string, v *string) {
		if v != nil {
			out = append(out, Set{col, strVal(strings.TrimSpace(*v))})
		}
	}
	l := func(col string, v *[]string) {
		if v != nil {
			x := *v
			if x == nil {
				x = []string{}
			}
			out = append(out, Set{col, x})
		}
	}
	b := func(col string, v *bool) {
		if v != nil {
			out = append(out, Set{col, *v})
		}
	}
	l("also_known_as", f.AlsoKnownAs)
	s("ownership", f.Ownership)
	s("institution_category", f.InstitutionCategory)
	s("us_program_length", f.USProgramLength)
	s("cover_image_alt", f.CoverImageAlt)
	b("cover_image_rights_confirmed", f.CoverImageRightsConfirmed)
	l("gallery_image_alts", f.GalleryImageAlts)
	s("og_image", f.OgImage)
	if f.Campuses != nil {
		out = append(out, Set{"campuses", content.Marshal(*f.Campuses)})
	}
	s("international_admissions_url", f.InternationalAdmissionsURL)
	s("enquiry_email", f.EnquiryEmail)
	l("languages_of_instruction", f.LanguagesOfInstruction)
	if f.Faculties != nil {
		out = append(out, Set{"faculties", content.Marshal(*f.Faculties)})
	}
	if f.IntakeMonths != nil {
		months := make([]int16, 0, len(*f.IntakeMonths))
		seen := map[int]bool{}
		for _, m := range *f.IntakeMonths {
			if !seen[m] {
				seen[m] = true
				months = append(months, int16(m))
			}
		}
		out = append(out, Set{"intake_months", months})
	}
	b("intakes_vary", f.IntakesVary)
	if f.Accreditations != nil {
		out = append(out, Set{"accreditations", content.Marshal(*f.Accreditations)})
	}
	if f.Rankings != nil {
		out = append(out, Set{"rankings", content.Marshal(*f.Rankings)})
	}
	if f.Fees != nil {
		out = append(out, Set{"fees", content.Marshal(*f.Fees)})
	}
	if f.EnglishTests != nil {
		out = append(out, Set{"english_tests", content.Marshal(*f.EnglishTests)})
	}
	s("application_route", f.ApplicationRoute)
	s("apply_url", f.ApplyURL)
	if f.ApplicationFee != nil {
		out = append(out, Set{"application_fee", content.MarshalObject(f.ApplicationFee)})
	}
	if f.LivingCost != nil {
		out = append(out, Set{"living_cost", content.MarshalObject(f.LivingCost)})
	}
	if f.EmploymentRateDetails != nil {
		out = append(out, Set{"employment_rate_details", content.MarshalObject(f.EmploymentRateDetails)})
	}
	if f.AcceptanceRateDetails != nil {
		out = append(out, Set{"acceptance_rate_details", content.MarshalObject(f.AcceptanceRateDetails)})
	}
	s("need_blind_international", f.NeedBlindInternational)
	s("scholarships_for_international", f.ScholarshipsForInternational)
	s("housing_status", f.HousingStatus)
	s("accommodation_url", f.AccommodationURL)
	l("university_groups", f.UniversityGroups)
	if f.StudentNumbers != nil {
		out = append(out, Set{"student_numbers", content.MarshalObject(f.StudentNumbers)})
	}
	if f.Faqs != nil {
		out = append(out, Set{"faqs", content.Marshal(*f.Faqs)})
	}
	if f.Sources != nil {
		out = append(out, Set{"sources", content.Marshal(*f.Sources)})
	}
	if f.LastVerifiedOn != nil {
		out = append(out, Set{"last_verified_on", strVal(*f.LastVerifiedOn)})
	}
	b("noindex", f.Noindex)
	s("internal_notes", f.InternalNotes)
	if len(out) > 0 && suppliedBy != "" {
		out = append(out, Set{"supplied_by", suppliedBy})
	}
	return out
}

func (c *CollegeFields) Sets() []Set {
	var out []Set
	if c.RelationshipToUniversity != nil {
		out = append(out, Set{"relationship_to_university", strVal(*c.RelationshipToUniversity)})
	}
	if c.DegreeAwardedBy != nil {
		out = append(out, Set{"degree_awarded_by", strVal(strings.TrimSpace(*c.DegreeAwardedBy))})
	}
	if c.AwardingUniversityID != nil {
		out = append(out, Set{"awarding_university_id", strVal(*c.AwardingUniversityID)})
	}
	if c.AffiliationDetails != nil {
		out = append(out, Set{"affiliation_details", content.MarshalObject(c.AffiliationDetails)})
	}
	return out
}

// Exec is satisfied by pgxpool.Pool and pgx.Tx.
type Exec interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// Apply writes sets to one row of table ("universities" or "colleges").
func Apply(ctx context.Context, db Exec, table, id string, sets []Set) error {
	if len(sets) == 0 {
		return nil
	}
	parts := make([]string, len(sets))
	args := make([]any, len(sets)+1)
	for i, s := range sets {
		parts[i] = fmt.Sprintf("%s = $%d", s.Col, i+1)
		args[i] = s.Val
	}
	args[len(sets)] = id
	var got string
	return db.QueryRow(ctx,
		fmt.Sprintf("UPDATE %s SET %s WHERE id = $%d RETURNING id", table, strings.Join(parts, ", "), len(args)),
		args...).Scan(&got)
}

const viewCols = `COALESCE(overview, ''), COALESCE(country, ''),
	also_known_as, COALESCE(ownership, ''), COALESCE(institution_category, ''), COALESCE(us_program_length, ''),
	COALESCE(cover_image_alt, ''), cover_image_rights_confirmed, gallery_image_alts, COALESCE(og_image, ''),
	campuses, COALESCE(international_admissions_url, ''), COALESCE(enquiry_email, ''),
	languages_of_instruction, faculties, intake_months, intakes_vary,
	accreditations, rankings, fees, english_tests, COALESCE(application_route, ''), COALESCE(apply_url, ''),
	application_fee, living_cost, employment_rate_details, acceptance_rate_details,
	COALESCE(need_blind_international, ''), COALESCE(scholarships_for_international, ''),
	COALESCE(housing_status, ''), COALESCE(accommodation_url, ''), university_groups, student_numbers,
	faqs, sources, last_verified_on, COALESCE(supplied_by, ''), noindex, COALESCE(internal_notes, '')`

// Load reads the profile fields of one university or college.
func Load(ctx context.Context, db Exec, table, id string) (*View, error) {
	var (
		v                                                 View
		overview, country                                 string
		campuses, faculties, accr, ranks, fees, eng       []byte
		appFee, living, emp, acc, students, faqs, sources []byte
		months                                            []int16
		verified                                          pgtype.Date
	)
	err := db.QueryRow(ctx, "SELECT "+viewCols+" FROM "+table+" WHERE id = $1", id).Scan(
		&overview, &country,
		&v.AlsoKnownAs, &v.Ownership, &v.InstitutionCategory, &v.USProgramLength,
		&v.CoverImageAlt, &v.CoverImageRightsConfirmed, &v.GalleryImageAlts, &v.OgImage,
		&campuses, &v.InternationalAdmissionsURL, &v.EnquiryEmail,
		&v.LanguagesOfInstruction, &faculties, &months, &v.IntakesVary,
		&accr, &ranks, &fees, &eng, &v.ApplicationRoute, &v.ApplyURL,
		&appFee, &living, &emp, &acc,
		&v.NeedBlindInternational, &v.ScholarshipsForInternational,
		&v.HousingStatus, &v.AccommodationURL, &v.UniversityGroups, &students,
		&faqs, &sources, &verified, &v.SuppliedBy, &v.Noindex, &v.InternalNotes,
	)
	if err != nil {
		return nil, err
	}
	v.OverviewHTML = richtext.Sanitize(overview)
	v.IsUS = IsUS(country)
	v.Campuses = content.Unmarshal[content.Campus](campuses)
	v.Faculties = content.Unmarshal[content.Faculty](faculties)
	v.IntakeMonths = make([]int, len(months))
	for i, m := range months {
		v.IntakeMonths[i] = int(m)
	}
	v.Accreditations = content.Unmarshal[content.Accreditation](accr)
	v.Rankings = content.Unmarshal[content.Ranking](ranks)
	v.Fees = content.Unmarshal[content.FeeRow](fees)
	v.EnglishTests = content.Unmarshal[content.EnglishTest](eng)
	v.ApplicationFee = content.UnmarshalObject[content.ApplicationFee](appFee)
	v.LivingCost = content.UnmarshalObject[content.LivingCost](living)
	v.EmploymentRateDetails = content.UnmarshalObject[content.StatDetails](emp)
	v.AcceptanceRateDetails = content.UnmarshalObject[content.StatDetails](acc)
	v.StudentNumbers = content.UnmarshalObject[content.StudentNumbers](students)
	v.Faqs = content.Unmarshal[content.FAQ](faqs)
	v.Sources = content.Unmarshal[content.Source](sources)
	if verified.Valid {
		s := verified.Time.Format("2006-01-02")
		v.LastVerifiedOn = &s
	}
	for _, p := range []*[]string{&v.AlsoKnownAs, &v.GalleryImageAlts, &v.LanguagesOfInstruction, &v.UniversityGroups} {
		if *p == nil {
			*p = []string{}
		}
	}
	return &v, nil
}

// Public strips what only editors see: draft FAQs, internal notes and the
// enquiry routing email.
func (v *View) Public() {
	v.Faqs = content.PublishedFAQs(v.Faqs)
	v.InternalNotes = ""
	v.EnquiryEmail = ""
}

// LoadCollege reads the college-only fields.
func LoadCollege(ctx context.Context, db Exec, id string) (*CollegeView, error) {
	var (
		c   CollegeView
		aff []byte
	)
	err := db.QueryRow(ctx, `SELECT COALESCE(relationship_to_university, ''), COALESCE(degree_awarded_by, ''),
		awarding_university_id, affiliation_details FROM colleges WHERE id = $1`, id).
		Scan(&c.RelationshipToUniversity, &c.DegreeAwardedBy, &c.AwardingUniversityID, &aff)
	if err != nil {
		return nil, err
	}
	c.AffiliationDetails = content.UnmarshalObject[content.AffiliationDetails](aff)
	rows, err := db.Query(ctx, `SELECT s.id, s.name FROM support_services s
		JOIN college_support_services cs ON cs.support_service_id = s.id
		WHERE cs.college_id = $1 ORDER BY s.name`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	c.SupportServices = []NamedRef{}
	for rows.Next() {
		var n NamedRef
		if err := rows.Scan(&n.ID, &n.Name); err != nil {
			return nil, err
		}
		c.SupportServices = append(c.SupportServices, n)
	}
	return &c, rows.Err()
}

// IsUS reports whether a stored country value means the United States.
func IsUS(country string) bool {
	switch strings.ToLower(strings.TrimSpace(country)) {
	case "us", "usa", "united states", "united states of america", "u.s.", "u.s.a.":
		return true
	}
	return false
}
