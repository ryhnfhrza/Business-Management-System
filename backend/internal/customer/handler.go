package customer

import (
	"encoding/json"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"business-management-saas/backend/internal/authorization"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for customer management.
type Handler struct {
	service Service
}

// NewHandler creates a new customer Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Create(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Customer created successfully", res)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	page, limit := parsePageLimit(r)

	var isActivePtr *bool
	if v := strings.TrimSpace(q.Get("is_active")); v != "" {
		b := strings.EqualFold(v, "true") || v == "1"
		isActivePtr = &b
	} else if st := strings.ToUpper(strings.TrimSpace(q.Get("status"))); st == "ACTIVE" || st == "INACTIVE" {
		b := st == "ACTIVE"
		isActivePtr = &b
	}

	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListQuery{
		Search:    q.Get("search"),
		IsActive:  isActivePtr,
		StartDate: q.Get("start_date"),
		EndDate:   q.Get("end_date"),
		SortBy:    q.Get("sort_by"),
		Page:      page,
		Limit:     limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

func (h *Handler) ListForPOS(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	items, err := h.service.ListForPOS(r.Context(), tc.BusinessID, r.URL.Query().Get("search"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "POS customers retrieved", items)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetByID(r.Context(), tc.BusinessID, chi.URLParam(r, "customer_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Customer retrieved", res)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req UpdateCustomerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Update(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "customer_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Customer updated successfully", res)
}

func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req UpdateStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.UpdateStatus(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "customer_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Customer status updated", res)
}

func (h *Handler) GetSalesHistory(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	page, limit := parsePageLimit(r)
	items, total, err := h.service.GetSalesHistory(r.Context(), tc.BusinessID, chi.URLParam(r, "customer_id"), page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

func (h *Handler) GetSummary(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetSummary(r.Context(), tc.BusinessID, chi.URLParam(r, "customer_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Customer summary retrieved", res)
}

func parsePageLimit(r *http.Request) (int, int) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	return page, limit
}

func extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}
