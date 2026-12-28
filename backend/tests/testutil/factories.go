package testutil

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

var uniqueSeq atomic.Int64

// UniqueSuffix returns a collision-free suffix for synthetic test fixtures.
func UniqueSuffix(prefix string) string {
	n := uniqueSeq.Add(1)
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), n)
}

// DoJSONRequest executes an HTTP JSON request against a router with automatic CSRF header injection.
func DoJSONRequest(
	t *testing.T,
	router http.Handler,
	method, path string,
	body any,
	cookies []*http.Cookie,
	headers map[string]string,
) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		require.NoError(t, json.NewEncoder(&buf).Encode(body))
	}

	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	for _, c := range cookies {
		req.AddCookie(c)
		if c.Name == "csrf_token" && (method == http.MethodPost || method == http.MethodPatch || method == http.MethodPut || method == http.MethodDelete) {
			if _, exists := headers["X-CSRF-Token"]; !exists {
				req.Header.Set("X-CSRF-Token", c.Value)
			}
		}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// OwnerFixture holds synthetic owner + business + store context created via API.
type OwnerFixture struct {
	UserID     string
	BusinessID string
	StoreID    string
	Email      string
	Cookies    []*http.Cookie
}

// RegisterOwner registers a synthetic owner + business + main store and returns its context.
func RegisterOwner(t *testing.T, router http.Handler, prefix string) OwnerFixture {
	t.Helper()
	suffix := UniqueSuffix(prefix)
	email := suffix + "@example.com"

	rec := DoJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", map[string]any{
		"name":                  "Owner " + suffix,
		"email":                 email,
		"password":              "Password123!",
		"password_confirmation": "Password123!",
		"business_name":         "Biz " + suffix,
		"business_category":     "Retail",
	}, nil, nil)
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			User struct {
				ID string `json:"id"`
			} `json:"user"`
			ActiveBusinessID string `json:"active_business_id"`
			ActiveStoreID    string `json:"active_store_id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	cookies := rec.Result().Cookies()
	storeID := resp.Data.ActiveStoreID
	if storeID == "" {
		stRec := DoJSONRequest(t, router, http.MethodGet, "/api/v1/stores", nil, cookies, map[string]string{
			"X-Business-ID": resp.Data.ActiveBusinessID,
		})
		require.Equal(t, http.StatusOK, stRec.Code, stRec.Body.String())
		var stResp struct {
			Data []struct {
				ID        string `json:"id"`
				IsPrimary bool   `json:"is_primary"`
			} `json:"data"`
		}
		require.NoError(t, json.Unmarshal(stRec.Body.Bytes(), &stResp))
		for _, st := range stResp.Data {
			if st.IsPrimary {
				storeID = st.ID
				break
			}
		}
		if storeID == "" && len(stResp.Data) > 0 {
			storeID = stResp.Data[0].ID
		}
	}
	return OwnerFixture{
		UserID:     resp.Data.User.ID,
		BusinessID: resp.Data.ActiveBusinessID,
		StoreID:    storeID,
		Email:      email,
		Cookies:    cookies,
	}
}

// CreateStore creates a branch store for a business and returns its ID.
func CreateStore(t *testing.T, router http.Handler, owner OwnerFixture, name, code string) string {
	t.Helper()
	rec := DoJSONRequest(t, router, http.MethodPost, "/api/v1/stores", map[string]any{
		"name":    name,
		"code":    code,
		"address": "Jl. Testing No. 1",
		"phone":   "081200000001",
	}, owner.Cookies, map[string]string{"X-Business-ID": owner.BusinessID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ID
}

// CreateProduct creates a product in the given business and returns its ID.
func CreateProduct(t *testing.T, router http.Handler, owner OwnerFixture, name, sku string, purchasePrice, sellingPrice int64) string {
	t.Helper()
	rec := DoJSONRequest(t, router, http.MethodPost, "/api/v1/products", map[string]any{
		"name":           name,
		"sku":            sku,
		"purchase_price": purchasePrice,
		"selling_price":  sellingPrice,
		"unit":           "pcs",
		"minimum_stock":  "5",
		"status":         "ACTIVE",
	}, owner.Cookies, map[string]string{"X-Business-ID": owner.BusinessID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ID
}

// CreateCustomer creates a synthetic customer in the given business and returns its ID.
func CreateCustomer(t *testing.T, router http.Handler, owner OwnerFixture, name, phone string) string {
	t.Helper()
	rec := DoJSONRequest(t, router, http.MethodPost, "/api/v1/customers", map[string]any{
		"name":  name,
		"phone": phone,
	}, owner.Cookies, map[string]string{"X-Business-ID": owner.BusinessID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ID
}

// CreateSupplier creates a synthetic supplier in the given business and returns its ID.
func CreateSupplier(t *testing.T, router http.Handler, owner OwnerFixture, name, phone string) string {
	t.Helper()
	rec := DoJSONRequest(t, router, http.MethodPost, "/api/v1/suppliers", map[string]any{
		"name":  name,
		"phone": phone,
	}, owner.Cookies, map[string]string{"X-Business-ID": owner.BusinessID})
	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())

	var resp struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &resp))
	return resp.Data.ID
}
