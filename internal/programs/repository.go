package programs

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
)

type Filter struct {
	// DegreeID filters to programs under one degree. Empty = no filter.
	DegreeID       string
	FieldOfStudyID string
	CatalogType    string
	// Status "" = every status (admin); public callers pass "published".
	Status string
}

func (f Filter) Empty() bool { return f.DegreeID == "" }

type ProgramRepository interface {
	Create(ctx context.Context, params sqlc.CreateProgramParams, related *[]string) (sqlc.Program, error)
	GetByID(ctx context.Context, id string) (sqlc.Program, error)
	// GetBySlug also resolves old slugs; redirected reports that it did.
	GetBySlug(ctx context.Context, slug string) (row sqlc.Program, redirected bool, err error)
	Update(ctx context.Context, params sqlc.UpdateProgramParams, related *[]string) (sqlc.Program, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, q pagination.Query, f Filter) ([]sqlc.Program, int64, error)
	// ListAll returns every program sorted by title — used by the /lookups
	// bundle. Unbounded by design; the admin-curated programs table is small.
	ListAll(ctx context.Context) ([]sqlc.Program, error)
	Related(ctx context.Context, id string) ([]sqlc.Program, error)
	DegreeLevelName(ctx context.Context, id string) (string, error)
	FieldOfStudy(ctx context.Context, id string) (*FieldOfStudyRef, error)
	InstitutionCount(ctx context.Context, programID string) (int64, error)
}

type programRepository struct {
	queries *sqlc.Queries
	pool    *pgxpool.Pool
}

func NewProgramRepository(queries *sqlc.Queries, pool *pgxpool.Pool) ProgramRepository {
	return &programRepository{queries: queries, pool: pool}
}

func mapWriteErr(err error, degreeID string) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23503":
			if pgErr.ConstraintName == "programs_field_of_study_id_fkey" {
				return &errs.InvalidReferencesError{References: map[string][]string{"field_of_study_id": {"unknown field of study"}}}
			}
			return fmt.Errorf("%w (degree_id=%s)", errs.ErrProgramDegreeNotFound, degreeID)
		case "23505":
			return errs.ErrProgramSlugTaken
		case "22P02":
			return errs.ErrNotFound
		}
	}
	return err
}

func (r *programRepository) checkRelated(ctx context.Context, q *sqlc.Queries, related *[]string) error {
	if related == nil || len(*related) == 0 {
		return nil
	}
	n, err := q.CountExistingProgramIDs(ctx, *related)
	if err != nil {
		return err
	}
	if int(n) != len(uniq(*related)) {
		return &errs.InvalidReferencesError{References: map[string][]string{"related_program_ids": *related}}
	}
	return nil
}

func uniq(in []string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	for _, v := range in {
		if _, ok := seen[v]; !ok {
			seen[v] = struct{}{}
			out = append(out, v)
		}
	}
	return out
}

func (r *programRepository) replaceRelated(ctx context.Context, q *sqlc.Queries, id string, related *[]string) error {
	if related == nil {
		return nil
	}
	if err := q.DeleteRelatedPrograms(ctx, id); err != nil {
		return err
	}
	ids := []string{}
	for _, v := range uniq(*related) {
		if v != id {
			ids = append(ids, v)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	return q.InsertRelatedPrograms(ctx, sqlc.InsertRelatedProgramsParams{ProgramID: id, RelatedIds: ids})
}

func (r *programRepository) Create(ctx context.Context, params sqlc.CreateProgramParams, related *[]string) (sqlc.Program, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return sqlc.Program{}, err
	}
	defer tx.Rollback(ctx)
	q := r.queries.WithTx(tx)

	if err := r.checkRelated(ctx, q, related); err != nil {
		return sqlc.Program{}, err
	}
	row, err := q.CreateProgram(ctx, params)
	if err != nil {
		return sqlc.Program{}, mapWriteErr(err, params.DegreeID)
	}
	// A new program may take a slug that used to redirect elsewhere.
	if err := q.DeleteProgramSlugRedirect(ctx, row.Slug); err != nil {
		return sqlc.Program{}, err
	}
	if err := r.replaceRelated(ctx, q, row.ID, related); err != nil {
		return sqlc.Program{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlc.Program{}, err
	}
	return row, nil
}

func (r *programRepository) GetByID(ctx context.Context, id string) (sqlc.Program, error) {
	row, err := r.queries.GetProgramByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.Program{}, errs.ErrNotFound
		}
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return sqlc.Program{}, errs.ErrNotFound
		}
		return sqlc.Program{}, err
	}
	return row, nil
}

func (r *programRepository) GetBySlug(ctx context.Context, slug string) (sqlc.Program, bool, error) {
	row, err := r.queries.GetProgramBySlug(ctx, slug)
	if err == nil {
		return row, false, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return sqlc.Program{}, false, err
	}
	id, err := r.queries.GetProgramIDByOldSlug(ctx, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.Program{}, false, errs.ErrNotFound
		}
		return sqlc.Program{}, false, err
	}
	row, err = r.GetByID(ctx, id)
	return row, err == nil, err
}

func (r *programRepository) Update(ctx context.Context, params sqlc.UpdateProgramParams, related *[]string) (sqlc.Program, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return sqlc.Program{}, err
	}
	defer tx.Rollback(ctx)
	q := r.queries.WithTx(tx)

	old, err := q.GetProgramByID(ctx, params.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.Program{}, errs.ErrNotFound
		}
		return sqlc.Program{}, mapWriteErr(err, params.DegreeID)
	}
	if err := r.checkRelated(ctx, q, related); err != nil {
		return sqlc.Program{}, err
	}
	row, err := q.UpdateProgram(ctx, params)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sqlc.Program{}, errs.ErrNotFound
		}
		return sqlc.Program{}, mapWriteErr(err, params.DegreeID)
	}
	if row.Slug != old.Slug {
		// The old URL keeps working: the page 301s to the new slug.
		if err := q.DeleteProgramSlugRedirect(ctx, row.Slug); err != nil {
			return sqlc.Program{}, err
		}
		if err := q.InsertProgramSlugRedirect(ctx, sqlc.InsertProgramSlugRedirectParams{OldSlug: old.Slug, ProgramID: row.ID}); err != nil {
			return sqlc.Program{}, err
		}
	}
	if err := r.replaceRelated(ctx, q, row.ID, related); err != nil {
		return sqlc.Program{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return sqlc.Program{}, err
	}
	return row, nil
}

func (r *programRepository) Delete(ctx context.Context, id string) error {
	rows, err := r.queries.DeleteProgram(ctx, id)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
			return errs.ErrNotFound
		}
		return err
	}
	if rows == 0 {
		return errs.ErrNotFound
	}
	return nil
}

func optUUID(s string) pgtype.UUID {
	var u pgtype.UUID
	if s != "" {
		_ = u.Scan(s)
	}
	return u
}

func optText(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (r *programRepository) List(ctx context.Context, q pagination.Query, f Filter) ([]sqlc.Program, int64, error) {
	total, err := r.queries.CountPrograms(ctx, sqlc.CountProgramsParams{
		DegreeID:       optUUID(f.DegreeID),
		Status:         optText(f.Status),
		FieldOfStudyID: optUUID(f.FieldOfStudyID),
		CatalogType:    optText(f.CatalogType),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count programs: %w", err)
	}
	rows, err := r.queries.ListPrograms(ctx, sqlc.ListProgramsParams{
		DegreeID:       optUUID(f.DegreeID),
		Status:         optText(f.Status),
		FieldOfStudyID: optUUID(f.FieldOfStudyID),
		CatalogType:    optText(f.CatalogType),
		Limit:          int32(q.Limit()),
		Offset:         int32(q.Offset()),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list programs: %w", err)
	}
	return rows, total, nil
}

func (r *programRepository) ListAll(ctx context.Context) ([]sqlc.Program, error) {
	rows, err := r.queries.ListAllPrograms(ctx)
	if err != nil {
		return nil, fmt.Errorf("list all programs: %w", err)
	}
	return rows, nil
}

func (r *programRepository) Related(ctx context.Context, id string) ([]sqlc.Program, error) {
	return r.queries.ListRelatedPrograms(ctx, id)
}

func (r *programRepository) DegreeLevelName(ctx context.Context, id string) (string, error) {
	var name string
	err := r.pool.QueryRow(ctx, `SELECT name FROM degree_levels WHERE id = $1`, id).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil
	}
	return name, err
}

func (r *programRepository) FieldOfStudy(ctx context.Context, id string) (*FieldOfStudyRef, error) {
	var f FieldOfStudyRef
	var code, broad *string
	err := r.pool.QueryRow(ctx, `
		SELECT m.id, m.name, m.broad_field_code, b.name
		FROM majors m LEFT JOIN field_of_study_broad b ON b.code = m.broad_field_code
		WHERE m.id = $1`, id).Scan(&f.ID, &f.Name, &code, &broad)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	f.BroadCode, f.BroadName = str(code), str(broad)
	return &f, nil
}

// InstitutionCount counts published institution programs linked to the
// catalog program directly or through their parent program (affiliated
// colleges).
func (r *programRepository) InstitutionCount(ctx context.Context, programID string) (int64, error) {
	var n int64
	err := r.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM institution_programs ip
		LEFT JOIN institution_programs pp ON pp.id = ip.parent_program_id
		WHERE ip.status = 'published'
		  AND COALESCE(ip.catalog_program_id, pp.catalog_program_id) = $1`, programID).Scan(&n)
	return n, err
}
