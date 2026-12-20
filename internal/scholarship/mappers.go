package scholarship

import (
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/richtext"
)

func toCreateScholarshipParams(req *CreateScholarshipRequest) sqlc.CreateScholarshipParams {
	return sqlc.CreateScholarshipParams{
		Title:                         req.Title,
		Slug:                          req.Slug,
		Description:                   req.Description,
		AwardAmount:                   req.AwardAmount,
		AwardMin:                      toPgNumeric(req.AwardMin),
		AwardMax:                      toPgNumeric(req.AwardMax),
		Logo:                          &req.Logo,
		NumberOfAwards:                &req.NumberOfAwards,
		IsRenewable:                   req.IsRenewable,
		MinGpa:                        toPgNumeric(req.MinGpa),
		RequiresFinancialNeed:         req.RequiresFinancialNeed,
		Country:                       &req.Country,
		State:                         &req.State,
		City:                          &req.City,
		ApplicationOpenDate:           toPgTimestamptz(req.ApplicationOpenDate.Ptr()),
		ApplicationDeadline:           toPgTimestamptz(req.ApplicationDeadline.Ptr()),
		AwardNotificationDate:         toPgTimestamptz(req.AwardNotificationDate.Ptr()),
		EssayRequired:                 req.EssayRequired,
		EssayPrompt:                   &req.EssayPrompt,
		RecommendationLettersRequired: req.RecommendationLettersRequired,
		TranscriptRequirement:         transcriptOrDefault(req.TranscriptRequirement),
		PortfolioRequired:             req.PortfolioRequired,
		ApplicationUrl:                &req.ApplicationUrl,
		ProviderType:                  &req.ProviderType,
		ProviderName:                  &req.ProviderName,
		ContactEmail:                  &req.ContactEmail,
		ContactPhone:                  &req.ContactPhone,
		InternalNotes:                 &req.InternalNotes,
		UniversityID:                  uuidFromString(req.UniversityID),
		CollegeID:                     uuidFromString(req.CollegeID),
		SeoTitle:                      &req.SeoTitle,
		SeoDescription:                &req.SeoDescription,
		IsPopular:                     req.IsPopular,
		IsFeatured:                    req.IsFeatured,
		Status:                        statusOrDefault(req.Status),

		Overview:                  &req.Overview,
		CoverImage:                &req.CoverImage,
		CoverImageAlt:             &req.CoverImageAlt,
		OgImage:                   &req.OgImage,
		HostCountries:             nonNil(req.HostCountries),
		HostInstitutions:          nonNil(req.HostInstitutions),
		AwardCurrency:             strOrNil(req.AwardCurrency),
		AwardOriginalMin:          toPgNumeric(req.AwardOriginalMin),
		AwardOriginalMax:          toPgNumeric(req.AwardOriginalMax),
		AwardUsdConvertedOn:       toPgDate(req.AwardUsdConvertedOn),
		Duration:                  &req.Duration,
		Coverage:                  marshalJSONList(req.Coverage),
		FundingType:               strOrNil(req.FundingType),
		NationalityScope:          strOrNil(req.NationalityScope),
		NationalityCountries:      nonNil(req.NationalityCountries),
		OpenToAllFields:           req.OpenToAllFields,
		AcademicRequirement:       &req.AcademicRequirement,
		LanguageRequirement:       &req.LanguageRequirement,
		OtherRequirements:         &req.OtherRequirements,
		DeadlineType:              deadlineTypeOrDefault(req.DeadlineType),
		DeadlineTimezone:          strOrNil(req.DeadlineTimezone),
		DeadlineNote:              &req.DeadlineNote,
		ApplicationStatusOverride: strOrNil(req.ApplicationStatusOverride),
		Intake:                    &req.Intake,
		CourseStartDate:           toPgTimestamptz(req.CourseStartDate.Ptr()),
		ApplicationType:           strOrNil(req.ApplicationType),
		HowToApplySteps:           nonNil(req.HowToApplySteps),
		DocumentsRequired:         nonNil(req.DocumentsRequired),
		DocumentsVary:             req.DocumentsVary,
		DocumentsNote:             &req.DocumentsNote,
		ThingsToKnow:              nonNil(req.ThingsToKnow),
		OfficialInfoUrl:           &req.OfficialInfoUrl,
		LastVerifiedOn:            toPgDate(req.LastVerifiedOn),
		Sources:                   marshalJSONList(req.Sources),
		Faqs:                      marshalJSONList(req.Faqs),
		RelatedGuides:             marshalJSONList(req.RelatedGuides),
	}
}

func deadlineTypeOrDefault(s string) string {
	if s == "" {
		return DeadlineFixed
	}
	return s
}

// strOrNil maps "" to NULL — needed for columns with a CHECK on their values.
func strOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func statusOrDefault(s string) string {
	if s == "" {
		return "published"
	}
	return s
}

func transcriptOrDefault(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

func toScholarshipResponse(s sqlc.Scholarship) *ScholarshipResponse {
	r := &ScholarshipResponse{
		ID:                            s.ID,
		Title:                         s.Title,
		Slug:                          s.Slug,
		Description:                   s.Description,
		AwardAmount:                   s.AwardAmount,
		AwardMin:                      fromPgNumeric(s.AwardMin),
		AwardMax:                      fromPgNumeric(s.AwardMax),
		Logo:                          derefString(s.Logo),
		NumberOfAwards:                derefInt32(s.NumberOfAwards),
		IsRenewable:                   s.IsRenewable,
		MinGpa:                        fromPgNumeric(s.MinGpa),
		RequiresFinancialNeed:         s.RequiresFinancialNeed,
		Country:                       derefString(s.Country),
		State:                         derefString(s.State),
		City:                          derefString(s.City),
		ApplicationOpenDate:           fromPgTimestamptz(s.ApplicationOpenDate),
		ApplicationDeadline:           fromPgTimestamptz(s.ApplicationDeadline),
		AwardNotificationDate:         fromPgTimestamptz(s.AwardNotificationDate),
		EssayRequired:                 s.EssayRequired,
		EssayPrompt:                   derefString(s.EssayPrompt),
		RecommendationLettersRequired: s.RecommendationLettersRequired,
		TranscriptRequirement:         s.TranscriptRequirement,
		PortfolioRequired:             s.PortfolioRequired,
		ApplicationUrl:                derefString(s.ApplicationUrl),
		ProviderType:                  derefString(s.ProviderType),
		ProviderName:                  derefString(s.ProviderName),
		ContactEmail:                  derefString(s.ContactEmail),
		ContactPhone:                  derefString(s.ContactPhone),
		InternalNotes:                 s.InternalNotes,
		UniversityID:                  uuidStringPtr(s.UniversityID),
		CollegeID:                     uuidStringPtr(s.CollegeID),
		SeoTitle:                      derefString(s.SeoTitle),
		SeoDescription:                derefString(s.SeoDescription),
		IsPopular:                     s.IsPopular,
		IsFeatured:                    s.IsFeatured,
		Status:                        s.Status,
		PublishedAt:                   fromPgTimestamptz(s.PublishedAt),
		CreatedAt:                     s.CreatedAt,
		UpdatedAt:                     s.UpdatedAt,
	}
	applyPageFields(r, s, time.Now())
	return r
}

// applyPageFields fills the 2026-12-03 page fields, including the computed
// application_status and the derived funding_type.
func applyPageFields(r *ScholarshipResponse, s sqlc.Scholarship, now time.Time) {
	coverage := unmarshalJSONList[CoverageItem](s.Coverage)
	fundingType := derefString(s.FundingType)
	if fundingType == "" {
		fundingType = deriveFundingType(coverage)
	}

	r.Overview = derefString(s.Overview)
	r.OverviewHTML = richtext.Sanitize(r.Overview)
	r.CoverImage = derefString(s.CoverImage)
	r.CoverImageAlt = derefString(s.CoverImageAlt)
	r.OgImage = derefString(s.OgImage)
	r.HostCountries = nonNil(s.HostCountries)
	r.HostInstitutions = nonNil(s.HostInstitutions)
	r.AwardCurrency = strings.TrimSpace(derefString(s.AwardCurrency))
	r.AwardOriginalMin = fromPgNumeric(s.AwardOriginalMin)
	r.AwardOriginalMax = fromPgNumeric(s.AwardOriginalMax)
	r.AwardUsdConvertedOn = fromPgDate(s.AwardUsdConvertedOn)
	r.Duration = derefString(s.Duration)
	r.Coverage = coverage
	r.FundingType = fundingType
	r.NationalityScope = derefString(s.NationalityScope)
	r.NationalityCountries = nonNil(s.NationalityCountries)
	r.OpenToAllFields = s.OpenToAllFields
	r.AcademicRequirement = derefString(s.AcademicRequirement)
	r.LanguageRequirement = derefString(s.LanguageRequirement)
	r.OtherRequirements = derefString(s.OtherRequirements)
	r.DeadlineType = s.DeadlineType
	r.DeadlineTimezone = derefString(s.DeadlineTimezone)
	r.DeadlineNote = derefString(s.DeadlineNote)
	r.ApplicationStatusOverride = derefString(s.ApplicationStatusOverride)
	r.ApplicationStatus = computeApplicationStatus(
		r.ApplicationStatusOverride, s.DeadlineType,
		fromPgTimestamptz(s.ApplicationOpenDate), fromPgTimestamptz(s.ApplicationDeadline), now,
	)
	r.Intake = derefString(s.Intake)
	r.CourseStartDate = fromPgTimestamptz(s.CourseStartDate)
	r.ApplicationType = derefString(s.ApplicationType)
	r.HowToApplySteps = nonNil(s.HowToApplySteps)
	r.DocumentsRequired = nonNil(s.DocumentsRequired)
	r.DocumentsVary = s.DocumentsVary
	r.DocumentsNote = derefString(s.DocumentsNote)
	r.ThingsToKnow = nonNil(s.ThingsToKnow)
	r.OfficialInfoUrl = derefString(s.OfficialInfoUrl)
	r.LastVerifiedOn = fromPgDate(s.LastVerifiedOn)
	r.Sources = unmarshalJSONList[SourceLink](s.Sources)
	r.Faqs = unmarshalJSONList[FAQ](s.Faqs)
	r.RelatedGuides = unmarshalJSONList[GuideLink](s.RelatedGuides)
}

func toScholarshipDetailResponse(
	s sqlc.Scholarship,
	educationLevels []sqlc.EducationLevel,
	majors []sqlc.Major,
	demographics []sqlc.Demographic,
) *ScholarshipDetailResponse {
	return &ScholarshipDetailResponse{
		ScholarshipResponse: *toScholarshipResponse(s),
		EducationLevels: toLookupItems(educationLevels, func(e sqlc.EducationLevel) EducationLevelResponse {
			return EducationLevelResponse{ID: e.ID, Name: e.Name}
		}),
		Majors: toLookupItems(majors, func(m sqlc.Major) MajorResponse {
			return MajorResponse{ID: m.ID, Name: m.Name}
		}),
		Demographics: toLookupItems(demographics, func(d sqlc.Demographic) DemographicResponse {
			return DemographicResponse{ID: d.ID, Name: d.Name}
		}),
	}
}

func toScholarshipSearchResult(r sqlc.SearchScholarshipsRow) ScholarshipSearchResult {
	return ScholarshipSearchResult{
		ID:           r.ID,
		Title:        r.Title,
		Slug:         r.Slug,
		ProviderName: r.ProviderName,
		ProviderType: r.ProviderType,
		Logo:         r.Logo,
		AwardAmount:  r.AwardAmount,
	}
}

func toLookupItems[In any, Out any](items []In, convert func(In) Out) []Out {
	out := make([]Out, len(items))
	for i, item := range items {
		out[i] = convert(item)
	}
	return out
}

// --- pg type + pointer helpers (kept package-local, matching the per-package
// convention used by university/college/claim). ---

func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefInt32(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}

// toPgNumeric converts a float64 into a pgtype.Numeric. A zero value maps to
// NULL so unset optional numerics (award_min/max, min_gpa) don't get caught by
// range filters. pgtype.Numeric.Scan rejects a float64, so the value is passed
// as its string form.
func toPgNumeric(v float64) pgtype.Numeric {
	if v == 0 {
		return pgtype.Numeric{}
	}
	var n pgtype.Numeric
	_ = n.Scan(strconv.FormatFloat(v, 'f', -1, 64))
	return n
}

// nullableNumeric mirrors toPgNumeric; named separately for use at PATCH call
// sites where the pointer is already known to be non-nil.
func nullableNumeric(v float64) pgtype.Numeric {
	return toPgNumeric(v)
}

func fromPgNumeric(n pgtype.Numeric) float64 {
	if !n.Valid {
		return 0
	}
	f, _ := n.Float64Value()
	return f.Float64
}

func toPgTimestamptz(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

func fromPgTimestamptz(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

// toPgDate parses a YYYY-MM-DD string; "" (or a bad value, which validation
// already rejected) maps to NULL.
func toPgDate(s string) pgtype.Date {
	if s == "" {
		return pgtype.Date{}
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: t, Valid: true}
}

func fromPgDate(d pgtype.Date) *string {
	if !d.Valid {
		return nil
	}
	s := d.Time.Format("2006-01-02")
	return &s
}

func uuidFromString(s string) pgtype.UUID {
	if s == "" {
		return pgtype.UUID{}
	}
	var u pgtype.UUID
	if err := u.Scan(s); err != nil {
		return pgtype.UUID{}
	}
	return u
}

// uuidStringPtr renders a pgtype.UUID as a canonical 8-4-4-4-12 string when
// valid, otherwise nil.
func uuidStringPtr(u pgtype.UUID) *string {
	if !u.Valid {
		return nil
	}
	const digits = "0123456789abcdef"
	out := make([]byte, 36)
	pos := 0
	for i, b := range u.Bytes {
		if i == 4 || i == 6 || i == 8 || i == 10 {
			out[pos] = '-'
			pos++
		}
		out[pos] = digits[b>>4]
		out[pos+1] = digits[b&0x0f]
		pos += 2
	}
	s := string(out)
	return &s
}
