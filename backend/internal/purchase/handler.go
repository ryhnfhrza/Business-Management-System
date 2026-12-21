package purchase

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

// Handler handles HTTP requests for purchase management.
type Handler struct {
	service Service
}

// NewHandler creates a new purchase Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreatePurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	if strings.TrimSpace(req.StoreID) == "" {
		req.StoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}
	res, err := h.service.Create(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Purchase created successfully", res)
}

func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req UpdatePurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Update(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "purchase_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase updated successfully", res)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CancelPurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Cancel(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "purchase_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase cancelled successfully", res)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetByID(r.Context(), tc.BusinessID, chi.URLParam(r, "purchase_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase retrieved", res)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	page, limit := parsePageLimit(r)

	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListQuery{
		StoreID:    q.Get("store_id"),
		SupplierID: q.Get("supplier_id"),
		Status:     q.Get("status"),
		StartDate:  q.Get("start_date"),
		EndDate:    q.Get("end_date"),
		Search:     q.Get("search"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

func (h *Handler) ListBySupplier(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	page, limit := parsePageLimit(r)
	items, total, summary, err := h.service.ListBySupplier(r.Context(), tc.BusinessID, chi.URLParam(r, "supplier_id"), page, limit)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Supplier purchases retrieved", map[string]any{
		"summary": summary,
		"items":   items,
		"meta": map[string]any{
			"page":        page,
			"limit":       limit,
			"total":       total,
			"total_pages": (total + int64(limit) - 1) / int64(limit),
		},
	})
}

func (h *Handler) Receive(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req ReceivePurchaseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Receive(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "purchase_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Goods receipt recorded successfully", res)
}

func (h *Handler) ListReceipts(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	items, err := h.service.ListReceipts(r.Context(), tc.BusinessID, chi.URLParam(r, "purchase_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase receipts retrieved", items)
}

func (h *Handler) RecordPayment(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req RecordPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.RecordPayment(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "purchase_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Purchase payment recorded successfully", res)
}

func (h *Handler) ListPayments(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	items, err := h.service.ListPayments(r.Context(), tc.BusinessID, chi.URLParam(r, "purchase_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase payments retrieved", items)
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
