-- name: CreateProgram :one
INSERT INTO programs (
    title, slug, description, excerpt, career_options, degree_id,
    catalog_type, field_of_study_id, also_known_as, career_tags, typical_duration_note,
    named_degree_countries, curriculum_body, curriculum_body_url,
    cover_image, cover_image_alt, og_image, seo_title, seo_description, noindex,
    status, faqs, sources, last_verified_on
)
VALUES (
    $1, $2, $3, $4, $5, $6,
    $7, $8, $9, $10, $11,
    $12, $13, $14,
    $15, $16, $17, $18, $19, $20,
    $21, $22, $23, $24
)
RETURNING *;

-- name: GetProgramByID :one
SELECT * FROM programs WHERE id = $1;

-- name: GetProgramBySlug :one
SELECT * FROM programs WHERE slug = $1;

-- name: GetProgramIDByOldSlug :one
SELECT program_id FROM program_slug_redirects WHERE old_slug = $1;

-- name: DeleteProgram :execrows
DELETE FROM programs WHERE id = $1;

-- name: ListPrograms :many
SELECT * FROM programs
WHERE (sqlc.narg('degree_id')::uuid IS NULL OR degree_id = sqlc.narg('degree_id')::uuid)
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('field_of_study_id')::uuid IS NULL OR field_of_study_id = sqlc.narg('field_of_study_id')::uuid)
  AND (sqlc.narg('catalog_type')::text IS NULL OR catalog_type = sqlc.narg('catalog_type')::text)
ORDER BY title
LIMIT sqlc.arg('limit') OFFSET sqlc.arg('offset');

-- name: CountPrograms :one
SELECT COUNT(*) FROM programs
WHERE (sqlc.narg('degree_id')::uuid IS NULL OR degree_id = sqlc.narg('degree_id')::uuid)
  AND (sqlc.narg('status')::text IS NULL OR status = sqlc.narg('status')::text)
  AND (sqlc.narg('field_of_study_id')::uuid IS NULL OR field_of_study_id = sqlc.narg('field_of_study_id')::uuid)
  AND (sqlc.narg('catalog_type')::text IS NULL OR catalog_type = sqlc.narg('catalog_type')::text);

-- name: ListAllPrograms :many
SELECT * FROM programs ORDER BY title;

-- name: UpdateProgram :one
-- The five original fields are always written. Every newer field is only
-- written when sent (NULL = leave unchanged), so the old admin form keeps
-- working.
UPDATE programs
SET title = sqlc.arg('title'),
    description = sqlc.arg('description'),
    excerpt = sqlc.arg('excerpt'),
    career_options = sqlc.arg('career_options'),
    degree_id = sqlc.arg('degree_id'),
    slug = COALESCE(sqlc.narg('slug')::text, slug),
    catalog_type = COALESCE(sqlc.narg('catalog_type')::text, catalog_type),
    field_of_study_id = CASE WHEN sqlc.arg('set_field_of_study')::bool THEN sqlc.narg('field_of_study_id')::uuid ELSE field_of_study_id END,
    also_known_as = COALESCE(sqlc.narg('also_known_as')::text[], also_known_as),
    career_tags = COALESCE(sqlc.narg('career_tags')::text[], career_tags),
    typical_duration_note = COALESCE(sqlc.narg('typical_duration_note')::text, typical_duration_note),
    named_degree_countries = COALESCE(sqlc.narg('named_degree_countries')::text[], named_degree_countries),
    curriculum_body = COALESCE(sqlc.narg('curriculum_body')::text, curriculum_body),
    curriculum_body_url = COALESCE(sqlc.narg('curriculum_body_url')::text, curriculum_body_url),
    cover_image = COALESCE(sqlc.narg('cover_image')::text, cover_image),
    cover_image_alt = COALESCE(sqlc.narg('cover_image_alt')::text, cover_image_alt),
    og_image = COALESCE(sqlc.narg('og_image')::text, og_image),
    seo_title = COALESCE(sqlc.narg('seo_title')::text, seo_title),
    seo_description = COALESCE(sqlc.narg('seo_description')::text, seo_description),
    noindex = COALESCE(sqlc.narg('noindex')::bool, noindex),
    status = COALESCE(sqlc.narg('status')::text, status),
    faqs = COALESCE(sqlc.narg('faqs')::jsonb, faqs),
    sources = COALESCE(sqlc.narg('sources')::jsonb, sources),
    last_verified_on = CASE WHEN sqlc.arg('set_last_verified_on')::bool THEN sqlc.narg('last_verified_on')::date ELSE last_verified_on END,
    updated_at = NOW()
WHERE id = sqlc.arg('id')
RETURNING *;

-- name: InsertProgramSlugRedirect :exec
INSERT INTO program_slug_redirects (old_slug, program_id)
VALUES ($1, $2)
ON CONFLICT (old_slug) DO UPDATE SET program_id = EXCLUDED.program_id;

-- name: DeleteProgramSlugRedirect :exec
DELETE FROM program_slug_redirects WHERE old_slug = $1;

-- name: DeleteRelatedPrograms :exec
DELETE FROM program_related_programs WHERE program_id = $1 OR related_program_id = $1;

-- name: InsertRelatedPrograms :exec
INSERT INTO program_related_programs (program_id, related_program_id)
SELECT $1, unnest(sqlc.arg('related_ids')::uuid[])
ON CONFLICT DO NOTHING;

-- name: ListRelatedPrograms :many
-- Related links are read in both directions.
SELECT p.* FROM programs p
WHERE p.id IN (
    SELECT related_program_id FROM program_related_programs r1 WHERE r1.program_id = $1
    UNION
    SELECT r2.program_id FROM program_related_programs r2 WHERE r2.related_program_id = $1
)
ORDER BY p.title;

-- name: CountExistingProgramIDs :one
SELECT COUNT(*) FROM programs WHERE id = ANY(sqlc.arg('ids')::uuid[]);
