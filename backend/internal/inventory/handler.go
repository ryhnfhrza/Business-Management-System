package inventory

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

// Handler handles HTTP requests for inventory and stock movements.
type Handler struct {
	service Service
}

// NewHandler creates a new inventory Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func pickStoreID(r *http.Request) string {
	if sid := strings.TrimSpace(r.URL.Query().Get("store_id")); sid != "" {
		return sid
	}
	return strings.TrimSpace(r.Header.Get("X-Store-ID"))
}

// Summary handles GET /api/v1/inventory/summary.
func (h *Handler) Summary(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetSummary(r.Context(), tc.BusinessID, pickStoreID(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Inventory summary retrieved", res)
}

// List handles GET /api/v1/inventory.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	page, limit := parsePageLimit(r)
	lowStockOnly := strings.EqualFold(r.URL.Query().Get("low_stock_only"), "true")

	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListInventoryQuery{
		StoreID:      pickStoreID(r),
		Search:       r.URL.Query().Get("search"),
		LowStockOnly: lowStockOnly,
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

// LowStock handles GET /api/v1/inventory/low-stock.
func (h *Handler) LowStock(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	page, limit := parsePageLimit(r)

	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListInventoryQuery{
		StoreID:      pickStoreID(r),
		Search:       r.URL.Query().Get("search"),
		LowStockOnly: true,
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

// GetByProduct handles GET /api/v1/inventory/{product_id}.
func (h *Handler) GetByProduct(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	productID := chi.URLParam(r, "product_id")

	res, err := h.service.GetByProduct(r.Context(), tc.BusinessID, pickStoreID(r), productID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Product inventory retrieved", res)
}

// StockIn handles POST /api/v1/inventory/stock-in.
func (h *Handler) StockIn(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())

	var req StockInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	if strings.TrimSpace(req.StoreID) == "" {
		req.StoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}

	res, err := h.service.StockIn(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock added successfully", res)
}

// StockOut handles POST /api/v1/inventory/stock-out.
func (h *Handler) StockOut(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())

	var req StockOutRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	if strings.TrimSpace(req.StoreID) == "" {
		req.StoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}

	res, err := h.service.StockOut(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock deducted successfully", res)
}

// Adjust handles POST /api/v1/inventory/adjustments.
func (h *Handler) Adjust(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())

	var req StockAdjustmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	if strings.TrimSpace(req.StoreID) == "" {
		req.StoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}

	res, err := h.service.Adjust(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock adjusted successfully", res)
}

// ListMovements handles GET /api/v1/inventory/movements.
func (h *Handler) ListMovements(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	page, limit := parsePageLimit(r)

	items, total, err := h.service.ListMovements(r.Context(), tc.BusinessID, ListMovementsQuery{
		StoreID:      pickStoreID(r),
		ProductID:    r.URL.Query().Get("product_id"),
		MovementType: r.URL.Query().Get("movement_type"),
		StartDate:    r.URL.Query().Get("start_date"),
		EndDate:      r.URL.Query().Get("end_date"),
		Search:       r.URL.Query().Get("search"),
		SortDir:      r.URL.Query().Get("sort_dir"),
		Page:         page,
		Limit:        limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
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
