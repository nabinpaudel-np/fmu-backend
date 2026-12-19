package programs

import (
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"fmu-backend/internal/content"
	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/richtext"
)

// normalize sanitizes rich text and FAQ answers, cleans tag lists, fills
// the slug and career tags. Runs on create and update.
func normalize(title, description *string, careerOptions string, x *ProgramExtras) {
	*title = strings.TrimSpace(*title)
	*description = richtext.Sanitize(*description)
	if x.Slug != nil {
		s := content.Slugify(*x.Slug)
		x.Slug = &s
	}
	if x.AlsoKnownAs != nil {
		v := content.CleanStrings(*x.AlsoKnownAs)
		x.AlsoKnownAs = &v
	}
	if x.CareerTags != nil {
		v := content.CleanStrings(*x.CareerTags)
		x.CareerTags = &v
	} else if careerOptions != "" {
		// Old form: derive tags from the comma/dot separated text.
		v := splitCareerOptions(careerOptions)
		x.CareerTags = &v
	}
	if x.NamedDegreeCountries != nil {
		v := content.CleanStrings(*x.NamedDegreeCountries)
		for i := range v {
			v[i] = strings.ToUpper(v[i])
		}
		x.NamedDegreeCountries = &v
	}
	if x.Faqs != nil {
		v := content.SanitizeFAQs(*x.Faqs)
		x.Faqs = &v
	}
}

func splitCareerOptions(s string) []string {
	parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ';' || r == '·' || r == '\n' })
	return content.CleanStrings(parts)
}

// careerOptionsText keeps the old career_options text in step with the
// tags, so the current frontend keeps showing them.
func careerOptionsText(given string, x *ProgramExtras) *string {
	if given != "" {
		return &given
	}
	if x.CareerTags != nil && len(*x.CareerTags) > 0 {
		s := strings.Join(*x.CareerTags, " · ")
		return &s
	}
	return nil
}

func toCreateParams(req *CreateProgramRequest) sqlc.CreateProgramParams {
	x := req.ProgramExtras
	slug := content.Slugify(req.Title)
	if x.Slug != nil && *x.Slug != "" {
		slug = *x.Slug
	}
	return sqlc.CreateProgramParams{
		Title:                req.Title,
		Slug:                 slug,
		Description:          req.Description,
		Excerpt:              ptr(req.Excerpt),
		CareerOptions:        careerOptionsText(req.CareerOptions, &x),
		DegreeID:             req.DegreeID,
		CatalogType:          valOr(x.CatalogType, "general_subject"),
		FieldOfStudyID:       pgUUID(x.FieldOfStudyID),
		AlsoKnownAs:          listOr(x.AlsoKnownAs),
		CareerTags:           listOr(x.CareerTags),
		TypicalDurationNote:  emptyNil(x.TypicalDurationNote),
		NamedDegreeCountries: listOr(x.NamedDegreeCountries),
		CurriculumBody:       emptyNil(x.CurriculumBody),
		CurriculumBodyUrl:    emptyNil(x.CurriculumBodyURL),
		CoverImage:           emptyNil(x.CoverImage),
		CoverImageAlt:        emptyNil(x.CoverImageAlt),
		OgImage:              emptyNil(x.OgImage),
		SeoTitle:             emptyNil(x.SeoTitle),
		SeoDescription:       emptyNil(x.SeoDescription),
		Noindex:              x.Noindex != nil && *x.Noindex,
		Status:               valOr(x.Status, "published"),
		Faqs:                 content.Marshal(deref(x.Faqs)),
		Sources:              content.Marshal(deref(x.Sources)),
		LastVerifiedOn:       pgDate(x.LastVerifiedOn),
	}
}

func toUpdateParams(id string, req *UpdateProgramRequest) sqlc.UpdateProgramParams {
	x := req.ProgramExtras
	p := sqlc.UpdateProgramParams{
		ID:                   id,
		Title:                req.Title,
		Description:          req.Description,
		Excerpt:              ptr(req.Excerpt),
		CareerOptions:        careerOptionsText(req.CareerOptions, &x),
		DegreeID:             req.DegreeID,
		CatalogType:          x.CatalogType,
		AlsoKnownAs:          nilOrList(x.AlsoKnownAs),
		CareerTags:           nilOrList(x.CareerTags),
		TypicalDurationNote:  x.TypicalDurationNote,
		NamedDegreeCountries: nilOrList(x.NamedDegreeCountries),
		CurriculumBody:       x.CurriculumBody,
		CurriculumBodyUrl:    x.CurriculumBodyURL,
		CoverImage:           x.CoverImage,
		CoverImageAlt:        x.CoverImageAlt,
		OgImage:              x.OgImage,
		SeoTitle:             x.SeoTitle,
		SeoDescription:       x.SeoDescription,
		Noindex:              x.Noindex,
		Status:               x.Status,
	}
	if x.Slug != nil && *x.Slug != "" {
		p.Slug = x.Slug
	}
	if x.FieldOfStudyID != nil {
		p.SetFieldOfStudy = true
		p.FieldOfStudyID = pgUUID(x.FieldOfStudyID)
	}
	if x.Faqs != nil {
		p.Faqs = content.Marshal(*x.Faqs)
	}
	if x.Sources != nil {
		p.Sources = content.Marshal(*x.Sources)
	}
	if x.LastVerifiedOn != nil {
		p.SetLastVerifiedOn = true
		p.LastVerifiedOn = pgDate(x.LastVerifiedOn)
	}
	return p
}

func toResponse(p sqlc.Program) *ProgramResponse {
	return &ProgramResponse{
		ID:                   p.ID,
		Title:                p.Title,
		Slug:                 p.Slug,
		Description:          p.Description,
		DescriptionHTML:      richtext.Sanitize(p.Description),
		Excerpt:              p.Excerpt,
		CareerOptions:        p.CareerOptions,
		CareerTags:           nonNil(p.CareerTags),
		DegreeID:             p.DegreeID,
		CatalogType:          p.CatalogType,
		FieldOfStudyID:       uuidPtr(p.FieldOfStudyID),
		AlsoKnownAs:          nonNil(p.AlsoKnownAs),
		TypicalDurationNote:  str(p.TypicalDurationNote),
		NamedDegreeCountries: nonNil(p.NamedDegreeCountries),
		CurriculumBody:       str(p.CurriculumBody),
		CurriculumBodyURL:    str(p.CurriculumBodyUrl),
		CoverImage:           str(p.CoverImage),
		CoverImageAlt:        str(p.CoverImageAlt),
		OgImage:              str(p.OgImage),
		SeoTitle:             str(p.SeoTitle),
		SeoDescription:       str(p.SeoDescription),
		Noindex:              p.Noindex,
		Status:               p.Status,
		Faqs:                 content.Unmarshal[content.FAQ](p.Faqs),
		Sources:              content.Unmarshal[content.Source](p.Sources),
		LastVerifiedOn:       dateStr(p.LastVerifiedOn),
		CreatedAt:            p.CreatedAt.UTC().Format(time.RFC3339),
		UpdatedAt:            p.UpdatedAt.UTC().Format(time.RFC3339),
	}
}

func toLookupItem(p sqlc.Program) ProgramLookupItem {
	return ProgramLookupItem{
		ID:             p.ID,
		Title:          p.Title,
		Slug:           p.Slug,
		DegreeID:       p.DegreeID,
		CatalogType:    p.CatalogType,
		FieldOfStudyID: uuidPtr(p.FieldOfStudyID),
		AlsoKnownAs:    nonNil(p.AlsoKnownAs),
		Status:         p.Status,
	}
}

func toRelated(p sqlc.Program) RelatedProgram {
	return RelatedProgram{ID: p.ID, Title: p.Title, Slug: p.Slug, CatalogType: p.CatalogType, DegreeID: p.DegreeID}
}

func ptr(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func emptyNil(s *string) *string {
	if s == nil || *s == "" {
		return nil
	}
	return s
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func valOr(s *string, def string) string {
	if s == nil || *s == "" {
		return def
	}
	return *s
}

func deref[T any](p *[]T) []T {
	if p == nil {
		return nil
	}
	return *p
}

func listOr(p *[]string) []string {
	if p == nil {
		return []string{}
	}
	return *p
}

// nilOrList: nil = leave unchanged; a sent empty list clears.
func nilOrList(p *[]string) []string {
	if p == nil {
		return nil
	}
	if *p == nil {
		return []string{}
	}
	return *p
}

func nonNil(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}

func pgUUID(s *string) pgtype.UUID {
	var u pgtype.UUID
	if s == nil || *s == "" {
		return u
	}
	_ = u.Scan(*s)
	return u
}

func uuidPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	v, err := u.Value()
	if err != nil || v == nil {
		return nil
	}
	s := v.(string)
	return &s
}

func pgDate(s *string) pgtype.Date {
	var d pgtype.Date
	if s == nil || *s == "" {
		return d
	}
	t, err := time.Parse("2006-01-02", *s)
	if err != nil {
		return d
	}
	return pgtype.Date{Time: t, Valid: true}
}

func dateStr(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

func publishedFAQs(in []content.FAQ) []content.FAQ {
	return content.PublishedFAQs(in)
}
