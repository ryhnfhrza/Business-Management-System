package audit

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

type stubExecResult struct{}

func (stubExecResult) LastInsertId() (int64, error) { return 0, nil }
func (stubExecResult) RowsAffected() (int64, error) { return 1, nil }

type mockAuditDBTX struct {
	lastArgs []interface{}
	execErr  error
}

func (m *mockAuditDBTX) ExecContext(_ context.Context, _ string, args ...interface{}) (sql.Result, error) {
	m.lastArgs = args
	if m.execErr != nil {
		return nil, m.execErr
	}
	return stubExecResult{}, nil
}
func (m *mockAuditDBTX) PrepareContext(context.Context, string) (*sql.Stmt, error) { return nil, nil }
func (m *mockAuditDBTX) QueryContext(context.Context, string, ...interface{}) (*sql.Rows, error) {
	return nil, nil
}
func (m *mockAuditDBTX) QueryRowContext(context.Context, string, ...interface{}) *sql.Row { return nil }

func TestService_Record(t *testing.T) {
	svc := NewService(nil)

	t.Run("serializes old/new values and optional fields", func(t *testing.T) {
		mockDB := &mockAuditDBTX{}
		err := svc.Record(context.Background(), mockDB, Entry{
			BusinessID: "biz-1",
			UserID:     "usr-1",
			Action:     "PRODUCT_UPDATED",
			EntityType: "product",
			EntityID:   "prod-1",
			OldValue:   map[string]any{"price": 10000},
			NewValue:   map[string]any{"price": 12000},
			IPAddress:  "127.0.0.1",
		})
		require.NoError(t, err)
		require.Len(t, mockDB.lastArgs, 10)
		assert.Equal(t, "biz-1", mockDB.lastArgs[1])
		assert.Equal(t, "usr-1", mockDB.lastArgs[2])
		assert.Equal(t, "PRODUCT_UPDATED", mockDB.lastArgs[3])
		assert.Equal(t, "product", mockDB.lastArgs[4])
		assert.Equal(t, sql.NullString{String: "prod-1", Valid: true}, mockDB.lastArgs[5])
		assert.JSONEq(t, `{"price":10000}`, string(mockDB.lastArgs[6].(json.RawMessage)))
		assert.JSONEq(t, `{"price":12000}`, string(mockDB.lastArgs[7].(json.RawMessage)))
		assert.Equal(t, sql.NullString{String: "127.0.0.1", Valid: true}, mockDB.lastArgs[8])
	})

	t.Run("propagates DB error on failure", func(t *testing.T) {
		mockDB := &mockAuditDBTX{execErr: errors.New("insert failed")}
		err := svc.Record(context.Background(), mockDB, Entry{BusinessID: "b1", UserID: "u1", Action: "TEST", EntityType: "test"})
		require.Error(t, err)
	})

	_ = db.CreateAuditLogParams{}
}

type stubAuditService struct {
	gotBusinessID string
	gotAction     string
	gotEntityType string
	gotPage       int
	gotPerPage    int
	items         []AuditLogItem
	meta          response.PaginationMeta
	err           error
}

func (s *stubAuditService) Record(context.Context, db.DBTX, Entry) error { return nil }
func (s *stubAuditService) List(_ context.Context, businessID, action, entityType string, page, perPage int) ([]AuditLogItem, response.PaginationMeta, error) {
	s.gotBusinessID = businessID
	s.gotAction = action
	s.gotEntityType = entityType
	s.gotPage = page
	s.gotPerPage = perPage
	return s.items, s.meta, s.err
}

func TestHandler_List(t *testing.T) {
	t.Run("clamps pagination and returns paginated items", func(t *testing.T) {
		stub := &stubAuditService{
			items: []AuditLogItem{
				{ID: "a1", BusinessID: "biz-1", Action: "SALE_CREATED", CreatedAt: time.Now().UTC()},
			},
			meta: response.PaginationMeta{Page: 1, Limit: 20, Total: 1},
		}
		h := NewHandler(stub)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs?page=-2&per_page=999&action=SALE_CREATED&entity_type=sale", nil)
		ctx := authorization.WithTenantContext(req.Context(), authorization.TenantContext{BusinessID: "biz-1"})
		rec := httptest.NewRecorder()

		h.List(rec, req.WithContext(ctx))
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "biz-1", stub.gotBusinessID)
		assert.Equal(t, "SALE_CREATED", stub.gotAction)
		assert.Equal(t, "sale", stub.gotEntityType)
		assert.Equal(t, 1, stub.gotPage)
		assert.Equal(t, 20, stub.gotPerPage)
	})

	t.Run("maps service error to structured JSON error", func(t *testing.T) {
		stub := &stubAuditService{err: apperrors.InternalError(errors.New("db down"))}
		h := NewHandler(stub)

		req := httptest.NewRequest(http.MethodGet, "/api/v1/audit-logs", nil)
		ctx := authorization.WithTenantContext(req.Context(), authorization.TenantContext{BusinessID: "biz-1"})
		rec := httptest.NewRecorder()

		h.List(rec, req.WithContext(ctx))
		assert.Equal(t, http.StatusInternalServerError, rec.Code)

		var errBody response.ErrorBody
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &errBody))
		assert.Equal(t, "INTERNAL_SERVER_ERROR", errBody.Error.Code)
		assert.NotContains(t, errBody.Message, "db down")
	})
}
