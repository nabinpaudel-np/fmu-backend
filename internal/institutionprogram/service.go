package institutionprogram

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"fmu-backend/internal/auth"
	"fmu-backend/internal/content"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/richtext"
	"fmu-backend/internal/taxonomy"
)

type Service struct {
	repo *Repository
	now  func() time.Time
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

// --- who is asking ---

type actor struct {
	admin  bool
	rep    bool
	userID string
	repUni string
	repCol string
}

func actorFrom(ctx context.Context) actor {
	c, err := auth.ClaimsFromContext(ctx)
	if err != nil {
		return actor{}
	}
	return actor{
		admin:  c.Role == auth.RoleAdmin,
		rep:    c.Role == auth.RoleRepresentative,
		userID: c.UserID,
		repUni: c.RepresentativeUniversityID,
		repCol: c.RepresentativeCollegeID,
	}
}

// canEdit: admins edit everything; a representative edits the programs of
// the one university or college they represent.
func (a actor) canEdit(ownerType, ownerID string) bool {
	if a.admin {
		return true
	}
	if !a.rep {
		return false
	}
	if ownerType == OwnerUniversity {
		return a.repUni != "" && a.repUni == ownerID
	}
	return a.repCol != "" && a.repCol == ownerID
}

// repForbiddenFields lists FMU-only fields present in the input.
func repForbiddenFields(in *Input, creating bool) []string {
	var f []string
	if in.Accreditations != nil {
		f = append(f, "accreditations")
	}
	if in.Slug != nil && !creating {
		f = append(f, "slug")
	}
	if in.LastVerifiedOn != nil {
		f = append(f, "last_verified_on")
	}
	if in.Noindex != nil {
		f = append(f, "noindex")
	}
	if in.Status != nil && *in.Status != "draft" && *in.Status != "pending_review" {
		f = append(f, "status")
	}
	return f
}

// --- writes ---

func (s *Service) Create(ctx context.Context, ownerType, ownerID string, in *Input) (*Response, error) {
	a := actorFrom(ctx)
	inst, err := s.repo.Institution(ctx, ownerType, ownerID)
	if err != nil {
		return nil, err
	}
	if !a.canEdit(ownerType, inst.ID) {
		return nil, errs.ErrForbidden
	}
	if a.rep {
		if bad := repForbiddenFields(in, true); len(bad) > 0 {
			return nil, fieldErr(bad, "only FindMeUniversity editors can set this field")
		}
	}
	if in.OfficialName == nil || strings.TrimSpace(*in.OfficialName) == "" {
		return nil, content.FieldErrors{{Field: "official_name", Message: "official_name is required"}}
	}
	normalizeInput(in)
	if err := s.checkLinks(ctx, ownerType, inst.ID, in); err != nil {
		return nil, err
	}

	slugBase := *in.OfficialName
	if in.Slug != nil && *in.Slug != "" {
		slugBase = *in.Slug
	}
	slug, err := s.uniqueSlug(ctx, ownerType, inst.ID, content.Slugify(slugBase), "")
	if err != nil {
		return nil, err
	}

	status := "draft"
	publish := false
	if in.Status != nil {
		status = *in.Status
	}
	if status == "published" {
		// Created as a draft, then published through the same checks as the
		// publish endpoint.
		status, publish = "draft", true
	}

	sets := inputSets(in)
	sets = append(sets,
		set{"slug", slug},
		set{"status", status},
		set{"supplied_by", suppliedBy(a)},
	)
	if ownerType == OwnerUniversity {
		sets = append(sets, set{"university_id", inst.ID})
	} else {
		sets = append(sets, set{"college_id", inst.ID})
	}
	if a.rep && status == "pending_review" {
		sets = append(sets, set{"submitted_by", a.userID})
	}
	id, err := s.repo.Insert(ctx, sets)
	if err != nil {
		return nil, err
	}
	if publish {
		res, err := s.Publish(ctx, id)
		if err != nil {
			// Nothing half-created: the caller fixes the fields and posts again.
			_ = s.repo.Delete(ctx, id)
			return nil, err
		}
		return res, nil
	}
	return s.GetForEditor(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, in *Input) (*Response, error) {
	a := actorFrom(ctx)
	cur, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	if !a.canEdit(cur.ownerType(), cur.ownerID()) {
		return nil, errs.ErrForbidden
	}
	if a.rep {
		if cur.Status == "published" || cur.Status == "archived" {
			return nil, errs.ErrRepFieldNotEditable
		}
		if bad := repForbiddenFields(in, false); len(bad) > 0 {
			return nil, fieldErr(bad, "only FindMeUniversity editors can change this field")
		}
	}
	normalizeInput(in)
	if in.OfficialName != nil && *in.OfficialName == "" {
		return nil, content.FieldErrors{{Field: "official_name", Message: "official_name cannot be empty"}}
	}
	if err := s.checkLinks(ctx, cur.ownerType(), cur.ownerID(), in); err != nil {
		return nil, err
	}

	sets := inputSets(in)
	if in.Slug != nil && *in.Slug != "" && *in.Slug != cur.Slug {
		taken, err := s.repo.SlugExists(ctx, cur.ownerType(), cur.ownerID(), *in.Slug, cur.ID)
		if err != nil {
			return nil, err
		}
		if taken {
			return nil, errs.ErrInstitutionProgramSlugTaken
		}
		sets = append(sets, set{"slug", *in.Slug})
	}
	publish := false
	if in.Status != nil {
		switch *in.Status {
		case "published":
			if cur.Status != "published" {
				publish = true
			}
		default:
			sets = append(sets, set{"status", *in.Status})
			if a.rep && *in.Status == "pending_review" {
				sets = append(sets, set{"submitted_by", a.userID})
			}
		}
	}
	if len(sets) > 0 || publish {
		sets = append(sets, set{"supplied_by", suppliedBy(a)})
		if err := s.repo.Update(ctx, id, sets); err != nil {
			return nil, err
		}
	}
	if publish {
		return s.Publish(ctx, id)
	}
	return s.GetForEditor(ctx, id)
}

// Publish (admins): checks the fields a public program page needs, then
// publishes. Also approves a representative's pending submission.
func (s *Service) Publish(ctx context.Context, id string) (*Response, error) {
	a := actorFrom(ctx)
	if !a.admin {
		return nil, errs.ErrForbidden
	}
	cur, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	built, err := s.build(ctx, []row{cur}, false)
	if err != nil {
		return nil, err
	}
	res := built[0]
	var missing []string
	if strings.TrimSpace(res.OfficialName) == "" {
		missing = append(missing, "official_name")
	}
	if res.Effective.DegreeLevel == nil {
		missing = append(missing, "degree_level_id")
	}
	if res.OfficialURL == "" {
		missing = append(missing, "official_url")
	}
	if res.LastVerifiedOn == nil {
		missing = append(missing, "last_verified_on")
	}
	if len(missing) > 0 {
		return nil, &errs.PublishValidationError{Fields: missing}
	}
	sets := []set{
		{"status", "published"},
		{"review_note", nil},
		{"reviewed_by", nullIfEmpty(a.userID)},
		{"reviewed_at", s.now()},
	}
	if cur.PublishedAt == nil {
		sets = append(sets, set{"published_at", s.now()})
	}
	if err := s.repo.Update(ctx, id, sets); err != nil {
		return nil, err
	}
	return s.GetForEditor(ctx, id)
}

// Reject (admins) sends a pending program back to draft with a note.
func (s *Service) Reject(ctx context.Context, id, note string) (*Response, error) {
	a := actorFrom(ctx)
	if !a.admin {
		return nil, errs.ErrForbidden
	}
	if err := s.repo.Update(ctx, id, []set{
		{"status", "draft"},
		{"review_note", note},
		{"reviewed_by", nullIfEmpty(a.userID)},
		{"reviewed_at", s.now()},
	}); err != nil {
		return nil, err
	}
	return s.GetForEditor(ctx, id)
}

func (s *Service) Delete(ctx context.Context, id string) error {
	if !actorFrom(ctx).admin {
		return errs.ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}

func (s *Service) uniqueSlug(ctx context.Context, ownerType, ownerID, base, exceptID string) (string, error) {
	if base == "" {
		base = "program"
	}
	slug := base
	for i := 2; i < 200; i++ {
		taken, err := s.repo.SlugExists(ctx, ownerType, ownerID, slug, exceptID)
		if err != nil {
			return "", err
		}
		if !taken {
			return slug, nil
		}
		slug = fmt.Sprintf("%s-%d", base, i)
	}
	return "", errs.ErrInstitutionProgramSlugTaken
}

// checkLinks validates the catalog and parent links.
func (s *Service) checkLinks(ctx context.Context, ownerType, ownerID string, in *Input) error {
	var fe content.FieldErrors
	if in.CatalogProgramID != nil && *in.CatalogProgramID != "" {
		ok, err := s.repo.CatalogExists(ctx, *in.CatalogProgramID)
		if err != nil {
			return err
		}
		if !ok {
			fe = append(fe, content.FieldError{Field: "catalog_program_id", Message: "catalog program does not exist"})
		}
	}
	if in.ParentProgramID != nil && *in.ParentProgramID != "" {
		if ownerType != OwnerCollege {
			fe = append(fe, content.FieldError{Field: "parent_program_id", Message: "only college programs have a parent university program"})
		} else {
			parent, err := s.repo.Get(ctx, *in.ParentProgramID)
			switch {
			case err == errs.ErrNotFound:
				fe = append(fe, content.FieldError{Field: "parent_program_id", Message: "parent program does not exist"})
			case err != nil:
				return err
			case parent.UniversityID == nil:
				fe = append(fe, content.FieldError{Field: "parent_program_id", Message: "the parent program must belong to a university"})
			}
		}
	}
	if len(fe) > 0 {
		return fe
	}
	return nil
}

func fieldErr(fields []string, msg string) content.FieldErrors {
	out := make(content.FieldErrors, len(fields))
	for i, f := range fields {
		out[i] = content.FieldError{Field: f, Message: msg}
	}
	return out
}

func suppliedBy(a actor) string {
	if a.rep {
		return "institution_representative"
	}
	return "fmu_research"
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// normalizeInput trims, sanitizes rich text and FAQ answers, upper-cases
// currencies and slugifies the slug.
func normalizeInput(in *Input) {
	trim := func(p *string) {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	trim(in.OfficialName)
	trim(in.Credential)
	trim(in.AwardingBody)
	if in.Slug != nil {
		v := content.Slugify(*in.Slug)
		in.Slug = &v
	}
	in.Description = richtext.SanitizePtr(in.Description)
	in.StudyContent = richtext.SanitizePtr(in.StudyContent)
	in.AcademicRequirements = richtext.SanitizePtr(in.AcademicRequirements)
	for _, p := range []**[]string{&in.Campuses, &in.Languages, &in.Specialisations, &in.CareerTags} {
		if *p != nil {
			v := content.CleanStrings(**p)
			*p = &v
		}
	}
	if in.Faqs != nil {
		v := content.SanitizeFAQs(*in.Faqs)
		in.Faqs = &v
	}
	if in.Fees != nil {
		for i := range *in.Fees {
			(*in.Fees)[i].Currency = strings.ToUpper((*in.Fees)[i].Currency)
		}
	}
}

// inputSets turns the sent fields into column assignments.
func inputSets(in *Input) []set {
	var out []set
	str := func(col string, v *string) {
		if v != nil {
			out = append(out, set{col, nullIfEmpty(*v)})
		}
	}
	uuidCol := func(col string, v *string) {
		if v != nil {
			out = append(out, set{col, nullIfEmpty(*v)})
		}
	}
	list := func(col string, v *[]string) {
		if v != nil {
			l := *v
			if l == nil {
				l = []string{}
			}
			out = append(out, set{col, l})
		}
	}
	num := func(col string, v *float64) {
		if v != nil {
			out = append(out, set{col, *v})
		}
	}
	boolean := func(col string, v *bool) {
		if v != nil {
			out = append(out, set{col, *v})
		}
	}

	uuidCol("catalog_program_id", in.CatalogProgramID)
	uuidCol("parent_program_id", in.ParentProgramID)
	if in.OfficialName != nil {
		out = append(out, set{"official_name", *in.OfficialName})
	}
	str("credential", in.Credential)
	str("awarding_body", in.AwardingBody)
	uuidCol("awarding_university_id", in.AwardingUniversityID)
	uuidCol("degree_level_id", in.DegreeLevelID)
	uuidCol("field_of_study_id", in.FieldOfStudyID)
	num("duration_value", in.DurationValue)
	str("duration_unit", in.DurationUnit)
	num("part_time_duration_value", in.PartTimeDurationValue)
	str("part_time_duration_unit", in.PartTimeDurationUnit)
	list("study_modes", in.StudyModes)
	list("formats", in.Formats)
	list("campuses", in.Campuses)
	list("languages", in.Languages)
	list("specialisations", in.Specialisations)
	if in.Intakes != nil {
		out = append(out, set{"intakes", content.Marshal(*in.Intakes)})
	}
	str("application_status", in.ApplicationStatus)
	if in.Fees != nil {
		out = append(out, set{"fees", content.Marshal(*in.Fees)})
	}
	if in.SeatsPerIntake != nil {
		out = append(out, set{"seats_per_intake", *in.SeatsPerIntake})
	}
	str("academic_requirements", in.AcademicRequirements)
	if in.EnglishTests != nil {
		out = append(out, set{"english_tests", content.Marshal(*in.EnglishTests)})
	}
	if in.OtherTests != nil {
		out = append(out, set{"other_tests", content.Marshal(*in.OtherTests)})
	}
	boolean("portfolio_required", in.PortfolioRequired)
	boolean("interview_required", in.InterviewRequired)
	boolean("work_experience_required", in.WorkExperienceRequired)
	str("requirements_note", in.RequirementsNote)
	if in.Accreditations != nil {
		out = append(out, set{"accreditations", content.Marshal(*in.Accreditations)})
	}
	str("description", in.Description)
	str("study_content", in.StudyContent)
	if in.InheritCareerTags {
		out = append(out, set{"career_tags", nil})
	} else {
		list("career_tags", in.CareerTags)
	}
	str("official_url", in.OfficialURL)
	str("apply_url", in.ApplyURL)
	if in.Faqs != nil {
		out = append(out, set{"faqs", content.Marshal(*in.Faqs)})
	}
	if in.Sources != nil {
		out = append(out, set{"sources", content.Marshal(*in.Sources)})
	}
	if in.LastVerifiedOn != nil {
		if *in.LastVerifiedOn == "" {
			out = append(out, set{"last_verified_on", nil})
		} else {
			out = append(out, set{"last_verified_on", *in.LastVerifiedOn})
		}
	}
	str("seo_title", in.SeoTitle)
	str("seo_description", in.SeoDescription)
	boolean("noindex", in.Noindex)
	return out
}

// --- reads ---

// GetForEditor returns a program with drafts and draft FAQs included. Used
// after writes and by the admin form.
func (s *Service) GetForEditor(ctx context.Context, id string) (*Response, error) {
	cur, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	out, err := s.build(ctx, []row{cur}, false)
	if err != nil {
		return nil, err
	}
	return &out[0], nil
}

// Get returns one program by id. The public sees published programs of
// published institutions; editors of the owner see every status.
func (s *Service) Get(ctx context.Context, id string) (*DetailResponse, error) {
	cur, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, cur)
}

// GetBySlug serves /universities/{slug}/programs/{programSlug}.
func (s *Service) GetBySlug(ctx context.Context, ownerType, institution, program string) (*DetailResponse, error) {
	inst, err := s.repo.Institution(ctx, ownerType, institution)
	if err != nil {
		if err == errs.ErrInstitutionNotFound {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	var cur row
	if _, perr := uuid.Parse(program); perr == nil {
		cur, err = s.repo.Get(ctx, program)
		if err == nil && cur.ownerID() != inst.ID {
			err = errs.ErrNotFound
		}
	} else {
		cur, err = s.repo.GetBySlug(ctx, ownerType, inst.ID, program)
	}
	if err != nil {
		return nil, err
	}
	return s.detail(ctx, cur)
}

func (s *Service) detail(ctx context.Context, cur row) (*DetailResponse, error) {
	a := actorFrom(ctx)
	editor := a.canEdit(cur.ownerType(), cur.ownerID())
	built, err := s.build(ctx, []row{cur}, !editor)
	if err != nil {
		return nil, err
	}
	res := built[0]
	if !editor && (res.Status != "published" || res.Institution == nil || res.Institution.Status != "published") {
		return nil, errs.ErrNotFound
	}
	d := &DetailResponse{Response: res, OtherInstitutions: []Response{}, AffiliatedColleges: []Response{}, Scholarships: []ScholarshipCard{}}

	if catID := res.Effective.CatalogProgramID; catID != nil {
		others, _, err := s.repo.List(ctx, ListFilter{
			CatalogProgramID:          *catID,
			Statuses:                  []string{"published"},
			ExcludeID:                 cur.ID,
			PublishedInstitutionsOnly: true,
			Limit:                     12,
		})
		if err != nil {
			return nil, err
		}
		if d.OtherInstitutions, err = s.build(ctx, others, true); err != nil {
			return nil, err
		}
	}
	if cur.UniversityID != nil {
		kids, _, err := s.repo.List(ctx, ListFilter{
			ParentProgramID:           cur.ID,
			Statuses:                  []string{"published"},
			PublishedInstitutionsOnly: true,
			Limit:                     100,
		})
		if err != nil {
			return nil, err
		}
		if d.AffiliatedColleges, err = s.build(ctx, kids, true); err != nil {
			return nil, err
		}
	}
	if d.Scholarships, err = s.repo.Scholarships(ctx, cur.ownerType(), cur.ownerID(), res.Effective.CatalogProgramID, 6); err != nil {
		return nil, err
	}
	return d, nil
}

// ListForInstitution is the Programs tab. Editors of the institution see
// every status (filter with statuses); everyone else sees published.
func (s *Service) ListForInstitution(ctx context.Context, ownerType, idOrSlug string, statuses []string) (*InstitutionProgramsResponse, error) {
	inst, err := s.repo.Institution(ctx, ownerType, idOrSlug)
	if err != nil {
		if err == errs.ErrInstitutionNotFound {
			return nil, errs.ErrNotFound
		}
		return nil, err
	}
	editor := actorFrom(ctx).canEdit(ownerType, inst.ID)
	if !editor {
		if inst.Status != "published" {
			return nil, errs.ErrNotFound
		}
		statuses = []string{"published"}
	}
	rows, _, err := s.repo.List(ctx, ListFilter{OwnerType: ownerType, OwnerID: inst.ID, Statuses: statuses, Limit: 1000})
	if err != nil {
		return nil, err
	}
	items, err := s.build(ctx, rows, !editor)
	if err != nil {
		return nil, err
	}
	return groupByLevel(inst, items), nil
}

func groupByLevel(inst *InstitutionRef, items []Response) *InstitutionProgramsResponse {
	out := &InstitutionProgramsResponse{
		Institution: inst, Items: items, Groups: []LevelGroup{},
		DerivedDegreeLevels: []NamedRef{}, DerivedFieldsOfStudy: []NamedRef{},
	}
	groups := map[string]*LevelGroup{}
	var order []string
	seenField := map[string]bool{}
	for _, it := range items {
		key := ""
		if lvl := it.Effective.DegreeLevel; lvl != nil {
			key = lvl.ID
		}
		g, ok := groups[key]
		if !ok {
			g = &LevelGroup{DegreeLevel: it.Effective.DegreeLevel, ProgramIDs: []string{}}
			groups[key] = g
			order = append(order, key)
		}
		g.ProgramIDs = append(g.ProgramIDs, it.ID)
		if it.Status == "published" {
			if f := it.Effective.FieldOfStudy; f != nil && !seenField[f.ID] {
				seenField[f.ID] = true
				out.DerivedFieldsOfStudy = append(out.DerivedFieldsOfStudy, *f)
			}
		}
	}
	sort.SliceStable(order, func(i, j int) bool {
		return levelPos(groups[order[i]].DegreeLevel) < levelPos(groups[order[j]].DegreeLevel)
	})
	for _, k := range order {
		g := groups[k]
		out.Groups = append(out.Groups, *g)
		if g.DegreeLevel != nil {
			for _, id := range g.ProgramIDs {
				if isPublished(items, id) {
					out.DerivedDegreeLevels = append(out.DerivedDegreeLevels, *g.DegreeLevel)
					break
				}
			}
		}
	}
	sort.Slice(out.DerivedFieldsOfStudy, func(i, j int) bool { return out.DerivedFieldsOfStudy[i].Name < out.DerivedFieldsOfStudy[j].Name })
	return out
}

func isPublished(items []Response, id string) bool {
	for _, it := range items {
		if it.ID == id {
			return it.Status == "published"
		}
	}
	return false
}

func levelPos(l *NamedRef) int {
	if l == nil {
		return 1000
	}
	for _, d := range taxonomy.DegreeLevels {
		if d.Name == l.Name {
			return d.Position
		}
	}
	return 999
}

// WhereToStudy is the catalog page's "Where you can study this" list.
func (s *Service) WhereToStudy(ctx context.Context, catalogIDOrSlug string, f ListFilter) ([]Response, int64, error) {
	id, status, err := s.repo.CatalogID(ctx, catalogIDOrSlug)
	if err != nil {
		return nil, 0, err
	}
	if status != "published" && !actorFrom(ctx).admin {
		return nil, 0, errs.ErrNotFound
	}
	f.CatalogProgramID = id
	f.Statuses = []string{"published"}
	f.PublishedInstitutionsOnly = true
	rows, total, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	items, err := s.build(ctx, rows, true)
	return items, total, err
}

// AdminList is the review queue and the "Not in catalog" list.
func (s *Service) AdminList(ctx context.Context, f ListFilter) ([]Response, int64, error) {
	if !actorFrom(ctx).admin {
		return nil, 0, errs.ErrForbidden
	}
	rows, total, err := s.repo.List(ctx, f)
	if err != nil {
		return nil, 0, err
	}
	items, err := s.build(ctx, rows, false)
	return items, total, err
}

// build turns rows into responses, loading the institutions, parent
// programs and catalog programs in batches and applying the inheritance
// rules. public drops draft FAQs.
func (s *Service) build(ctx context.Context, rows []row, public bool) ([]Response, error) {
	if len(rows) == 0 {
		return []Response{}, nil
	}
	parentIDs := []string{}
	for _, r := range rows {
		if r.ParentProgramID != nil {
			parentIDs = append(parentIDs, *r.ParentProgramID)
		}
	}
	parents, err := s.repo.GetMany(ctx, parentIDs)
	if err != nil {
		return nil, err
	}

	var uniIDs, colIDs, catIDs, levelIDs, fieldIDs, ids []string
	addRefs := func(r row) {
		if r.UniversityID != nil {
			uniIDs = append(uniIDs, *r.UniversityID)
		} else {
			colIDs = append(colIDs, *r.CollegeID)
		}
		if r.CatalogProgramID != nil {
			catIDs = append(catIDs, *r.CatalogProgramID)
		}
		if r.DegreeLevelID != nil {
			levelIDs = append(levelIDs, *r.DegreeLevelID)
		}
		if r.FieldOfStudyID != nil {
			fieldIDs = append(fieldIDs, *r.FieldOfStudyID)
		}
	}
	for _, r := range rows {
		addRefs(r)
		ids = append(ids, r.ID)
		if r.AwardingUniversityID != nil {
			uniIDs = append(uniIDs, *r.AwardingUniversityID)
		}
	}
	for _, p := range parents {
		addRefs(p)
	}
	cats, err := s.repo.Catalogs(ctx, catIDs)
	if err != nil {
		return nil, err
	}
	for _, c := range cats {
		levelIDs = append(levelIDs, c.DegreeID)
		if c.FieldOfStudyID != nil {
			fieldIDs = append(fieldIDs, *c.FieldOfStudyID)
		}
	}
	insts, err := s.repo.Institutions(ctx, uniIDs, colIDs)
	if err != nil {
		return nil, err
	}
	levels, err := s.repo.NamedRefs(ctx, "degree_levels", levelIDs)
	if err != nil {
		return nil, err
	}
	fields, err := s.repo.NamedRefs(ctx, "majors", fieldIDs)
	if err != nil {
		return nil, err
	}
	affiliated, err := s.repo.AffiliatedCounts(ctx, ids)
	if err != nil {
		return nil, err
	}

	out := make([]Response, len(rows))
	for i, r := range rows {
		var parent *row
		if r.ParentProgramID != nil {
			if p, ok := parents[*r.ParentProgramID]; ok {
				parent = &p
			}
		}
		out[i] = s.toResponse(r, parent, cats, insts, levels, fields, public)
		out[i].AffiliatedCollegeCount = affiliated[r.ID]
	}
	return out, nil
}

func (s *Service) toResponse(r row, parent *row, cats map[string]catalogRow, insts map[string]*InstitutionRef,
	levels, fields map[string]NamedRef, public bool) Response {

	inst := insts[r.ownerType()+":"+r.ownerID()]
	res := Response{
		ID:                     r.ID,
		Institution:            inst,
		OfficialName:           r.OfficialName,
		Slug:                   r.Slug,
		Credential:             deref(r.Credential),
		AwardingBody:           deref(r.AwardingBody),
		AwardingUniversityID:   r.AwardingUniversityID,
		DegreeLevelID:          r.DegreeLevelID,
		FieldOfStudyID:         r.FieldOfStudyID,
		DurationValue:          r.DurationValue,
		DurationUnit:           deref(r.DurationUnit),
		PartTimeDurationValue:  r.PartTimeDurationValue,
		PartTimeDurationUnit:   deref(r.PartTimeDurationUnit),
		StudyModes:             nonNil(r.StudyModes),
		Formats:                nonNil(r.Formats),
		Campuses:               nonNil(r.Campuses),
		Languages:              nonNil(r.Languages),
		Specialisations:        nonNil(r.Specialisations),
		Intakes:                content.Unmarshal[content.Intake](r.Intakes),
		ApplicationStatus:      deref(r.ApplicationStatus),
		Fees:                   content.Unmarshal[content.FeeRow](r.Fees),
		AcademicRequirements:   deref(r.AcademicRequirements),
		EnglishTests:           content.Unmarshal[content.EnglishTest](r.EnglishTests),
		OtherTests:             content.Unmarshal[content.OtherTest](r.OtherTests),
		PortfolioRequired:      r.PortfolioRequired,
		InterviewRequired:      r.InterviewRequired,
		WorkExperienceRequired: r.WorkExperienceRequired,
		RequirementsNote:       deref(r.RequirementsNote),
		Accreditations:         content.Unmarshal[content.Accreditation](r.Accreditations),
		Description:            r.Description,
		StudyContent:           r.StudyContent,
		OfficialURL:            deref(r.OfficialURL),
		ApplyURL:               deref(r.ApplyURL),
		Faqs:                   content.Unmarshal[content.FAQ](r.Faqs),
		Sources:                content.Unmarshal[content.Source](r.Sources),
		LastVerifiedOn:         dateStr(r.LastVerifiedOn),
		SuppliedBy:             deref(r.SuppliedBy),
		SeoTitle:               deref(r.SeoTitle),
		SeoDescription:         deref(r.SeoDescription),
		Noindex:                r.Noindex,
		Status:                 r.Status,
		ReviewNote:             deref(r.ReviewNote),
		ReviewedAt:             r.ReviewedAt,
		PublishedAt:            r.PublishedAt,
		CreatedAt:              r.CreatedAt,
		UpdatedAt:              r.UpdatedAt,
	}
	if r.SeatsPerIntake != nil {
		n := int(*r.SeatsPerIntake)
		res.SeatsPerIntake = &n
	}
	if r.CareerTagsSet {
		res.CareerTags = nonNil(r.CareerTags)
	}
	if public {
		res.Faqs = content.PublishedFAQs(res.Faqs)
		res.ReviewNote = ""
	}
	if inst != nil {
		if inst.Type == OwnerUniversity {
			res.PagePath = "/universities/" + inst.Slug + "/programs/" + r.Slug
		} else {
			res.PagePath = "/colleges/" + inst.Slug + "/programs/" + r.Slug
		}
	}

	// Links
	catID := r.CatalogProgramID
	if parent != nil {
		pInst := insts[parent.ownerType()+":"+parent.ownerID()]
		res.ParentProgram = &ParentRef{ID: parent.ID, OfficialName: parent.OfficialName, Slug: parent.Slug, Institution: pInst}
		if catID == nil {
			catID = parent.CatalogProgramID
		}
	}
	var cat *catalogRow
	if catID != nil {
		if c, ok := cats[*catID]; ok {
			cat = &c
		}
	}
	if r.CatalogProgramID != nil {
		if c, ok := cats[*r.CatalogProgramID]; ok {
			res.CatalogProgram = &CatalogRef{ID: c.ID, Title: c.Title, Slug: c.Slug, CatalogType: c.CatalogType}
		}
	}
	res.NotInCatalog = catID == nil

	res.Effective = effective(r, parent, cat, insts, levels, fields)
	res.NextIntake = nextIntake(res.Intakes, s.now())
	res.Quality = quality(r, res.Intakes, res.Fees, res.EnglishTests)
	return res
}

// effective applies the inheritance rules (spec 2.3, 2.4): a field this
// program fills in wins; descriptive text, degree details and career
// outcomes fall back to the parent university program, then the catalog.
// Facts (fees, duration, intakes, deadlines, requirements, English scores,
// official URL) never inherit.
func effective(r row, parent *row, cat *catalogRow, insts map[string]*InstitutionRef, levels, fields map[string]NamedRef) Effective {
	e := Effective{CareerTags: []string{}}
	if cat != nil {
		id := cat.ID
		e.CatalogProgramID = &id
	}

	switch {
	case nonEmpty(r.Credential):
		e.Credential, e.CredentialSource = *r.Credential, "program"
	case parent != nil && nonEmpty(parent.Credential):
		e.Credential, e.CredentialSource = *parent.Credential, "parent_program"
	}

	switch {
	case nonEmpty(r.AwardingBody):
		e.AwardingBody, e.AwardingBodySource = *r.AwardingBody, "program"
	case r.AwardingUniversityID != nil && insts[OwnerUniversity+":"+*r.AwardingUniversityID] != nil:
		e.AwardingBody, e.AwardingBodySource = insts[OwnerUniversity+":"+*r.AwardingUniversityID].Name, "program"
	case parent != nil && nonEmpty(parent.AwardingBody):
		e.AwardingBody, e.AwardingBodySource = *parent.AwardingBody, "parent_program"
	case parent != nil && parent.UniversityID != nil && insts[OwnerUniversity+":"+*parent.UniversityID] != nil:
		// Affiliated colleges: the degree is awarded by the parent university.
		e.AwardingBody, e.AwardingBodySource = insts[OwnerUniversity+":"+*parent.UniversityID].Name, "parent_program"
	case r.UniversityID != nil && insts[OwnerUniversity+":"+*r.UniversityID] != nil:
		e.AwardingBody, e.AwardingBodySource = insts[OwnerUniversity+":"+*r.UniversityID].Name, "institution"
	}

	pick := func(own *string, fromParent func() *string, fromCat func() *string, m map[string]NamedRef) (*NamedRef, string) {
		if own != nil {
			if n, ok := m[*own]; ok {
				return &n, "program"
			}
		}
		if parent != nil {
			if v := fromParent(); v != nil {
				if n, ok := m[*v]; ok {
					return &n, "parent_program"
				}
			}
		}
		if cat != nil {
			if v := fromCat(); v != nil {
				if n, ok := m[*v]; ok {
					return &n, "catalog"
				}
			}
		}
		return nil, ""
	}
	e.DegreeLevel, e.DegreeLevelSource = pick(r.DegreeLevelID,
		func() *string { return parent.DegreeLevelID },
		func() *string { return &cat.DegreeID }, levels)
	e.FieldOfStudy, _ = pick(r.FieldOfStudyID,
		func() *string { return parent.FieldOfStudyID },
		func() *string { return cat.FieldOfStudyID }, fields)

	switch {
	case nonEmpty(r.Description):
		e.DescriptionHTML, e.DescriptionSource = richtext.Sanitize(*r.Description), "program"
	case parent != nil && nonEmpty(parent.Description):
		e.DescriptionHTML, e.DescriptionSource = richtext.Sanitize(*parent.Description), "parent_program"
	case cat != nil && strings.TrimSpace(cat.Description) != "":
		e.DescriptionHTML, e.DescriptionSource = richtext.Sanitize(cat.Description), "catalog"
	}
	switch {
	case nonEmpty(r.StudyContent):
		e.StudyContentHTML, e.StudyContentSource = richtext.Sanitize(*r.StudyContent), "program"
	case parent != nil && nonEmpty(parent.StudyContent):
		e.StudyContentHTML, e.StudyContentSource = richtext.Sanitize(*parent.StudyContent), "parent_program"
	}
	switch {
	case r.CareerTagsSet:
		e.CareerTags, e.CareerTagsSource = nonNil(r.CareerTags), "program"
	case parent != nil && parent.CareerTagsSet:
		e.CareerTags, e.CareerTagsSource = nonNil(parent.CareerTags), "parent_program"
	case cat != nil:
		e.CareerTags, e.CareerTagsSource = nonNil(cat.CareerTags), "catalog"
	}
	if nonEmpty(r.AcademicRequirements) {
		e.AcademicReqsHTML = richtext.Sanitize(*r.AcademicRequirements)
	}
	return e
}

// Quality facts, in the order the meter lists them.
const (
	FactDuration    = "duration"
	FactTuition     = "tuition_with_currency"
	FactIntakes     = "intake_months"
	FactLanguage    = "language_of_instruction"
	FactEnglish     = "english_test_minimum"
	FactDeadline    = "application_deadline"
	FactDescription = "own_description_80_words"

	factsNeeded = 4
)

func quality(r row, intakes []content.Intake, fees []content.FeeRow, english []content.EnglishTest) Quality {
	q := Quality{FactsMet: []string{}, FactsMissing: []string{}, FactsNeeded: factsNeeded}
	q.HasOfficialURL = nonEmpty(r.OfficialURL)
	check := func(name string, ok bool) {
		if ok {
			q.FactsMet = append(q.FactsMet, name)
		} else {
			q.FactsMissing = append(q.FactsMissing, name)
		}
	}
	check(FactDuration, r.DurationValue != nil && nonEmpty(r.DurationUnit))
	tuition := false
	for _, f := range fees {
		if f.Currency != "" && (f.AmountMin != nil || f.AmountMax != nil) {
			tuition = true
		}
	}
	check(FactTuition, tuition)
	check(FactIntakes, len(intakes) > 0)
	check(FactLanguage, len(r.Languages) > 0)
	eng := false
	for _, t := range english {
		if t.OverallMin != nil {
			eng = true
		}
	}
	check(FactEnglish, eng)
	deadline := false
	for _, in := range intakes {
		if in.Deadline != "" || in.Rolling {
			deadline = true
		}
	}
	check(FactDeadline, deadline)
	check(FactDescription, r.Description != nil && richtext.WordCount(*r.Description) >= 80)

	if q.HasOfficialURL {
		q.Score = 30
	}
	q.Score += 10 * len(q.FactsMet)
	if q.Score > 100 {
		q.Score = 100
	}
	q.MeetsBar = q.HasOfficialURL && len(q.FactsMet) >= factsNeeded
	q.Indexable = q.MeetsBar && r.Status == "published" && !r.Noindex
	return q
}

// nextIntake picks the soonest intake that starts this month or later.
func nextIntake(intakes []content.Intake, now time.Time) *NextIntake {
	var best *NextIntake
	bestKey := 0
	cy, cm := now.Year(), int(now.Month())
	for _, in := range intakes {
		y := in.StartYear
		if y == 0 {
			y = cy
			if in.StartMonth < cm {
				y++
			}
		}
		if y < cy || (y == cy && in.StartMonth < cm) {
			continue
		}
		key := y*12 + in.StartMonth
		if best == nil || key < bestKey {
			best = &NextIntake{Month: in.StartMonth, Year: y, Deadline: in.Deadline}
			bestKey = key
		}
	}
	return best
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nonEmpty(s *string) bool {
	return s != nil && strings.TrimSpace(*s) != ""
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func dateStr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}
