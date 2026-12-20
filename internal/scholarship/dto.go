package scholarship

import "time"

// EducationLevelResponse / DemographicResponse / MajorResponse are the slim
// {id, name} shapes returned in detail payloads and the /lookups bundle.
type EducationLevelResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type DemographicResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type MajorResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// CreateScholarshipRequest is the body for POST /scholarships. Only title and
// slug are required to save. Publishing (status "published", or no status)
// also needs description and award_amount, and the cross-field page rules;
// the service checks those, the same checks the publish endpoint runs.
// Every other field is optional, and "" means "no value".
type CreateScholarshipRequest struct {
	Title       string  `json:"title" validate:"max=255"`
	Slug        string  `json:"slug" validate:"max=255"`
	Description string  `json:"description"`
	AwardAmount string  `json:"award_amount" validate:"max=255"`
	AwardMin    float64 `json:"award_min" validate:"omitempty,gte=0"`
	AwardMax    float64 `json:"award_max" validate:"omitempty,gte=0"`
	Logo        string  `json:"logo" validate:"omitempty,url"`

	NumberOfAwards int32 `json:"number_of_awards" validate:"omitempty,gte=0"`
	IsRenewable    bool  `json:"is_renewable"`

	MinGpa                float64 `json:"min_gpa" validate:"omitempty,gte=0,lte=5"`
	RequiresFinancialNeed bool    `json:"requires_financial_need"`
	Country               string  `json:"country" validate:"omitempty,max=100"`
	State                 string  `json:"state" validate:"omitempty,max=100"`
	City                  string  `json:"city" validate:"omitempty,max=100"`

	// Dates take an RFC 3339 timestamp; "" or null means no date.
	ApplicationOpenDate   NullableTime `json:"application_open_date"`
	ApplicationDeadline   NullableTime `json:"application_deadline"`
	AwardNotificationDate NullableTime `json:"award_notification_date"`

	EssayRequired                 bool   `json:"essay_required"`
	EssayPrompt                   string `json:"essay_prompt"`
	RecommendationLettersRequired int32  `json:"recommendation_letters_required" validate:"omitempty,gte=0"`
	TranscriptRequirement         string `json:"transcript_requirement" validate:"omitempty,oneof=none official unofficial"`
	PortfolioRequired             bool   `json:"portfolio_required"`
	ApplicationUrl                string `json:"application_url" validate:"omitempty,url,max=500"`

	ProviderType  string `json:"provider_type" validate:"omitempty,max=50"`
	ProviderName  string `json:"provider_name" validate:"omitempty,max=255"`
	ContactEmail  string `json:"contact_email" validate:"omitempty,email,max=255"`
	ContactPhone  string `json:"contact_phone" validate:"omitempty,max=50"`
	InternalNotes string `json:"internal_notes"`
	UniversityID  string `json:"university_id" validate:"omitempty,uuid"`
	CollegeID     string `json:"college_id" validate:"omitempty,uuid"`

	SeoTitle       string `json:"seo_title" validate:"omitempty,max=70"`
	SeoDescription string `json:"seo_description" validate:"omitempty,max=160"`
	IsPopular      bool   `json:"is_popular"`
	IsFeatured     bool   `json:"is_featured"`

	EducationLevelIDs []string `json:"education_level_ids" validate:"omitempty,dive,uuid"`
	MajorIDs          []string `json:"major_ids" validate:"omitempty,dive,uuid"`
	DemographicIDs    []string `json:"demographic_ids" validate:"omitempty,dive,uuid"`

	// --- Page fields (2026-12-03 spec) ---

	// Basics
	Overview          string   `json:"overview"`
	CoverImage        string   `json:"cover_image" validate:"omitempty,url,max=500"`
	CoverImageAlt     string   `json:"cover_image_alt" validate:"omitempty,max=255"`
	OgImage           string   `json:"og_image" validate:"omitempty,url,max=500"`
	HostCountries     []string `json:"host_countries" validate:"omitempty,max=60,dive,iso3166_1_alpha2"`
	HostInstitutions  []string `json:"host_institutions" validate:"omitempty,max=50,dive,max=255"`
	HostUniversityIDs []string `json:"host_university_ids" validate:"omitempty,max=50,dive,uuid"`

	// Award
	AwardCurrency       string         `json:"award_currency" validate:"omitempty,iso4217"`
	AwardOriginalMin    float64        `json:"award_original_min" validate:"omitempty,gte=0"`
	AwardOriginalMax    float64        `json:"award_original_max" validate:"omitempty,gte=0"`
	AwardUsdConvertedOn string         `json:"award_usd_converted_on" validate:"omitempty,datetime=2006-01-02"`
	Duration            string         `json:"duration" validate:"omitempty,max=255"`
	Coverage            []CoverageItem `json:"coverage" validate:"omitempty,max=20,dive"`
	// FundingType is derived from Coverage when left empty.
	FundingType string `json:"funding_type" validate:"omitempty,oneof=full partial tuition_only stipend_only"`

	// Eligibility
	NationalityScope     string   `json:"nationality_scope" validate:"omitempty,oneof=all only except"`
	NationalityCountries []string `json:"nationality_countries" validate:"omitempty,max=250,dive,iso3166_1_alpha2"`
	OpenToAllFields      bool     `json:"open_to_all_fields"`
	AcademicRequirement  string   `json:"academic_requirement" validate:"omitempty,max=2000"`
	LanguageRequirement  string   `json:"language_requirement" validate:"omitempty,max=2000"`
	OtherRequirements    string   `json:"other_requirements" validate:"omitempty,max=5000"`

	// Application
	DeadlineType              string       `json:"deadline_type" validate:"omitempty,oneof=fixed varies rolling not_announced"`
	DeadlineTimezone          string       `json:"deadline_timezone" validate:"omitempty,max=64"`
	DeadlineNote              string       `json:"deadline_note" validate:"omitempty,max=1000"`
	ApplicationStatusOverride string       `json:"application_status_override" validate:"omitempty,oneof=open opens_soon closed not_announced varies"`
	Intake                    string       `json:"intake" validate:"omitempty,max=255"`
	CourseStartDate           NullableTime `json:"course_start_date"`
	ApplicationType           string       `json:"application_type" validate:"omitempty,oneof=automatic separate both"`
	HowToApplySteps           []string     `json:"how_to_apply_steps" validate:"omitempty,max=12,dive,max=1000"`
	DocumentsRequired         []string     `json:"documents_required" validate:"omitempty,dive,oneof=cv motivation_letter references transcripts degree_certificate language_test passport research_proposal portfolio other"`
	DocumentsVary             bool         `json:"documents_vary"`
	DocumentsNote             string       `json:"documents_note" validate:"omitempty,max=2000"`
	ThingsToKnow              []string     `json:"things_to_know" validate:"omitempty,max=20,dive,max=1000"`

	// Contact
	OfficialInfoUrl string `json:"official_info_url" validate:"omitempty,url,max=500"`

	// Trust, SEO & related
	LastVerifiedOn        string       `json:"last_verified_on" validate:"omitempty,datetime=2006-01-02"`
	Sources               []SourceLink `json:"sources" validate:"omitempty,max=10,dive"`
	Faqs                  []FAQ        `json:"faqs" validate:"omitempty,max=20,dive"`
	RelatedGuides         []GuideLink  `json:"related_guides" validate:"omitempty,max=10,dive"`
	RelatedScholarshipIDs []string     `json:"related_scholarship_ids" validate:"omitempty,max=12,dive,uuid"`
	RelatedProgramIDs     []string     `json:"related_program_ids" validate:"omitempty,max=12,dive,uuid"`

	Status string `json:"status" validate:"omitempty,oneof=draft published"`
}

// UpdateScholarshipRequest is the body for PATCH /scholarships/{id}. All fields
// are optional — pointer types distinguish "omit" (no change) from "send the
// zero value" (explicit update). On an optional field "" always clears it, so
// format rules are written `len=0|...` (a non-nil pointer to "" is still
// validated). Title and slug can't be cleared. The `*[]string` association
// fields are nil = leave untouched, non-nil (including []) = replace the list.
type UpdateScholarshipRequest struct {
	Title       *string  `json:"title,omitempty" validate:"omitempty,min=1,max=255"`
	Slug        *string  `json:"slug,omitempty" validate:"omitempty,min=2,max=255"`
	Description *string  `json:"description,omitempty"`
	AwardAmount *string  `json:"award_amount,omitempty" validate:"omitempty,max=255"`
	AwardMin    *float64 `json:"award_min,omitempty" validate:"omitempty,gte=0"`
	AwardMax    *float64 `json:"award_max,omitempty" validate:"omitempty,gte=0"`
	Logo        *string  `json:"logo,omitempty" validate:"omitempty,len=0|url"`

	NumberOfAwards *int32 `json:"number_of_awards,omitempty" validate:"omitempty,gte=0"`
	IsRenewable    *bool  `json:"is_renewable,omitempty"`

	MinGpa                *float64 `json:"min_gpa,omitempty" validate:"omitempty,gte=0,lte=5"`
	RequiresFinancialNeed *bool    `json:"requires_financial_need,omitempty"`
	Country               *string  `json:"country,omitempty" validate:"omitempty,max=100"`
	State                 *string  `json:"state,omitempty" validate:"omitempty,max=100"`
	City                  *string  `json:"city,omitempty" validate:"omitempty,max=100"`

	// Dates: left out or null = no change, "" = clear, RFC 3339 = set.
	ApplicationOpenDate   *NullableTime `json:"application_open_date,omitempty"`
	ApplicationDeadline   *NullableTime `json:"application_deadline,omitempty"`
	AwardNotificationDate *NullableTime `json:"award_notification_date,omitempty"`

	EssayRequired                 *bool   `json:"essay_required,omitempty"`
	EssayPrompt                   *string `json:"essay_prompt,omitempty"`
	RecommendationLettersRequired *int32  `json:"recommendation_letters_required,omitempty" validate:"omitempty,gte=0"`
	TranscriptRequirement         *string `json:"transcript_requirement,omitempty" validate:"omitempty,oneof='' none official unofficial"`
	PortfolioRequired             *bool   `json:"portfolio_required,omitempty"`
	ApplicationUrl                *string `json:"application_url,omitempty" validate:"omitempty,len=0|url,max=500"`

	ProviderType  *string `json:"provider_type,omitempty" validate:"omitempty,max=50"`
	ProviderName  *string `json:"provider_name,omitempty" validate:"omitempty,max=255"`
	ContactEmail  *string `json:"contact_email,omitempty" validate:"omitempty,len=0|email,max=255"`
	ContactPhone  *string `json:"contact_phone,omitempty" validate:"omitempty,max=50"`
	InternalNotes *string `json:"internal_notes,omitempty"`
	UniversityID  *string `json:"university_id,omitempty" validate:"omitempty,len=0|uuid"`
	CollegeID     *string `json:"college_id,omitempty" validate:"omitempty,len=0|uuid"`

	SeoTitle       *string `json:"seo_title,omitempty" validate:"omitempty,max=70"`
	SeoDescription *string `json:"seo_description,omitempty" validate:"omitempty,max=160"`
	IsPopular      *bool   `json:"is_popular,omitempty"`
	IsFeatured     *bool   `json:"is_featured,omitempty"`

	EducationLevelIDs *[]string `json:"education_level_ids,omitempty" validate:"omitempty,dive,uuid"`
	MajorIDs          *[]string `json:"major_ids,omitempty" validate:"omitempty,dive,uuid"`
	DemographicIDs    *[]string `json:"demographic_ids,omitempty" validate:"omitempty,dive,uuid"`

	// --- Page fields (2026-12-03 spec). Slices: nil = leave as is, [] = clear. ---

	Overview          *string   `json:"overview,omitempty"`
	CoverImage        *string   `json:"cover_image,omitempty" validate:"omitempty,len=0|url,max=500"`
	CoverImageAlt     *string   `json:"cover_image_alt,omitempty" validate:"omitempty,max=255"`
	OgImage           *string   `json:"og_image,omitempty" validate:"omitempty,len=0|url,max=500"`
	HostCountries     *[]string `json:"host_countries,omitempty" validate:"omitempty,max=60,dive,iso3166_1_alpha2"`
	HostInstitutions  *[]string `json:"host_institutions,omitempty" validate:"omitempty,max=50,dive,max=255"`
	HostUniversityIDs *[]string `json:"host_university_ids,omitempty" validate:"omitempty,max=50,dive,uuid"`

	AwardCurrency       *string         `json:"award_currency,omitempty" validate:"omitempty,len=0|iso4217"`
	AwardOriginalMin    *float64        `json:"award_original_min,omitempty" validate:"omitempty,gte=0"`
	AwardOriginalMax    *float64        `json:"award_original_max,omitempty" validate:"omitempty,gte=0"`
	AwardUsdConvertedOn *string         `json:"award_usd_converted_on,omitempty" validate:"omitempty,len=0|datetime=2006-01-02"`
	Duration            *string         `json:"duration,omitempty" validate:"omitempty,max=255"`
	Coverage            *[]CoverageItem `json:"coverage,omitempty" validate:"omitempty,max=20,dive"`
	// FundingType "" re-derives it from coverage. Left out, it is re-derived
	// when coverage changes unless it was picked by hand.
	FundingType *string `json:"funding_type,omitempty" validate:"omitempty,oneof='' full partial tuition_only stipend_only"`

	NationalityScope     *string   `json:"nationality_scope,omitempty" validate:"omitempty,oneof='' all only except"`
	NationalityCountries *[]string `json:"nationality_countries,omitempty" validate:"omitempty,max=250,dive,iso3166_1_alpha2"`
	OpenToAllFields      *bool     `json:"open_to_all_fields,omitempty"`
	AcademicRequirement  *string   `json:"academic_requirement,omitempty" validate:"omitempty,max=2000"`
	LanguageRequirement  *string   `json:"language_requirement,omitempty" validate:"omitempty,max=2000"`
	OtherRequirements    *string   `json:"other_requirements,omitempty" validate:"omitempty,max=5000"`

	DeadlineType              *string       `json:"deadline_type,omitempty" validate:"omitempty,oneof='' fixed varies rolling not_announced"`
	DeadlineTimezone          *string       `json:"deadline_timezone,omitempty" validate:"omitempty,max=64"`
	DeadlineNote              *string       `json:"deadline_note,omitempty" validate:"omitempty,max=1000"`
	ApplicationStatusOverride *string       `json:"application_status_override,omitempty" validate:"omitempty,oneof='' open opens_soon closed not_announced varies"`
	Intake                    *string       `json:"intake,omitempty" validate:"omitempty,max=255"`
	CourseStartDate           *NullableTime `json:"course_start_date,omitempty"`
	ApplicationType           *string       `json:"application_type,omitempty" validate:"omitempty,oneof='' automatic separate both"`
	HowToApplySteps           *[]string     `json:"how_to_apply_steps,omitempty" validate:"omitempty,max=12,dive,max=1000"`
	DocumentsRequired         *[]string     `json:"documents_required,omitempty" validate:"omitempty,dive,oneof=cv motivation_letter references transcripts degree_certificate language_test passport research_proposal portfolio other"`
	DocumentsVary             *bool         `json:"documents_vary,omitempty"`
	DocumentsNote             *string       `json:"documents_note,omitempty" validate:"omitempty,max=2000"`
	ThingsToKnow              *[]string     `json:"things_to_know,omitempty" validate:"omitempty,max=20,dive,max=1000"`

	OfficialInfoUrl *string `json:"official_info_url,omitempty" validate:"omitempty,len=0|url,max=500"`

	LastVerifiedOn        *string       `json:"last_verified_on,omitempty" validate:"omitempty,len=0|datetime=2006-01-02"`
	Sources               *[]SourceLink `json:"sources,omitempty" validate:"omitempty,max=10,dive"`
	Faqs                  *[]FAQ        `json:"faqs,omitempty" validate:"omitempty,max=20,dive"`
	RelatedGuides         *[]GuideLink  `json:"related_guides,omitempty" validate:"omitempty,max=10,dive"`
	RelatedScholarshipIDs *[]string     `json:"related_scholarship_ids,omitempty" validate:"omitempty,max=12,dive,uuid"`
	RelatedProgramIDs     *[]string     `json:"related_program_ids,omitempty" validate:"omitempty,max=12,dive,uuid"`
}

// ScholarshipResponse is the full row shape returned by the admin-only
// create/update/publish endpoints. InternalNotes is admin-only — the public
// GET handlers strip it before responding.
type ScholarshipResponse struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Slug        string  `json:"slug"`
	Description string  `json:"description"`
	AwardAmount string  `json:"award_amount"`
	AwardMin    float64 `json:"award_min"`
	AwardMax    float64 `json:"award_max"`
	Logo        string  `json:"logo"`

	NumberOfAwards int32 `json:"number_of_awards"`
	IsRenewable    bool  `json:"is_renewable"`

	MinGpa                float64 `json:"min_gpa"`
	RequiresFinancialNeed bool    `json:"requires_financial_need"`
	Country               string  `json:"country"`
	State                 string  `json:"state"`
	City                  string  `json:"city"`

	ApplicationOpenDate   *time.Time `json:"application_open_date"`
	ApplicationDeadline   *time.Time `json:"application_deadline"`
	AwardNotificationDate *time.Time `json:"award_notification_date"`

	EssayRequired                 bool   `json:"essay_required"`
	EssayPrompt                   string `json:"essay_prompt"`
	RecommendationLettersRequired int32  `json:"recommendation_letters_required"`
	TranscriptRequirement         string `json:"transcript_requirement"`
	PortfolioRequired             bool   `json:"portfolio_required"`
	ApplicationUrl                string `json:"application_url"`

	ProviderType string `json:"provider_type"`
	ProviderName string `json:"provider_name"`
	ContactEmail string `json:"contact_email"`
	ContactPhone string `json:"contact_phone"`
	// InternalNotes is admin-only; omitted from public responses.
	InternalNotes *string `json:"internal_notes,omitempty"`
	UniversityID  *string `json:"university_id"`
	CollegeID     *string `json:"college_id"`

	SeoTitle       string `json:"seo_title"`
	SeoDescription string `json:"seo_description"`
	IsPopular      bool   `json:"is_popular"`
	IsFeatured     bool   `json:"is_featured"`

	// --- Page fields (2026-12-03 spec) ---

	Overview string `json:"overview"`
	// OverviewHTML is the overview sanitized, plain text upgraded to
	// paragraphs. Render this one.
	OverviewHTML     string   `json:"overview_html"`
	CoverImage       string   `json:"cover_image"`
	CoverImageAlt    string   `json:"cover_image_alt"`
	OgImage          string   `json:"og_image"`
	HostCountries    []string `json:"host_countries"`
	HostInstitutions []string `json:"host_institutions"`

	AwardCurrency       string         `json:"award_currency"`
	AwardOriginalMin    float64        `json:"award_original_min"`
	AwardOriginalMax    float64        `json:"award_original_max"`
	AwardUsdConvertedOn *string        `json:"award_usd_converted_on"`
	Duration            string         `json:"duration"`
	Coverage            []CoverageItem `json:"coverage"`
	// FundingType is the stored value, or the one derived from Coverage.
	FundingType string `json:"funding_type"`

	NationalityScope     string   `json:"nationality_scope"`
	NationalityCountries []string `json:"nationality_countries"`
	OpenToAllFields      bool     `json:"open_to_all_fields"`
	AcademicRequirement  string   `json:"academic_requirement"`
	LanguageRequirement  string   `json:"language_requirement"`
	OtherRequirements    string   `json:"other_requirements"`

	DeadlineType              string `json:"deadline_type"`
	DeadlineTimezone          string `json:"deadline_timezone"`
	DeadlineNote              string `json:"deadline_note"`
	ApplicationStatusOverride string `json:"application_status_override"`
	// ApplicationStatus is computed: the override, else from deadline type + dates.
	ApplicationStatus string     `json:"application_status"`
	Intake            string     `json:"intake"`
	CourseStartDate   *time.Time `json:"course_start_date"`
	ApplicationType   string     `json:"application_type"`
	HowToApplySteps   []string   `json:"how_to_apply_steps"`
	DocumentsRequired []string   `json:"documents_required"`
	DocumentsVary     bool       `json:"documents_vary"`
	DocumentsNote     string     `json:"documents_note"`
	ThingsToKnow      []string   `json:"things_to_know"`

	OfficialInfoUrl string `json:"official_info_url"`

	LastVerifiedOn *string      `json:"last_verified_on"`
	Sources        []SourceLink `json:"sources"`
	Faqs           []FAQ        `json:"faqs"`
	RelatedGuides  []GuideLink  `json:"related_guides"`

	Status      string     `json:"status"`
	PublishedAt *time.Time `json:"published_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	// Warnings come back only from create and update: what the save fixed
	// on its own, and what still has to be fixed before publishing. The save
	// itself succeeded.
	Warnings []FieldError `json:"warnings,omitempty"`
}

// ScholarshipListItem is the slim shape returned by the paginated list and the
// favorites list. It carries the fields a search card needs plus the facet
// flags used for client-side badges.
type ScholarshipListItem struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Slug  string `json:"slug"`
	// Description is the card summary.
	Description           string     `json:"description"`
	AwardAmount           string     `json:"award_amount"`
	Logo                  string     `json:"logo"`
	ProviderType          string     `json:"provider_type"`
	ProviderName          string     `json:"provider_name"`
	Country               string     `json:"country"`
	ApplicationDeadline   *time.Time `json:"application_deadline"`
	MinGpa                float64    `json:"min_gpa"`
	RequiresFinancialNeed bool       `json:"requires_financial_need"`
	EssayRequired         bool       `json:"essay_required"`
	IsRenewable           bool       `json:"is_renewable"`
	IsPopular             bool       `json:"is_popular"`
	IsFeatured            bool       `json:"is_featured"`
	IsFavorited           bool       `json:"is_favorited"`

	CoverImage        string   `json:"cover_image"`
	HostCountries     []string `json:"host_countries"`
	FundingType       string   `json:"funding_type"`
	DeadlineType      string   `json:"deadline_type"`
	ApplicationStatus string   `json:"application_status"`
	NationalityScope  string   `json:"nationality_scope"`
	Duration          string   `json:"duration"`
	LastVerifiedOn    *string  `json:"last_verified_on"`
}

// ScholarshipDetailResponse is the full detail payload for GET /{id} — the row
// plus its resolved multi-value associations and the per-user is_favorited flag.
type ScholarshipDetailResponse struct {
	ScholarshipResponse
	EducationLevels []EducationLevelResponse `json:"education_levels"`
	Majors          []MajorResponse          `json:"majors"`
	Demographics    []DemographicResponse    `json:"demographics"`
	IsFavorited     bool                     `json:"is_favorited"`

	HostUniversities []HostUniversityResponse `json:"host_universities"`
	// RelatedScholarships are the hand-picked ones, or auto-matched ones when
	// none were picked (RelatedScholarshipsAuto tells which).
	RelatedScholarships     []RelatedScholarshipResponse `json:"related_scholarships"`
	RelatedScholarshipsAuto bool                         `json:"related_scholarships_auto"`
	RelatedPrograms         []RelatedProgramResponse     `json:"related_programs"`
}

// ScholarshipSearchResult is the slim typeahead shape for /scholarships/search.
type ScholarshipSearchResult struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	Slug         string `json:"slug"`
	ProviderName string `json:"provider_name"`
	ProviderType string `json:"provider_type"`
	Logo         string `json:"logo"`
	AwardAmount  string `json:"award_amount"`
	IsFavorited  bool   `json:"is_favorited"`
}

// AllScholarshipLookupsResponse is the bundled reference data for the create/
// filter forms. ProviderTypes is a static list (not a lookup table).
type AllScholarshipLookupsResponse struct {
	EducationLevels []EducationLevelResponse `json:"education_levels"`
	Demographics    []DemographicResponse    `json:"demographics"`
	Majors          []MajorResponse          `json:"majors"`
	ProviderTypes   []string                 `json:"provider_types"`

	CoverageItems       []Option `json:"coverage_items"`
	CoverageStatuses    []Option `json:"coverage_statuses"`
	FundingTypes        []Option `json:"funding_types"`
	NationalityScopes   []Option `json:"nationality_scopes"`
	DeadlineTypes       []Option `json:"deadline_types"`
	ApplicationStatuses []Option `json:"application_statuses"`
	ApplicationTypes    []Option `json:"application_types"`
	DocumentTypes       []Option `json:"document_types"`
}
