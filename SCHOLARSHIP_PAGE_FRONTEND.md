# Scholarship page fields: API changes for the frontend

Backend support for the 2026-12-03 spec "What an FMU scholarship page should have".
Everything is **additive**: no existing field was removed or renamed in the API, so the
current admin form and `/scholarships/[slug]` page keep working until they move over.

Migration: `20261203000001_scholarship_page_fields`.

## Endpoints touched

| Endpoint | Change |
|---|---|
| `POST /api/v1/scholarships` | Accepts the new fields below |
| `PATCH /api/v1/scholarships/{id}` | Accepts the new fields below (omit = unchanged, `[]` / `""` = clear) |
| `GET /api/v1/scholarships/{id}` | `{id}` now also accepts the **slug**. Returns the new fields plus `host_universities`, `related_scholarships`, `related_scholarships_auto`, `related_programs` |
| `GET /api/v1/scholarships` | New filters; list items carry a few new card fields |
| `GET /api/v1/favorites/scholarships` | Same list-item shape as above |
| `GET /api/v1/scholarships/lookups` | New option lists for the form; renamed study levels and provider types |

## New fields (create / patch / response)

Grouped by the admin form's steps.

### Basics
| Field | Type | Notes |
|---|---|---|
| `overview` | string | Long SEO text (250–500 words). `description` stays the 1–2 sentence card summary. |
| `cover_image`, `og_image` | URL | 1200 × 630. `og_image` falls back to `cover_image` on the frontend. |
| `cover_image_alt` | string ≤255 | |
| `host_countries` | string[] | **Where you study.** ISO 3166-1 alpha-2 codes. Names are accepted on write (`"Germany"` → `"DE"`). |
| `host_institutions` | string[] | Free-text names for institutions without an FMU profile |
| `host_university_ids` | uuid[] (write only) | Institutions with an FMU profile. Read back as `host_universities: [{id, name, slug, logo, country}]` (published profiles only). |

### Award
| Field | Type | Notes |
|---|---|---|
| `award_currency` | ISO 4217 code | e.g. `EUR` |
| `award_original_min`, `award_original_max` | number | In `award_currency`. `award_min`/`award_max` stay as the **USD** filter values. |
| `award_usd_converted_on` | `YYYY-MM-DD` | When the USD values were converted |
| `duration` | string | e.g. "Full master's, 1 to 2 years". `is_renewable` stays for yearly awards. |
| `coverage` | `[{item, status, amount?, note?}]` | **The coverage breakdown.** `item`: `tuition`, `living_allowance`, `housing`, `travel`, `visa`, `health_insurance`, `other`. `status`: `covered`, `contribution`, `not_covered`, `not_stated`. `amount` is display text ("€992/month"). Each item once, except `other` (which needs a `note`). |
| `funding_type` | `full` \| `partial` \| `tuition_only` \| `stipend_only` | Derived from `coverage` when left empty. `full` is **rejected** unless tuition and living allowance are both `covered`, so "fully funded" can't appear without the rows to back it. |

### Eligibility
| Field | Type | Notes |
|---|---|---|
| `nationality_scope` | `all` \| `only` \| `except` \| `""` | `""` = not stated yet (existing rows) |
| `nationality_countries` | string[] | ISO codes (names accepted). Must be empty for `all`, non-empty for `only`/`except`. |
| `open_to_all_fields` | bool | "All fields" option. Matches every field-of-study filter. |
| `academic_requirement` | string | Free text, e.g. "Upper second-class degree or equivalent". `min_gpa` stays. |
| `language_requirement` | string | e.g. "IELTS 6.5 or equivalent, set by each programme" |
| `other_requirements` | string | Age limits, work experience, return-home rules… |

### Application
| Field | Type | Notes |
|---|---|---|
| `deadline_type` | `fixed` \| `varies` \| `rolling` \| `not_announced` | Default `fixed` |
| `deadline_timezone` | IANA zone | e.g. `Europe/Brussels`. `application_deadline` is still the exact instant. |
| `deadline_note` | string | e.g. "Most programmes take applications between October and January." |
| `application_status_override` | `open` \| `opens_soon` \| `closed` \| `not_announced` \| `varies` \| `""` | Manual override |
| `application_status` | (response only) | **Computed badge**: the override if set, otherwise from `deadline_type` and the dates (`varies`→varies, `rolling`→open, open date in the future→opens_soon, past deadline→closed, no deadline→not_announced). |
| `intake` | string | e.g. "For courses starting September 2027" |
| `course_start_date` | RFC 3339 | For the Key dates block |
| `application_type` | `automatic` \| `separate` \| `both` | Separate scholarship application? |
| `how_to_apply_steps` | string[] | 3–6 steps (max 12) |
| `documents_required` | string[] | `cv`, `motivation_letter`, `references`, `transcripts`, `degree_certificate`, `language_test`, `passport`, `research_proposal`, `portfolio`, `other`. Use `recommendation_letters_required` for the number of references. |
| `documents_vary` | bool | "Varies, check the official page" |
| `documents_note` | string | Free text for the checklist |
| `things_to_know` | string[] | "Things to know before applying" bullets |

The old toggles (`essay_required`, `transcript_requirement`, `portfolio_required`) still work; new forms should use the documents checklist instead.

### Contact, trust & SEO
| Field | Type | Notes |
|---|---|---|
| `official_info_url` | URL | Official information page (may differ from `application_url`) |
| `last_verified_on` | `YYYY-MM-DD` | Show as "Checked on 3 Dec 2026" |
| `sources` | `[{label?, url}]` | 1–3 official links (max 10) |
| `faqs` | `[{question, answer}]` | For readers (max 20) |
| `related_guides` | `[{title, url}]` | Guide / blog links (url can be a relative path) |
| `related_scholarship_ids` | uuid[] (write only) | Hand-picked. When none are set, the detail response **auto-matches** up to 4 published scholarships sharing a study level or destination; `related_scholarships_auto` tells which. |
| `related_program_ids` | uuid[] (write only) | Read back as `related_programs: [{id, title}]` |

## List items (search cards + favorites)

New fields on each item: `cover_image`, `host_countries`, `funding_type`, `deadline_type`,
`application_status`, `nationality_scope`, `duration`, `last_verified_on`.

## New list filters (`GET /api/v1/scholarships`)

| Param | Example | Meaning |
|---|---|---|
| `nationality` | `NP` or `Nepal` | Open to this nationality: scope `all`, listed under `only`, or not listed under `except`. Rows with no nationality info are excluded. |
| `host_countries` / `host_country` | `DE,FR` | Can study in any of these |
| `country` / `countries` | `Germany` | Now matches the old `country` column **or** `host_countries` |
| `funding_type` | `full,partial` | |
| `application_status` | `open,opens_soon` | Uses the computed status |
| `deadline_type` | `varies` | |
| `application_type` | `separate` | |
| `covers` | `tuition,living_allowance` | Each listed item must be `covered` |
| `majors` | `law` | Now also matches `open_to_all_fields` scholarships |

Unknown values in these filters are ignored rather than returning nothing.

## Lookup changes (`GET /api/v1/scholarships/lookups`)

- **Study levels** renamed in place (same ids): "Graduate" → "Master's", "High School Senior" → "School leaver". Added "Postdoc / Research", "Short course / Exchange", "Language course". Filter slugs: `school-leaver`, `undergraduate`, `masters`, `phd`, `postdoc`, `short-course`, `language-course` (old `graduate` and `high-school-senior` still work).
- **Provider types** are now Government · University · Foundation / Non-profit · Company · Intergovernmental / EU. Existing rows were migrated (College/University → University, Corporation → Company, NGO → Foundation / Non-profit). Filter slugs: `government`, `university`, `foundation`, `company`, `intergovernmental` (old slugs still work).
- New `{value, label}` lists for form dropdowns: `coverage_items`, `coverage_statuses`, `funding_types`, `nationality_scopes`, `deadline_types`, `application_statuses`, `application_types`, `document_types`.

## Validation errors

Cross-field rules come back in the usual 400 shape:

```json
{"success": false, "errors": [
  {"field": "funding_type", "message": "\"full\" needs coverage rows marking both tuition and living allowance as covered"},
  {"field": "nationality_countries", "message": "list at least one country when nationality_scope is \"only\""}
]}
```

Drafts still skip the required fields, but any new field they send is validated.

## Not done in the backend

- Page layout, breadcrumbs, `BreadcrumbList` JSON-LD, SEO title/description patterns: frontend.
- Publishing does not yet require the "must have" fields (nationality, coverage, etc.), so existing rows can still be published. Easy to add once the content is filled in.
- The live Erasmus Mundus record still has the old data; it needs re-entering through the admin form with the new fields (see the spec's worked example).
