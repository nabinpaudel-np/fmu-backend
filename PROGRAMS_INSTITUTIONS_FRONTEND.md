# Programs, universities and colleges: frontend changes

This guide lists what the frontend needs to change for the backend work on the
"Universities, colleges and programs" spec (2026-12-20). It covers new and
changed endpoints, breaking changes, the admin forms and the public pages.

All responses keep the usual envelope (`{ success, data, error }`). Lists keep
`{ items, meta }` with `page` / `limit` query params.

---

## 1. Breaking changes (do these first)

1. **Stricter publish rules for universities.** Creating with
   `status: "published"` or calling publish now needs: `name`, `slug`,
   `excerpt`, `overview`, `country`, `city`, `website`, `ownership`,
   `institution_category`, at least one entry in `sources`, and
   `last_verified_on`. The 422 `PublishValidationError` lists missing fields
   as before. These are now optional: `institution_type`, `campus_setting`,
   `contact_email`, `degree_level_ids` and `major_ids`. Drafts can still be
   saved with anything missing. Universities that are already published are
   not unpublished.
2. **Stricter publish rules for colleges.** Required: `name`, `slug`, `excerpt`,
   `overview`, `country`, `city`, `sources` (1 or more), `last_verified_on`, and
   `relationship_to_university` when `parent_university_id` is set. A parent
   university is **no longer required**, so independent colleges can publish.
3. **Render `overview_html` and `description_html`, not the raw fields.**
   Universities, colleges and scholarships now return `overview_html`. Catalog
   programs return `description_html`. These are sanitized on the server. Plain
   text from old records is turned into `<p>` paragraphs. Only these tags can
   appear: `p, br, h2, h3, strong, em, ul, ol, li, a`. Style them, then render
   them with `dangerouslySetInnerHTML` (or the equivalent).
4. **Renamed lookups.** Labels come from the database. Refetch them and don't
   hard-code these labels:
   - Degree levels: "Associate" is now **"Diploma / associate degree"**. Three
     levels are new: "Foundation / pathway", "Postgraduate certificate /
     diploma" and "Short course / language course". Lookups now come back in
     **`position` order**. Don't sort them alphabetically.
   - Majors: "Business" is now **"Business & Management"**. About 40 subjects are
     seeded, each grouped under an ISCED-F broad field.
   - Support services: "International Student Center" is now "International
     student office", "Disability Services" is now "Disability support", and
     "LGBTQ+ Support" is now "LGBTQ+ support". Five global services are new. Greek
     Life, Marching Band, ROTC and Veteran Services are **US only**. Show them
     only when `is_us` is true.
   - Search filter slugs still accept the old ones (`associate`, `diploma`,
     `business`). The new slugs are `diploma-associate` and
     `business-management`.
5. **Catalog program URLs moved to slugs.** `GET /api/v1/programs/{id}` accepts
   an id, a slug or an **old slug**. When an old slug matched, the response
   has `redirect_from` set. The page should then **301 to `/programs/{slug}`**.
   Seven of the first eight programs were renamed. Examples: `computer-science`
   is now `bachelors-in-computer-science`, `bachelors-of-computer-application`
   is now `bca`, and MBA is now `mba`. BSc CSIT keeps `bsc-csit`. Switch every
   program link to `/programs/{slug}`.
6. **Public program lists show published programs only.** `GET /programs` hides
   drafts unless the caller is an admin. Admins can pass
   `?status=draft|published|archived|all`.
7. **`career_options` is optional.** Use `career_tags` (a string array) from now
   on. The backend still fills `career_tags` from `career_options` when only the
   old field is sent.

---

## 2. Shared lists: `GET /api/v1/taxonomy`

This is new and public. Load it once and use it for every dropdown, so labels
stay the same everywhere.

```jsonc
{
  "degree_levels": [{ "id", "name", "slug", "position" }],      // in display order
  "fields_of_study": [{ "code": "06", "name": "Information and Communication Technologies",
                        "subjects": [{ "id", "name", "slug" }] }],
  "ungrouped_subjects": [{ "id", "name", "slug" }],
  "support_services": [{ "id", "name", "us_only": true }],
  "options": {
    "ownership": [{ "value", "label" }],
    "institution_category": [{ "value", "label", "us_only" }],
    "us_program_length": [...], "college_relationship": [...],
    "fee_student_category": [...], "fee_level": [...], "fee_period": [...],
    "english_tests": [...], "application_routes": [...], "housing": [...],
    "yes_no_not_stated": [...], "living_cost_source_types": [...],
    "supplied_by": [...], "catalog_types": [...], "study_modes": [...],
    "program_formats": [...], "duration_units": [...],
    "program_application_status": [...], "program_status": [...]
  },
  "us_only_fields": ["us_program_length", ...],
  "program_quality_rule": { ... }   // the 4-of-7 rule, for help text
}
```

**US-only rule:** hide any option with `us_only: true` and every field in
`us_only_fields` unless the institution's `is_us` is true. On a create form,
`is_us` is true when the selected country is the United States.

---

## 3. University and college forms (admin and representative)

The new fields sit **flat on the existing create/PATCH bodies and responses**.
They are not nested. Every field is optional. On PATCH, a missing key means
"leave unchanged".

### New fields on both

| Section | Fields |
|---|---|
| Identity | `also_known_as` (string[]), `ownership`, `institution_category`, `us_program_length` (US only, replaces the old 2-Year/4-Year type) |
| Images | `cover_image_alt`, `cover_image_rights_confirmed` (bool), `gallery_image_alts` (string[], same order as gallery), `og_image` |
| Location and contact | `campuses` ([{name, city, note}]), `international_admissions_url`, `enquiry_email` (private, editors only) |
| Study | `languages_of_instruction` (string[]), `faculties` ([{name, url}]), `intake_months` (int[] 1-12), `intakes_vary` (bool) |
| Recognition (**FMU only**) | `accreditations` ([{body, registration_id, url}]), `rankings` ([{publisher, edition_year, rank, subject, url}]) |
| Costs | `fees` (fee rows, see below), `application_fee` ({no_fee, amount, currency, note}), `living_cost` ({amount, currency, period, source_type, source_url}) |
| Admissions | `english_tests` (see below), `application_route`, `apply_url`, `acceptance_rate_details` / `employment_rate_details` ({year, source_url, definition}), `need_blind_international`, `scholarships_for_international` (yes/no/not_stated) |
| Student life | `housing_status`, `accommodation_url`, `university_groups` (string[]), `student_numbers` ({total, international_percent, year, source_url}) |
| Trust | `faqs`, `sources`, `last_verified_on` (YYYY-MM-DD, **FMU only**), `noindex` (**FMU only**), `internal_notes` (**FMU only**, never public) |

Read-only fields in the response: `overview_html`, `supplied_by`
(`fmu_research` or `institution_representative`) and `is_us`.

### College-only fields

- `relationship_to_university`: one of `affiliated`, `constituent`,
  `pathway_partner` or `independent`. It is required to publish when a parent
  is set.
- `degree_awarded_by` (text) and `awarding_university_id` (uuid).
- `affiliation_details`: `{number, year, approval_body, approval_body_url}`.
  This one is **FMU only**.
- `support_service_ids` (uuid[]). The response returns `support_services`
  as `[{id, name}]`.
- `institution_category` defaults to `college`.

### Repeating rows

```jsonc
// fees[]: amounts in the currency the institution publishes. Don't convert.
{ "student_category": "international|domestic|in_state|out_of_state",
  "level": "undergraduate|postgraduate|all", "amount_min": 12000, "amount_max": 15000,
  "currency": "GBP", "period": "per_year|per_semester|per_credit|whole_program",
  "fee_year": 2026, "source_url": "...", "note": "..." }
// in_state / out_of_state are US only. Currency is any ISO 4217 code; the backend upper-cases it.

// english_tests[]
{ "test": "ielts_academic|toefl_ibt|pte_academic|duolingo|cambridge|other",
  "test_name": "(when other)", "overall_min": 6.5, "section_min": 6.0,
  "varies_by_program": false, "note": "", "source_url": "" }

// faqs[]: same shape on every content type
{ "question": "max 120 chars", "answer": "rich text (no headings)",
  "source_url": "", "status": "draft|published", "last_reviewed_on": "YYYY-MM-DD" }
// Public responses only return published FAQs. Editors get all of them.

// sources[]
{ "claim": "Tuition 2026", "url": "required", "accessed_on": "YYYY-MM-DD", "notes": "" }
```

Suggested UI: an "Add row" table for fees, English tests, campuses, rankings,
accreditations, FAQs and sources. Use a currency picker with a free ISO code
fallback. FAQ answers use the rich text editor without headings.

### Representatives

- If a representative sends any FMU-only field (`accreditations`, `rankings`,
  `last_verified_on`, `noindex`, `internal_notes`, `affiliation_details`,
  `is_featured`, `is_popular`), the request gets **403**. Hide those fields
  from representatives. Don't send them as `null` either.
- `supplied_by` is set automatically.
- Representative edits to a **published** university or college still save
  directly, as they did before. The spec's "edits go to review" for published
  profiles is phase 3 (see section 8). Representative edits to **programs** do
  go to review (see section 4).

### Rich text editor

The server keeps only `p, br, h2, h3, strong, em, ul, ol, li` and
`a[href]` (http, https or mailto). It also maps the tags it drops: `h1` becomes
`h2`, `h4`-`h6` become `h3`, `b` becomes `strong`, `i` becomes `em` and `div`
becomes `p`. External links get `target="_blank" rel="noreferrer noopener"`.

Give the editor a toolbar that matches. Tiptap StarterKit works well with
headings limited to `[2, 3]`, Link, and code, blockquote, strike, image and
horizontal rule turned off. Paste is cleaned on the server anyway. Send the
editor's HTML as the existing `overview` field. Catalog programs send it in
`description`. Institution programs send it in `description`, `study_content`
and `academic_requirements`.

---

## 4. Institution programs (new)

An **institution program** is a subject as taught at one university or
college. It has its own official name, fees, intakes and requirements. Each one
links to a catalog program, or is flagged "Not in catalog". A college program
can also link to its parent university's program (`parent_program_id`), and
then it inherits from it.

### Endpoints

| Method | Path | Who | Use |
|---|---|---|---|
| GET | `/api/v1/universities/{idOrSlug}/programs` | public (editors see all statuses; `?status=draft,pending_review`) | Programs tab |
| GET | `/api/v1/colleges/{idOrSlug}/programs` | same | Programs tab |
| POST | `/api/v1/universities/{id}/programs` | admin or that university's rep | Add program |
| POST | `/api/v1/colleges/{id}/programs` | admin or that college's rep | Add program |
| GET | `/api/v1/universities/{idOrSlug}/programs/{programSlug}` | public | Program page |
| GET | `/api/v1/colleges/{idOrSlug}/programs/{programSlug}` | public | Program page |
| GET | `/api/v1/programs/{idOrSlug}/institutions` | public | "Where you can study this" on the catalog page |
| GET | `/api/v1/institution-programs` | admin | Review queue and "not in catalog" list |
| GET | `/api/v1/institution-programs/{id}` | public (published) or editor | Edit form load |
| PATCH | `/api/v1/institution-programs/{id}` | admin or own rep | Edit |
| DELETE | `/api/v1/institution-programs/{id}` | admin | Delete |
| POST | `/api/v1/institution-programs/{id}/publish` | admin | Approve and publish |
| POST | `/api/v1/institution-programs/{id}/reject` | admin, body `{ "note": "..." }` | Send back to draft with a note |

The filters on `/programs/{id}/institutions` and `/institution-programs` are
`country`, `institution_type` (`university`/`college`), `intake_month` (1-12),
`study_mode`, `format`, `language`, `degree_level_id`, `q`, `page` and `limit`.
The admin list adds `status` (comma list, e.g. `pending_review`),
`not_in_catalog=true` and `catalog_program_id`.

### Request body (POST and PATCH)

Only `official_name` is needed to create a program. Everything else is
optional.

```jsonc
{
  "catalog_program_id": "uuid | \"\" (= Not in catalog)",
  "parent_program_id": "uuid (college only: the parent university's program)",
  "official_name": "BSc (Hons) Computer Science",
  "slug": "(defaults from name; FMU only after create; a -2 suffix is added if taken)",
  "credential": "BSc (Hons)", "awarding_body": "", "awarding_university_id": "uuid",
  "degree_level_id": "uuid", "field_of_study_id": "uuid (a major id)",
  "duration_value": 3, "duration_unit": "years|semesters|months|weeks",
  "part_time_duration_value": 6, "part_time_duration_unit": "years",
  "study_modes": ["full_time","part_time"], "formats": ["in_person","online","hybrid"],
  "campuses": ["Main campus"], "languages": ["English"], "specialisations": ["AI"],
  "intakes": [{ "start_month": 9, "start_year": 2027, "deadline": "2027-06-30",
                "deadline_timezone": "Europe/London", "for_international": true,
                "rolling": false, "note": "" }],
  "application_status": "accepting|closed|not_open_to_international",
  "fees": [ /* fee rows, same as above */ ], "seats_per_intake": 60,
  "academic_requirements": "<p>rich text</p>",
  "english_tests": [ /* same as above */ ],
  "other_tests": [{ "name": "SAT", "minimum": "1200", "note": "" }],
  "portfolio_required": false, "interview_required": false, "work_experience_required": false,
  "requirements_note": "",
  "accreditations": [ /* FMU only */ ],
  "description": "<p>rich text, \"\" = inherit</p>", "study_content": "<p>...</p>",
  "career_tags": ["Software developer"], "inherit_career_tags": false,
  "official_url": "https://...", "apply_url": "https://...",
  "faqs": [], "sources": [], "last_verified_on": "YYYY-MM-DD (FMU only)",
  "seo_title": "", "seo_description": "", "noindex": false,
  "status": "draft|pending_review|published|archived"
}
```

### Response (one program)

Key fields, on top of the stored ones above:

- `institution`: `{type, id, name, slug, country, city, logo, status}`.
- `page_path`: for example `/universities/oxford/programs/bsc-computer-science`.
  Link to this path.
- `catalog_program` (`{id, title, slug, catalog_type}` or null) and
  `not_in_catalog` (bool).
- `parent_program`: `{id, official_name, slug, institution}`.
- `effective`: the values to **show** once inheritance is applied. Each one has a
  matching `*_source`: `program`, `parent_program`, `catalog` or `""`.
  - Fields: `credential`, `awarding_body`, `degree_level` ({id, name}),
    `field_of_study`, `description_html`, `study_content_html`, `career_tags`,
    `academic_requirements_html` and `catalog_program_id`.
  - When `description_source` is `catalog`, label the text "About this subject
    in general". In the form, show inherited values greyed out with "Inherited
    from …".
  - Facts (fees, intakes, duration, English scores) **never** inherit.
- `next_intake`: `{month, year, deadline}` or null.
- `quality`: `{has_official_url, facts_met[], facts_missing[], facts_needed, score (0-100), meets_bar, indexable}`.
- `status`, `review_note`, `reviewed_at`, `published_at`, `supplied_by`.
- `affiliated_college_count`: on a university program, "Taught at N affiliated
  colleges".

### Admin and representative UI

1. **Programs tab on the university and college edit pages.** Show a table from
   `GET /universities/{id}/programs?status=all`. Columns: name, level, status
   badge, a quality meter, and "Not in catalog" or the catalog title. Add
   **Add program** and edit/delete actions.
2. **Add program form**, in this order:
   1. Pick a catalog program. Load `GET /api/v1/universities/lookups`
      (`programs`) or `GET /api/v1/programs/all`, and search by title or
      `also_known_as`. Offer a "Not in catalog" option.
   2. For colleges, pick the parent university's program (load it from
      `GET /universities/{parentId}/programs`).
   3. Fill the sections above.

   Leave inheritable fields empty, and show the inherited value as a
   placeholder from `effective`.
3. **Page quality meter.** Read it from `quality`. Show
   "4 of 7 facts + official URL" with the missing facts listed in plain
   language:
   - `duration`: Duration
   - `tuition_with_currency`: Tuition with currency
   - `intake_months`: Intake months
   - `language_of_instruction`: Language of instruction
   - `english_test_minimum`: English test minimum
   - `application_deadline`: Application deadline
   - `own_description_80_words`: A description of 80+ words written for this
     program
4. **Publish rule for a program** (admin). Publishing needs `official_name`, an
   effective degree level, `official_url` and `last_verified_on`. A failure
   returns the usual 422 with the missing fields.
5. **Representatives:**
   - They can create and edit their own institution's programs as `draft` or
     `pending_review`. Use a "Submit for review" button that sends
     `status: "pending_review"`.
   - They get 403 on published or archived programs, on other institutions, and
     on FMU-only fields (`accreditations`, `slug` after create,
     `last_verified_on`, `noindex`, `status: published`).
   - Show `review_note` when a program comes back as a draft after rejection.
6. **Admin review queue.** This is a new page. List
   `GET /institution-programs?status=pending_review` with Approve (calls
   publish) and Reject (a note modal) buttons.
7. **"Not in catalog" report.** List `GET /institution-programs?not_in_catalog=true`
   so an admin can link each one to a catalog program or create a new catalog
   entry.

---

## 5. Catalog programs (changed)

### New fields on create and PUT

These are all optional. On PUT, a key that isn't sent stays unchanged.

- `slug`: changing it keeps the old slug as a redirect.
- `catalog_type`: `general_subject` or `named_national_degree`.
- `field_of_study_id`, `also_known_as[]` and `career_tags[]`.
- `typical_duration_note`.
- Named national degrees only: `named_degree_countries[]` (ISO-2 codes),
  `curriculum_body` and `curriculum_body_url`.
- `cover_image`, `cover_image_alt`, `og_image`, `seo_title` (max 70) and
  `seo_description` (max 160).
- `noindex` and `status` (`draft`, `published` or `archived`).
- `faqs`, `sources` and `last_verified_on`.
- `related_program_ids[]`: for example, link BSc CSIT and BCA to "Bachelor's in
  Computer Science".

### Detail response: `GET /programs/{idOrSlug}`

It adds `description_html`, `degree_level_name`, `field_of_study`
(`{id, name, broad_code, broad_name}`), `related_programs[]`,
`institution_count` and `redirect_from`.

### Catalog page changes

- Use `/programs/{slug}` URLs and handle `redirect_from` with a 301.
- Add a **"Where you can study this"** section from
  `GET /programs/{slug}/institutions`, with filters for country, institution
  type, intake month, study mode and format. Each card shows the institution,
  official name, credential, duration, the international fee row, the next
  intake and a link to `page_path`. Show `institution_count` in the heading.
- Named national degrees (BSc CSIT, BCA): show a "Named degree in Nepal" badge
  and the curriculum body link, and link the related general subject.
- Render FAQs (`status: published` only comes back publicly) as an accordion
  with FAQPage JSON-LD.
- Show the general text as "About this subject in general". Fees and intakes
  belong to institutions, not the catalog.

---

## 6. New public pages

### `/universities/[slug]/programs/[programSlug]` and `/colleges/[slug]/programs/[programSlug]`

Data comes from `GET /api/v1/{universities|colleges}/{slug}/programs/{programSlug}`.
It returns the program plus:

- `other_institutions[]`: other places teaching the same catalog program.
- `affiliated_colleges[]`: for a university program, the colleges that teach it.
- `scholarships[]`: `{id, title, slug, provider_name, award_amount, logo}`.

Sections, in order:

1. Header: official name, credential, awarding body and institution.
2. Key facts: duration, modes, formats, languages and next intake.
3. Fees table: show the original currency, with the fee year and source.
4. Intakes and deadlines, with the timezone.
5. Entry requirements: `effective.academic_requirements_html`, English tests and
   other tests.
6. What you'll study: `effective.study_content_html` or `effective.description_html`.
7. Careers.
8. Accreditation.
9. FAQs.
10. Sources and "Last verified".
11. Links back to the catalog program, the parent program and the related lists.

**Indexing:** if `quality.indexable` is false, render
`<meta name="robots" content="noindex,follow">`. Leave it out of the sitemap
and canonicalize to the catalog page. Only programs where
`quality.indexable === true` go into the sitemap.

### Programs tab on university and college pages

Data comes from `GET /universities/{slug}/programs`. It returns:

- `items[]`
- `groups[]`: `{degree_level, program_ids[]}`, already in level order.
- `derived_degree_levels[]` and `derived_fields_of_study[]`

Render the groups as sections (Bachelor's, Master's and so on). When the list
isn't empty, use the derived levels and fields for the badges instead of the
hand-ticked ones.

The universities search `?programs=` filter now matches real institution
programs. Universities with no programs fall back to the old degree-level
match, so the UI doesn't change.

### University and college pages: show the new fields

- Ownership, category, campuses, languages, intake months, the fee table,
  English tests, application route, application fee and living cost.
- Rankings (with publisher and year) and accreditations.
- Housing, FAQs, sources and "Last verified".
- **Hide empty fields.** Don't show "N/A".
- US-only fields appear only when `is_us`.
- Add `noindex` to the meta tags when `noindex` is true.

---

## 7. Validation messages

New 4xx cases the forms should show:

| Status | When |
|---|---|
| 409 | Catalog program slug already taken |
| 403 | A representative sent an FMU-only field, edited another institution's program, or edited a published program |
| 404 | Institution or program not found (also for an unknown slug) |
| 422 | The publish rule failed (missing fields listed) |
| 400 | Field validation, for example `currency` must be 3 letters, `start_month` must be 1-12, `question` max 120 characters, or `url` is required on sources |

---

## 8. Not in this release (later phases)

- **Change requests for published content (phase 3).** The spec has
  representative edits to a published university, college or program go through
  a reviewed revision. For now:
  - Programs: representatives can't edit a published program. They get 403, and
    an admin edits it, or unpublishes it to draft.
  - University and college profiles: representative edits save directly, as
    before.
- **Search filters on tuition range and English score** across institutions. The
  data is stored as rows, and the filters come later.
- **Currency conversion** for display. Show the original currency only.
- **Bulk upload** of institution programs (CSV).

---

## 9. Bulk CSV upload (universities and colleges)

The upload endpoints are unchanged. What changed:

- **New publish rule.** Published rows need the same fields as the single
  forms. `institution_type`, `campus_setting` and `contact_email` are no
  longer required.
  - Universities: `excerpt`, `ownership`, `source_urls` (pipe-separated) and
    `last_verified_on`. An empty `ownership` is worked out from
    `institution_type`.
  - Colleges: `excerpt`, `city`, `source_urls` and `last_verified_on`.
- **New optional columns.** The column list is in `API.md`.
  - `ownership`, `institution_category` and `us_program_length`.
  - `also_known_as` and `languages_of_instruction`.
  - `intake_months`.
  - `international_admissions_url`, `apply_url` and `application_route`.
  - `housing_status` and `accommodation_url`.
  - `enquiry_email`.
  - Colleges also take `relationship_to_university` and `degree_awarded_by`.
- **Old lookup names still work.** `Associate`, `Diploma` and `Business` are
  still accepted in CSV files, and in the scholarship upload too.
- Show the row errors exactly as before. The new columns produce the same
  `{row, column, value, message}` errors.
