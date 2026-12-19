-- Rolling back keeps every row and value. Everything this migration added
-- is copied into archived_20261219_* tables before its column or table is
-- removed, and the copies are never dropped. New lookup rows (degree
-- levels, subjects, support services) stay in place, so no link to them is
-- cut. Lookup names go back to their old values from the backup_20261219_*
-- tables taken by the up migration. Catalog titles stay as they are now,
-- so later edits aren't overwritten; the original titles are in
-- backup_20261219_programs.

-- Whole new tables: copy every row.
CREATE TABLE IF NOT EXISTS archived_20261219_institution_programs AS SELECT * FROM institution_programs WITH NO DATA;
INSERT INTO archived_20261219_institution_programs SELECT * FROM institution_programs;
CREATE TABLE IF NOT EXISTS archived_20261219_college_support_services AS SELECT * FROM college_support_services WITH NO DATA;
INSERT INTO archived_20261219_college_support_services SELECT * FROM college_support_services;
CREATE TABLE IF NOT EXISTS archived_20261219_program_slug_redirects AS SELECT * FROM program_slug_redirects WITH NO DATA;
INSERT INTO archived_20261219_program_slug_redirects SELECT * FROM program_slug_redirects;
CREATE TABLE IF NOT EXISTS archived_20261219_program_related_programs AS SELECT * FROM program_related_programs WITH NO DATA;
INSERT INTO archived_20261219_program_related_programs SELECT * FROM program_related_programs;
CREATE TABLE IF NOT EXISTS archived_20261219_field_of_study_broad AS SELECT * FROM field_of_study_broad WITH NO DATA;
INSERT INTO archived_20261219_field_of_study_broad SELECT * FROM field_of_study_broad;

-- New columns: copy them, keyed by id.
CREATE TABLE IF NOT EXISTS archived_20261219_universities AS SELECT id, also_known_as, ownership, institution_category, us_program_length, cover_image_alt, cover_image_rights_confirmed, gallery_image_alts, og_image, campuses, international_admissions_url, enquiry_email, languages_of_instruction, faculties, intake_months, intakes_vary, accreditations, rankings, fees, english_tests, application_route, apply_url, application_fee, living_cost, employment_rate_details, acceptance_rate_details, need_blind_international, scholarships_for_international, housing_status, accommodation_url, university_groups, student_numbers, faqs, sources, last_verified_on, supplied_by, noindex, internal_notes FROM universities WITH NO DATA;
INSERT INTO archived_20261219_universities SELECT id, also_known_as, ownership, institution_category, us_program_length, cover_image_alt, cover_image_rights_confirmed, gallery_image_alts, og_image, campuses, international_admissions_url, enquiry_email, languages_of_instruction, faculties, intake_months, intakes_vary, accreditations, rankings, fees, english_tests, application_route, apply_url, application_fee, living_cost, employment_rate_details, acceptance_rate_details, need_blind_international, scholarships_for_international, housing_status, accommodation_url, university_groups, student_numbers, faqs, sources, last_verified_on, supplied_by, noindex, internal_notes FROM universities;
CREATE TABLE IF NOT EXISTS archived_20261219_colleges AS SELECT id, also_known_as, ownership, institution_category, us_program_length, cover_image_alt, cover_image_rights_confirmed, gallery_image_alts, og_image, campuses, international_admissions_url, enquiry_email, languages_of_instruction, faculties, intake_months, intakes_vary, accreditations, rankings, fees, english_tests, application_route, apply_url, application_fee, living_cost, employment_rate_details, acceptance_rate_details, need_blind_international, scholarships_for_international, housing_status, accommodation_url, university_groups, student_numbers, faqs, sources, last_verified_on, supplied_by, noindex, internal_notes, relationship_to_university, degree_awarded_by, awarding_university_id, affiliation_details FROM colleges WITH NO DATA;
INSERT INTO archived_20261219_colleges SELECT id, also_known_as, ownership, institution_category, us_program_length, cover_image_alt, cover_image_rights_confirmed, gallery_image_alts, og_image, campuses, international_admissions_url, enquiry_email, languages_of_instruction, faculties, intake_months, intakes_vary, accreditations, rankings, fees, english_tests, application_route, apply_url, application_fee, living_cost, employment_rate_details, acceptance_rate_details, need_blind_international, scholarships_for_international, housing_status, accommodation_url, university_groups, student_numbers, faqs, sources, last_verified_on, supplied_by, noindex, internal_notes, relationship_to_university, degree_awarded_by, awarding_university_id, affiliation_details FROM colleges;
CREATE TABLE IF NOT EXISTS archived_20261219_programs AS SELECT id, slug, catalog_type, field_of_study_id, also_known_as, career_tags, typical_duration_note, named_degree_countries, curriculum_body, curriculum_body_url, cover_image, cover_image_alt, og_image, seo_title, seo_description, noindex, status, faqs, sources, last_verified_on FROM programs WITH NO DATA;
INSERT INTO archived_20261219_programs SELECT id, slug, catalog_type, field_of_study_id, also_known_as, career_tags, typical_duration_note, named_degree_countries, curriculum_body, curriculum_body_url, cover_image, cover_image_alt, og_image, seo_title, seo_description, noindex, status, faqs, sources, last_verified_on FROM programs;
CREATE TABLE IF NOT EXISTS archived_20261219_majors AS SELECT id, broad_field_code FROM majors WITH NO DATA;
INSERT INTO archived_20261219_majors SELECT id, broad_field_code FROM majors;
CREATE TABLE IF NOT EXISTS archived_20261219_degree_levels AS SELECT id, position FROM degree_levels WITH NO DATA;
INSERT INTO archived_20261219_degree_levels SELECT id, position FROM degree_levels;

DROP TABLE IF EXISTS college_support_services;

ALTER TABLE colleges DROP CONSTRAINT IF EXISTS colleges_relationship_check;
ALTER TABLE colleges
    DROP COLUMN IF EXISTS also_known_as, DROP COLUMN IF EXISTS ownership, DROP COLUMN IF EXISTS institution_category,
    DROP COLUMN IF EXISTS us_program_length, DROP COLUMN IF EXISTS cover_image_alt, DROP COLUMN IF EXISTS cover_image_rights_confirmed,
    DROP COLUMN IF EXISTS gallery_image_alts, DROP COLUMN IF EXISTS og_image, DROP COLUMN IF EXISTS campuses,
    DROP COLUMN IF EXISTS international_admissions_url, DROP COLUMN IF EXISTS enquiry_email, DROP COLUMN IF EXISTS languages_of_instruction,
    DROP COLUMN IF EXISTS faculties, DROP COLUMN IF EXISTS intake_months, DROP COLUMN IF EXISTS intakes_vary,
    DROP COLUMN IF EXISTS accreditations, DROP COLUMN IF EXISTS rankings, DROP COLUMN IF EXISTS fees, DROP COLUMN IF EXISTS english_tests,
    DROP COLUMN IF EXISTS application_route, DROP COLUMN IF EXISTS apply_url, DROP COLUMN IF EXISTS application_fee,
    DROP COLUMN IF EXISTS living_cost, DROP COLUMN IF EXISTS employment_rate_details, DROP COLUMN IF EXISTS acceptance_rate_details,
    DROP COLUMN IF EXISTS need_blind_international, DROP COLUMN IF EXISTS scholarships_for_international, DROP COLUMN IF EXISTS housing_status,
    DROP COLUMN IF EXISTS accommodation_url, DROP COLUMN IF EXISTS university_groups, DROP COLUMN IF EXISTS student_numbers,
    DROP COLUMN IF EXISTS faqs, DROP COLUMN IF EXISTS sources, DROP COLUMN IF EXISTS last_verified_on, DROP COLUMN IF EXISTS supplied_by,
    DROP COLUMN IF EXISTS noindex, DROP COLUMN IF EXISTS internal_notes,
    DROP COLUMN IF EXISTS relationship_to_university, DROP COLUMN IF EXISTS degree_awarded_by,
    DROP COLUMN IF EXISTS awarding_university_id, DROP COLUMN IF EXISTS affiliation_details;

ALTER TABLE universities
    DROP COLUMN IF EXISTS also_known_as, DROP COLUMN IF EXISTS ownership, DROP COLUMN IF EXISTS institution_category,
    DROP COLUMN IF EXISTS us_program_length, DROP COLUMN IF EXISTS cover_image_alt, DROP COLUMN IF EXISTS cover_image_rights_confirmed,
    DROP COLUMN IF EXISTS gallery_image_alts, DROP COLUMN IF EXISTS og_image, DROP COLUMN IF EXISTS campuses,
    DROP COLUMN IF EXISTS international_admissions_url, DROP COLUMN IF EXISTS enquiry_email, DROP COLUMN IF EXISTS languages_of_instruction,
    DROP COLUMN IF EXISTS faculties, DROP COLUMN IF EXISTS intake_months, DROP COLUMN IF EXISTS intakes_vary,
    DROP COLUMN IF EXISTS accreditations, DROP COLUMN IF EXISTS rankings, DROP COLUMN IF EXISTS fees, DROP COLUMN IF EXISTS english_tests,
    DROP COLUMN IF EXISTS application_route, DROP COLUMN IF EXISTS apply_url, DROP COLUMN IF EXISTS application_fee,
    DROP COLUMN IF EXISTS living_cost, DROP COLUMN IF EXISTS employment_rate_details, DROP COLUMN IF EXISTS acceptance_rate_details,
    DROP COLUMN IF EXISTS need_blind_international, DROP COLUMN IF EXISTS scholarships_for_international, DROP COLUMN IF EXISTS housing_status,
    DROP COLUMN IF EXISTS accommodation_url, DROP COLUMN IF EXISTS university_groups, DROP COLUMN IF EXISTS student_numbers,
    DROP COLUMN IF EXISTS faqs, DROP COLUMN IF EXISTS sources, DROP COLUMN IF EXISTS last_verified_on, DROP COLUMN IF EXISTS supplied_by,
    DROP COLUMN IF EXISTS noindex, DROP COLUMN IF EXISTS internal_notes;

DROP TABLE IF EXISTS institution_programs;

DROP TABLE IF EXISTS program_related_programs;
DROP TABLE IF EXISTS program_slug_redirects;
DROP INDEX IF EXISTS idx_programs_also_known_as;
DROP INDEX IF EXISTS idx_programs_field_of_study_id;
ALTER TABLE programs
    DROP CONSTRAINT IF EXISTS programs_slug_key,
    DROP CONSTRAINT IF EXISTS programs_catalog_type_check,
    DROP CONSTRAINT IF EXISTS programs_status_check,
    DROP CONSTRAINT IF EXISTS programs_faqs_is_array,
    DROP CONSTRAINT IF EXISTS programs_sources_is_array;
ALTER TABLE programs
    DROP COLUMN IF EXISTS slug, DROP COLUMN IF EXISTS catalog_type, DROP COLUMN IF EXISTS field_of_study_id,
    DROP COLUMN IF EXISTS also_known_as, DROP COLUMN IF EXISTS career_tags, DROP COLUMN IF EXISTS typical_duration_note,
    DROP COLUMN IF EXISTS named_degree_countries, DROP COLUMN IF EXISTS curriculum_body, DROP COLUMN IF EXISTS curriculum_body_url,
    DROP COLUMN IF EXISTS cover_image, DROP COLUMN IF EXISTS cover_image_alt, DROP COLUMN IF EXISTS og_image,
    DROP COLUMN IF EXISTS seo_title, DROP COLUMN IF EXISTS seo_description, DROP COLUMN IF EXISTS noindex,
    DROP COLUMN IF EXISTS status, DROP COLUMN IF EXISTS faqs, DROP COLUMN IF EXISTS sources, DROP COLUMN IF EXISTS last_verified_on;
-- Catalog titles renamed by the up migration are left as they are.
DROP FUNCTION IF EXISTS fmu_slugify(TEXT);


ALTER TABLE majors DROP COLUMN IF EXISTS broad_field_code;
DROP TABLE IF EXISTS field_of_study_broad;

ALTER TABLE degree_levels DROP COLUMN IF EXISTS position;

-- Lookup names back to their values before the up migration, when the old
-- name is still free.
UPDATE degree_levels d SET name = b.name FROM backup_20261219_degree_levels b
WHERE b.id = d.id AND d.name <> b.name AND NOT EXISTS (SELECT 1 FROM degree_levels x WHERE x.name = b.name);
UPDATE majors m SET name = b.name FROM backup_20261219_majors b
WHERE b.id = m.id AND m.name <> b.name AND NOT EXISTS (SELECT 1 FROM majors x WHERE x.name = b.name);
UPDATE support_services t SET name = b.name FROM backup_20261219_support_services b
WHERE b.id = t.id AND t.name <> b.name AND NOT EXISTS (SELECT 1 FROM support_services x WHERE x.name = b.name);
