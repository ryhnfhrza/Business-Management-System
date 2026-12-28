package category

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

type stubCategoryRepo struct {
	countResult int64
	countErr    error
	listRows    []db.ListCategoriesByBusinessRow
	listErr     error
	getRow      db.GetCategoryByIDAndBusinessRow
	getErr      error
}

func (s *stubCategoryRepo) Create(context.Context, db.DBTX, db.CreateCategoryParams) error {
	return nil
}
func (s *stubCategoryRepo) ListByBusiness(context.Context, db.ListCategoriesByBusinessParams) ([]db.ListCategoriesByBusinessRow, error) {
	return s.listRows, s.listErr
}
func (s *stubCategoryRepo) CountByBusiness(context.Context, db.CountCategoriesByBusinessParams) (int64, error) {
	return s.countResult, s.countErr
}
func (s *stubCategoryRepo) GetByIDAndBusiness(context.Context, string, string) (db.GetCategoryByIDAndBusinessRow, error) {
	return s.getRow, s.getErr
}
func (s *stubCategoryRepo) Update(context.Context, db.DBTX, db.UpdateCategoryParams) error {
	return nil
}
func (s *stubCategoryRepo) Deactivate(context.Context, db.DBTX, db.DeactivateCategoryParams) error {
	return nil
}

func TestCategoryService_Unit(t *testing.T) {
	t.Run("Create validates empty and >100 char name", func(t *testing.T) {
		svc := NewService(nil, &stubCategoryRepo{}, nil)

		_, errEmpty := svc.Create(context.Background(), "biz-1", "u-1", CreateCategoryRequest{Name: "   "}, "127.0.0.1")
		require.Error(t, errEmpty)
		appErr, ok := apperrors.AsAppError(errEmpty)
		require.True(t, ok)
		assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

		_, errLong := svc.Create(context.Background(), "biz-1", "u-1", CreateCategoryRequest{Name: strings.Repeat("x", 101)}, "127.0.0.1")
		require.Error(t, errLong)
		appErrLong, ok := apperrors.AsAppError(errLong)
		require.True(t, ok)
		assert.Equal(t, "VALIDATION_ERROR", appErrLong.Code)
	})

	t.Run("List maps repository rows and handles empty/error states", func(t *testing.T) {
		now := time.Now().UTC()
		repo := &stubCategoryRepo{
			countResult: 1,
			listRows: []db.ListCategoriesByBusinessRow{
				{
					ID:           "cat-1",
					BusinessID:   "biz-1",
					Name:         "Kopi",
					Description:  sql.NullString{String: "Aneka kopi", Valid: true},
					Status:       "ACTIVE",
					ProductCount: 4,
					CreatedAt:    now,
					UpdatedAt:    now,
				},
			},
		}
		svc := NewService(nil, repo, nil)

		items, total, err := svc.List(context.Background(), "biz-1", ListCategoriesQuery{Page: 0, Limit: 500})
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, items, 1)
		assert.Equal(t, "Kopi", items[0].Name)
		assert.Equal(t, int64(4), items[0].ProductCount)

		repoErr := &stubCategoryRepo{countErr: errors.New("query failed")}
		svcErr := NewService(nil, repoErr, nil)
		_, _, err = svcErr.List(context.Background(), "biz-1", ListCategoriesQuery{})
		require.Error(t, err)
		appErr, ok := apperrors.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, "INTERNAL_SERVER_ERROR", appErr.Code)
	})

	t.Run("GetByID returns RESOURCE_NOT_FOUND when sql.ErrNoRows", func(t *testing.T) {
		svc := NewService(nil, &stubCategoryRepo{getErr: sql.ErrNoRows}, nil)
		_, err := svc.GetByID(context.Background(), "biz-1", "missing")
		require.Error(t, err)
		appErr, ok := apperrors.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, 404, appErr.HTTPStatus)
		assert.Equal(t, "RESOURCE_NOT_FOUND", appErr.Code)
	})

	t.Run("Update validates name, not found, and status", func(t *testing.T) {
		svcNotFound := NewService(nil, &stubCategoryRepo{getErr: sql.ErrNoRows}, nil)
		_, err := svcNotFound.Update(context.Background(), "biz-1", "u-1", "cat-1", UpdateCategoryRequest{Name: "Teh"}, "127.0.0.1")
		require.Error(t, err)
		appErr, _ := apperrors.AsAppError(err)
		assert.Equal(t, "RESOURCE_NOT_FOUND", appErr.Code)

		svcBadStatus := NewService(nil, &stubCategoryRepo{
			getRow: db.GetCategoryByIDAndBusinessRow{ID: "cat-1", BusinessID: "biz-1", Name: "Teh", Status: "ACTIVE"},
		}, nil)
		_, err = svcBadStatus.Update(context.Background(), "biz-1", "u-1", "cat-1", UpdateCategoryRequest{Name: "Teh", Status: "DELETED"}, "127.0.0.1")
		require.Error(t, err)
		appErrStatus, _ := apperrors.AsAppError(err)
		assert.Equal(t, "VALIDATION_ERROR", appErrStatus.Code)
	})

	t.Run("Deactivate returns RESOURCE_NOT_FOUND when missing", func(t *testing.T) {
		svc := NewService(nil, &stubCategoryRepo{getErr: sql.ErrNoRows}, nil)
		err := svc.Deactivate(context.Background(), "biz-1", "u-1", "cat-x", "127.0.0.1")
		require.Error(t, err)
		appErr, _ := apperrors.AsAppError(err)
		assert.Equal(t, "RESOURCE_NOT_FOUND", appErr.Code)
	})

	t.Run("normalizePagination clamps bounds", func(t *testing.T) {
		p, l := normalizePagination(-5, 0)
		assert.Equal(t, 1, p)
		assert.Equal(t, 20, l)

		p, l = normalizePagination(2, 500)
		assert.Equal(t, 2, p)
		assert.Equal(t, 100, l)
	})
}
