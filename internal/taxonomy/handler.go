package taxonomy

import (
	"context"
	"net/http"
	"sort"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"fmu-backend/internal/response"
)

type DegreeLevelItem struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	Position int    `json:"position"`
}

type SubjectItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type BroadFieldItem struct {
	Code     string        `json:"code"`
	Name     string        `json:"name"`
	Subjects []SubjectItem `json:"subjects"`
}

type SupportServiceItem struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	USOnly bool   `json:"us_only"`
}

// Response is GET /api/v1/taxonomy: every shared list the admin forms and
// public filters need, in one call.
type Response struct {
	DegreeLevels []DegreeLevelItem `json:"degree_levels"`
	// FieldsOfStudy: ISCED-F 2013 broad fields with FMU subjects under
	// them. Subject ids are the same ids as major_ids.
	FieldsOfStudy      []BroadFieldItem     `json:"fields_of_study"`
	UngroupedSubjects  []SubjectItem        `json:"ungrouped_subjects"`
	SupportServices    []SupportServiceItem `json:"support_services"`
	Options            map[string]any       `json:"options"`
	USOnlyFields       []string             `json:"us_only_fields"`
	ProgramQualityRule map[string]any       `json:"program_quality_rule"`
}

type Handler struct {
	pool *pgxpool.Pool
}

func NewHandler(pool *pgxpool.Pool) *Handler {
	return &Handler{pool: pool}
}

func RegisterRoutes(r chi.Router, h *Handler) {
	r.Get("/api/v1/taxonomy", h.Get)
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	res, err := h.load(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, "something went wrong")
		return
	}
	response.Success(w, http.StatusOK, res)
}

func (h *Handler) load(ctx context.Context) (*Response, error) {
	res := &Response{
		DegreeLevels:      []DegreeLevelItem{},
		FieldsOfStudy:     []BroadFieldItem{},
		UngroupedSubjects: []SubjectItem{},
		SupportServices:   []SupportServiceItem{},
		USOnlyFields:      USOnlyFields,
		Options: map[string]any{
			"ownership":                  Ownership,
			"institution_category":       InstitutionCategory,
			"us_program_length":          USProgramLength,
			"college_relationship":       CollegeRelationship,
			"fee_student_category":       FeeStudentCategory,
			"fee_level":                  FeeLevel,
			"fee_period":                 FeePeriod,
			"english_tests":              EnglishTests,
			"application_routes":         ApplicationRoutes,
			"housing":                    Housing,
			"yes_no_not_stated":          YesNoNotStated,
			"living_cost_source_types":   LivingCostSourceTypes,
			"supplied_by":                SuppliedBy,
			"catalog_types":              CatalogTypes,
			"study_modes":                StudyModes,
			"program_formats":            ProgramFormats,
			"duration_units":             DurationUnits,
			"program_application_status": ProgramApplicationStatus,
			"program_status":             ProgramStatus,
		},
		ProgramQualityRule: map[string]any{
			"requires_official_url": true,
			"facts_needed":          4,
			"facts": []Option{
				{"duration", "Duration"},
				{"tuition_with_currency", "Tuition with currency"},
				{"intake_months", "Intake months"},
				{"language_of_instruction", "Language of instruction"},
				{"english_test_minimum", "English test minimum"},
				{"application_deadline", "Application deadline"},
				{"own_description_80_words", "Its own description of 80 or more words"},
			},
		},
	}

	slugs := map[string]DegreeLevel{}
	for _, d := range DegreeLevels {
		slugs[d.Name] = d
	}
	rows, err := h.pool.Query(ctx, `SELECT id, name FROM degree_levels`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var it DegreeLevelItem
		if err := rows.Scan(&it.ID, &it.Name); err != nil {
			rows.Close()
			return nil, err
		}
		it.Slug, it.Position = slugs[it.Name].Slug, DegreeLevelPosition(it.Name)
		res.DegreeLevels = append(res.DegreeLevels, it)
	}
	rows.Close()
	sort.SliceStable(res.DegreeLevels, func(i, j int) bool { return res.DegreeLevels[i].Position < res.DegreeLevels[j].Position })

	subjSlug := map[string]string{}
	for _, s := range Subjects {
		subjSlug[s.Name] = s.Slug
	}
	broad := map[string]*BroadFieldItem{}
	for _, b := range BroadFields {
		res.FieldsOfStudy = append(res.FieldsOfStudy, BroadFieldItem{Code: b.Code, Name: b.Name, Subjects: []SubjectItem{}})
	}
	for i := range res.FieldsOfStudy {
		broad[res.FieldsOfStudy[i].Code] = &res.FieldsOfStudy[i]
	}
	rows, err = h.pool.Query(ctx, `SELECT id, name, COALESCE(broad_field_code, '') FROM majors ORDER BY name`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var s SubjectItem
		var code string
		if err := rows.Scan(&s.ID, &s.Name, &code); err != nil {
			rows.Close()
			return nil, err
		}
		s.Slug = subjSlug[s.Name]
		if b, ok := broad[code]; ok {
			b.Subjects = append(b.Subjects, s)
		} else {
			res.UngroupedSubjects = append(res.UngroupedSubjects, s)
		}
	}
	rows.Close()

	rows, err = h.pool.Query(ctx, `SELECT id, name FROM support_services ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var s SupportServiceItem
		if err := rows.Scan(&s.ID, &s.Name); err != nil {
			return nil, err
		}
		s.USOnly = SupportServiceUSOnly(s.Name)
		res.SupportServices = append(res.SupportServices, s)
	}
	return res, rows.Err()
}
