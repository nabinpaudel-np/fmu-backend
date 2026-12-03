-- name: CreateScholarship :one
INSERT INTO scholarships (
    title, slug, description, award_amount, award_min, award_max, logo,
    number_of_awards, is_renewable,
    min_gpa, requires_financial_need, country, state, city,
    application_open_date, application_deadline, award_notification_date,
    essay_required, essay_prompt, recommendation_letters_required,
    transcript_requirement, portfolio_required, application_url,
    provider_type, provider_name, contact_email, contact_phone, internal_notes,
    university_id, college_id,
    seo_title, seo_description,
    is_popular, is_featured, status,
    overview, cover_image, cover_image_alt, og_image, host_countries, host_institutions,
    award_currency, award_original_min, award_original_max, award_usd_converted_on, duration,
    coverage, funding_type,
    nationality_scope, nationality_countries, open_to_all_fields,
    academic_requirement, language_requirement, other_requirements,
    deadline_type, deadline_timezone, deadline_note, application_status_override,
    intake, course_start_date, application_type, how_to_apply_steps,
    documents_required, documents_vary, documents_note, things_to_know,
    official_info_url, last_verified_on, sources, faqs, related_guides
)
VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
    $11, $12, $13, $14, $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24, $25, $26, $27, $28, $29, $30,
    $31, $32, $33, $34, $35, $36, $37, $38, $39, $40,
    $41, $42, $43, $44, $45, $46, $47, $48, $49, $50,
    $51, $52, $53, $54, $55, $56, $57, $58, $59, $60,
    $61, $62, $63, $64, $65, $66, $67, $68, $69, $70,
    $71
)
RETURNING *;

-- name: GetScholarshipByID :one
SELECT * FROM scholarships WHERE id = $1;

-- name: GetScholarshipBySlug :one
SELECT * FROM scholarships WHERE slug = $1;

-- name: DeleteScholarship :execrows
DELETE FROM scholarships WHERE id = $1;

-- name: PublishScholarship :one
UPDATE scholarships
SET status = 'published',
    published_at = NOW(),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: SearchScholarships :many
-- Search over title: a case-insensitive substring match (so a short query like
-- "stem" finds "STEM Excellence Scholarship") OR typo-tolerant pg_trgm
-- similarity (threshold 0.2, below the PG default of 0.3, so near-misses still
-- match). Both forms are index-accelerated by the trigram GIN index on title.
-- Only published rows are searchable; COALESCE keeps nullable columns as
-- plain strings.
SELECT
    id,
    title,
    slug,
    COALESCE(provider_name, '') AS provider_name,
    COALESCE(provider_type, '') AS provider_type,
    COALESCE(logo, '') AS logo,
    award_amount
FROM scholarships
WHERE status = 'published'
  AND (title ILIKE '%' || sqlc.arg(query) || '%' OR similarity(title, sqlc.arg(query)) > 0.2)
ORDER BY similarity(title, sqlc.arg(query)) DESC, title ASC
LIMIT sqlc.arg(result_limit);

-- name: GetExistingEducationLevelIDs :many
SELECT id FROM education_levels WHERE id = ANY($1::uuid[]);

-- name: GetExistingDemographicIDs :many
SELECT id FROM demographics WHERE id = ANY($1::uuid[]);

-- name: InsertScholarshipEducationLevels :exec
INSERT INTO scholarship_education_levels (scholarship_id, education_level_id)
SELECT $1, unnest($2::uuid[])
ON CONFLICT (scholarship_id, education_level_id) DO NOTHING;

-- name: InsertScholarshipMajors :exec
INSERT INTO scholarship_majors (scholarship_id, major_id)
SELECT $1, unnest($2::uuid[])
ON CONFLICT (scholarship_id, major_id) DO NOTHING;

-- name: InsertScholarshipDemographics :exec
INSERT INTO scholarship_demographics (scholarship_id, demographic_id)
SELECT $1, unnest($2::uuid[])
ON CONFLICT (scholarship_id, demographic_id) DO NOTHING;

-- name: DeleteScholarshipEducationLevels :exec
DELETE FROM scholarship_education_levels WHERE scholarship_id = $1;

-- name: DeleteScholarshipMajors :exec
DELETE FROM scholarship_majors WHERE scholarship_id = $1;

-- name: DeleteScholarshipDemographics :exec
DELETE FROM scholarship_demographics WHERE scholarship_id = $1;

-- name: GetScholarshipEducationLevels :many
SELECT el.id, el.name
FROM education_levels el
JOIN scholarship_education_levels sel ON el.id = sel.education_level_id
WHERE sel.scholarship_id = $1
ORDER BY el.name;

-- name: GetScholarshipMajors :many
SELECT m.id, m.name
FROM majors m
JOIN scholarship_majors sm ON m.id = sm.major_id
WHERE sm.scholarship_id = $1
ORDER BY m.name;

-- name: GetScholarshipDemographics :many
SELECT d.id, d.name
FROM demographics d
JOIN scholarship_demographics sd ON d.id = sd.demographic_id
WHERE sd.scholarship_id = $1
ORDER BY d.name;

-- name: GetEducationLevels :many
SELECT id, name FROM education_levels ORDER BY name;

-- name: GetDemographics :many
SELECT id, name FROM demographics ORDER BY name;

-- =====================================================
-- Host universities / related scholarships / related programs
-- =====================================================

-- name: GetExistingUniversityIDs :many
SELECT id FROM universities WHERE id = ANY($1::uuid[]);

-- name: GetExistingScholarshipIDs :many
SELECT id FROM scholarships WHERE id = ANY($1::uuid[]);

-- name: InsertScholarshipHostUniversities :exec
INSERT INTO scholarship_host_universities (scholarship_id, university_id)
SELECT $1, unnest($2::uuid[])
ON CONFLICT (scholarship_id, university_id) DO NOTHING;

-- name: InsertScholarshipRelatedScholarships :exec
INSERT INTO scholarship_related_scholarships (scholarship_id, related_scholarship_id)
SELECT $1, r FROM unnest($2::uuid[]) AS r
WHERE r <> $1
ON CONFLICT (scholarship_id, related_scholarship_id) DO NOTHING;

-- name: InsertScholarshipRelatedPrograms :exec
INSERT INTO scholarship_related_programs (scholarship_id, program_id)
SELECT $1, unnest($2::uuid[])
ON CONFLICT (scholarship_id, program_id) DO NOTHING;

-- name: DeleteScholarshipHostUniversities :exec
DELETE FROM scholarship_host_universities WHERE scholarship_id = $1;

-- name: DeleteScholarshipRelatedScholarships :exec
DELETE FROM scholarship_related_scholarships WHERE scholarship_id = $1;

-- name: DeleteScholarshipRelatedPrograms :exec
DELETE FROM scholarship_related_programs WHERE scholarship_id = $1;

-- name: GetScholarshipHostUniversities :many
-- Only published universities are returned so the page never links to a
-- draft profile.
SELECT u.id, u.name, u.slug, COALESCE(u.logo, '') AS logo, COALESCE(u.country, '') AS country
FROM universities u
JOIN scholarship_host_universities shu ON u.id = shu.university_id
WHERE shu.scholarship_id = $1 AND u.status = 'published'
ORDER BY u.name;

-- name: GetScholarshipRelatedScholarships :many
SELECT s.id, s.title, s.slug, s.award_amount,
       COALESCE(s.logo, '') AS logo,
       COALESCE(s.provider_name, '') AS provider_name,
       s.application_deadline
FROM scholarships s
JOIN scholarship_related_scholarships srs ON s.id = srs.related_scholarship_id
WHERE srs.scholarship_id = $1 AND s.status = 'published'
ORDER BY s.title;

-- name: GetScholarshipRelatedPrograms :many
SELECT p.id, p.title
FROM programs p
JOIN scholarship_related_programs srp ON p.id = srp.program_id
WHERE srp.scholarship_id = $1
ORDER BY p.title;

-- name: GetSimilarScholarships :many
-- Auto-match for the "Related" block when no scholarships were hand-picked:
-- published scholarships that share a study level or a destination country,
-- ranked by how much they share, open ones first.
SELECT s.id, s.title, s.slug, s.award_amount,
       COALESCE(s.logo, '') AS logo,
       COALESCE(s.provider_name, '') AS provider_name,
       s.application_deadline
FROM scholarships s
CROSS JOIN (SELECT src_s.host_countries FROM scholarships src_s WHERE src_s.id = sqlc.arg(scholarship_id)) src
WHERE s.status = 'published'
  AND s.id <> sqlc.arg(scholarship_id)
  AND (
      s.host_countries && src.host_countries
      OR EXISTS (
          SELECT 1 FROM scholarship_education_levels a
          JOIN scholarship_education_levels b ON a.education_level_id = b.education_level_id
          WHERE a.scholarship_id = s.id AND b.scholarship_id = sqlc.arg(scholarship_id)
      )
  )
ORDER BY
    (CASE WHEN s.host_countries && src.host_countries THEN 1 ELSE 0 END) +
    (SELECT COUNT(*) FROM scholarship_education_levels a
       JOIN scholarship_education_levels b ON a.education_level_id = b.education_level_id
      WHERE a.scholarship_id = s.id AND b.scholarship_id = sqlc.arg(scholarship_id)) DESC,
    (s.application_deadline IS NOT NULL AND s.application_deadline >= NOW()) DESC,
    s.is_featured DESC,
    s.title ASC
LIMIT sqlc.arg(result_limit);
