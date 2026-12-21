package transfer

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

// Handler handles HTTP requests for stock transfers.
type Handler struct {
	service Service
}

// NewHandler creates a new transfer Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Create(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Stock transfer created successfully", res)
}

func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetByID(r.Context(), tc.BusinessID, chi.URLParam(r, "transfer_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock transfer retrieved", res)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	page, limit := parsePageLimit(r)
	items, total, err := h.service.List(r.Context(), tc.BusinessID, ListQuery{
		StoreID: q.Get("store_id"),
		Status:  q.Get("status"),
		Search:  q.Get("search"),
		Page:    page,
		Limit:   limit,
	})
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, page, limit, total)
}

func (h *Handler) Dispatch(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.Dispatch(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "transfer_id"), extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock transfer dispatched", res)
}

func (h *Handler) Receive(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.Receive(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "transfer_id"), extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock transfer received", res)
}

func (h *Handler) Cancel(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CancelTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.service.Cancel(r.Context(), tc.BusinessID, ac.UserID, chi.URLParam(r, "transfer_id"), req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Stock transfer cancelled", res)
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
