//go:build integration

package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSecurityPriority3_UpdateScheduleStatus_Authz_Transition_Concurrency(t *testing.T) {
	router, db, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "secp3_a")
	bizB, cookiesB := registerTestOwner(t, router, "secp3_b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	// Get Store A1 and create Store A2
	recStoresA := doJSONReq(t, router, http.MethodGet, "/api/v1/stores", nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recStoresA.Code)
	var storesResp struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recStoresA.Body.Bytes(), &storesResp))
	storeA1 := storesResp.Data[0].ID

	recBranch := doJSONReq(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name": "Cabang P3 A2", "code": "P3-A2",
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recBranch.Code)
	var branchResp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recBranch.Body.Bytes(), &branchResp))
	storeA2 := branchResp.Data.ID

	// Create Store Manager A1, Store Manager A2, and Cashier in Store A1
	mgrA1Cookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "STORE_MANAGER", storeA1, "p3_mgr1")
	mgrA2Cookies := createStaffMemberAndLogin(t, router, bizA, cookiesA, "STORE_MANAGER", storeA2, "p3_mgr2")

	// Create a cashier and get their user_id for schedule
	cashierEmail := fmt.Sprintf("p3_cashier_%d@example.com", time.Now().UnixNano())
	recCashier := doJSONReq(t, router, http.MethodPost, "/api/v1/businesses/"+bizA+"/members", map[string]any{
		"name": "Cashier P3", "email": cashierEmail, "temporary_password": "TempPassword123!", "store_id": storeA1,
	}, cookiesA, headersA)
	require.Equal(t, http.StatusCreated, recCashier.Code)
	var cashierResp struct {
		Data struct {
			UserID string `json:"user_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recCashier.Body.Bytes(), &cashierResp))
	cashierUserID := cashierResp.Data.UserID

	todayStr := time.Now().UTC().Format("2006-01-02")
	createSched := func(storeID string) string {
		rec := doJSONReq(t, router, http.MethodPost, "/api/v1/branch-schedules", map[string]any{
			"store_id":   storeID,
			"user_id":    cashierUserID,
			"shift_date": todayStr,
			"shift_name": "Pagi",
			"start_time": "08:00",
			"end_time":   "16:00",
		}, cookiesA, headersA)
		require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
		var sResp struct {
			Data struct {
				ID string `json:"id"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &sResp))
		return sResp.Data.ID
	}

	schedA1 := createSched(storeA1)
	schedA1Concurrent := createSched(storeA1)

	t.Run("CrossTenant_And_UnauthorizedStore_Rejected", func(t *testing.T) {
		// Business B owner cannot update Business A schedule
		recCross := doJSONReq(t, router, http.MethodPatch, "/api/v1/branch-schedules/"+schedA1+"/status", map[string]any{
			"status": "COMPLETED",
		}, cookiesB, headersB)
		assert.Equal(t, http.StatusNotFound, recCross.Code)

		// Store Manager A2 cannot update Store A1 schedule
		recUnauth := doJSONReq(t, router, http.MethodPatch, "/api/v1/branch-schedules/"+schedA1+"/status", map[string]any{
			"status": "COMPLETED",
		}, mgrA2Cookies, headersA)
		assert.Equal(t, http.StatusForbidden, recUnauth.Code, recUnauth.Body.String())
		assert.Contains(t, recUnauth.Body.String(), "STORE_ACCESS_DENIED")

		// Verify DB status still SCHEDULED
		var st string
		require.NoError(t, db.QueryRow(`SELECT status FROM cashier_schedules WHERE id = ?`, schedA1).Scan(&st))
		assert.Equal(t, "SCHEDULED", st)
	})

	t.Run("AuthorizedStore_UpdatesStatus_RecordsAudit_And_BlocksInvalidTransition", func(t *testing.T) {
		recOK := doJSONReq(t, router, http.MethodPatch, "/api/v1/branch-schedules/"+schedA1+"/status", map[string]any{
			"status": "COMPLETED",
		}, mgrA1Cookies, headersA)
		require.Equal(t, http.StatusOK, recOK.Code, recOK.Body.String())

		var st string
		require.NoError(t, db.QueryRow(`SELECT status FROM cashier_schedules WHERE id = ?`, schedA1).Scan(&st))
		assert.Equal(t, "COMPLETED", st)

		var auditCount int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE business_id = ? AND action = 'SCHEDULE_STATUS_UPDATED' AND entity_id = ?`, bizA, schedA1).Scan(&auditCount))
		assert.Equal(t, 1, auditCount)

		// Invalid transition from COMPLETED -> ABSENT
		recInvalid := doJSONReq(t, router, http.MethodPatch, "/api/v1/branch-schedules/"+schedA1+"/status", map[string]any{
			"status": "ABSENT",
		}, mgrA1Cookies, headersA)
		assert.Equal(t, http.StatusUnprocessableEntity, recInvalid.Code, recInvalid.Body.String())
		assert.Contains(t, recInvalid.Body.String(), "INVALID_STATUS_TRANSITION")
	})

	t.Run("Concurrent_UpdateScheduleStatus_OnlyOneSucceeds", func(t *testing.T) {
		var wg sync.WaitGroup
		codes := make([]int, 2)
		statuses := []string{"COMPLETED", "ABSENT"}
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				rec := doJSONReq(t, router, http.MethodPatch, "/api/v1/branch-schedules/"+schedA1Concurrent+"/status", map[string]any{
					"status": statuses[idx],
				}, mgrA1Cookies, headersA)
				codes[idx] = rec.Code
			}(i)
		}
		wg.Wait()

		okCount, err422Count := 0, 0
		for _, c := range codes {
			switch c {
			case http.StatusOK:
				okCount++
			case http.StatusUnprocessableEntity:
				err422Count++
			}
		}
		assert.Equal(t, 1, okCount, "expected 1 HTTP 200, got %v", codes)
		assert.Equal(t, 1, err422Count, "expected 1 HTTP 422, got %v", codes)

		var auditCount int
		require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM audit_logs WHERE business_id = ? AND action = 'SCHEDULE_STATUS_UPDATED' AND entity_id = ?`, bizA, schedA1Concurrent).Scan(&auditCount))
		assert.Equal(t, 1, auditCount)
	})
}

func TestSecurityFinal_ServeReceiptHeaders(t *testing.T) {
	router, _, cleanup := setupPhase2TestServer(t)
	defer cleanup()

	bizA, cookiesA := registerTestOwner(t, router, "rcpt_a")
	bizB, cookiesB := registerTestOwner(t, router, "rcpt_b")
	headersA := map[string]string{"X-Business-ID": bizA}
	headersB := map[string]string{"X-Business-ID": bizB}

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("file", "nota.png")
	require.NoError(t, err)
	_, err = part.Write([]byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde"))
	require.NoError(t, err)
	require.NoError(t, mw.Close())

	reqUp, err := http.NewRequest(http.MethodPost, "/api/v1/uploads/receipts", &body)
	require.NoError(t, err)
	reqUp.Header.Set("Content-Type", mw.FormDataContentType())
	reqUp.Header.Set("X-Business-ID", bizA)
	for _, c := range cookiesA {
		reqUp.AddCookie(c)
		if c.Name == "csrf_token" {
			reqUp.Header.Set("X-CSRF-Token", c.Value)
		}
	}
	recUp := httptest.NewRecorder()
	router.ServeHTTP(recUp, reqUp)
	require.Equal(t, http.StatusCreated, recUp.Code, recUp.Body.String())

	var upResp struct {
		Data struct {
			URL string `json:"url"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(recUp.Body.Bytes(), &upResp))
	require.NotEmpty(t, upResp.Data.URL)
	defer func() { _ = os.RemoveAll("uploads/receipts/" + bizA) }()

	// Authorized download sets attachment & nosniff
	recGet := doJSONReq(t, router, http.MethodGet, upResp.Data.URL, nil, cookiesA, headersA)
	require.Equal(t, http.StatusOK, recGet.Code)
	assert.Equal(t, "nosniff", recGet.Header().Get("X-Content-Type-Options"))
	assert.Contains(t, recGet.Header().Get("Content-Disposition"), "attachment; filename=")

	// Cross-tenant download denied (404)
	recCross := doJSONReq(t, router, http.MethodGet, upResp.Data.URL, nil, cookiesB, headersB)
	assert.Equal(t, http.StatusNotFound, recCross.Code)
}
