// Package taxonomy holds the shared lists used by universities, colleges,
// catalog programs, institution programs and scholarships: degree levels,
// fields of study (UNESCO ISCED-F 2013 broad fields with FMU subjects under
// them) and the fixed option lists of the admin forms.
//
// The database rows are seeded by migration
// 20261219000001_institution_programs.up.sql; keep the two in sync.
package taxonomy

import "strings"

// Option is a {value, label} pair served by the lookups endpoints so the
// admin forms and the public pages use the same wording as the API.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// USOnly marks an option that the admin form shows only when the country is
// the United States.
type USOption struct {
	Value  string `json:"value"`
	Label  string `json:"label"`
	USOnly bool   `json:"us_only,omitempty"`
}

// DegreeLevel is one entry of the shared degree level list.
type DegreeLevel struct {
	Name     string
	Slug     string
	Position int
	// OldSlugs still resolve in URL filters.
	OldSlugs []string
}

// DegreeLevels is ordered by position (lowest first).
var DegreeLevels = []DegreeLevel{
	{Name: "Foundation / pathway", Slug: "foundation", Position: 10},
	{Name: "Certificate", Slug: "certificate", Position: 20},
	{Name: "Diploma / associate degree", Slug: "diploma-associate", Position: 30, OldSlugs: []string{"associate", "diploma"}},
	{Name: "Bachelor's", Slug: "bachelors", Position: 40},
	{Name: "Postgraduate certificate / diploma", Slug: "postgraduate-diploma", Position: 50},
	{Name: "Master's", Slug: "masters", Position: 60},
	{Name: "Doctorate", Slug: "doctorate", Position: 70},
	{Name: "Short course / language course", Slug: "short-course", Position: 80},
}

// BroadField is a UNESCO ISCED-F 2013 broad field.
type BroadField struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// BroadFields are the ISCED-F 2013 broad fields FMU uses (00 "Generic
// programmes and qualifications" is left out on purpose).
var BroadFields = []BroadField{
	{"01", "Education"},
	{"02", "Arts and humanities"},
	{"03", "Social sciences, journalism and information"},
	{"04", "Business, administration and law"},
	{"05", "Natural sciences, mathematics and statistics"},
	{"06", "Information and Communication Technologies"},
	{"07", "Engineering, manufacturing and construction"},
	{"08", "Agriculture, forestry, fisheries and veterinary"},
	{"09", "Health and welfare"},
	{"10", "Services"},
}

// Subject is an FMU field of study (level 2). Subjects live in the majors
// table so every existing university, college and scholarship link keeps
// working.
type Subject struct {
	Name      string
	Slug      string
	BroadCode string
	OldSlugs  []string
}

var Subjects = []Subject{
	{"Teaching & Education", "teaching-education", "01", nil},

	{"Art & Design", "art-design", "02", nil},
	{"Music & Performing Arts", "music-performing-arts", "02", nil},
	{"History & Philosophy", "history-philosophy", "02", nil},
	{"Languages & Literature", "languages-literature", "02", nil},

	{"Economics", "economics", "03", nil},
	{"Psychology", "psychology", "03", nil},
	{"Political Science & International Relations", "political-science", "03", nil},
	{"Sociology", "sociology", "03", nil},
	{"Journalism & Media", "journalism-media", "03", nil},

	{"Business & Management", "business-management", "04", []string{"business"}},
	{"Accounting & Finance", "accounting-finance", "04", nil},
	{"Marketing", "marketing", "04", nil},
	{"Law", "law", "04", nil},

	{"Biology", "biology", "05", nil},
	{"Chemistry", "chemistry", "05", nil},
	{"Physics", "physics", "05", nil},
	{"Environmental Science", "environmental-science", "05", nil},
	{"Mathematics & Statistics", "mathematics-statistics", "05", nil},

	{"Computer Science", "computer-science", "06", nil},
	{"Information Technology", "information-technology", "06", nil},
	{"Software Engineering", "software-engineering", "06", nil},
	{"Data Science", "data-science", "06", nil},
	{"Cybersecurity", "cybersecurity", "06", nil},

	{"Engineering", "engineering", "07", nil},
	{"Civil Engineering", "civil-engineering", "07", nil},
	{"Mechanical Engineering", "mechanical-engineering", "07", nil},
	{"Electrical & Electronic Engineering", "electrical-electronic-engineering", "07", nil},
	{"Chemical Engineering", "chemical-engineering", "07", nil},
	{"Architecture & Construction", "architecture-construction", "07", nil},

	{"Agriculture", "agriculture", "08", nil},
	{"Forestry", "forestry", "08", nil},
	{"Veterinary Science", "veterinary-science", "08", nil},

	{"Medicine", "medicine", "09", nil},
	{"Nursing", "nursing", "09", nil},
	{"Pharmacy", "pharmacy", "09", nil},
	{"Dentistry", "dentistry", "09", nil},
	{"Public Health", "public-health", "09", nil},
	{"Social Work", "social-work", "09", nil},

	{"Hospitality & Tourism", "hospitality-tourism", "10", nil},
	{"Sports Science", "sports-science", "10", nil},
	{"Transport & Logistics", "transport-logistics", "10", nil},
}

// DegreeLevelSlugToName maps every current and old slug to the DB name.
func DegreeLevelSlugToName() map[string]string {
	m := map[string]string{}
	for _, d := range DegreeLevels {
		m[d.Slug] = d.Name
		for _, o := range d.OldSlugs {
			m[o] = d.Name
		}
	}
	return m
}

// SubjectSlugToName maps every current and old subject slug to the DB name.
func SubjectSlugToName() map[string]string {
	m := map[string]string{}
	for _, s := range Subjects {
		m[s.Slug] = s.Name
		for _, o := range s.OldSlugs {
			m[o] = s.Name
		}
	}
	return m
}

func DegreeLevelNames() []string {
	out := make([]string, len(DegreeLevels))
	for i, d := range DegreeLevels {
		out[i] = d.Name
	}
	return out
}

func SubjectNames() []string {
	out := make([]string, len(Subjects))
	for i, s := range Subjects {
		out[i] = s.Name
	}
	return out
}

// BroadFieldName returns the broad field name for a code, "" if unknown.
func BroadFieldName(code string) string {
	for _, b := range BroadFields {
		if b.Code == code {
			return b.Name
		}
	}
	return ""
}

// --- Fixed option lists ---

var Ownership = []Option{
	{"public", "Public"},
	{"private_non_profit", "Private non-profit"},
	{"private_for_profit", "Private for-profit"},
	{"not_stated", "Not stated"},
}

var InstitutionCategory = []USOption{
	{"university", "University", false},
	{"college", "College", false},
	{"institute_of_technology", "Institute of technology / polytechnic", false},
	{"university_of_applied_sciences", "University of applied sciences", false},
	{"community_college", "Community college", true},
	{"other", "Other", false},
}

// USProgramLength is the old 2-Year / 4-Year split, US only.
var USProgramLength = []USOption{
	{"2_year", "2-Year", true},
	{"4_year", "4-Year", true},
}

var CollegeRelationship = []Option{
	{"affiliated", "Affiliated college (a university sets the curriculum and awards the degree)"},
	{"constituent", "Constituent college (part of the university)"},
	{"pathway_partner", "Pathway / partner college"},
	{"independent", "Independent college"},
}

var FeeStudentCategory = []USOption{
	{"international", "International", false},
	{"domestic", "Domestic", false},
	{"in_state", "In-state", true},
	{"out_of_state", "Out-of-state", true},
}

var FeeLevel = []Option{
	{"undergraduate", "Undergraduate"},
	{"postgraduate", "Postgraduate"},
	{"all", "All levels"},
}

var FeePeriod = []Option{
	{"per_year", "Per year"},
	{"per_semester", "Per semester"},
	{"per_credit", "Per credit"},
	{"whole_program", "Whole program"},
}

var EnglishTests = []Option{
	{"ielts_academic", "IELTS Academic"},
	{"toefl_ibt", "TOEFL iBT"},
	{"pte_academic", "PTE Academic"},
	{"duolingo", "Duolingo English Test"},
	{"cambridge", "Cambridge English"},
	{"other", "Other"},
}

var ApplicationRoutes = []USOption{
	{"direct", "Direct to the institution", false},
	{"ucas", "UCAS", false},
	{"common_app", "Common App", true},
	{"uni_assist", "uni-assist", false},
	{"national_portal", "National application portal", false},
	{"agent_only", "Agent only", false},
	{"varies", "Varies", false},
}

var Housing = []Option{
	{"guaranteed_first_year_international", "Guaranteed for first-year international students"},
	{"available_not_guaranteed", "Available, not guaranteed"},
	{"none", "No university housing"},
	{"not_stated", "Not stated"},
}

var YesNoNotStated = []Option{
	{"yes", "Yes"},
	{"no", "No"},
	{"not_stated", "Not stated"},
}

var LivingCostSourceTypes = []Option{
	{"institution_estimate", "The institution's own estimate"},
	{"visa_requirement", "Visa financial requirement"},
	{"other", "Other"},
}

// SupportServices are the global options for international students. The
// support_services lookup table holds them; US-only ones are flagged.
var SupportServices = []USOption{
	{"International student office", "International student office", false},
	{"Arrival / airport pickup", "Arrival / airport pickup", false},
	{"Accommodation help", "Accommodation help", false},
	{"Career services", "Career services", false},
	{"Counselling / mental health", "Counselling / mental health", false},
	{"Disability support", "Disability support", false},
	{"English language support", "English language support", false},
	{"LGBTQ+ support", "LGBTQ+ support", false},
	{"Greek Life", "Greek Life", true},
	{"Marching Band", "Marching Band", true},
	{"ROTC", "ROTC", true},
	{"Veteran Services", "Veteran Services", true},
}

var SuppliedBy = []Option{
	{"fmu_research", "FindMeUniversity research"},
	{"institution_representative", "Institution representative"},
}

var CatalogTypes = []Option{
	{"general_subject", "General subject"},
	{"named_national_degree", "Named national degree"},
}

var StudyModes = []Option{
	{"full_time", "Full-time"},
	{"part_time", "Part-time"},
}

var ProgramFormats = []Option{
	{"in_person", "In person"},
	{"online", "Online"},
	{"hybrid", "Hybrid"},
}

var DurationUnits = []Option{
	{"years", "Years"},
	{"semesters", "Semesters"},
	{"months", "Months"},
	{"weeks", "Weeks"},
}

var ProgramApplicationStatus = []Option{
	{"accepting", "Accepting applications"},
	{"closed", "Closed for this intake"},
	{"not_open_to_international", "Not open to international students"},
}

var ProgramStatus = []Option{
	{"draft", "Draft"},
	{"pending_review", "Pending review"},
	{"published", "Published"},
	{"archived", "Archived"},
}

// USOnlyFields lists the university and college fields the admin form and
// the public page show only when the country is the United States.
var USOnlyFields = []string{
	"in_state_tuition", "out_of_state_tuition", "acceptance_rate",
	"testing_policy", "sat_range", "act_range", "avg_high_school_gpa",
	"research_output", "need_based_aid", "work_study", "us_program_length",
	"special_affiliation_ids", "athletic_ids",
}

// Values returns the value list of an option slice (for oneof validation
// messages and tests).
func Values[T Option | USOption](opts []T) []string {
	out := make([]string, len(opts))
	for i, o := range opts {
		switch v := any(o).(type) {
		case Option:
			out[i] = v.Value
		case USOption:
			out[i] = v.Value
		}
	}
	return out
}

// Has reports whether v is one of the option values.
func Has[T Option | USOption](opts []T, v string) bool {
	for _, x := range Values(opts) {
		if x == v {
			return true
		}
	}
	return false
}

// DegreeLevelPosition returns the sort position of a degree level name
// (unknown names sort last).
func DegreeLevelPosition(name string) int {
	for _, d := range DegreeLevels {
		if d.Name == name {
			return d.Position
		}
	}
	return 1000
}

// SupportServiceUSOnly reports whether a support service is US only.
func SupportServiceUSOnly(name string) bool {
	for _, s := range SupportServices {
		if s.Value == name {
			return s.USOnly
		}
	}
	return false
}

// LegacyLookupNames maps lookup names used before the 2026-12-20 renames
// (lower case) to their current names. CSV uploads and other name-based
// inputs keep accepting the old names through AddLegacyNames.
var LegacyLookupNames = map[string]string{
	"associate":                    "Diploma / associate degree",
	"diploma":                      "Diploma / associate degree",
	"business":                     "Business & Management",
	"international student center": "International student office",
	"disability services":          "Disability support",
}

// AddLegacyNames adds the old names to a lower-cased name → id map, each
// pointing at the id of its current name. Names already in the map and
// names whose current name isn't in the map are left alone, so it is safe
// to call on any lookup table.
func AddLegacyNames(m map[string]string) {
	for old, cur := range LegacyLookupNames {
		if _, ok := m[old]; ok {
			continue
		}
		if id, ok := m[strings.ToLower(cur)]; ok {
			m[old] = id
		}
	}
}
