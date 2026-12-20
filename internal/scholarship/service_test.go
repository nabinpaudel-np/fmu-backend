package scholarship

import (
	"context"
	"errors"
	"testing"

	"fmu-backend/internal/db/sqlc"
	"fmu-backend/internal/errs"
)

// fakeRepo implements the calls Create/Update/Publish make; the embedded
// interface panics on anything else.
type fakeRepo struct {
	ScholarshipRepository
	row     sqlc.Scholarship
	created *sqlc.CreateScholarshipParams
	patched *UpdateScholarshipRequest
}

func (f *fakeRepo) Create(_ context.Context, p sqlc.CreateScholarshipParams, _ lookupIDs) (sqlc.Scholarship, error) {
	f.created = &p
	return sqlc.Scholarship{Title: p.Title, Slug: p.Slug}, nil
}
func (f *fakeRepo) GetByID(context.Context, string) (sqlc.Scholarship, error) { return f.row, nil }
func (f *fakeRepo) Patch(_ context.Context, _ string, req *UpdateScholarshipRequest) (sqlc.Scholarship, error) {
	f.patched = req
	return f.row, nil
}
func (f *fakeRepo) Publish(context.Context, string) (sqlc.Scholarship, error) { return f.row, nil }

func TestCreate_SavesWithOnlyTitleAndSlug(t *testing.T) {
	repo := &fakeRepo{}
	svc := NewScholarshipService(repo)
	req := &CreateScholarshipRequest{
		Title: "T", Slug: "t", Status: "draft",
		Coverage:             []CoverageItem{{Item: CoverageOther, Status: CoverageCovered}}, // no note
		FundingType:          FundingFull,
		NationalityScope:     NationalityAll,
		NationalityCountries: []string{"NP"},
		DeadlineTimezone:     "Mars/Base",
	}
	res, err := svc.Create(context.Background(), req)
	if err != nil {
		t.Fatalf("draft create failed: %v", err)
	}
	if len(repo.created.NationalityCountries) != 0 || derefString(repo.created.FundingType) != FundingPartial {
		t.Errorf("fixes not applied: countries %v funding %v", repo.created.NationalityCountries, repo.created.FundingType)
	}
	// two fixes + "other" note + time zone
	if len(res.Warnings) != 4 {
		t.Errorf("warnings = %+v", res.Warnings)
	}

	if _, err := svc.Create(context.Background(), &CreateScholarshipRequest{Status: "draft"}); err == nil {
		t.Error("title and slug are still required")
	}
}

func TestCreate_PublishingChecksEverything(t *testing.T) {
	svc := NewScholarshipService(&fakeRepo{})
	_, err := svc.Create(context.Background(), &CreateScholarshipRequest{
		Title: "T", Slug: "t", DeadlineTimezone: "Mars/Base",
	})
	var fe FieldErrors
	if !errors.As(err, &fe) || len(fe) != 3 {
		t.Fatalf("want description, award_amount and time zone errors, got %v", err)
	}
}

func TestUpdate_CrossFieldRulesDoNotBlock(t *testing.T) {
	repo := &fakeRepo{row: sqlc.Scholarship{Title: "T", Slug: "t", Coverage: []byte("[]")}}
	svc := NewScholarshipService(repo)
	scope, all := NationalityOnly, NationalityAll
	res, err := svc.Update(context.Background(), "id", &UpdateScholarshipRequest{NationalityScope: &scope})
	if err != nil {
		t.Fatalf("update blocked: %v", err)
	}
	if len(res.Warnings) != 1 || res.Warnings[0].Field != "nationality_countries" {
		t.Errorf("warnings = %+v", res.Warnings)
	}

	countries := []string{"NP"}
	if _, err := svc.Update(context.Background(), "id", &UpdateScholarshipRequest{NationalityScope: &all, NationalityCountries: &countries}); err != nil {
		t.Fatal(err)
	}
	if repo.patched.NationalityCountries == nil || len(*repo.patched.NationalityCountries) != 0 {
		t.Errorf("countries should be cleared for scope all: %v", repo.patched.NationalityCountries)
	}

	empty := ""
	_, err = svc.Update(context.Background(), "id", &UpdateScholarshipRequest{Title: &empty})
	var pe *errs.PublishValidationError
	if !errors.As(err, &pe) {
		t.Errorf("clearing the title must fail, got %v", err)
	}
}

func TestPublish_RunsCrossFieldRules(t *testing.T) {
	scope := NationalityOnly
	repo := &fakeRepo{row: sqlc.Scholarship{Title: "T", Slug: "t", Description: "d", AwardAmount: "$1", NationalityScope: &scope}}
	_, err := NewScholarshipService(repo).Publish(context.Background(), "id")
	var fe FieldErrors
	if !errors.As(err, &fe) || fe[0].Field != "nationality_countries" {
		t.Errorf("publish should be blocked by the page rules, got %v", err)
	}
}
