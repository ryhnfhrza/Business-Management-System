package business

import (
	"encoding/json"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"business-management-saas/backend/internal/authorization"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for businesses and stores.
type Handler struct {
	service Service
}

// NewHandler creates a new business Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// Create handles POST /api/v1/businesses.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}

	var req CreateBusinessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.Create(r.Context(), ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Business created successfully", res)
}

// List handles GET /api/v1/businesses.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}

	res, err := h.service.ListForUser(r.Context(), ac.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Businesses retrieved successfully", res)
}

// GetActive handles GET /api/v1/businesses/{business_id}.
func (h *Handler) GetActive(w http.ResponseWriter, r *http.Request) {
	tc, ok := authorization.GetTenantContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
		return
	}

	pathID := chi.URLParam(r, "business_id")
	if pathID != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}

	res, err := h.service.GetByID(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Business retrieved successfully", res)
}

// UpdateActive handles PATCH /api/v1/businesses/{business_id}.
func (h *Handler) UpdateActive(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}
	tc, ok := authorization.GetTenantContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
		return
	}

	pathID := chi.URLParam(r, "business_id")
	if pathID != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}

	var req UpdateBusinessRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.Update(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Business updated successfully", res)
}

// ListStores handles GET /api/v1/stores.
func (h *Handler) ListStores(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}
	tc, ok := authorization.GetTenantContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
		return
	}

	res, err := h.service.ListStores(r.Context(), tc.BusinessID, ac.UserID, tc.RoleName)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stores retrieved successfully", res)
}

// GetStore handles GET /api/v1/stores/{store_id}.
func (h *Handler) GetStore(w http.ResponseWriter, r *http.Request) {
	tc, ok := authorization.GetTenantContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
		return
	}

	storeID := chi.URLParam(r, "store_id")
	res, err := h.service.GetStore(r.Context(), tc.BusinessID, storeID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Store retrieved successfully", res)
}

// UpdateStore handles PATCH /api/v1/stores/{store_id}.
func (h *Handler) UpdateStore(w http.ResponseWriter, r *http.Request) {
	ac, ok := authorization.GetAuthContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required"))
		return
	}
	tc, ok := authorization.GetTenantContext(r.Context())
	if !ok {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business context is required"))
		return
	}

	var req UpdateStoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	storeID := chi.URLParam(r, "store_id")
	res, err := h.service.UpdateStore(r.Context(), tc.BusinessID, storeID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Store updated successfully", res)
}

// CreateStore handles POST /api/v1/stores.
func (h *Handler) CreateStore(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateStoreRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.CreateStore(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Store created successfully", res)
}

// UpdateStoreStatus handles PATCH /api/v1/stores/{store_id}/status.
func (h *Handler) UpdateStoreStatus(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req UpdateStoreStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.UpdateStoreStatus(r.Context(), tc.BusinessID, chi.URLParam(r, "store_id"), ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Store status updated", res)
}

// SetMainStore handles PATCH /api/v1/stores/{store_id}/main.
func (h *Handler) SetMainStore(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.SetMainStore(r.Context(), tc.BusinessID, chi.URLParam(r, "store_id"), ac.UserID, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Main store updated successfully", res)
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
