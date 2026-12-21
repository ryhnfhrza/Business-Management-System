package pos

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

// Handler handles HTTP requests for POS, payment methods, checkout, transactions, and void.
type Handler struct {
	service Service
}

// NewHandler creates a new POS Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// ListPaymentMethods handles GET /api/v1/payment-methods.
func (h *Handler) ListPaymentMethods(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.ListPaymentMethods(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Payment methods retrieved", res)
}

// ListPOSProducts handles GET /api/v1/pos/products.
func (h *Handler) ListPOSProducts(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	storeID := strings.TrimSpace(r.URL.Query().Get("store_id"))
	if storeID == "" {
		storeID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}
	res, err := h.service.ListPOSProducts(
		r.Context(),
		tc.BusinessID,
		storeID,
		r.URL.Query().Get("search"),
		r.URL.Query().Get("category_id"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "POS products retrieved", res)
}

// Checkout handles POST /api/v1/pos/checkout.
func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())

	idempotencyKey := r.Header.Get("Idempotency-Key")
	var req CheckoutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	if strings.TrimSpace(req.StoreID) == "" {
		req.StoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}

	res, isReplay, err := h.service.Checkout(r.Context(), tc.BusinessID, ac.UserID, idempotencyKey, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}

	status := http.StatusCreated
	msg := "Checkout completed successfully"
	if isReplay {
		status = http.StatusOK
		msg = "Checkout already processed (idempotent replay)"
	}
	response.Success(w, status, msg, res)
}

// ListTransactions handles GET /api/v1/transactions.
func (h *Handler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	canViewAll := tc.HasPermission("transaction.view_all")
	if !canViewAll && !tc.HasPermission("transaction.view_own") {
		response.Error(w, apperrors.New(http.StatusForbidden, "FORBIDDEN", "You do not have permission to view transactions"))
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	items, total, err := h.service.ListTransactions(r.Context(), tc.BusinessID, ac.UserID, canViewAll, ListSalesQuery{
		StoreID:   r.URL.Query().Get("store_id"),
		Search:    r.URL.Query().Get("search"),
		CashierID: r.URL.Query().Get("cashier_id"),
		Status:    r.URL.Query().Get("status"),
		StartDate: r.URL.Query().Get("start_date"),
		EndDate:   r.URL.Query().Get("end_date"),
		SortDir:   r.URL.Query().Get("sort_dir"),
		Page:      page,
		Limit:     limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

// GetTransaction handles GET /api/v1/transactions/{transaction_id}.
func (h *Handler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	canViewAll := tc.HasPermission("transaction.view_all")
	if !canViewAll && !tc.HasPermission("transaction.view_own") {
		response.Error(w, apperrors.New(http.StatusForbidden, "FORBIDDEN", "You do not have permission to view transactions"))
		return
	}

	saleID := chi.URLParam(r, "transaction_id")
	res, err := h.service.GetTransaction(r.Context(), tc.BusinessID, ac.UserID, canViewAll, saleID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Transaction retrieved", res)
}

// VoidTransaction handles POST /api/v1/transactions/{transaction_id}/void.
func (h *Handler) VoidTransaction(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	saleID := chi.URLParam(r, "transaction_id")

	var req VoidSaleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.VoidTransaction(r.Context(), tc.BusinessID, ac.UserID, saleID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Transaction voided successfully", res)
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
