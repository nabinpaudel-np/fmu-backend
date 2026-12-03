-- =====================================================
-- Scholarship page fields (spec: "What an FMU scholarship page should have",
-- 2026-12-03). Everything here is additive: the existing columns stay so the
-- current admin form and detail page keep working while the frontend moves
-- over to the new fields.
-- =====================================================

ALTER TABLE scholarships
    -- Basics
    ADD COLUMN IF NOT EXISTS overview TEXT,
    ADD COLUMN IF NOT EXISTS cover_image VARCHAR(500),
    ADD COLUMN IF NOT EXISTS cover_image_alt VARCHAR(255),
    ADD COLUMN IF NOT EXISTS og_image VARCHAR(500),
    -- Where you study: ISO 3166-1 alpha-2 codes, upper case.
    ADD COLUMN IF NOT EXISTS host_countries TEXT[] NOT NULL DEFAULT '{}',
    -- Host institutions that are not on FMU (free-text names). Ones that are
    -- on FMU go in scholarship_host_universities so the page can link them.
    ADD COLUMN IF NOT EXISTS host_institutions TEXT[] NOT NULL DEFAULT '{}',

    -- Award
    ADD COLUMN IF NOT EXISTS award_currency CHAR(3),
    ADD COLUMN IF NOT EXISTS award_original_min NUMERIC(14,2),
    ADD COLUMN IF NOT EXISTS award_original_max NUMERIC(14,2),
    -- award_min / award_max stay as the USD filter values; this records when
    -- they were converted from the original currency.
    ADD COLUMN IF NOT EXISTS award_usd_converted_on DATE,
    ADD COLUMN IF NOT EXISTS duration VARCHAR(255),
    -- Coverage breakdown: [{item, status, amount, note}], one row per cost.
    ADD COLUMN IF NOT EXISTS coverage JSONB NOT NULL DEFAULT '[]'::jsonb,
    ADD COLUMN IF NOT EXISTS funding_type VARCHAR(20),

    -- Eligibility
    -- NULL = not stated yet. Not defaulted to 'all', which would claim every
    -- existing scholarship is open to every nationality.
    ADD COLUMN IF NOT EXISTS nationality_scope VARCHAR(10),
    ADD COLUMN IF NOT EXISTS nationality_countries TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS open_to_all_fields BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS academic_requirement TEXT,
    ADD COLUMN IF NOT EXISTS language_requirement TEXT,
    ADD COLUMN IF NOT EXISTS other_requirements TEXT,

    -- Application
    ADD COLUMN IF NOT EXISTS deadline_type VARCHAR(20) NOT NULL DEFAULT 'fixed',
    ADD COLUMN IF NOT EXISTS deadline_timezone VARCHAR(64),
    ADD COLUMN IF NOT EXISTS deadline_note TEXT,
    ADD COLUMN IF NOT EXISTS application_status_override VARCHAR(20),
    ADD COLUMN IF NOT EXISTS intake VARCHAR(255),
    ADD COLUMN IF NOT EXISTS course_start_date TIMESTAMP WITH TIME ZONE,
    ADD COLUMN IF NOT EXISTS application_type VARCHAR(20),
    ADD COLUMN IF NOT EXISTS how_to_apply_steps TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS documents_required TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS documents_vary BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS documents_note TEXT,
    ADD COLUMN IF NOT EXISTS things_to_know TEXT[] NOT NULL DEFAULT '{}',

    -- Contact
    ADD COLUMN IF NOT EXISTS official_info_url VARCHAR(500),

    -- Trust & SEO
    ADD COLUMN IF NOT EXISTS last_verified_on DATE,
    -- [{label, url}]
    ADD COLUMN IF NOT EXISTS sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    -- [{question, answer}]
    ADD COLUMN IF NOT EXISTS faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    -- [{title, url}] — guides / blog posts
    ADD COLUMN IF NOT EXISTS related_guides JSONB NOT NULL DEFAULT '[]'::jsonb;

ALTER TABLE scholarships
    ADD CONSTRAINT scholarships_funding_type_check
        CHECK (funding_type IS NULL OR funding_type IN ('full', 'partial', 'tuition_only', 'stipend_only')),
    ADD CONSTRAINT scholarships_nationality_scope_check
        CHECK (nationality_scope IS NULL OR nationality_scope IN ('all', 'only', 'except')),
    ADD CONSTRAINT scholarships_deadline_type_check
        CHECK (deadline_type IN ('fixed', 'varies', 'rolling', 'not_announced')),
    ADD CONSTRAINT scholarships_application_status_override_check
        CHECK (application_status_override IS NULL OR application_status_override IN ('open', 'opens_soon', 'closed', 'not_announced', 'varies')),
    ADD CONSTRAINT scholarships_application_type_check
        CHECK (application_type IS NULL OR application_type IN ('automatic', 'separate', 'both')),
    ADD CONSTRAINT scholarships_coverage_is_array CHECK (jsonb_typeof(coverage) = 'array'),
    ADD CONSTRAINT scholarships_sources_is_array CHECK (jsonb_typeof(sources) = 'array'),
    ADD CONSTRAINT scholarships_faqs_is_array CHECK (jsonb_typeof(faqs) = 'array'),
    ADD CONSTRAINT scholarships_related_guides_is_array CHECK (jsonb_typeof(related_guides) = 'array');

CREATE INDEX IF NOT EXISTS idx_scholarships_host_countries ON scholarships USING gin (host_countries);
CREATE INDEX IF NOT EXISTS idx_scholarships_nationality_countries ON scholarships USING gin (nationality_countries);
CREATE INDEX IF NOT EXISTS idx_scholarships_funding_type ON scholarships(funding_type);

-- Carry existing two-letter country codes over to the new destination field.
UPDATE scholarships
SET host_countries = ARRAY[UPPER(country)]
WHERE country ~ '^[A-Za-z]{2}$' AND host_countries = '{}';

-- =====================================================
-- JUNCTIONS
-- =====================================================

-- Host institutions that have an FMU university profile.
CREATE TABLE IF NOT EXISTS scholarship_host_universities (
    scholarship_id UUID NOT NULL REFERENCES scholarships(id) ON DELETE CASCADE,
    university_id UUID NOT NULL REFERENCES universities(id) ON DELETE CASCADE,
    PRIMARY KEY (scholarship_id, university_id)
);
CREATE INDEX IF NOT EXISTS idx_scholarship_host_universities_university_id
    ON scholarship_host_universities(university_id);

-- Hand-picked related scholarships (the detail endpoint auto-matches when
-- none are set).
CREATE TABLE IF NOT EXISTS scholarship_related_scholarships (
    scholarship_id UUID NOT NULL REFERENCES scholarships(id) ON DELETE CASCADE,
    related_scholarship_id UUID NOT NULL REFERENCES scholarships(id) ON DELETE CASCADE,
    PRIMARY KEY (scholarship_id, related_scholarship_id),
    CONSTRAINT scholarship_related_not_self CHECK (scholarship_id <> related_scholarship_id)
);

CREATE TABLE IF NOT EXISTS scholarship_related_programs (
    scholarship_id UUID NOT NULL REFERENCES scholarships(id) ON DELETE CASCADE,
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    PRIMARY KEY (scholarship_id, program_id)
);

-- =====================================================
-- LOOKUP DATA
-- =====================================================

-- Study levels: global names instead of US ones. Renamed in place so the ids
-- (and every scholarship already tagged with them) stay the same.
UPDATE education_levels SET name = 'Master''s' WHERE name = 'Graduate';
UPDATE education_levels SET name = 'School leaver' WHERE name = 'High School Senior';
INSERT INTO education_levels (name) VALUES
    ('Postdoc / Research'),
    ('Short course / Exchange'),
    ('Language course')
ON CONFLICT (name) DO NOTHING;

-- Provider types: the new dropdown values.
UPDATE scholarships SET provider_type = 'University' WHERE provider_type = 'College/University';
UPDATE scholarships SET provider_type = 'Company' WHERE provider_type = 'Corporation';
UPDATE scholarships SET provider_type = 'Foundation / Non-profit' WHERE provider_type = 'NGO';
