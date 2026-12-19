-- =====================================================
-- Universities, colleges and programs (spec 2026-12-20, "how to connect
-- them, and what the admin forms need").
--
-- 1. Shared lookups: degree levels in a fixed order, fields of study
--    (UNESCO ISCED-F 2013 broad fields with FMU subjects under them),
--    global support services.
-- 2. Catalog programs: slug, catalog type, field of study, aliases, SEO,
--    FAQs, sources, related programs, slug redirects; clean-up of the first
--    catalog entries.
-- 3. Institution programs: a subject as taught at one university or
--    college, linked to the catalog (or "not in catalog"), and for
--    affiliated colleges to the parent university's program.
-- 4. University and college profile fields for a global directory.
--
-- Everything is additive: old columns stay so the current admin forms keep
-- working while the frontend moves over.
--
-- No data is lost. No column or table is dropped, and no existing value is
-- cleared. The only existing values changed are a few lookup names and the
-- titles of the first catalog programs. Before anything changes, full copies
-- of those four tables are saved in backup_20261219_* tables, which nothing
-- removes. Renamed program titles are also kept in also_known_as.
-- =====================================================

-- =====================================================
-- 0. BACKUPS (taken once; a re-run keeps the first copy)
-- =====================================================

CREATE TABLE IF NOT EXISTS backup_20261219_degree_levels AS SELECT * FROM degree_levels;
CREATE TABLE IF NOT EXISTS backup_20261219_majors AS SELECT * FROM majors;
CREATE TABLE IF NOT EXISTS backup_20261219_support_services AS SELECT * FROM support_services;
CREATE TABLE IF NOT EXISTS backup_20261219_programs AS SELECT * FROM programs;

-- =====================================================
-- 1. SHARED LOOKUPS
-- =====================================================

ALTER TABLE degree_levels ADD COLUMN IF NOT EXISTS position SMALLINT NOT NULL DEFAULT 100;

-- "Associate" stays, inside "Diploma / associate degree". Renamed in place
-- so every existing link keeps its id.
UPDATE degree_levels SET name = 'Diploma / associate degree' WHERE name = 'Associate';
INSERT INTO degree_levels (name) VALUES
    ('Foundation / pathway'),
    ('Postgraduate certificate / diploma'),
    ('Short course / language course')
ON CONFLICT (name) DO NOTHING;

UPDATE degree_levels SET position = CASE name
    WHEN 'Foundation / pathway' THEN 10
    WHEN 'Certificate' THEN 20
    WHEN 'Diploma / associate degree' THEN 30
    WHEN 'Bachelor''s' THEN 40
    WHEN 'Postgraduate certificate / diploma' THEN 50
    WHEN 'Master''s' THEN 60
    WHEN 'Doctorate' THEN 70
    WHEN 'Short course / language course' THEN 80
    ELSE position
END;

-- Fields of study, level 1: ISCED-F 2013 broad fields.
CREATE TABLE IF NOT EXISTS field_of_study_broad (
    code CHAR(2) PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);
INSERT INTO field_of_study_broad (code, name) VALUES
    ('01', 'Education'),
    ('02', 'Arts and humanities'),
    ('03', 'Social sciences, journalism and information'),
    ('04', 'Business, administration and law'),
    ('05', 'Natural sciences, mathematics and statistics'),
    ('06', 'Information and Communication Technologies'),
    ('07', 'Engineering, manufacturing and construction'),
    ('08', 'Agriculture, forestry, fisheries and veterinary'),
    ('09', 'Health and welfare'),
    ('10', 'Services')
ON CONFLICT (code) DO NOTHING;

-- Fields of study, level 2: FMU subjects. They live in the majors table so
-- every existing university, college and scholarship link keeps working.
ALTER TABLE majors ADD COLUMN IF NOT EXISTS broad_field_code CHAR(2) REFERENCES field_of_study_broad(code) ON DELETE SET NULL;

UPDATE majors SET name = 'Business & Management' WHERE name = 'Business'
    AND NOT EXISTS (SELECT 1 FROM majors WHERE name = 'Business & Management');

INSERT INTO majors (name) VALUES
    ('Teaching & Education'),
    ('Art & Design'), ('Music & Performing Arts'), ('History & Philosophy'), ('Languages & Literature'),
    ('Economics'), ('Psychology'), ('Political Science & International Relations'), ('Sociology'), ('Journalism & Media'),
    ('Business & Management'), ('Accounting & Finance'), ('Marketing'), ('Law'),
    ('Biology'), ('Chemistry'), ('Physics'), ('Environmental Science'), ('Mathematics & Statistics'),
    ('Computer Science'), ('Information Technology'), ('Software Engineering'), ('Data Science'), ('Cybersecurity'),
    ('Engineering'), ('Civil Engineering'), ('Mechanical Engineering'), ('Electrical & Electronic Engineering'), ('Chemical Engineering'), ('Architecture & Construction'),
    ('Agriculture'), ('Forestry'), ('Veterinary Science'),
    ('Medicine'), ('Nursing'), ('Pharmacy'), ('Dentistry'), ('Public Health'), ('Social Work'),
    ('Hospitality & Tourism'), ('Sports Science'), ('Transport & Logistics')
ON CONFLICT (name) DO NOTHING;

UPDATE majors SET broad_field_code = CASE
    WHEN name IN ('Teaching & Education') THEN '01'
    WHEN name IN ('Art & Design', 'Music & Performing Arts', 'History & Philosophy', 'Languages & Literature') THEN '02'
    WHEN name IN ('Economics', 'Psychology', 'Political Science & International Relations', 'Sociology', 'Journalism & Media') THEN '03'
    WHEN name IN ('Business & Management', 'Accounting & Finance', 'Marketing', 'Law') THEN '04'
    WHEN name IN ('Biology', 'Chemistry', 'Physics', 'Environmental Science', 'Mathematics & Statistics') THEN '05'
    WHEN name IN ('Computer Science', 'Information Technology', 'Software Engineering', 'Data Science', 'Cybersecurity') THEN '06'
    WHEN name IN ('Engineering', 'Civil Engineering', 'Mechanical Engineering', 'Electrical & Electronic Engineering', 'Chemical Engineering', 'Architecture & Construction') THEN '07'
    WHEN name IN ('Agriculture', 'Forestry', 'Veterinary Science') THEN '08'
    WHEN name IN ('Medicine', 'Nursing', 'Pharmacy', 'Dentistry', 'Public Health', 'Social Work') THEN '09'
    WHEN name IN ('Hospitality & Tourism', 'Sports Science', 'Transport & Logistics') THEN '10'
    ELSE broad_field_code
END;

-- Support services: global names for international students. Renamed in
-- place so existing links keep their ids; US-only ones stay.
UPDATE support_services SET name = 'International student office' WHERE name = 'International Student Center'
    AND NOT EXISTS (SELECT 1 FROM support_services WHERE name = 'International student office');
UPDATE support_services SET name = 'Disability support' WHERE name = 'Disability Services'
    AND NOT EXISTS (SELECT 1 FROM support_services WHERE name = 'Disability support');
UPDATE support_services SET name = 'LGBTQ+ support' WHERE name = 'LGBTQ+ Support'
    AND NOT EXISTS (SELECT 1 FROM support_services WHERE name = 'LGBTQ+ support');
INSERT INTO support_services (name) VALUES
    ('International student office'),
    ('Arrival / airport pickup'),
    ('Accommodation help'),
    ('Career services'),
    ('Counselling / mental health'),
    ('Disability support'),
    ('English language support'),
    ('LGBTQ+ support')
ON CONFLICT (name) DO NOTHING;

-- =====================================================
-- 2. CATALOG PROGRAMS
-- =====================================================

ALTER TABLE programs
    ADD COLUMN IF NOT EXISTS slug VARCHAR(255),
    ADD COLUMN IF NOT EXISTS catalog_type VARCHAR(30) NOT NULL DEFAULT 'general_subject',
    ADD COLUMN IF NOT EXISTS field_of_study_id UUID REFERENCES majors(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS also_known_as TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS career_tags TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS typical_duration_note TEXT,
    -- Named national degrees: where the name is used and who sets the
    -- curriculum.
    ADD COLUMN IF NOT EXISTS named_degree_countries TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS curriculum_body VARCHAR(255),
    ADD COLUMN IF NOT EXISTS curriculum_body_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS cover_image VARCHAR(500),
    ADD COLUMN IF NOT EXISTS cover_image_alt VARCHAR(255),
    ADD COLUMN IF NOT EXISTS og_image VARCHAR(500),
    ADD COLUMN IF NOT EXISTS seo_title VARCHAR(70),
    ADD COLUMN IF NOT EXISTS seo_description VARCHAR(160),
    ADD COLUMN IF NOT EXISTS noindex BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS status VARCHAR(20) NOT NULL DEFAULT 'published',
    ADD COLUMN IF NOT EXISTS faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS last_verified_on DATE;

ALTER TABLE programs
    ADD CONSTRAINT programs_catalog_type_check CHECK (catalog_type IN ('general_subject', 'named_national_degree')),
    ADD CONSTRAINT programs_status_check CHECK (status IN ('draft', 'published', 'archived')),
    ADD CONSTRAINT programs_faqs_is_array CHECK (jsonb_typeof(faqs) = 'array'),
    ADD CONSTRAINT programs_sources_is_array CHECK (jsonb_typeof(sources) = 'array');

-- Slugs from the current titles, so URLs the front end builds today
-- ("/programs/bsc-csit") keep resolving.
CREATE OR REPLACE FUNCTION fmu_slugify(t TEXT) RETURNS TEXT AS $$
    SELECT trim(BOTH '-' FROM regexp_replace(lower(replace(replace(t, '''', ''), '’', '')), '[^a-z0-9]+', '-', 'g'));
$$ LANGUAGE sql IMMUTABLE;

UPDATE programs SET slug = fmu_slugify(title) WHERE slug IS NULL;
-- Any clash gets a short id suffix.
UPDATE programs p SET slug = p.slug || '-' || left(p.id::text, 6)
WHERE EXISTS (SELECT 1 FROM programs o WHERE o.slug = p.slug AND o.id < p.id);

ALTER TABLE programs ALTER COLUMN slug SET NOT NULL;
ALTER TABLE programs ADD CONSTRAINT programs_slug_key UNIQUE (slug);
CREATE INDEX IF NOT EXISTS idx_programs_field_of_study_id ON programs(field_of_study_id);
CREATE INDEX IF NOT EXISTS idx_programs_also_known_as ON programs USING gin (also_known_as);

-- Career options become tags (split on "·", "," or ";").
UPDATE programs
SET career_tags = ARRAY(
    SELECT tag FROM (
        SELECT DISTINCT ON (lower(trim(x))) trim(x) AS tag, n
        FROM unnest(regexp_split_to_array(career_options, '\s*[·,;]\s*')) WITH ORDINALITY AS u(x, n)
        WHERE trim(x) <> ''
        ORDER BY lower(trim(x)), n
    ) t ORDER BY n
)
WHERE career_options IS NOT NULL AND career_tags = '{}';

-- Old slugs keep working: the front end gets the new slug and sends a 301.
CREATE TABLE IF NOT EXISTS program_slug_redirects (
    old_slug VARCHAR(255) PRIMARY KEY,
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_program_slug_redirects_program_id ON program_slug_redirects(program_id);

-- Related catalog programs (stored once per pair, both directions read).
CREATE TABLE IF NOT EXISTS program_related_programs (
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    related_program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    PRIMARY KEY (program_id, related_program_id),
    CONSTRAINT program_related_not_self CHECK (program_id <> related_program_id)
);
CREATE INDEX IF NOT EXISTS idx_program_related_programs_related ON program_related_programs(related_program_id);

-- Clean-up of the first catalog entries (spec section 2.7). Each rename
-- matches the live title or the original seed title, and only runs when
-- the new title is free. Data Science is left alone until its level is
-- decided.
CREATE OR REPLACE FUNCTION fmu_rename_program(
    old_titles TEXT[], new_title TEXT, new_slug TEXT, new_type TEXT, aliases TEXT[], subject TEXT, required_level TEXT
) RETURNS VOID AS $$
DECLARE
    p RECORD;
BEGIN
    SELECT pr.* INTO p FROM programs pr
    JOIN degree_levels dl ON dl.id = pr.degree_id
    WHERE lower(pr.title) = ANY (SELECT lower(x) FROM unnest(old_titles) x)
      AND (required_level IS NULL OR dl.name = required_level)
    ORDER BY pr.created_at
    LIMIT 1;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    IF EXISTS (SELECT 1 FROM programs WHERE title = new_title AND id <> p.id) THEN
        RETURN;
    END IF;
    IF p.slug <> new_slug AND NOT EXISTS (SELECT 1 FROM programs WHERE slug = new_slug AND id <> p.id) THEN
        INSERT INTO program_slug_redirects (old_slug, program_id) VALUES (p.slug, p.id)
        ON CONFLICT (old_slug) DO UPDATE SET program_id = EXCLUDED.program_id;
        DELETE FROM program_slug_redirects WHERE old_slug = new_slug;
        UPDATE programs SET slug = new_slug WHERE id = p.id;
    END IF;
    UPDATE programs SET
        title = new_title,
        catalog_type = new_type,
        -- The old title stays searchable as an alias.
        also_known_as = (SELECT ARRAY(SELECT DISTINCT x FROM unnest(also_known_as || aliases ||
            CASE WHEN p.title <> new_title THEN ARRAY[p.title] ELSE ARRAY[]::TEXT[] END) x)),
        field_of_study_id = COALESCE(field_of_study_id, (SELECT id FROM majors WHERE name = subject)),
        updated_at = NOW()
    WHERE id = p.id;
END;
$$ LANGUAGE plpgsql;

SELECT fmu_rename_program(ARRAY['Bachelor''s in Software Engineering', 'Bachelors in Software Engineering', 'Software Eng'],
    'Bachelor''s in Software Engineering', 'bachelors-in-software-engineering', 'general_subject', ARRAY[]::TEXT[], 'Software Engineering', 'Bachelor''s');
SELECT fmu_rename_program(ARRAY['Bachelors in Business Management', 'Bachelor''s in Business Management', 'Business'],
    'Bachelor''s in Business Management', 'bachelors-in-business-management', 'general_subject', ARRAY[]::TEXT[], 'Business & Management', 'Bachelor''s');
SELECT fmu_rename_program(ARRAY['Bachelors in Information Technology (IT)', 'Bachelor''s in Information Technology', 'IT'],
    'Bachelor''s in Information Technology', 'bachelors-in-information-technology', 'general_subject', ARRAY['IT'], 'Information Technology', 'Bachelor''s');
SELECT fmu_rename_program(ARRAY['Bachelors of Computer Application', 'Bachelor of Computer Applications (BCA)', 'BCA'],
    'Bachelor of Computer Applications (BCA)', 'bca', 'named_national_degree', ARRAY['BCA'], 'Computer Science', NULL);
SELECT fmu_rename_program(ARRAY['Bsc. CSIT', 'BSc CSIT', 'BSc in Computer Science and Information Technology (BSc CSIT)', 'CSIT'],
    'BSc in Computer Science and Information Technology (BSc CSIT)', 'bsc-csit', 'named_national_degree', ARRAY['BSc CSIT', 'B.Sc. CSIT', 'CSIT'], 'Computer Science', NULL);
SELECT fmu_rename_program(ARRAY['Computer Science', 'Bachelor''s in Computer Science', 'CS'],
    'Bachelor''s in Computer Science', 'bachelors-in-computer-science', 'general_subject', ARRAY['BS CS', 'Computing'], 'Computer Science', 'Bachelor''s');
SELECT fmu_rename_program(ARRAY['Masters in Business Administration (MBA)', 'Master of Business Administration (MBA)', 'MBA'],
    'Master of Business Administration (MBA)', 'mba', 'general_subject', ARRAY['MBA'], 'Business & Management', 'Master''s');

UPDATE programs SET field_of_study_id = (SELECT id FROM majors WHERE name = 'Data Science')
WHERE lower(title) = 'data science' AND field_of_study_id IS NULL;

-- BSc CSIT and BCA link to Bachelor's in Computer Science as related.
INSERT INTO program_related_programs (program_id, related_program_id)
SELECT n.id, g.id FROM programs n, programs g
WHERE n.slug IN ('bsc-csit', 'bca') AND g.slug = 'bachelors-in-computer-science'
ON CONFLICT DO NOTHING;

DROP FUNCTION fmu_rename_program(TEXT[], TEXT, TEXT, TEXT, TEXT[], TEXT, TEXT);

-- =====================================================
-- 3. INSTITUTION PROGRAMS
-- =====================================================

CREATE TABLE IF NOT EXISTS institution_programs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Exactly one of university_id / college_id is set.
    university_id UUID REFERENCES universities(id) ON DELETE CASCADE,
    college_id UUID REFERENCES colleges(id) ON DELETE CASCADE,
    -- NULL = "Not in catalog": shown on the institution's page, flagged for
    -- an FMU editor to link or to turn into a new catalog entry.
    catalog_program_id UUID REFERENCES programs(id) ON DELETE SET NULL,
    -- Affiliated colleges: the parent university's program whose curriculum
    -- and degree this college teaches.
    parent_program_id UUID REFERENCES institution_programs(id) ON DELETE SET NULL,

    -- Identity
    official_name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    credential VARCHAR(100),
    awarding_body VARCHAR(255),
    awarding_university_id UUID REFERENCES universities(id) ON DELETE SET NULL,

    -- Study
    degree_level_id UUID REFERENCES degree_levels(id) ON DELETE SET NULL,
    field_of_study_id UUID REFERENCES majors(id) ON DELETE SET NULL,
    duration_value NUMERIC(5,1),
    duration_unit VARCHAR(10),
    part_time_duration_value NUMERIC(5,1),
    part_time_duration_unit VARCHAR(10),
    study_modes TEXT[] NOT NULL DEFAULT '{}',
    formats TEXT[] NOT NULL DEFAULT '{}',
    campuses TEXT[] NOT NULL DEFAULT '{}',
    languages TEXT[] NOT NULL DEFAULT '{}',
    specialisations TEXT[] NOT NULL DEFAULT '{}',

    -- Dates
    intakes JSONB NOT NULL DEFAULT '[]'::jsonb,
    application_status VARCHAR(30),

    -- Costs
    fees JSONB NOT NULL DEFAULT '[]'::jsonb,
    seats_per_intake INTEGER,

    -- Requirements
    academic_requirements TEXT,
    english_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    other_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    portfolio_required BOOLEAN NOT NULL DEFAULT FALSE,
    interview_required BOOLEAN NOT NULL DEFAULT FALSE,
    work_experience_required BOOLEAN NOT NULL DEFAULT FALSE,
    requirements_note TEXT,

    -- Recognition (FMU-only)
    accreditations JSONB NOT NULL DEFAULT '[]'::jsonb,

    -- Content. NULL description / career_tags = inherit from the parent
    -- program or the catalog program.
    description TEXT,
    study_content TEXT,
    career_tags TEXT[],

    -- Links
    official_url VARCHAR(500),
    apply_url VARCHAR(500),

    -- Trust
    faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    last_verified_on DATE,
    supplied_by VARCHAR(30),

    -- SEO
    seo_title VARCHAR(70),
    seo_description VARCHAR(160),
    noindex BOOLEAN NOT NULL DEFAULT FALSE,

    -- Workflow
    status VARCHAR(20) NOT NULL DEFAULT 'draft',
    review_note TEXT,
    submitted_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_by UUID REFERENCES users(id) ON DELETE SET NULL,
    reviewed_at TIMESTAMP WITH TIME ZONE,
    published_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),

    CONSTRAINT institution_programs_one_owner CHECK ((university_id IS NULL) <> (college_id IS NULL)),
    CONSTRAINT institution_programs_not_own_parent CHECK (parent_program_id IS NULL OR parent_program_id <> id),
    CONSTRAINT institution_programs_status_check CHECK (status IN ('draft', 'pending_review', 'published', 'archived')),
    CONSTRAINT institution_programs_duration_unit_check CHECK (duration_unit IS NULL OR duration_unit IN ('years', 'semesters', 'months', 'weeks')),
    CONSTRAINT institution_programs_pt_duration_unit_check CHECK (part_time_duration_unit IS NULL OR part_time_duration_unit IN ('years', 'semesters', 'months', 'weeks')),
    CONSTRAINT institution_programs_application_status_check CHECK (application_status IS NULL OR application_status IN ('accepting', 'closed', 'not_open_to_international')),
    CONSTRAINT institution_programs_supplied_by_check CHECK (supplied_by IS NULL OR supplied_by IN ('fmu_research', 'institution_representative')),
    CONSTRAINT institution_programs_intakes_is_array CHECK (jsonb_typeof(intakes) = 'array'),
    CONSTRAINT institution_programs_fees_is_array CHECK (jsonb_typeof(fees) = 'array'),
    CONSTRAINT institution_programs_english_is_array CHECK (jsonb_typeof(english_tests) = 'array'),
    CONSTRAINT institution_programs_other_tests_is_array CHECK (jsonb_typeof(other_tests) = 'array'),
    CONSTRAINT institution_programs_accreditations_is_array CHECK (jsonb_typeof(accreditations) = 'array'),
    CONSTRAINT institution_programs_faqs_is_array CHECK (jsonb_typeof(faqs) = 'array'),
    CONSTRAINT institution_programs_sources_is_array CHECK (jsonb_typeof(sources) = 'array')
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_institution_programs_university_slug
    ON institution_programs(university_id, slug) WHERE university_id IS NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS uq_institution_programs_college_slug
    ON institution_programs(college_id, slug) WHERE college_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_institution_programs_catalog ON institution_programs(catalog_program_id);
CREATE INDEX IF NOT EXISTS idx_institution_programs_parent ON institution_programs(parent_program_id);
CREATE INDEX IF NOT EXISTS idx_institution_programs_status ON institution_programs(status);
CREATE INDEX IF NOT EXISTS idx_institution_programs_level ON institution_programs(degree_level_id);
CREATE INDEX IF NOT EXISTS idx_institution_programs_intakes ON institution_programs USING gin (intakes jsonb_path_ops);
CREATE INDEX IF NOT EXISTS idx_institution_programs_name_trgm ON institution_programs USING gin (official_name gin_trgm_ops);

-- =====================================================
-- 4. UNIVERSITY AND COLLEGE PROFILE FIELDS
-- =====================================================

ALTER TABLE universities
    ADD COLUMN IF NOT EXISTS also_known_as TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS ownership VARCHAR(30),
    ADD COLUMN IF NOT EXISTS institution_category VARCHAR(40),
    ADD COLUMN IF NOT EXISTS us_program_length VARCHAR(10),
    ADD COLUMN IF NOT EXISTS cover_image_alt VARCHAR(255),
    ADD COLUMN IF NOT EXISTS cover_image_rights_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS gallery_image_alts TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS og_image VARCHAR(500),
    ADD COLUMN IF NOT EXISTS campuses JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS international_admissions_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS enquiry_email VARCHAR(255),
    ADD COLUMN IF NOT EXISTS languages_of_instruction TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS faculties JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS intake_months SMALLINT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS intakes_vary BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS accreditations JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS rankings JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS fees JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS english_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS application_route VARCHAR(30),
    ADD COLUMN IF NOT EXISTS apply_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS application_fee JSONB,
    ADD COLUMN IF NOT EXISTS living_cost JSONB,
    ADD COLUMN IF NOT EXISTS employment_rate_details JSONB,
    ADD COLUMN IF NOT EXISTS acceptance_rate_details JSONB,
    ADD COLUMN IF NOT EXISTS need_blind_international VARCHAR(20),
    ADD COLUMN IF NOT EXISTS scholarships_for_international VARCHAR(20),
    ADD COLUMN IF NOT EXISTS housing_status VARCHAR(50),
    ADD COLUMN IF NOT EXISTS accommodation_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS university_groups TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS student_numbers JSONB,
    ADD COLUMN IF NOT EXISTS faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS last_verified_on DATE,
    ADD COLUMN IF NOT EXISTS supplied_by VARCHAR(30),
    ADD COLUMN IF NOT EXISTS noindex BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS internal_notes TEXT;

ALTER TABLE colleges
    ADD COLUMN IF NOT EXISTS also_known_as TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS ownership VARCHAR(30),
    ADD COLUMN IF NOT EXISTS institution_category VARCHAR(40),
    ADD COLUMN IF NOT EXISTS us_program_length VARCHAR(10),
    ADD COLUMN IF NOT EXISTS cover_image_alt VARCHAR(255),
    ADD COLUMN IF NOT EXISTS cover_image_rights_confirmed BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS gallery_image_alts TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS og_image VARCHAR(500),
    ADD COLUMN IF NOT EXISTS campuses JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS international_admissions_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS enquiry_email VARCHAR(255),
    ADD COLUMN IF NOT EXISTS languages_of_instruction TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS faculties JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS intake_months SMALLINT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS intakes_vary BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS accreditations JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS rankings JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS fees JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS english_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS application_route VARCHAR(30),
    ADD COLUMN IF NOT EXISTS apply_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS application_fee JSONB,
    ADD COLUMN IF NOT EXISTS living_cost JSONB,
    ADD COLUMN IF NOT EXISTS employment_rate_details JSONB,
    ADD COLUMN IF NOT EXISTS acceptance_rate_details JSONB,
    ADD COLUMN IF NOT EXISTS need_blind_international VARCHAR(20),
    ADD COLUMN IF NOT EXISTS scholarships_for_international VARCHAR(20),
    ADD COLUMN IF NOT EXISTS housing_status VARCHAR(50),
    ADD COLUMN IF NOT EXISTS accommodation_url VARCHAR(500),
    ADD COLUMN IF NOT EXISTS university_groups TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS student_numbers JSONB,
    ADD COLUMN IF NOT EXISTS faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS last_verified_on DATE,
    ADD COLUMN IF NOT EXISTS supplied_by VARCHAR(30),
    ADD COLUMN IF NOT EXISTS noindex BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS internal_notes TEXT,
    -- College only
    ADD COLUMN IF NOT EXISTS relationship_to_university VARCHAR(30),
    ADD COLUMN IF NOT EXISTS degree_awarded_by VARCHAR(255),
    ADD COLUMN IF NOT EXISTS awarding_university_id UUID REFERENCES universities(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS affiliation_details JSONB;

ALTER TABLE colleges
    ADD CONSTRAINT colleges_relationship_check CHECK (relationship_to_university IS NULL OR relationship_to_university IN ('affiliated', 'constituent', 'pathway_partner', 'independent'));

-- Colleges get the same support services list as universities.
CREATE TABLE IF NOT EXISTS college_support_services (
    college_id UUID NOT NULL REFERENCES colleges(id) ON DELETE CASCADE,
    support_service_id UUID NOT NULL REFERENCES support_services(id) ON DELETE CASCADE,
    PRIMARY KEY (college_id, support_service_id)
);

-- Ownership and category from the old mixed "institution type".
UPDATE universities SET ownership = CASE
        WHEN lower(institution_type) = 'public' THEN 'public'
        WHEN lower(institution_type) LIKE '%non%profit%' THEN 'private_non_profit'
        WHEN lower(institution_type) LIKE '%for%profit%' THEN 'private_for_profit'
        ELSE ownership END
WHERE ownership IS NULL;
UPDATE universities SET us_program_length = CASE
        WHEN institution_type ILIKE '2%year' THEN '2_year'
        WHEN institution_type ILIKE '4%year' THEN '4_year'
        ELSE us_program_length END
WHERE us_program_length IS NULL;
UPDATE universities SET institution_category = 'university' WHERE institution_category IS NULL;

UPDATE colleges SET ownership = CASE
        WHEN lower(institution_type) = 'public' THEN 'public'
        WHEN lower(institution_type) LIKE '%non%profit%' THEN 'private_non_profit'
        WHEN lower(institution_type) LIKE '%for%profit%' THEN 'private_for_profit'
        ELSE ownership END
WHERE ownership IS NULL;
UPDATE colleges SET institution_category = 'college' WHERE institution_category IS NULL;

-- A campus setting typed into campus size is copied to campus setting when
-- that is empty. campus_size itself is left untouched.
UPDATE universities SET campus_setting = initcap(trim(campus_size))
WHERE lower(trim(campus_size)) IN ('urban', 'suburban', 'rural') AND COALESCE(campus_setting, '') = '';
UPDATE colleges SET campus_setting = initcap(trim(campus_size))
WHERE lower(trim(campus_size)) IN ('urban', 'suburban', 'rural') AND COALESCE(campus_setting, '') = '';
