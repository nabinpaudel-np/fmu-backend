package programs

import (
	"context"
	"log"

	"github.com/google/uuid"

	"fmu-backend/internal/auth"
	"fmu-backend/internal/errs"
	"fmu-backend/internal/pagination"
)

type ProgramService interface {
	Create(ctx context.Context, req *CreateProgramRequest) (*ProgramResponse, error)
	GetByID(ctx context.Context, id string) (*ProgramResponse, error)
	// Get finds a program by id or slug (old slugs included) and returns the
	// catalog page payload. Drafts are visible to admins only.
	Get(ctx context.Context, idOrSlug string) (*ProgramDetailResponse, error)
	Update(ctx context.Context, id string, req *UpdateProgramRequest) (*ProgramResponse, error)
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, q pagination.Query, f Filter) ([]ProgramResponse, int64, error)
	// ListAll is the unbounded list used by the /lookups bundle. Sorted by
	// title so the dropdown is stable.
	ListAll(ctx context.Context) ([]ProgramLookupItem, error)
	ListAllFull(ctx context.Context) ([]ProgramResponse, error)
}

type programService struct {
	repo ProgramRepository
}

func NewProgramService(repo ProgramRepository) ProgramService {
	return &programService{repo: repo}
}

func (s *programService) Create(ctx context.Context, req *CreateProgramRequest) (*ProgramResponse, error) {
	normalize(&req.Title, &req.Description, req.CareerOptions, &req.ProgramExtras)
	row, err := s.repo.Create(ctx, toCreateParams(req), req.RelatedProgramIDs)
	if err != nil {
		log.Default().Printf("failed to create program: %v", err)
		return nil, err
	}
	return toResponse(row), nil
}

func (s *programService) GetByID(ctx context.Context, id string) (*ProgramResponse, error) {
	row, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toResponse(row), nil
}

func (s *programService) Get(ctx context.Context, idOrSlug string) (*ProgramDetailResponse, error) {
	var (
		res        *ProgramDetailResponse
		redirected bool
	)
	if _, perr := uuid.Parse(idOrSlug); perr == nil {
		row, err := s.repo.GetByID(ctx, idOrSlug)
		if err != nil {
			return nil, err
		}
		res = &ProgramDetailResponse{ProgramResponse: *toResponse(row)}
	} else {
		row, red, err := s.repo.GetBySlug(ctx, idOrSlug)
		if err != nil {
			return nil, err
		}
		redirected = red
		res = &ProgramDetailResponse{ProgramResponse: *toResponse(row)}
	}
	if res.Status != "published" && !auth.IsAdmin(ctx) {
		return nil, errs.ErrNotFound
	}
	if redirected {
		res.RedirectFrom = idOrSlug
	}
	if !auth.IsAdmin(ctx) {
		res.Faqs = publishedFAQs(res.Faqs)
	}

	var err error
	if res.DegreeLevelName, err = s.repo.DegreeLevelName(ctx, res.DegreeID); err != nil {
		return nil, err
	}
	if res.FieldOfStudyID != nil {
		if res.FieldOfStudy, err = s.repo.FieldOfStudy(ctx, *res.FieldOfStudyID); err != nil {
			return nil, err
		}
	}
	related, err := s.repo.Related(ctx, res.ID)
	if err != nil {
		return nil, err
	}
	res.RelatedPrograms = []RelatedProgram{}
	for _, p := range related {
		if p.Status == "published" || auth.IsAdmin(ctx) {
			res.RelatedPrograms = append(res.RelatedPrograms, toRelated(p))
		}
	}
	if res.InstitutionCount, err = s.repo.InstitutionCount(ctx, res.ID); err != nil {
		return nil, err
	}
	return res, nil
}

func (s *programService) Update(ctx context.Context, id string, req *UpdateProgramRequest) (*ProgramResponse, error) {
	normalize(&req.Title, &req.Description, req.CareerOptions, &req.ProgramExtras)
	row, err := s.repo.Update(ctx, toUpdateParams(id, req), req.RelatedProgramIDs)
	if err != nil {
		log.Default().Printf("failed to update program %s: %v", id, err)
		return nil, err
	}
	return toResponse(row), nil
}

func (s *programService) Delete(ctx context.Context, id string) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		log.Default().Printf("failed to delete program %s: %v", id, err)
		return err
	}
	return nil
}

func (s *programService) List(ctx context.Context, q pagination.Query, f Filter) ([]ProgramResponse, int64, error) {
	rows, total, err := s.repo.List(ctx, q, f)
	if err != nil {
		log.Default().Printf("failed to list programs: %v", err)
		return nil, 0, err
	}
	items := make([]ProgramResponse, len(rows))
	for i, row := range rows {
		items[i] = *toResponse(row)
	}
	return items, total, nil
}

func (s *programService) ListAll(ctx context.Context) ([]ProgramLookupItem, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		log.Default().Printf("failed to list programs for lookups: %v", err)
		return nil, err
	}
	items := make([]ProgramLookupItem, len(rows))
	for i, row := range rows {
		items[i] = toLookupItem(row)
	}
	return items, nil
}

func (s *programService) ListAllFull(ctx context.Context) ([]ProgramResponse, error) {
	rows, err := s.repo.ListAll(ctx)
	if err != nil {
		log.Default().Printf("failed to list all programs: %v", err)
		return nil, err
	}
	items := make([]ProgramResponse, len(rows))
	for i, row := range rows {
		items[i] = *toResponse(row)
	}
	return items, nil
}
