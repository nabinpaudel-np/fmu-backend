package institutionprogram

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"fmu-backend/internal/errs"
)

// row is one institution_programs row.
type row struct {
	ID                     string
	UniversityID           *string
	CollegeID              *string
	CatalogProgramID       *string
	ParentProgramID        *string
	OfficialName           string
	Slug                   string
	Credential             *string
	AwardingBody           *string
	AwardingUniversityID   *string
	DegreeLevelID          *string
	FieldOfStudyID         *string
	DurationValue          *float64
	DurationUnit           *string
	PartTimeDurationValue  *float64
	PartTimeDurationUnit   *string
	StudyModes             []string
	Formats                []string
	Campuses               []string
	Languages              []string
	Specialisations        []string
	Intakes                []byte
	ApplicationStatus      *string
	Fees                   []byte
	SeatsPerIntake         *int32
	AcademicRequirements   *string
	EnglishTests           []byte
	OtherTests             []byte
	PortfolioRequired      bool
	InterviewRequired      bool
	WorkExperienceRequired bool
	RequirementsNote       *string
	Accreditations         []byte
	Description            *string
	StudyContent           *string
	CareerTags             []string
	CareerTagsSet          bool
	OfficialURL            *string
	ApplyURL               *string
	Faqs                   []byte
	Sources                []byte
	LastVerifiedOn         pgtype.Date
	SuppliedBy             *string
	SeoTitle               *string
	SeoDescription         *string
	Noindex                bool
	Status                 string
	ReviewNote             *string
	SubmittedBy            *string
	ReviewedBy             *string
	ReviewedAt             *time.Time
	PublishedAt            *time.Time
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

const selectCols = `ip.id, ip.university_id, ip.college_id, ip.catalog_program_id, ip.parent_program_id,
	ip.official_name, ip.slug, ip.credential, ip.awarding_body, ip.awarding_university_id,
	ip.degree_level_id, ip.field_of_study_id, ip.duration_value::float8, ip.duration_unit,
	ip.part_time_duration_value::float8, ip.part_time_duration_unit,
	ip.study_modes, ip.formats, ip.campuses, ip.languages, ip.specialisations,
	ip.intakes, ip.application_status, ip.fees, ip.seats_per_intake,
	ip.academic_requirements, ip.english_tests, ip.other_tests,
	ip.portfolio_required, ip.interview_required, ip.work_experience_required, ip.requirements_note,
	ip.accreditations, ip.description, ip.study_content, COALESCE(ip.career_tags, '{}'), ip.career_tags IS NOT NULL,
	ip.official_url, ip.apply_url, ip.faqs, ip.sources, ip.last_verified_on, ip.supplied_by,
	ip.seo_title, ip.seo_description, ip.noindex,
	ip.status, ip.review_note, ip.submitted_by, ip.reviewed_by, ip.reviewed_at, ip.published_at,
	ip.created_at, ip.updated_at`

func scanRow(s pgx.Row) (row, error) {
	var r row
	err := s.Scan(
		&r.ID, &r.UniversityID, &r.CollegeID, &r.CatalogProgramID, &r.ParentProgramID,
		&r.OfficialName, &r.Slug, &r.Credential, &r.AwardingBody, &r.AwardingUniversityID,
		&r.DegreeLevelID, &r.FieldOfStudyID, &r.DurationValue, &r.DurationUnit,
		&r.PartTimeDurationValue, &r.PartTimeDurationUnit,
		&r.StudyModes, &r.Formats, &r.Campuses, &r.Languages, &r.Specialisations,
		&r.Intakes, &r.ApplicationStatus, &r.Fees, &r.SeatsPerIntake,
		&r.AcademicRequirements, &r.EnglishTests, &r.OtherTests,
		&r.PortfolioRequired, &r.InterviewRequired, &r.WorkExperienceRequired, &r.RequirementsNote,
		&r.Accreditations, &r.Description, &r.StudyContent, &r.CareerTags, &r.CareerTagsSet,
		&r.OfficialURL, &r.ApplyURL, &r.Faqs, &r.Sources, &r.LastVerifiedOn, &r.SuppliedBy,
		&r.SeoTitle, &r.SeoDescription, &r.Noindex,
		&r.Status, &r.ReviewNote, &r.SubmittedBy, &r.ReviewedBy, &r.ReviewedAt, &r.PublishedAt,
		&r.CreatedAt, &r.UpdatedAt,
	)
	return r, err
}

func collect(rows pgx.Rows) ([]row, error) {
	defer rows.Close()
	out := []row{}
	for rows.Next() {
		r, err := scanRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (r row) ownerType() string {
	if r.UniversityID != nil {
		return OwnerUniversity
	}
	return OwnerCollege
}

func (r row) ownerID() string {
	if r.UniversityID != nil {
		return *r.UniversityID
	}
	return *r.CollegeID
}

// catalogRow is the part of a catalog program inheritance needs.
type catalogRow struct {
	ID             string
	Title          string
	Slug           string
	CatalogType    string
	Description    string
	CareerTags     []string
	DegreeID       string
	FieldOfStudyID *string
	Status         string
}

// set is one column assignment for INSERT/UPDATE.
type set struct {
	col string
	val any
}

// ListFilter selects institution programs.
type ListFilter struct {
	OwnerType string // university | college | "" (both)
	OwnerID   string
	// CatalogProgramID matches directly linked programs and college
	// programs whose parent program links to it.
	CatalogProgramID string
	ParentProgramID  string
	Statuses         []string
	NotInCatalog     bool
	Search           string
	Country          string
	IntakeMonth      int
	StudyMode        string
	Format           string
	Language         string
	DegreeLevelID    string
	ExcludeID        string
	// PublishedInstitutionsOnly hides programs whose university or college
	// is not published (public pages).
	PublishedInstitutionsOnly bool
	Limit                     int
	Offset                    int
}

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func mapErr(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return errs.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "22P02":
			return errs.ErrNotFound
		case "23505":
			return errs.ErrInstitutionProgramSlugTaken
		case "23503":
			field := strings.TrimPrefix(strings.TrimSuffix(pgErr.ConstraintName, "_fkey"), "institution_programs_")
			return &errs.InvalidReferencesError{References: map[string][]string{field: {"does not exist"}}}
		}
	}
	return err
}

func (r *Repository) Insert(ctx context.Context, sets []set) (string, error) {
	cols := make([]string, len(sets))
	ph := make([]string, len(sets))
	args := make([]any, len(sets))
	for i, s := range sets {
		cols[i] = s.col
		ph[i] = fmt.Sprintf("$%d", i+1)
		args[i] = s.val
	}
	var id string
	err := r.pool.QueryRow(ctx,
		"INSERT INTO institution_programs ("+strings.Join(cols, ", ")+") VALUES ("+strings.Join(ph, ", ")+") RETURNING id",
		args...).Scan(&id)
	return id, mapErr(err)
}

func (r *Repository) Update(ctx context.Context, id string, sets []set) error {
	parts := make([]string, 0, len(sets)+1)
	args := make([]any, 0, len(sets)+1)
	for _, s := range sets {
		args = append(args, s.val)
		parts = append(parts, fmt.Sprintf("%s = $%d", s.col, len(args)))
	}
	parts = append(parts, "updated_at = NOW()")
	args = append(args, id)
	tag, err := r.pool.Exec(ctx,
		fmt.Sprintf("UPDATE institution_programs SET %s WHERE id = $%d", strings.Join(parts, ", "), len(args)),
		args...)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM institution_programs WHERE id = $1", id)
	if err != nil {
		return mapErr(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func (r *Repository) Get(ctx context.Context, id string) (row, error) {
	res, err := scanRow(r.pool.QueryRow(ctx, "SELECT "+selectCols+" FROM institution_programs ip WHERE ip.id = $1", id))
	return res, mapErr(err)
}

func (r *Repository) GetBySlug(ctx context.Context, ownerType, ownerID, slug string) (row, error) {
	col := "university_id"
	if ownerType == OwnerCollege {
		col = "college_id"
	}
	res, err := scanRow(r.pool.QueryRow(ctx,
		"SELECT "+selectCols+" FROM institution_programs ip WHERE ip."+col+" = $1 AND ip.slug = $2", ownerID, slug))
	return res, mapErr(err)
}

func (r *Repository) SlugExists(ctx context.Context, ownerType, ownerID, slug, exceptID string) (bool, error) {
	col := "university_id"
	if ownerType == OwnerCollege {
		col = "college_id"
	}
	var ok bool
	err := r.pool.QueryRow(ctx,
		"SELECT EXISTS (SELECT 1 FROM institution_programs WHERE "+col+" = $1 AND slug = $2 AND id::text <> $3)",
		ownerID, slug, exceptID).Scan(&ok)
	return ok, err
}

func buildWhere(f ListFilter) (string, []any) {
	var (
		conds []string
		args  []any
	)
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, strings.ReplaceAll(cond, "?", fmt.Sprintf("$%d", len(args))))
	}
	switch f.OwnerType {
	case OwnerUniversity:
		if f.OwnerID != "" {
			add("ip.university_id = ?", f.OwnerID)
		} else {
			conds = append(conds, "ip.university_id IS NOT NULL")
		}
	case OwnerCollege:
		if f.OwnerID != "" {
			add("ip.college_id = ?", f.OwnerID)
		} else {
			conds = append(conds, "ip.college_id IS NOT NULL")
		}
	}
	if f.CatalogProgramID != "" {
		add("COALESCE(ip.catalog_program_id, pp.catalog_program_id) = ?", f.CatalogProgramID)
	}
	if f.ParentProgramID != "" {
		add("ip.parent_program_id = ?", f.ParentProgramID)
	}
	if len(f.Statuses) > 0 {
		add("ip.status = ANY(?)", f.Statuses)
	}
	if f.NotInCatalog {
		conds = append(conds, "ip.catalog_program_id IS NULL AND (pp.id IS NULL OR pp.catalog_program_id IS NULL)")
	}
	if f.Search != "" {
		add("ip.official_name ILIKE ?", "%"+f.Search+"%")
	}
	if f.Country != "" {
		add("lower(COALESCE(u.country, c.country)) = lower(?)", f.Country)
	}
	if f.IntakeMonth > 0 {
		add("ip.intakes @> ?::jsonb", fmt.Sprintf(`[{"start_month": %d}]`, f.IntakeMonth))
	}
	if f.StudyMode != "" {
		add("? = ANY(ip.study_modes)", f.StudyMode)
	}
	if f.Format != "" {
		add("? = ANY(ip.formats)", f.Format)
	}
	if f.Language != "" {
		add("EXISTS (SELECT 1 FROM unnest(ip.languages) l WHERE lower(l) = lower(?))", f.Language)
	}
	if f.DegreeLevelID != "" {
		add("COALESCE(ip.degree_level_id, pp.degree_level_id) = ?", f.DegreeLevelID)
	}
	if f.ExcludeID != "" {
		add("ip.id <> ?", f.ExcludeID)
	}
	if f.PublishedInstitutionsOnly {
		conds = append(conds, "COALESCE(u.status, c.status) = 'published'")
	}
	if len(conds) == 0 {
		return "", args
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

const listFrom = ` FROM institution_programs ip
	LEFT JOIN institution_programs pp ON pp.id = ip.parent_program_id
	LEFT JOIN universities u ON u.id = ip.university_id
	LEFT JOIN colleges c ON c.id = ip.college_id`

func (r *Repository) List(ctx context.Context, f ListFilter) ([]row, int64, error) {
	where, args := buildWhere(f)
	var total int64
	if err := r.pool.QueryRow(ctx, "SELECT COUNT(*)"+listFrom+where, args...).Scan(&total); err != nil {
		return nil, 0, mapErr(err)
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 500
	}
	args = append(args, limit, f.Offset)
	q := "SELECT " + selectCols + listFrom + where +
		fmt.Sprintf(" ORDER BY COALESCE(u.name, c.name), ip.official_name LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, mapErr(err)
	}
	out, err := collect(rows)
	return out, total, err
}

func (r *Repository) GetMany(ctx context.Context, ids []string) (map[string]row, error) {
	out := map[string]row{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, "SELECT "+selectCols+" FROM institution_programs ip WHERE ip.id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	list, err := collect(rows)
	if err != nil {
		return nil, err
	}
	for _, x := range list {
		out[x.ID] = x
	}
	return out, nil
}

func (r *Repository) Catalogs(ctx context.Context, ids []string) (map[string]catalogRow, error) {
	out := map[string]catalogRow{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT id, title, slug, catalog_type, description, career_tags, degree_id, field_of_study_id, status
		FROM programs WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c catalogRow
		if err := rows.Scan(&c.ID, &c.Title, &c.Slug, &c.CatalogType, &c.Description, &c.CareerTags, &c.DegreeID, &c.FieldOfStudyID, &c.Status); err != nil {
			return nil, err
		}
		out[c.ID] = c
	}
	return out, rows.Err()
}

// Institutions loads institution refs keyed by "type:id".
func (r *Repository) Institutions(ctx context.Context, uniIDs, collegeIDs []string) (map[string]*InstitutionRef, error) {
	out := map[string]*InstitutionRef{}
	load := func(table, typ string, ids []string) error {
		if len(ids) == 0 {
			return nil
		}
		rows, err := r.pool.Query(ctx, `SELECT id, name, slug, COALESCE(country, ''), COALESCE(city, ''), COALESCE(logo, ''), status
			FROM `+table+` WHERE id = ANY($1)`, ids)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			ref := &InstitutionRef{Type: typ}
			if err := rows.Scan(&ref.ID, &ref.Name, &ref.Slug, &ref.Country, &ref.City, &ref.Logo, &ref.Status); err != nil {
				return err
			}
			out[typ+":"+ref.ID] = ref
		}
		return rows.Err()
	}
	if err := load("universities", OwnerUniversity, uniIDs); err != nil {
		return nil, err
	}
	if err := load("colleges", OwnerCollege, collegeIDs); err != nil {
		return nil, err
	}
	return out, nil
}

// Institution looks one institution up by id or slug.
func (r *Repository) Institution(ctx context.Context, ownerType, idOrSlug string) (*InstitutionRef, error) {
	table := "universities"
	if ownerType == OwnerCollege {
		table = "colleges"
	}
	ref := &InstitutionRef{Type: ownerType}
	err := r.pool.QueryRow(ctx, `SELECT id, name, slug, COALESCE(country, ''), COALESCE(city, ''), COALESCE(logo, ''), status
		FROM `+table+` WHERE id::text = $1 OR slug = $1 LIMIT 1`, idOrSlug).
		Scan(&ref.ID, &ref.Name, &ref.Slug, &ref.Country, &ref.City, &ref.Logo, &ref.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errs.ErrInstitutionNotFound
	}
	return ref, err
}

// CollegeParent returns a college's parent university id ("" if none).
func (r *Repository) CollegeParent(ctx context.Context, collegeID string) (string, error) {
	var id *string
	err := r.pool.QueryRow(ctx, `SELECT university_id FROM colleges WHERE id = $1`, collegeID).Scan(&id)
	if err != nil {
		return "", mapErr(err)
	}
	if id == nil {
		return "", nil
	}
	return *id, nil
}

// NamedRefs loads {id, name} for degree levels or majors.
func (r *Repository) NamedRefs(ctx context.Context, table string, ids []string) (map[string]NamedRef, error) {
	out := map[string]NamedRef{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT id, name FROM `+table+` WHERE id = ANY($1)`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var n NamedRef
		if err := rows.Scan(&n.ID, &n.Name); err != nil {
			return nil, err
		}
		out[n.ID] = n
	}
	return out, rows.Err()
}

// AffiliatedCounts counts published child programs per parent program.
func (r *Repository) AffiliatedCounts(ctx context.Context, ids []string) (map[string]int64, error) {
	out := map[string]int64{}
	if len(ids) == 0 {
		return out, nil
	}
	rows, err := r.pool.Query(ctx, `SELECT parent_program_id, COUNT(*) FROM institution_programs
		WHERE parent_program_id = ANY($1) AND status = 'published' GROUP BY parent_program_id`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var n int64
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

// Scholarships lists published scholarships a student of this program
// could use: offered by the institution, hosted at it, or tied to the
// catalog program.
func (r *Repository) Scholarships(ctx context.Context, ownerType, ownerID string, catalogID *string, limit int) ([]ScholarshipCard, error) {
	uni, col := "", ""
	if ownerType == OwnerUniversity {
		uni = ownerID
	} else {
		col = ownerID
	}
	cat := ""
	if catalogID != nil {
		cat = *catalogID
	}
	rows, err := r.pool.Query(ctx, `
		SELECT s.id, s.title, s.slug, COALESCE(s.provider_name, ''), COALESCE(s.award_amount, ''), COALESCE(s.logo, '')
		FROM scholarships s
		WHERE s.status = 'published' AND (
			($1 <> '' AND s.university_id::text = $1)
			OR ($2 <> '' AND s.college_id::text = $2)
			OR ($1 <> '' AND EXISTS (SELECT 1 FROM scholarship_host_universities h WHERE h.scholarship_id = s.id AND h.university_id::text = $1))
			OR ($3 <> '' AND EXISTS (SELECT 1 FROM scholarship_related_programs rp WHERE rp.scholarship_id = s.id AND rp.program_id::text = $3))
		)
		ORDER BY s.is_featured DESC, s.title
		LIMIT $4`, uni, col, cat, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ScholarshipCard{}
	for rows.Next() {
		var c ScholarshipCard
		if err := rows.Scan(&c.ID, &c.Title, &c.Slug, &c.ProviderName, &c.AwardAmount, &c.Logo); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// CatalogExists reports whether a catalog program id exists.
func (r *Repository) CatalogExists(ctx context.Context, id string) (bool, error) {
	var ok bool
	err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM programs WHERE id = $1)`, id).Scan(&ok)
	return ok, err
}

// CatalogID resolves a catalog program id or slug (old slugs included).
func (r *Repository) CatalogID(ctx context.Context, idOrSlug string) (string, string, error) {
	var id, status string
	err := r.pool.QueryRow(ctx, `
		SELECT p.id, p.status FROM programs p
		WHERE p.id::text = $1 OR p.slug = $1
		   OR p.id = (SELECT program_id FROM program_slug_redirects WHERE old_slug = $1)
		LIMIT 1`, idOrSlug).Scan(&id, &status)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", errs.ErrNotFound
	}
	return id, status, err
}
