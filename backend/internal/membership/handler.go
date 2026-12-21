package membership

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

// Handler handles HTTP requests for business members and Cashier onboarding.
type Handler struct {
	service Service
}

// NewHandler creates a new membership Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// List handles GET /api/v1/businesses/{business_id}/members.
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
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

	res, err := h.service.ListMembers(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Members retrieved successfully", res)
}

// CreateCashier handles POST /api/v1/businesses/{business_id}/members.
func (h *Handler) CreateCashier(w http.ResponseWriter, r *http.Request) {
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

	var req CreateCashierRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	res, err := h.service.CreateCashier(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Cashier account created successfully", res)
}

// UpdateStatus handles PATCH /api/v1/businesses/{business_id}/members/{member_id}.
func (h *Handler) UpdateStatus(w http.ResponseWriter, r *http.Request) {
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

	var req UpdateMemberStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}

	memberID := chi.URLParam(r, "member_id")
	res, err := h.service.UpdateMemberStatus(r.Context(), tc.BusinessID, ac.UserID, memberID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Member status updated successfully", res)
}

// GetStoreAccess handles GET /api/v1/businesses/{business_id}/members/{member_id}/stores.
func (h *Handler) GetStoreAccess(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	if chi.URLParam(r, "business_id") != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}
	ids, err := h.service.GetStoreAccess(r.Context(), tc.BusinessID, chi.URLParam(r, "member_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Member store access retrieved", map[string]any{"store_ids": ids})
}

// UpdateStoreAccess handles PUT /api/v1/businesses/{business_id}/members/{member_id}/stores.
func (h *Handler) UpdateStoreAccess(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	if chi.URLParam(r, "business_id") != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}
	var req struct {
		StoreIDs []string `json:"store_ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	ids, err := h.service.UpdateStoreAccess(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "member_id"), req.StoreIDs, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Member store access updated", map[string]any{"store_ids": ids})
}

// GetPermissions handles GET /api/v1/businesses/{business_id}/members/{member_id}/permissions.
func (h *Handler) GetPermissions(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	if chi.URLParam(r, "business_id") != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}
	res, err := h.service.GetMemberPermissions(r.Context(), tc.BusinessID, chi.URLParam(r, "member_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Member permissions retrieved", res)
}

// UpdatePermissions handles PUT /api/v1/businesses/{business_id}/members/{member_id}/permissions.
func (h *Handler) UpdatePermissions(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	if chi.URLParam(r, "business_id") != tc.BusinessID {
		response.Error(w, apperrors.New(http.StatusForbidden, "BUSINESS_ACCESS_DENIED", "Business ID mismatch"))
		return
	}
	var req struct {
		Permissions []string `json:"permissions"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.UpdateMemberPermissions(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "member_id"), req.Permissions, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Member permissions updated", res)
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
