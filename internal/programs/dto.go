package programs

import "fmu-backend/internal/content"

// CreateProgramRequest creates a catalog program: a subject at a level,
// written for students comparing options in general. The five original
// fields stay required; everything else is optional so the old admin form
// keeps working.
type CreateProgramRequest struct {
	Title         string `json:"title"          validate:"required,min=1,max=255"`
	Description   string `json:"description"    validate:"required"`
	Excerpt       string `json:"excerpt"        validate:"required"`
	CareerOptions string `json:"career_options" validate:"omitempty"`
	DegreeID      string `json:"degree_id"      validate:"required,uuid"`

	ProgramExtras
}

// UpdateProgramRequest is the PUT body. The original five fields are
// replaced; each newer field is only changed when it is sent.
type UpdateProgramRequest struct {
	Title         string `json:"title"          validate:"required,min=1,max=255"`
	Description   string `json:"description"    validate:"required"`
	Excerpt       string `json:"excerpt"        validate:"required"`
	CareerOptions string `json:"career_options" validate:"omitempty"`
	DegreeID      string `json:"degree_id"      validate:"required,uuid"`

	ProgramExtras
}

// ProgramExtras are the fields added for the 2026-12-20 spec. nil = not
// sent (on update: leave unchanged).
type ProgramExtras struct {
	// Slug defaults to the title, slugified. Changing it keeps the old slug
	// as a redirect.
	Slug *string `json:"slug,omitempty" validate:"omitempty,min=2,max=255"`
	// CatalogType: general_subject (default) or named_national_degree.
	CatalogType    *string   `json:"catalog_type,omitempty" validate:"omitempty,oneof=general_subject named_national_degree"`
	FieldOfStudyID *string   `json:"field_of_study_id,omitempty" validate:"omitempty,uuid"`
	AlsoKnownAs    *[]string `json:"also_known_as,omitempty" validate:"omitempty,max=30,dive,max=100"`
	// CareerTags replaces the comma-separated career_options text.
	CareerTags          *[]string `json:"career_tags,omitempty" validate:"omitempty,max=30,dive,max=100"`
	TypicalDurationNote *string   `json:"typical_duration_note,omitempty" validate:"omitempty,max=500"`

	// Named national degrees only.
	NamedDegreeCountries *[]string `json:"named_degree_countries,omitempty" validate:"omitempty,dive,len=2"`
	CurriculumBody       *string   `json:"curriculum_body,omitempty" validate:"omitempty,max=255"`
	CurriculumBodyURL    *string   `json:"curriculum_body_url,omitempty" validate:"omitempty,url,max=500"`

	CoverImage     *string `json:"cover_image,omitempty" validate:"omitempty,url,max=500"`
	CoverImageAlt  *string `json:"cover_image_alt,omitempty" validate:"omitempty,max=255"`
	OgImage        *string `json:"og_image,omitempty" validate:"omitempty,url,max=500"`
	SeoTitle       *string `json:"seo_title,omitempty" validate:"omitempty,max=70"`
	SeoDescription *string `json:"seo_description,omitempty" validate:"omitempty,max=160"`
	Noindex        *bool   `json:"noindex,omitempty"`
	Status         *string `json:"status,omitempty" validate:"omitempty,oneof=draft published archived"`

	Faqs           *[]content.FAQ    `json:"faqs,omitempty" validate:"omitempty,max=20,dive"`
	Sources        *[]content.Source `json:"sources,omitempty" validate:"omitempty,max=50,dive"`
	LastVerifiedOn *string           `json:"last_verified_on,omitempty" validate:"omitempty,datetime=2006-01-02"`

	RelatedProgramIDs *[]string `json:"related_program_ids,omitempty" validate:"omitempty,max=20,dive,uuid"`
}

type FieldOfStudyRef struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BroadCode string `json:"broad_code,omitempty"`
	BroadName string `json:"broad_name,omitempty"`
}

type ProgramResponse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	// Description is the stored value. DescriptionHTML is the same text,
	// sanitized, with plain text upgraded to paragraphs: render this one.
	Description     string   `json:"description"`
	DescriptionHTML string   `json:"description_html"`
	Excerpt         *string  `json:"excerpt"`
	CareerOptions   *string  `json:"career_options"`
	CareerTags      []string `json:"career_tags"`
	DegreeID        string   `json:"degree_id"`

	CatalogType          string   `json:"catalog_type"`
	FieldOfStudyID       *string  `json:"field_of_study_id"`
	AlsoKnownAs          []string `json:"also_known_as"`
	TypicalDurationNote  string   `json:"typical_duration_note"`
	NamedDegreeCountries []string `json:"named_degree_countries"`
	CurriculumBody       string   `json:"curriculum_body"`
	CurriculumBodyURL    string   `json:"curriculum_body_url"`

	CoverImage     string `json:"cover_image"`
	CoverImageAlt  string `json:"cover_image_alt"`
	OgImage        string `json:"og_image"`
	SeoTitle       string `json:"seo_title"`
	SeoDescription string `json:"seo_description"`
	Noindex        bool   `json:"noindex"`
	Status         string `json:"status"`

	Faqs           []content.FAQ    `json:"faqs"`
	Sources        []content.Source `json:"sources"`
	LastVerifiedOn *string          `json:"last_verified_on"`

	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

// ProgramDetailResponse is GET /programs/{idOrSlug}: the program plus the
// names and links the catalog page needs.
type ProgramDetailResponse struct {
	ProgramResponse
	DegreeLevelName string           `json:"degree_level_name"`
	FieldOfStudy    *FieldOfStudyRef `json:"field_of_study"`
	RelatedPrograms []RelatedProgram `json:"related_programs"`
	// RequestedSlug is set when the program was found through an old slug.
	// The page should 301 to /programs/{slug}.
	RedirectFrom string `json:"redirect_from,omitempty"`
	// InstitutionCount is how many published institution programs link to
	// this catalog entry ("Where you can study this").
	InstitutionCount int64 `json:"institution_count"`
}

type RelatedProgram struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Slug        string `json:"slug"`
	CatalogType string `json:"catalog_type"`
	DegreeID    string `json:"degree_id"`
}

// ProgramLookupItem is the slim shape used in the bundled /lookups endpoint
// and the admin "Add program" picker.
type ProgramLookupItem struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Slug           string   `json:"slug"`
	DegreeID       string   `json:"degree_id"`
	CatalogType    string   `json:"catalog_type"`
	FieldOfStudyID *string  `json:"field_of_study_id"`
	AlsoKnownAs    []string `json:"also_known_as"`
	Status         string   `json:"status"`
}
