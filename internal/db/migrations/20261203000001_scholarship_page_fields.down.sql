UPDATE scholarships SET provider_type = 'College/University' WHERE provider_type = 'University';
UPDATE scholarships SET provider_type = 'Corporation' WHERE provider_type = 'Company';
UPDATE scholarships SET provider_type = 'NGO' WHERE provider_type = 'Foundation / Non-profit';

DELETE FROM education_levels WHERE name IN ('Postdoc / Research', 'Short course / Exchange', 'Language course');
UPDATE education_levels SET name = 'Graduate' WHERE name = 'Master''s';
UPDATE education_levels SET name = 'High School Senior' WHERE name = 'School leaver';

DROP TABLE IF EXISTS scholarship_related_programs;
DROP TABLE IF EXISTS scholarship_related_scholarships;
DROP TABLE IF EXISTS scholarship_host_universities;

DROP INDEX IF EXISTS idx_scholarships_funding_type;
DROP INDEX IF EXISTS idx_scholarships_nationality_countries;
DROP INDEX IF EXISTS idx_scholarships_host_countries;

ALTER TABLE scholarships
    DROP CONSTRAINT IF EXISTS scholarships_funding_type_check,
    DROP CONSTRAINT IF EXISTS scholarships_nationality_scope_check,
    DROP CONSTRAINT IF EXISTS scholarships_deadline_type_check,
    DROP CONSTRAINT IF EXISTS scholarships_application_status_override_check,
    DROP CONSTRAINT IF EXISTS scholarships_application_type_check,
    DROP CONSTRAINT IF EXISTS scholarships_coverage_is_array,
    DROP CONSTRAINT IF EXISTS scholarships_sources_is_array,
    DROP CONSTRAINT IF EXISTS scholarships_faqs_is_array,
    DROP CONSTRAINT IF EXISTS scholarships_related_guides_is_array;

ALTER TABLE scholarships
    DROP COLUMN IF EXISTS overview,
    DROP COLUMN IF EXISTS cover_image,
    DROP COLUMN IF EXISTS cover_image_alt,
    DROP COLUMN IF EXISTS og_image,
    DROP COLUMN IF EXISTS host_countries,
    DROP COLUMN IF EXISTS host_institutions,
    DROP COLUMN IF EXISTS award_currency,
    DROP COLUMN IF EXISTS award_original_min,
    DROP COLUMN IF EXISTS award_original_max,
    DROP COLUMN IF EXISTS award_usd_converted_on,
    DROP COLUMN IF EXISTS duration,
    DROP COLUMN IF EXISTS coverage,
    DROP COLUMN IF EXISTS funding_type,
    DROP COLUMN IF EXISTS nationality_scope,
    DROP COLUMN IF EXISTS nationality_countries,
    DROP COLUMN IF EXISTS open_to_all_fields,
    DROP COLUMN IF EXISTS academic_requirement,
    DROP COLUMN IF EXISTS language_requirement,
    DROP COLUMN IF EXISTS other_requirements,
    DROP COLUMN IF EXISTS deadline_type,
    DROP COLUMN IF EXISTS deadline_timezone,
    DROP COLUMN IF EXISTS deadline_note,
    DROP COLUMN IF EXISTS application_status_override,
    DROP COLUMN IF EXISTS intake,
    DROP COLUMN IF EXISTS course_start_date,
    DROP COLUMN IF EXISTS application_type,
    DROP COLUMN IF EXISTS how_to_apply_steps,
    DROP COLUMN IF EXISTS documents_required,
    DROP COLUMN IF EXISTS documents_vary,
    DROP COLUMN IF EXISTS documents_note,
    DROP COLUMN IF EXISTS things_to_know,
    DROP COLUMN IF EXISTS official_info_url,
    DROP COLUMN IF EXISTS last_verified_on,
    DROP COLUMN IF EXISTS sources,
    DROP COLUMN IF EXISTS faqs,
    DROP COLUMN IF EXISTS related_guides;
