\restrict dbmate

-- Dumped from database version 17.10
-- Dumped by pg_dump version 18.4 (Homebrew)

SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: pgcrypto; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public;


--
-- Name: EXTENSION pgcrypto; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION pgcrypto IS 'cryptographic functions';


--
-- Name: pg_trgm; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;


--
-- Name: EXTENSION pg_trgm; Type: COMMENT; Schema: -; Owner: -
--

COMMENT ON EXTENSION pg_trgm IS 'text similarity measurement and index searching based on trigrams';


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: athletics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.athletics (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: degree_levels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.degree_levels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: majors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.majors (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(255) NOT NULL
);


--
-- Name: programs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.programs (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    title character varying(255) NOT NULL,
    description text NOT NULL,
    degree_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    excerpt text,
    career_options text
);


--
-- Name: refresh_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.refresh_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    token character varying(500) NOT NULL,
    user_id uuid NOT NULL,
    user_agent character varying(500),
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    revoked boolean DEFAULT false NOT NULL
);


--
-- Name: schema_migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.schema_migrations (
    version character varying NOT NULL
);


--
-- Name: special_affiliations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.special_affiliations (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: student_profile; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_profile (
    user_id uuid NOT NULL,
    budget bigint,
    intended_country character varying(100),
    current_education character varying(20),
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: student_profile_programs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.student_profile_programs (
    user_id uuid NOT NULL,
    program_id uuid NOT NULL
);


--
-- Name: study_formats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.study_formats (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: support_services; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.support_services (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: universities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.universities (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(255) NOT NULL,
    slug character varying(255) NOT NULL,
    overview text,
    excerpt character varying(500),
    country character varying(100),
    continent character varying(100),
    state character varying(100),
    city character varying(100),
    full_location character varying(255),
    cover_image character varying(500),
    logo character varying(500),
    institution_type character varying(50),
    campus_setting character varying(50),
    in_state_tuition numeric(12,2),
    out_of_state_tuition numeric(12,2),
    international_tuition numeric(12,2),
    need_based_aid boolean DEFAULT false NOT NULL,
    merit_scholarships boolean DEFAULT false NOT NULL,
    work_study boolean DEFAULT false NOT NULL,
    no_application_fee boolean DEFAULT false NOT NULL,
    acceptance_rate numeric(5,2),
    testing_policy character varying(50),
    sat_range character varying(20),
    act_range character varying(20),
    on_campus_housing boolean DEFAULT false NOT NULL,
    freshmen_required_on_campus boolean DEFAULT false NOT NULL,
    contact_email character varying(255),
    contact_phone character varying(50),
    website character varying(500),
    zipcode character varying(20),
    tuition_min integer,
    tuition_max integer,
    avg_high_school_gpa numeric(4,2),
    founded_year smallint,
    campus_size character varying(100),
    gallery_images text[],
    is_popular boolean DEFAULT false NOT NULL,
    is_featured boolean DEFAULT false NOT NULL,
    maps_url character varying(500),
    full_address character varying(500),
    employment_rate numeric(5,2),
    research_output character varying(50),
    housing_type character varying(50),
    seo_title character varying(70),
    seo_description character varying(160),
    status VARCHAR(20) DEFAULT 'published' NOT NULL,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: university_athletics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_athletics (
    university_id uuid NOT NULL,
    athletic_id uuid NOT NULL
);


--
-- Name: university_degree_levels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_degree_levels (
    university_id uuid NOT NULL,
    degree_level_id uuid NOT NULL
);


--
-- Name: university_majors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_majors (
    university_id uuid NOT NULL,
    major_id uuid NOT NULL
);


--
-- Name: university_special_affiliations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_special_affiliations (
    university_id uuid NOT NULL,
    special_affiliation_id uuid NOT NULL
);


--
-- Name: university_study_formats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_study_formats (
    university_id uuid NOT NULL,
    study_format_id uuid NOT NULL
);


--
-- Name: university_support_services; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_support_services (
    university_id uuid NOT NULL,
    support_service_id uuid NOT NULL
);


--
-- Name: users; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.users (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    full_name character varying(255) NOT NULL,
    avatar character varying(500),
    email character varying(255) NOT NULL,
    password character varying(255),
    oauth_provider character varying(50),
    oauth_id character varying(255),
    email_verified boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    role character varying(20) DEFAULT 'student'::character varying NOT NULL,
    representative_university_id uuid,
    representative_college_id uuid
);


--
-- Name: athletics athletics_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.athletics
    ADD CONSTRAINT athletics_name_key UNIQUE (name);


--
-- Name: athletics athletics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.athletics
    ADD CONSTRAINT athletics_pkey PRIMARY KEY (id);


--
-- Name: degree_levels degree_levels_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.degree_levels
    ADD CONSTRAINT degree_levels_name_key UNIQUE (name);


--
-- Name: degree_levels degree_levels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.degree_levels
    ADD CONSTRAINT degree_levels_pkey PRIMARY KEY (id);


--
-- Name: majors majors_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.majors
    ADD CONSTRAINT majors_name_key UNIQUE (name);


--
-- Name: majors majors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.majors
    ADD CONSTRAINT majors_pkey PRIMARY KEY (id);


--
-- Name: schema_migrations schema_migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.schema_migrations
    ADD CONSTRAINT schema_migrations_pkey PRIMARY KEY (version);


--
-- Name: special_affiliations special_affiliations_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.special_affiliations
    ADD CONSTRAINT special_affiliations_name_key UNIQUE (name);


--
-- Name: special_affiliations special_affiliations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.special_affiliations
    ADD CONSTRAINT special_affiliations_pkey PRIMARY KEY (id);


--
-- Name: study_formats study_formats_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.study_formats
    ADD CONSTRAINT study_formats_name_key UNIQUE (name);


--
-- Name: study_formats study_formats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.study_formats
    ADD CONSTRAINT study_formats_pkey PRIMARY KEY (id);


--
-- Name: support_services support_services_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_services
    ADD CONSTRAINT support_services_name_key UNIQUE (name);


--
-- Name: support_services support_services_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.support_services
    ADD CONSTRAINT support_services_pkey PRIMARY KEY (id);


--
-- Name: universities universities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.universities
    ADD CONSTRAINT universities_pkey PRIMARY KEY (id);


--
-- Name: universities universities_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.universities
    ADD CONSTRAINT universities_slug_key UNIQUE (slug);


--
-- Name: universities universities_status_check; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.universities
    ADD CONSTRAINT universities_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'published'::character varying, 'archived'::character varying])::text[])));


--
-- Name: university_athletics university_athletics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_athletics
    ADD CONSTRAINT university_athletics_pkey PRIMARY KEY (university_id, athletic_id);


--
-- Name: university_degree_levels university_degree_levels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_degree_levels
    ADD CONSTRAINT university_degree_levels_pkey PRIMARY KEY (university_id, degree_level_id);


--
-- Name: university_majors university_majors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_majors
    ADD CONSTRAINT university_majors_pkey PRIMARY KEY (university_id, major_id);


--
-- Name: university_special_affiliations university_special_affiliations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_special_affiliations
    ADD CONSTRAINT university_special_affiliations_pkey PRIMARY KEY (university_id, special_affiliation_id);


--
-- Name: university_study_formats university_study_formats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_study_formats
    ADD CONSTRAINT university_study_formats_pkey PRIMARY KEY (university_id, study_format_id);


--
-- Name: university_support_services university_support_services_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_support_services
    ADD CONSTRAINT university_support_services_pkey PRIMARY KEY (university_id, support_service_id);


--
-- Name: users users_email_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_email_key UNIQUE (email);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: idx_programs_degree_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_programs_degree_id ON public.programs USING btree (degree_id);


--
-- Name: idx_refresh_tokens_token; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refresh_tokens_token ON public.refresh_tokens USING btree (token);


--
-- Name: idx_refresh_tokens_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_refresh_tokens_user_id ON public.refresh_tokens USING btree (user_id);


--
-- Name: idx_universities_name; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_name ON public.universities USING btree (name);


--
-- Name: idx_universities_name_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_name_trgm ON public.universities USING gin (name gin_trgm_ops);


--
-- Name: idx_universities_full_location_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_full_location_trgm ON public.universities USING gin (full_location gin_trgm_ops);


--
-- Name: idx_universities_city_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_city_trgm ON public.universities USING gin (city gin_trgm_ops);


--
-- Name: idx_universities_state_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_state_trgm ON public.universities USING gin (state gin_trgm_ops);


--
-- Name: idx_universities_country_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_country_trgm ON public.universities USING gin (country gin_trgm_ops);


--
-- Name: idx_universities_slug; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_universities_slug ON public.universities USING btree (slug);


--
-- Name: idx_universities_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_universities_status ON public.universities USING btree (status);


--
-- Name: idx_users_email; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_email ON public.users USING btree (email);


--
-- Name: idx_users_oauth_provider; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_oauth_provider ON public.users USING btree (oauth_provider);


--
-- Name: programs programs_degree_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.programs
    ADD CONSTRAINT programs_degree_id_fkey FOREIGN KEY (degree_id) REFERENCES public.degree_levels(id) ON DELETE RESTRICT;


--
-- Name: programs programs_title_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.programs
    ADD CONSTRAINT programs_title_key UNIQUE (title);


--
-- Name: refresh_tokens refresh_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.refresh_tokens
    ADD CONSTRAINT refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: university_athletics university_athletics_athletic_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_athletics
    ADD CONSTRAINT university_athletics_athletic_id_fkey FOREIGN KEY (athletic_id) REFERENCES public.athletics(id) ON DELETE CASCADE;


--
-- Name: university_athletics university_athletics_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_athletics
    ADD CONSTRAINT university_athletics_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_degree_levels university_degree_levels_degree_level_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_degree_levels
    ADD CONSTRAINT university_degree_levels_degree_level_id_fkey FOREIGN KEY (degree_level_id) REFERENCES public.degree_levels(id) ON DELETE CASCADE;


--
-- Name: university_degree_levels university_degree_levels_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_degree_levels
    ADD CONSTRAINT university_degree_levels_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_majors university_majors_major_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_majors
    ADD CONSTRAINT university_majors_major_id_fkey FOREIGN KEY (major_id) REFERENCES public.majors(id) ON DELETE CASCADE;


--
-- Name: university_majors university_majors_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_majors
    ADD CONSTRAINT university_majors_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_special_affiliations university_special_affiliations_special_affiliation_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_special_affiliations
    ADD CONSTRAINT university_special_affiliations_special_affiliation_id_fkey FOREIGN KEY (special_affiliation_id) REFERENCES public.special_affiliations(id) ON DELETE CASCADE;


--
-- Name: university_special_affiliations university_special_affiliations_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_special_affiliations
    ADD CONSTRAINT university_special_affiliations_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_study_formats university_study_formats_study_format_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_study_formats
    ADD CONSTRAINT university_study_formats_study_format_id_fkey FOREIGN KEY (study_format_id) REFERENCES public.study_formats(id) ON DELETE CASCADE;


--
-- Name: university_study_formats university_study_formats_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_study_formats
    ADD CONSTRAINT university_study_formats_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_support_services university_support_services_support_service_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_support_services
    ADD CONSTRAINT university_support_services_support_service_id_fkey FOREIGN KEY (support_service_id) REFERENCES public.support_services(id) ON DELETE CASCADE;


--
-- Name: university_support_services university_support_services_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_support_services
    ADD CONSTRAINT university_support_services_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- PostgreSQL database dump complete
--

\unrestrict dbmate


--
-- Dbmate schema migrations
--

INSERT INTO public.schema_migrations (version) VALUES
    ('20260613092411'),
    ('20260614000000'),
    ('20260614000001'),
    ('20260619000001'),
    ('20260619000002'),
    ('20260630000001'),
    ('20260630000002'),
    ('20260701000001'),
    ('20260706000001'),
    ('20260719000001'),
    ('20260720000001'),
    ('20260720000002'),
    ('20260723000001'),
    ('20260724000001'),
    ('20260725000001'),
    ('20260726000001'),
    ('20260727000001'),
    ('20260728000001'),
    ('20260728000002'),
    ('20260729000001'),
    ('20260730000001'),
    ('20260730000002'),
    ('20260802000001'),
    ('20260802000002'),
    ('20260828000001'),
    ('20260921000001');

--
-- Name: colleges; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.colleges (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(255) NOT NULL,
    slug character varying(255) NOT NULL,
    university_id uuid,
    overview text NOT NULL,
    excerpt character varying(500),
    country character varying(100),
    continent character varying(100),
    state character varying(100),
    city character varying(100),
    full_location character varying(255),
    cover_image character varying(500),
    logo character varying(500),
    institution_type character varying(50),
    campus_setting character varying(50),
    contact_email character varying(255),
    contact_phone character varying(50),
    website character varying(500),
    zipcode character varying(20),
    founded_year smallint,
    campus_size character varying(100),
    gallery_images text[],
    is_popular boolean DEFAULT false NOT NULL,
    is_featured boolean DEFAULT false NOT NULL,
    full_address character varying(500),
    maps_url character varying(500),
    seo_title character varying(70),
    seo_description character varying(160),
    status VARCHAR(20) DEFAULT 'published' NOT NULL,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: colleges colleges_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.colleges
    ADD CONSTRAINT colleges_pkey PRIMARY KEY (id);


--
-- Name: colleges colleges_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.colleges
    ADD CONSTRAINT colleges_slug_key UNIQUE (slug);


--
-- Name: colleges colleges_status_check; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.colleges
    ADD CONSTRAINT colleges_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'published'::character varying, 'archived'::character varying])::text[])));


--
-- Name: colleges colleges_university_id_fkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.colleges
    ADD CONSTRAINT colleges_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id);


--
-- Name: idx_colleges_university_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_colleges_university_id ON public.colleges USING btree (university_id);


--
-- Name: idx_colleges_name_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_colleges_name_trgm ON public.colleges USING gin (name gin_trgm_ops);


--
-- Name: idx_colleges_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_colleges_status ON public.colleges USING btree (status);


--
-- Name: college_degree_levels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.college_degree_levels (
    college_id uuid NOT NULL,
    degree_level_id uuid NOT NULL
);


--
-- Name: college_majors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.college_majors (
    college_id uuid NOT NULL,
    major_id uuid NOT NULL
);


--
-- Name: college_study_formats; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.college_study_formats (
    college_id uuid NOT NULL,
    study_format_id uuid NOT NULL
);


--
-- Name: college_degree_levels college_degree_levels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_degree_levels
    ADD CONSTRAINT college_degree_levels_pkey PRIMARY KEY (college_id, degree_level_id);


--
-- Name: college_majors college_majors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_majors
    ADD CONSTRAINT college_majors_pkey PRIMARY KEY (college_id, major_id);


--
-- Name: college_study_formats college_study_formats_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_study_formats
    ADD CONSTRAINT college_study_formats_pkey PRIMARY KEY (college_id, study_format_id);


--
-- Name: college_degree_levels college_degree_levels_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_degree_levels
    ADD CONSTRAINT college_degree_levels_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE CASCADE;


--
-- Name: college_degree_levels college_degree_levels_degree_level_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_degree_levels
    ADD CONSTRAINT college_degree_levels_degree_level_id_fkey FOREIGN KEY (degree_level_id) REFERENCES public.degree_levels(id) ON DELETE CASCADE;


--
-- Name: college_majors college_majors_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_majors
    ADD CONSTRAINT college_majors_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE CASCADE;


--
-- Name: college_majors college_majors_major_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_majors
    ADD CONSTRAINT college_majors_major_id_fkey FOREIGN KEY (major_id) REFERENCES public.majors(id) ON DELETE CASCADE;


--
-- Name: college_study_formats college_study_formats_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_study_formats
    ADD CONSTRAINT college_study_formats_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE CASCADE;


--
-- Name: college_study_formats college_study_formats_study_format_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_study_formats
    ADD CONSTRAINT college_study_formats_study_format_id_fkey FOREIGN KEY (study_format_id) REFERENCES public.study_formats(id) ON DELETE CASCADE;


--
-- Name: university_favorites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_favorites (
    user_id uuid NOT NULL,
    university_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: college_favorites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.college_favorites (
    user_id uuid NOT NULL,
    college_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: university_favorites university_favorites_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_favorites
    ADD CONSTRAINT university_favorites_pkey PRIMARY KEY (user_id, university_id);


--
-- Name: college_favorites college_favorites_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_favorites
    ADD CONSTRAINT college_favorites_pkey PRIMARY KEY (user_id, college_id);


--
-- Name: university_favorites university_favorites_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_favorites
    ADD CONSTRAINT university_favorites_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_favorites university_favorites_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_favorites
    ADD CONSTRAINT university_favorites_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: college_favorites college_favorites_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_favorites
    ADD CONSTRAINT college_favorites_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE CASCADE;


--
-- Name: college_favorites college_favorites_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_favorites
    ADD CONSTRAINT college_favorites_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: idx_university_favorites_user_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_university_favorites_user_created ON public.university_favorites USING btree (user_id, created_at DESC);


--
-- Name: idx_college_favorites_user_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_college_favorites_user_created ON public.college_favorites USING btree (user_id, created_at DESC);


--
-- Name: users users_representative_university_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_representative_university_id_key UNIQUE (representative_university_id);


--
-- Name: users users_representative_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_representative_university_id_fkey FOREIGN KEY (representative_university_id) REFERENCES public.universities(id) ON DELETE SET NULL;


--
-- Name: idx_users_representative_university_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_representative_university_id ON public.users USING btree (representative_university_id) WHERE representative_university_id IS NOT NULL;


--
-- Name: university_claims; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.university_claims (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    university_id uuid NOT NULL,
    full_name character varying(255) NOT NULL,
    work_email character varying(255) NOT NULL,
    role character varying(100) DEFAULT ''::character varying NOT NULL,
    document_url character varying(500) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    reviewer_id uuid,
    reviewed_at timestamp with time zone,
    review_note text,
    created_user_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT university_claims_status_check CHECK (status::text = ANY (ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying]::text[]))
);


--
-- Name: university_claims university_claims_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_claims
    ADD CONSTRAINT university_claims_pkey PRIMARY KEY (id);


--
-- Name: university_claims university_claims_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_claims
    ADD CONSTRAINT university_claims_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: university_claims university_claims_reviewer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_claims
    ADD CONSTRAINT university_claims_reviewer_id_fkey FOREIGN KEY (reviewer_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: university_claims university_claims_created_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.university_claims
    ADD CONSTRAINT university_claims_created_user_id_fkey FOREIGN KEY (created_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: idx_university_claims_university_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_university_claims_university_id ON public.university_claims USING btree (university_id);


--
-- Name: idx_university_claims_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_university_claims_status ON public.university_claims USING btree (status, created_at DESC);


--
-- Name: college_claims; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.college_claims (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    college_id uuid NOT NULL,
    full_name character varying(255) NOT NULL,
    work_email character varying(255) NOT NULL,
    role character varying(100) DEFAULT ''::character varying NOT NULL,
    document_url character varying(500) NOT NULL,
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    reviewer_id uuid,
    reviewed_at timestamp with time zone,
    review_note text,
    created_user_id uuid,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT college_claims_status_check CHECK (status::text = ANY (ARRAY['pending'::character varying, 'approved'::character varying, 'rejected'::character varying]::text[]))
);


--
-- Name: college_claims college_claims_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_claims
    ADD CONSTRAINT college_claims_pkey PRIMARY KEY (id);


--
-- Name: college_claims college_claims_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_claims
    ADD CONSTRAINT college_claims_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE CASCADE;


--
-- Name: college_claims college_claims_reviewer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_claims
    ADD CONSTRAINT college_claims_reviewer_id_fkey FOREIGN KEY (reviewer_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: college_claims college_claims_created_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.college_claims
    ADD CONSTRAINT college_claims_created_user_id_fkey FOREIGN KEY (created_user_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: idx_college_claims_college_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_college_claims_college_id ON public.college_claims USING btree (college_id);


--
-- Name: idx_college_claims_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_college_claims_status ON public.college_claims USING btree (status, created_at DESC);


--
-- Name: users users_representative_college_id_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_representative_college_id_key UNIQUE (representative_college_id);


--
-- Name: users users_representative_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_representative_college_id_fkey FOREIGN KEY (representative_college_id) REFERENCES public.colleges(id) ON DELETE SET NULL;


--
-- Name: idx_users_representative_college_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_users_representative_college_id ON public.users USING btree (representative_college_id) WHERE representative_college_id IS NOT NULL;


--
-- Name: student_profile student_profile_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile
    ADD CONSTRAINT student_profile_pkey PRIMARY KEY (user_id);


--
-- Name: student_profile student_profile_current_education_check; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile
    ADD CONSTRAINT student_profile_current_education_check CHECK (((current_education)::text IS NULL OR (current_education)::text = ANY ((ARRAY['8-10'::character varying, '10-12'::character varying, 'bachelors'::character varying, 'masters'::character varying, 'phd'::character varying])::text[])));


--
-- Name: student_profile_programs student_profile_programs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_programs
    ADD CONSTRAINT student_profile_programs_pkey PRIMARY KEY (user_id, program_id);


--
-- Name: student_profile student_profile_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile
    ADD CONSTRAINT student_profile_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: student_profile_programs student_profile_programs_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_programs
    ADD CONSTRAINT student_profile_programs_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: student_profile_programs student_profile_programs_program_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.student_profile_programs
    ADD CONSTRAINT student_profile_programs_program_id_fkey FOREIGN KEY (program_id) REFERENCES public.programs(id) ON DELETE CASCADE;


--
-- Name: idx_student_profile_programs_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_student_profile_programs_user_id ON public.student_profile_programs USING btree (user_id);


--
-- Name: counselling_inquiries; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.counselling_inquiries (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    target_type character varying(20),
    target_id uuid,
    full_name character varying(255) NOT NULL,
    email character varying(255) NOT NULL,
    phone character varying(50),
    country character varying(100),
    preferred_university character varying(255),
    program_of_interest character varying(255),
    start_term character varying(100),
    current_education character varying(100),
    test_scores text,
    message text,
    resume_url character varying(500),
    status character varying(20) DEFAULT 'pending'::character varying NOT NULL,
    inquiry_type character varying(20) DEFAULT 'counselling'::character varying NOT NULL,
    reviewer_id uuid,
    reviewed_at timestamp with time zone,
    review_note text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT counselling_inquiries_target_type_check CHECK (target_type::text IS NULL OR target_type::text = ANY (ARRAY['university'::character varying, 'college'::character varying]::text[])),
    CONSTRAINT counselling_inquiries_target_pair_check CHECK (((target_type IS NULL) AND (target_id IS NULL)) OR ((target_type IS NOT NULL) AND (target_id IS NOT NULL))),
    CONSTRAINT counselling_inquiries_status_check CHECK (status::text = ANY (ARRAY['pending'::character varying, 'reviewed'::character varying, 'archived'::character varying]::text[])),
    CONSTRAINT counselling_inquiries_inquiry_type_check CHECK (inquiry_type::text = ANY (ARRAY['counselling'::character varying, 'brochure'::character varying]::text[]))
);


--
-- Name: counselling_inquiries counselling_inquiries_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counselling_inquiries
    ADD CONSTRAINT counselling_inquiries_pkey PRIMARY KEY (id);


--
-- Name: counselling_inquiries counselling_inquiries_reviewer_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.counselling_inquiries
    ADD CONSTRAINT counselling_inquiries_reviewer_id_fkey FOREIGN KEY (reviewer_id) REFERENCES public.users(id) ON DELETE SET NULL;


--
-- Name: idx_counselling_inquiries_target; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counselling_inquiries_target ON public.counselling_inquiries USING btree (target_type, target_id, created_at DESC) WHERE (target_type IS NOT NULL);


--
-- Name: idx_counselling_inquiries_status_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counselling_inquiries_status_created ON public.counselling_inquiries USING btree (status, created_at DESC);


--
-- Name: idx_counselling_inquiries_created_at; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counselling_inquiries_created_at ON public.counselling_inquiries USING btree (created_at DESC);


--
-- Name: idx_counselling_inquiries_inquiry_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_counselling_inquiries_inquiry_type ON public.counselling_inquiries USING btree (inquiry_type, created_at DESC);


--
-- Name: password_reset_tokens; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.password_reset_tokens (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    user_id uuid NOT NULL,
    token_hash character varying(255) NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    used_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: idx_password_reset_tokens_token; Type: INDEX; Schema: public; Owner: -
--

CREATE UNIQUE INDEX idx_password_reset_tokens_token ON public.password_reset_tokens USING btree (token_hash);


--
-- Name: idx_password_reset_tokens_user_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_password_reset_tokens_user_id ON public.password_reset_tokens USING btree (user_id);


--
-- Name: password_reset_tokens password_reset_tokens_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.password_reset_tokens
    ADD CONSTRAINT password_reset_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;


--
-- Name: education_levels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.education_levels (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: demographics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.demographics (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    name character varying(100) NOT NULL
);


--
-- Name: scholarships; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarships (
    id uuid DEFAULT gen_random_uuid() NOT NULL,
    title character varying(255) NOT NULL,
    slug character varying(255) NOT NULL,
    description text NOT NULL,
    award_amount character varying(255) NOT NULL,
    award_min numeric(12,2),
    award_max numeric(12,2),
    logo character varying(500),
    number_of_awards integer,
    is_renewable boolean DEFAULT false NOT NULL,
    min_gpa numeric(4,2),
    requires_financial_need boolean DEFAULT false NOT NULL,
    country character varying(100),
    state character varying(100),
    city character varying(100),
    application_open_date timestamp with time zone,
    application_deadline timestamp with time zone,
    award_notification_date timestamp with time zone,
    essay_required boolean DEFAULT false NOT NULL,
    essay_prompt text,
    recommendation_letters_required integer DEFAULT 0 NOT NULL,
    transcript_requirement character varying(20) DEFAULT 'none'::character varying NOT NULL,
    portfolio_required boolean DEFAULT false NOT NULL,
    application_url character varying(500),
    provider_type character varying(50),
    provider_name character varying(255),
    contact_email character varying(255),
    contact_phone character varying(50),
    internal_notes text,
    university_id uuid,
    college_id uuid,
    seo_title character varying(70),
    seo_description character varying(160),
    is_popular boolean DEFAULT false NOT NULL,
    is_featured boolean DEFAULT false NOT NULL,
    status character varying(20) DEFAULT 'published'::character varying NOT NULL,
    published_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    overview text,
    cover_image character varying(500),
    cover_image_alt character varying(255),
    og_image character varying(500),
    host_countries text[] DEFAULT '{}'::text[] NOT NULL,
    host_institutions text[] DEFAULT '{}'::text[] NOT NULL,
    award_currency character(3),
    award_original_min numeric(14,2),
    award_original_max numeric(14,2),
    award_usd_converted_on date,
    duration character varying(255),
    coverage jsonb DEFAULT '[]'::jsonb NOT NULL,
    funding_type character varying(20),
    nationality_scope character varying(10),
    nationality_countries text[] DEFAULT '{}'::text[] NOT NULL,
    open_to_all_fields boolean DEFAULT false NOT NULL,
    academic_requirement text,
    language_requirement text,
    other_requirements text,
    deadline_type character varying(20) DEFAULT 'fixed'::character varying NOT NULL,
    deadline_timezone character varying(64),
    deadline_note text,
    application_status_override character varying(20),
    intake character varying(255),
    course_start_date timestamp with time zone,
    application_type character varying(20),
    how_to_apply_steps text[] DEFAULT '{}'::text[] NOT NULL,
    documents_required text[] DEFAULT '{}'::text[] NOT NULL,
    documents_vary boolean DEFAULT false NOT NULL,
    documents_note text,
    things_to_know text[] DEFAULT '{}'::text[] NOT NULL,
    official_info_url character varying(500),
    last_verified_on date,
    sources jsonb DEFAULT '[]'::jsonb NOT NULL,
    faqs jsonb DEFAULT '[]'::jsonb NOT NULL,
    related_guides jsonb DEFAULT '[]'::jsonb NOT NULL,
    CONSTRAINT scholarships_application_status_override_check CHECK (((application_status_override IS NULL) OR ((application_status_override)::text = ANY ((ARRAY['open'::character varying, 'opens_soon'::character varying, 'closed'::character varying, 'not_announced'::character varying, 'varies'::character varying])::text[])))),
    CONSTRAINT scholarships_application_type_check CHECK (((application_type IS NULL) OR ((application_type)::text = ANY ((ARRAY['automatic'::character varying, 'separate'::character varying, 'both'::character varying])::text[])))),
    CONSTRAINT scholarships_coverage_is_array CHECK ((jsonb_typeof(coverage) = 'array'::text)),
    CONSTRAINT scholarships_deadline_type_check CHECK (((deadline_type)::text = ANY ((ARRAY['fixed'::character varying, 'varies'::character varying, 'rolling'::character varying, 'not_announced'::character varying])::text[]))),
    CONSTRAINT scholarships_faqs_is_array CHECK ((jsonb_typeof(faqs) = 'array'::text)),
    CONSTRAINT scholarships_funding_type_check CHECK (((funding_type IS NULL) OR ((funding_type)::text = ANY ((ARRAY['full'::character varying, 'partial'::character varying, 'tuition_only'::character varying, 'stipend_only'::character varying])::text[])))),
    CONSTRAINT scholarships_nationality_scope_check CHECK (((nationality_scope IS NULL) OR ((nationality_scope)::text = ANY ((ARRAY['all'::character varying, 'only'::character varying, 'except'::character varying])::text[])))),
    CONSTRAINT scholarships_related_guides_is_array CHECK ((jsonb_typeof(related_guides) = 'array'::text)),
    CONSTRAINT scholarships_sources_is_array CHECK ((jsonb_typeof(sources) = 'array'::text)),
    CONSTRAINT scholarships_status_check CHECK (((status)::text = ANY ((ARRAY['draft'::character varying, 'published'::character varying, 'archived'::character varying])::text[]))),
    CONSTRAINT scholarships_transcript_requirement_check CHECK (((transcript_requirement)::text = ANY ((ARRAY['none'::character varying, 'official'::character varying, 'unofficial'::character varying])::text[])))
);


--
-- Name: scholarship_education_levels; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_education_levels (
    scholarship_id uuid NOT NULL,
    education_level_id uuid NOT NULL
);


--
-- Name: scholarship_majors; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_majors (
    scholarship_id uuid NOT NULL,
    major_id uuid NOT NULL
);


--
-- Name: scholarship_demographics; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_demographics (
    scholarship_id uuid NOT NULL,
    demographic_id uuid NOT NULL
);


--
-- Name: scholarship_favorites; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_favorites (
    user_id uuid NOT NULL,
    scholarship_id uuid NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);


--
-- Name: education_levels education_levels_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.education_levels
    ADD CONSTRAINT education_levels_name_key UNIQUE (name);


--
-- Name: education_levels education_levels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.education_levels
    ADD CONSTRAINT education_levels_pkey PRIMARY KEY (id);


--
-- Name: demographics demographics_name_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.demographics
    ADD CONSTRAINT demographics_name_key UNIQUE (name);


--
-- Name: demographics demographics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.demographics
    ADD CONSTRAINT demographics_pkey PRIMARY KEY (id);


--
-- Name: scholarships scholarships_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarships
    ADD CONSTRAINT scholarships_pkey PRIMARY KEY (id);


--
-- Name: scholarships scholarships_slug_key; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarships
    ADD CONSTRAINT scholarships_slug_key UNIQUE (slug);


--
-- Name: scholarship_education_levels scholarship_education_levels_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_education_levels
    ADD CONSTRAINT scholarship_education_levels_pkey PRIMARY KEY (scholarship_id, education_level_id);


--
-- Name: scholarship_majors scholarship_majors_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_majors
    ADD CONSTRAINT scholarship_majors_pkey PRIMARY KEY (scholarship_id, major_id);


--
-- Name: scholarship_demographics scholarship_demographics_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_demographics
    ADD CONSTRAINT scholarship_demographics_pkey PRIMARY KEY (scholarship_id, demographic_id);


--
-- Name: scholarship_favorites scholarship_favorites_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_favorites
    ADD CONSTRAINT scholarship_favorites_pkey PRIMARY KEY (user_id, scholarship_id);


--
-- Name: idx_scholarships_status; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_status ON public.scholarships USING btree (status);


--
-- Name: idx_scholarships_application_deadline; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_application_deadline ON public.scholarships USING btree (application_deadline);


--
-- Name: idx_scholarships_provider_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_provider_type ON public.scholarships USING btree (provider_type);


--
-- Name: idx_scholarships_university_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_university_id ON public.scholarships USING btree (university_id);


--
-- Name: idx_scholarships_college_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_college_id ON public.scholarships USING btree (college_id);


--
-- Name: idx_scholarships_title_trgm; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_title_trgm ON public.scholarships USING gin (title gin_trgm_ops);


--
-- Name: idx_scholarship_education_levels_education_level_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarship_education_levels_education_level_id ON public.scholarship_education_levels USING btree (education_level_id);


--
-- Name: idx_scholarship_majors_major_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarship_majors_major_id ON public.scholarship_majors USING btree (major_id);


--
-- Name: idx_scholarship_demographics_demographic_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarship_demographics_demographic_id ON public.scholarship_demographics USING btree (demographic_id);


--
-- Name: idx_scholarship_favorites_user_created; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarship_favorites_user_created ON public.scholarship_favorites USING btree (user_id, created_at DESC);


--
-- Name: scholarships scholarships_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarships
    ADD CONSTRAINT scholarships_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE SET NULL;


--
-- Name: scholarships scholarships_college_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarships
    ADD CONSTRAINT scholarships_college_id_fkey FOREIGN KEY (college_id) REFERENCES public.colleges(id) ON DELETE SET NULL;


--
-- Name: scholarship_education_levels scholarship_education_levels_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_education_levels
    ADD CONSTRAINT scholarship_education_levels_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_education_levels scholarship_education_levels_education_level_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_education_levels
    ADD CONSTRAINT scholarship_education_levels_education_level_id_fkey FOREIGN KEY (education_level_id) REFERENCES public.education_levels(id) ON DELETE CASCADE;


--
-- Name: scholarship_majors scholarship_majors_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_majors
    ADD CONSTRAINT scholarship_majors_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_majors scholarship_majors_major_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_majors
    ADD CONSTRAINT scholarship_majors_major_id_fkey FOREIGN KEY (major_id) REFERENCES public.majors(id) ON DELETE CASCADE;


--
-- Name: scholarship_demographics scholarship_demographics_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_demographics
    ADD CONSTRAINT scholarship_demographics_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_demographics scholarship_demographics_demographic_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_demographics
    ADD CONSTRAINT scholarship_demographics_demographic_id_fkey FOREIGN KEY (demographic_id) REFERENCES public.demographics(id) ON DELETE CASCADE;


--
-- Name: scholarship_favorites scholarship_favorites_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_favorites
    ADD CONSTRAINT scholarship_favorites_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_favorites scholarship_favorites_user_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_favorites
    ADD CONSTRAINT scholarship_favorites_user_id_fkey FOREIGN KEY (user_id) REFERENCES public.users(id) ON DELETE CASCADE;

-- Scholarship page fields (20261203000001)

--
-- Name: scholarship_host_universities; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_host_universities (
    scholarship_id uuid NOT NULL,
    university_id uuid NOT NULL
);


--
-- Name: scholarship_related_programs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_related_programs (
    scholarship_id uuid NOT NULL,
    program_id uuid NOT NULL
);


--
-- Name: scholarship_related_scholarships; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.scholarship_related_scholarships (
    scholarship_id uuid NOT NULL,
    related_scholarship_id uuid NOT NULL,
    CONSTRAINT scholarship_related_not_self CHECK ((scholarship_id <> related_scholarship_id))
);


--
-- Name: scholarship_host_universities scholarship_host_universities_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_host_universities
    ADD CONSTRAINT scholarship_host_universities_pkey PRIMARY KEY (scholarship_id, university_id);


--
-- Name: scholarship_related_programs scholarship_related_programs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_programs
    ADD CONSTRAINT scholarship_related_programs_pkey PRIMARY KEY (scholarship_id, program_id);


--
-- Name: scholarship_related_scholarships scholarship_related_scholarships_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_scholarships
    ADD CONSTRAINT scholarship_related_scholarships_pkey PRIMARY KEY (scholarship_id, related_scholarship_id);


--
-- Name: idx_scholarship_host_universities_university_id; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarship_host_universities_university_id ON public.scholarship_host_universities USING btree (university_id);


--
-- Name: idx_scholarships_funding_type; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_funding_type ON public.scholarships USING btree (funding_type);


--
-- Name: idx_scholarships_host_countries; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_host_countries ON public.scholarships USING gin (host_countries);


--
-- Name: idx_scholarships_nationality_countries; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX idx_scholarships_nationality_countries ON public.scholarships USING gin (nationality_countries);


--
-- Name: scholarship_host_universities scholarship_host_universities_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_host_universities
    ADD CONSTRAINT scholarship_host_universities_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_host_universities scholarship_host_universities_university_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_host_universities
    ADD CONSTRAINT scholarship_host_universities_university_id_fkey FOREIGN KEY (university_id) REFERENCES public.universities(id) ON DELETE CASCADE;


--
-- Name: scholarship_related_programs scholarship_related_programs_program_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_programs
    ADD CONSTRAINT scholarship_related_programs_program_id_fkey FOREIGN KEY (program_id) REFERENCES public.programs(id) ON DELETE CASCADE;


--
-- Name: scholarship_related_programs scholarship_related_programs_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_programs
    ADD CONSTRAINT scholarship_related_programs_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_related_scholarships scholarship_related_scholarships_related_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_scholarships
    ADD CONSTRAINT scholarship_related_scholarships_related_scholarship_id_fkey FOREIGN KEY (related_scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;


--
-- Name: scholarship_related_scholarships scholarship_related_scholarships_scholarship_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.scholarship_related_scholarships
    ADD CONSTRAINT scholarship_related_scholarships_scholarship_id_fkey FOREIGN KEY (scholarship_id) REFERENCES public.scholarships(id) ON DELETE CASCADE;



--
-- 20261219000001_institution_programs (DDL only; see the migration for data changes).
-- The new columns on universities, colleges, degree_levels (position) and
-- majors (broad_field_code) are left out on purpose: they are read and
-- written with plain SQL in internal/profilefields and internal/taxonomy, and
-- adding them here would change the generated row types the existing
-- queries scan into.
--

CREATE TABLE IF NOT EXISTS field_of_study_broad (
    code CHAR(2) PRIMARY KEY,
    name VARCHAR(255) NOT NULL UNIQUE
);

ALTER TABLE programs
    ADD COLUMN IF NOT EXISTS slug VARCHAR(255),
    ADD COLUMN IF NOT EXISTS catalog_type VARCHAR(30) NOT NULL DEFAULT 'general_subject',
    ADD COLUMN IF NOT EXISTS field_of_study_id UUID REFERENCES majors(id) ON DELETE SET NULL,
    ADD COLUMN IF NOT EXISTS also_known_as TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS career_tags TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN IF NOT EXISTS typical_duration_note TEXT,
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

ALTER TABLE programs ALTER COLUMN slug SET NOT NULL;

ALTER TABLE programs ADD CONSTRAINT programs_slug_key UNIQUE (slug);

CREATE INDEX IF NOT EXISTS idx_programs_field_of_study_id ON programs(field_of_study_id);

CREATE INDEX IF NOT EXISTS idx_programs_also_known_as ON programs USING gin (also_known_as);

CREATE TABLE IF NOT EXISTS program_slug_redirects (
    old_slug VARCHAR(255) PRIMARY KEY,
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_program_slug_redirects_program_id ON program_slug_redirects(program_id);

CREATE TABLE IF NOT EXISTS program_related_programs (
    program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    related_program_id UUID NOT NULL REFERENCES programs(id) ON DELETE CASCADE,
    PRIMARY KEY (program_id, related_program_id),
    CONSTRAINT program_related_not_self CHECK (program_id <> related_program_id)
);

CREATE INDEX IF NOT EXISTS idx_program_related_programs_related ON program_related_programs(related_program_id);

CREATE TABLE IF NOT EXISTS institution_programs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    university_id UUID REFERENCES universities(id) ON DELETE CASCADE,
    college_id UUID REFERENCES colleges(id) ON DELETE CASCADE,
    catalog_program_id UUID REFERENCES programs(id) ON DELETE SET NULL,
    parent_program_id UUID REFERENCES institution_programs(id) ON DELETE SET NULL,

    official_name VARCHAR(255) NOT NULL,
    slug VARCHAR(255) NOT NULL,
    credential VARCHAR(100),
    awarding_body VARCHAR(255),
    awarding_university_id UUID REFERENCES universities(id) ON DELETE SET NULL,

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

    intakes JSONB NOT NULL DEFAULT '[]'::jsonb,
    application_status VARCHAR(30),

    fees JSONB NOT NULL DEFAULT '[]'::jsonb,
    seats_per_intake INTEGER,

    academic_requirements TEXT,
    english_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    other_tests JSONB NOT NULL DEFAULT '[]'::jsonb,
    portfolio_required BOOLEAN NOT NULL DEFAULT FALSE,
    interview_required BOOLEAN NOT NULL DEFAULT FALSE,
    work_experience_required BOOLEAN NOT NULL DEFAULT FALSE,
    requirements_note TEXT,

    accreditations JSONB NOT NULL DEFAULT '[]'::jsonb,

    description TEXT,
    study_content TEXT,
    career_tags TEXT[],

    official_url VARCHAR(500),
    apply_url VARCHAR(500),

    faqs JSONB NOT NULL DEFAULT '[]'::jsonb,
    sources JSONB NOT NULL DEFAULT '[]'::jsonb,
    last_verified_on DATE,
    supplied_by VARCHAR(30),

    seo_title VARCHAR(70),
    seo_description VARCHAR(160),
    noindex BOOLEAN NOT NULL DEFAULT FALSE,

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

CREATE TABLE IF NOT EXISTS college_support_services (
    college_id UUID NOT NULL REFERENCES colleges(id) ON DELETE CASCADE,
    support_service_id UUID NOT NULL REFERENCES support_services(id) ON DELETE CASCADE,
    PRIMARY KEY (college_id, support_service_id)
);
