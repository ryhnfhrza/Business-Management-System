package product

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

// Handler handles HTTP requests for products.
type Handler struct {
	service Service
}

// NewHandler creates a new product Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create handles POST /api/v1/products.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())

	var req CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.Create(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Product created successfully", res)
}

// List handles GET /api/v1/products.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}

	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListProductsQuery{
		Search:     r.URL.Query().Get("search"),
		CategoryID: r.URL.Query().Get("category_id"),
		Status:     r.URL.Query().Get("status"),
		SortBy:     r.URL.Query().Get("sort_by"),
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}

	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

// GetByID handles GET /api/v1/products/{product_id}.
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	productID := chi.URLParam(r, "product_id")

	res, err := h.service.GetByID(r.Context(), tc.BusinessID, productID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Product retrieved successfully", res)
}

// Update handles PATCH /api/v1/products/{product_id}.
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	productID := chi.URLParam(r, "product_id")

	var req UpdateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.Update(r.Context(), tc.BusinessID, ac.UserID, productID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Product updated successfully", res)
}

// Delete handles DELETE /api/v1/products/{product_id}.
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	productID := chi.URLParam(r, "product_id")

	if err := h.service.Deactivate(r.Context(), tc.BusinessID, ac.UserID, productID, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Product deactivated successfully", nil)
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
