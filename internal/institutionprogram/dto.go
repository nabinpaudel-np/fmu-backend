// Package institutionprogram serves institution programs: a subject as
// taught at one university or college, with its own name, fees, intakes and
// requirements. Each one links to a catalog program (or is flagged "Not in
// catalog"), and an affiliated college's program can link to the parent
// university's program whose curriculum it teaches.
package institutionprogram

import (
	"time"

	"fmu-backend/internal/content"
)

const (
	OwnerUniversity = "university"
	OwnerCollege    = "college"
)

// Input is the body of POST (create) and PATCH (update). Every field is
// optional on PATCH: nil = leave unchanged. On create, official_name is
// required.
type Input struct {
	// CatalogProgramID links to a catalog program. "" = Not in catalog.
	CatalogProgramID *string `json:"catalog_program_id,omitempty" validate:"omitempty,uuid"`
	// ParentProgramID (colleges): the parent university's program this
	// college teaches. "" clears it.
	ParentProgramID *string `json:"parent_program_id,omitempty" validate:"omitempty,uuid"`

	// Identity
	OfficialName *string `json:"official_name,omitempty" validate:"omitempty,min=2,max=255"`
	// Slug defaults to the official name. FMU-only after create.
	Slug                 *string `json:"slug,omitempty" validate:"omitempty,min=2,max=255"`
	Credential           *string `json:"credential,omitempty" validate:"omitempty,max=100"`
	AwardingBody         *string `json:"awarding_body,omitempty" validate:"omitempty,max=255"`
	AwardingUniversityID *string `json:"awarding_university_id,omitempty" validate:"omitempty,uuid"`

	// Study
	DegreeLevelID         *string   `json:"degree_level_id,omitempty" validate:"omitempty,uuid"`
	FieldOfStudyID        *string   `json:"field_of_study_id,omitempty" validate:"omitempty,uuid"`
	DurationValue         *float64  `json:"duration_value,omitempty" validate:"omitempty,gt=0,lte=20"`
	DurationUnit          *string   `json:"duration_unit,omitempty" validate:"omitempty,oneof=years semesters months weeks"`
	PartTimeDurationValue *float64  `json:"part_time_duration_value,omitempty" validate:"omitempty,gt=0,lte=20"`
	PartTimeDurationUnit  *string   `json:"part_time_duration_unit,omitempty" validate:"omitempty,oneof=years semesters months weeks"`
	StudyModes            *[]string `json:"study_modes,omitempty" validate:"omitempty,dive,oneof=full_time part_time"`
	Formats               *[]string `json:"formats,omitempty" validate:"omitempty,dive,oneof=in_person online hybrid"`
	Campuses              *[]string `json:"campuses,omitempty" validate:"omitempty,max=20,dive,max=255"`
	Languages             *[]string `json:"languages,omitempty" validate:"omitempty,max=10,dive,max=50"`
	Specialisations       *[]string `json:"specialisations,omitempty" validate:"omitempty,max=50,dive,max=150"`

	// Dates
	Intakes           *[]content.Intake `json:"intakes,omitempty" validate:"omitempty,max=12,dive"`
	ApplicationStatus *string           `json:"application_status,omitempty" validate:"omitempty,oneof=accepting closed not_open_to_international"`

	// Costs
	Fees           *[]content.FeeRow `json:"fees,omitempty" validate:"omitempty,max=20,dive"`
	SeatsPerIntake *int              `json:"seats_per_intake,omitempty" validate:"omitempty,gte=0"`

	// Requirements
	AcademicRequirements   *string                `json:"academic_requirements,omitempty"`
	EnglishTests           *[]content.EnglishTest `json:"english_tests,omitempty" validate:"omitempty,max=10,dive"`
	OtherTests             *[]content.OtherTest   `json:"other_tests,omitempty" validate:"omitempty,max=10,dive"`
	PortfolioRequired      *bool                  `json:"portfolio_required,omitempty"`
	InterviewRequired      *bool                  `json:"interview_required,omitempty"`
	WorkExperienceRequired *bool                  `json:"work_experience_required,omitempty"`
	RequirementsNote       *string                `json:"requirements_note,omitempty" validate:"omitempty,max=1000"`

	// Recognition. FMU-only.
	Accreditations *[]content.Accreditation `json:"accreditations,omitempty" validate:"omitempty,max=20,dive"`

	// Content. Description "" = inherit from the parent / catalog program.
	Description  *string `json:"description,omitempty"`
	StudyContent *string `json:"study_content,omitempty"`
	// CareerTags overrides the catalog's career outcomes. Send
	// inherit_career_tags: true to go back to inheriting.
	CareerTags        *[]string `json:"career_tags,omitempty" validate:"omitempty,max=30,dive,max=100"`
	InheritCareerTags bool      `json:"inherit_career_tags,omitempty"`

	// Links
	OfficialURL *string `json:"official_url,omitempty" validate:"omitempty,url,max=500"`
	ApplyURL    *string `json:"apply_url,omitempty" validate:"omitempty,url,max=500"`

	// Trust
	Faqs           *[]content.FAQ    `json:"faqs,omitempty" validate:"omitempty,max=20,dive"`
	Sources        *[]content.Source `json:"sources,omitempty" validate:"omitempty,max=50,dive"`
	LastVerifiedOn *string           `json:"last_verified_on,omitempty" validate:"omitempty,datetime=2006-01-02"`

	// SEO
	SeoTitle       *string `json:"seo_title,omitempty" validate:"omitempty,max=70"`
	SeoDescription *string `json:"seo_description,omitempty" validate:"omitempty,max=160"`
	Noindex        *bool   `json:"noindex,omitempty"`

	// Status: admins may set any; representatives draft or pending_review.
	Status *string `json:"status,omitempty" validate:"omitempty,oneof=draft pending_review published archived"`
}

// RejectRequest sends a pending program back to its author.
type RejectRequest struct {
	Note string `json:"note" validate:"required,max=2000"`
}

type InstitutionRef struct {
	Type    string `json:"type"` // university | college
	ID      string `json:"id"`
	Name    string `json:"name"`
	Slug    string `json:"slug"`
	Country string `json:"country"`
	City    string `json:"city"`
	Logo    string `json:"logo"`
	Status  string `json:"status"`
}

type CatalogRef struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	CatalogType string `json:"catalog_type"`
}

type ParentRef struct {
	ID           string          `json:"id"`
	OfficialName string          `json:"official_name"`
	Slug         string          `json:"slug"`
	Institution  *InstitutionRef `json:"institution"`
}

type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Effective holds what the page shows after inheritance. Source says where
// each value came from: "program" (this record), "parent_program",
// "catalog", or "" when nothing is available.
type Effective struct {
	Credential         string    `json:"credential"`
	CredentialSource   string    `json:"credential_source"`
	AwardingBody       string    `json:"awarding_body"`
	AwardingBodySource string    `json:"awarding_body_source"`
	DegreeLevel        *NamedRef `json:"degree_level"`
	DegreeLevelSource  string    `json:"degree_level_source"`
	FieldOfStudy       *NamedRef `json:"field_of_study"`
	// DescriptionHTML is sanitized HTML. When DescriptionSource is
	// "catalog" the page labels it as general information about the subject.
	DescriptionHTML    string   `json:"description_html"`
	DescriptionSource  string   `json:"description_source"`
	StudyContentHTML   string   `json:"study_content_html"`
	StudyContentSource string   `json:"study_content_source"`
	CareerTags         []string `json:"career_tags"`
	CareerTagsSource   string   `json:"career_tags_source"`
	AcademicReqsHTML   string   `json:"academic_requirements_html"`
	CatalogProgramID   *string  `json:"catalog_program_id"`
}

// Quality is the "Page quality" meter (spec 2.6). A program gets its own
// indexable page only with the official URL plus at least 4 of the 7 facts.
type Quality struct {
	HasOfficialURL bool     `json:"has_official_url"`
	FactsMet       []string `json:"facts_met"`
	FactsMissing   []string `json:"facts_missing"`
	FactsNeeded    int      `json:"facts_needed"`
	Score          int      `json:"score"` // 0-100
	// MeetsBar: official URL + 4 facts. Indexable additionally needs the
	// program published and noindex off.
	MeetsBar  bool `json:"meets_bar"`
	Indexable bool `json:"indexable"`
}

type NextIntake struct {
	Month    int    `json:"month"`
	Year     int    `json:"year"`
	Deadline string `json:"deadline,omitempty"`
}

type Response struct {
	ID          string          `json:"id"`
	Institution *InstitutionRef `json:"institution"`
	// PagePath is where the front end serves the program page.
	PagePath string `json:"page_path"`

	CatalogProgram *CatalogRef `json:"catalog_program"`
	NotInCatalog   bool        `json:"not_in_catalog"`
	ParentProgram  *ParentRef  `json:"parent_program"`

	OfficialName         string  `json:"official_name"`
	Slug                 string  `json:"slug"`
	Credential           string  `json:"credential"`
	AwardingBody         string  `json:"awarding_body"`
	AwardingUniversityID *string `json:"awarding_university_id"`

	DegreeLevelID         *string  `json:"degree_level_id"`
	FieldOfStudyID        *string  `json:"field_of_study_id"`
	DurationValue         *float64 `json:"duration_value"`
	DurationUnit          string   `json:"duration_unit"`
	PartTimeDurationValue *float64 `json:"part_time_duration_value"`
	PartTimeDurationUnit  string   `json:"part_time_duration_unit"`
	StudyModes            []string `json:"study_modes"`
	Formats               []string `json:"formats"`
	Campuses              []string `json:"campuses"`
	Languages             []string `json:"languages"`
	Specialisations       []string `json:"specialisations"`

	Intakes           []content.Intake `json:"intakes"`
	NextIntake        *NextIntake      `json:"next_intake"`
	ApplicationStatus string           `json:"application_status"`

	Fees           []content.FeeRow `json:"fees"`
	SeatsPerIntake *int             `json:"seats_per_intake"`

	AcademicRequirements   string                `json:"academic_requirements"`
	EnglishTests           []content.EnglishTest `json:"english_tests"`
	OtherTests             []content.OtherTest   `json:"other_tests"`
	PortfolioRequired      bool                  `json:"portfolio_required"`
	InterviewRequired      bool                  `json:"interview_required"`
	WorkExperienceRequired bool                  `json:"work_experience_required"`
	RequirementsNote       string                `json:"requirements_note"`

	Accreditations []content.Accreditation `json:"accreditations"`

	// Stored values (nil description = inherit).
	Description  *string  `json:"description"`
	StudyContent *string  `json:"study_content"`
	CareerTags   []string `json:"career_tags"`

	Effective Effective `json:"effective"`

	OfficialURL string `json:"official_url"`
	ApplyURL    string `json:"apply_url"`

	Faqs           []content.FAQ    `json:"faqs"`
	Sources        []content.Source `json:"sources"`
	LastVerifiedOn *string          `json:"last_verified_on"`
	SuppliedBy     string           `json:"supplied_by"`

	SeoTitle       string  `json:"seo_title"`
	SeoDescription string  `json:"seo_description"`
	Noindex        bool    `json:"noindex"`
	Quality        Quality `json:"quality"`

	Status      string     `json:"status"`
	ReviewNote  string     `json:"review_note"`
	ReviewedAt  *time.Time `json:"reviewed_at"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// AffiliatedCollegeCount: for a university program, how many published
	// college programs teach it ("Taught at 40 affiliated colleges").
	AffiliatedCollegeCount int64 `json:"affiliated_college_count"`
}

// DetailResponse is the public program page.
type DetailResponse struct {
	Response
	OtherInstitutions  []Response        `json:"other_institutions"`
	AffiliatedColleges []Response        `json:"affiliated_colleges"`
	Scholarships       []ScholarshipCard `json:"scholarships"`
}

type ScholarshipCard struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Slug         string `json:"slug"`
	ProviderName string `json:"provider_name"`
	AwardAmount  string `json:"award_amount"`
	Logo         string `json:"logo"`
}

// InstitutionProgramsResponse is GET /universities/{id}/programs and
// /colleges/{id}/programs: the Programs tab.
type InstitutionProgramsResponse struct {
	Institution *InstitutionRef `json:"institution"`
	Items       []Response      `json:"items"`
	// Groups: the items grouped by degree level, in the shared level order.
	Groups []LevelGroup `json:"groups"`
	// DerivedDegreeLevels / DerivedFieldsOfStudy are worked out from the
	// published programs; the page shows these instead of hand-ticked
	// badges once the program list is complete.
	DerivedDegreeLevels  []NamedRef `json:"derived_degree_levels"`
	DerivedFieldsOfStudy []NamedRef `json:"derived_fields_of_study"`
}

type LevelGroup struct {
	DegreeLevel *NamedRef `json:"degree_level"`
	ProgramIDs  []string  `json:"program_ids"`
}
