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

DELETE FROM support_services WHERE name IN ('Arrival / airport pickup', 'Accommodation help', 'Career services', 'Counselling / mental health', 'English language support');
UPDATE support_services SET name = 'International Student Center' WHERE name = 'International student office';
UPDATE support_services SET name = 'Disability Services' WHERE name = 'Disability support';
UPDATE support_services SET name = 'LGBTQ+ Support' WHERE name = 'LGBTQ+ support';

ALTER TABLE majors DROP COLUMN IF EXISTS broad_field_code;
DROP TABLE IF EXISTS field_of_study_broad;
UPDATE majors SET name = 'Business' WHERE name = 'Business & Management';

DELETE FROM degree_levels WHERE name IN ('Foundation / pathway', 'Postgraduate certificate / diploma', 'Short course / language course');
UPDATE degree_levels SET name = 'Associate' WHERE name = 'Diploma / associate degree';
ALTER TABLE degree_levels DROP COLUMN IF EXISTS position;
