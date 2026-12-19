# Scholarship Bulk CSV Upload — Frontend Integration Guide

Admins can now create many scholarships at once by uploading a CSV, the same way the
dashboard already does for universities and colleges. This document is the contract for
adding scholarships to that screen.

- **Endpoint:** `POST /api/v1/scholarships/bulk` (new in PR #26; live after it's merged and deployed)
- **Base URL (dev):** `http://localhost:3000`
- **Auth:** the admin session cookie (`admin` role only)
- **Body:** `multipart/form-data`

If the dashboard already has a university/college bulk-upload component, you can reuse it
almost unchanged. The request is the same, and so are the success and row-error shapes.
The scholarship-specific differences are listed in section 7.

---

## 1. Rules for this integration

1. **Admin only.** Gate the page on `GET /api/v1/auth/me` → `role === "admin"`.
   The server still returns `403` to anyone else.
2. **Uploads only create records.** A row whose `slug` already exists is skipped and
   counted in `skipped_existing`; it is **not** updated. Say this in the UI so nobody
   expects an upload to edit existing records.
3. **All-or-nothing.** If any row is invalid, nothing is saved and the response lists
   every problem. Re-uploading the fixed file is always safe, because rows that already
   went in are skipped.
4. **Don't parse or validate the CSV in the browser** beyond the size check below. The
   server is the source of truth, and its error list is written to be shown as-is.

---

## 2. Request

| Field    | Required | Value |
|----------|----------|-------|
| `file`   | yes      | The `.csv` file, UTF-8, max **20 MiB** (20 × 1024 × 1024 bytes) |
| `status` | no       | `draft` (default) or `published` |

`status` applies to every row in the file:

- **`draft`**: only `title` and `slug` are required. Rows are saved hidden from the public site.
- **`published`**: `title`, `slug`, `description` and `award_amount` are required, and rows
  go live straight away.

Do **not** set the `Content-Type` header yourself. Let the browser set the multipart
boundary. Send cookies with `credentials: "include"`.

```bash
curl -b cookies.txt \
  -F "file=@scholarships.csv" \
  -F "status=draft" \
  http://localhost:3000/api/v1/scholarships/bulk
```

---

## 3. Responses

There are **two body shapes**, so branch on the body, not only on the status code.

### 3.1 Success: `200 OK`

This is the standard envelope.

```json
{
  "success": true,
  "data": { "created": 12, "skipped_existing": 3, "errors": [] }
}
```

- `created`: rows inserted by this upload.
- `skipped_existing`: rows whose slug was already in the database, so they were left alone.
- `errors`: always `[]` on success.

### 3.2 Row or column problems: `400 Bad Request` (nothing was saved)

This body has **no** `success`/`data` wrapper. The counts and errors sit at the top level.

```json
{
  "created": 0,
  "skipped_existing": 0,
  "errors": [
    { "row": 0, "column": "header", "value": "sulg", "message": "unknown column \"sulg\"; valid columns: title, slug, ..." },
    { "row": 4, "column": "coverage_other_note", "message": "is required when coverage_other is filled in" },
    { "row": 9, "column": "majors", "value": "Astrology", "message": "unknown value \"Astrology\"; valid values: Art & Design, Biology, ..." }
  ]
}
```

- `row` counts data rows: `1` is the first row under the header, which is **line 2 in
  Excel or Google Sheets**. Show it as "Row 4 (spreadsheet line 5)" so admins land on the
  right line.
- `row: 0` means a problem with the whole file. `column` is then `"header"` (a bad,
  missing or duplicate column name) or `"file"` (empty, not valid CSV, or too many errors).
- `column` is the CSV header name. `value` is the offending cell, and it is left out when
  the cell was empty.
- The list is capped at about 200 entries. When it's cut, the last entry is
  `{ "row": 0, "column": "file", "message": "...and N more row error(s); fix and resubmit" }`.
- `message` is written for the admin. Show it as-is.

A `409 Conflict` with this same shape means another admin created one
of the slugs while the upload was running. Re-uploading the same file fixes it.

### 3.3 Request problems: standard error envelope

```json
{ "success": false, "error": "file is required (multipart field 'file')" }
```

| Code | When |
|------|------|
| `400` | `status` is not draft/published, the form is malformed, `file` is missing, or the file is 0 bytes |
| `401` | Not logged in, or the session has expired |
| `403` | Logged in, but not an admin |
| `413` | File is over 20 MiB |
| `415` | The file isn't text (for example, an `.xlsx` was uploaded instead of a `.csv`) |
| `500` | Server error. Show a generic message. |

---

## 4. TypeScript

```ts
export type BulkStatus = "draft" | "published";

export interface BulkRowError {
  row: number;      // 0 = header/file; 1 = first data row (spreadsheet line 2)
  column: string;
  value?: string;
  message: string;
}

export interface BulkResult {
  created: number;
  skipped_existing: number;
  errors: BulkRowError[];
}

export type BulkOutcome =
  | { kind: "ok"; result: BulkResult }
  | { kind: "rowErrors"; result: BulkResult; conflict: boolean }
  | { kind: "error"; status: number; message: string };

export const MAX_CSV_BYTES = 20 * 1024 * 1024;

export async function bulkUploadScholarships(
  file: File,
  status: BulkStatus,
): Promise<BulkOutcome> {
  const form = new FormData();
  form.append("file", file);
  form.append("status", status);

  const res = await fetch("/api/v1/scholarships/bulk", {
    method: "POST",
    body: form,
    credentials: "include",
  });

  let body: any = null;
  try {
    body = await res.json();
  } catch {
    /* non-JSON, e.g. a proxy error page */
  }

  if (res.ok && body?.success) {
    return { kind: "ok", result: body.data as BulkResult };
  }
  if (body && Array.isArray(body.errors)) {
    return { kind: "rowErrors", result: body as BulkResult, conflict: res.status === 409 };
  }
  return {
    kind: "error",
    status: res.status,
    message: body?.error ?? `Upload failed (${res.status})`,
  };
}
```

---

## 5. Screen

Add **Scholarships** as an option next to Universities and Colleges on the existing bulk
upload screen. It needs:

1. **Template download:** a link to `scholarships_template.csv` and the workbook (section 6).
2. **Status toggle:** Draft or Published, defaulting to Draft. Helper text: "Draft only needs
   the title and slug. Published also needs a description and an award amount, and makes
   the scholarships live."
3. **File input:** `accept=".csv,text/csv"`. Block files over `MAX_CSV_BYTES` before uploading.
4. **Upload button:** disable it while the request is running.
5. **Result:**
   - `ok`: "12 created, 3 already existed (skipped)."
   - `rowErrors`: "Nothing was saved. Fix these N problems and upload again." Show a table
     (*Row (sheet line)*, *Column*, *Value*, *Problem*), with the row-0 errors first.
     If `conflict` is true, add: "Someone added one of these scholarships while you were
     uploading. Upload the same file again."
   - `error`: show the message. On `401`, redirect to login.
6. Keep the line "Uploads don't update existing scholarships" visible near the button.

---

## 6. Template and column reference

The files are in this repo under `docs/bulk-upload/`. Copy them into the frontend's static
assets (for example `public/templates/`).

| File | What it is |
|------|------------|
| `scholarships_template.csv` | Header (79 columns) and one example row |
| `bulk_upload_templates.xlsx` | A Scholarships fill-in sheet with dropdowns, a Scholarships reference tab (column, required, format, allowed values, example), and an "Allowed values" tab |

The full column list and rules are also in `API.md` under `POST /api/v1/scholarships/bulk`.

---

## 7. What's different from the university/college upload

- The required header columns are `title` + `slug`, not `name` + `slug`.
- The 400 body is the same bare `{created, skipped_existing, errors}`. Scholarships can also
  return a `409` in that same shape (section 3.2).
- Dropdown cells accept the API value or its label (`tuition_only` or `Tuition only`).
- Lookup columns take display names: `education_levels` (School leaver, Undergraduate,
  Master's, Ph.D., Postdoc / Research, Short course / Exchange, Language course),
  `majors` and `demographics`. If you want to show the lists live, read them from
  `GET /api/v1/scholarships/lookups`.
- Universities and colleges are linked by **slug**: `host_university_slugs`,
  `provider_university_slug` and `provider_college_slug`. An unknown slug is a row error.
- Coverage is one column per cost (`coverage_tuition`, `coverage_living_allowance`, ...),
  written like `covered: €1,400/month`.
- FAQs, related guides, related scholarships and related programs are **not** in the CSV.
  They're added afterwards on the scholarship edit page.
