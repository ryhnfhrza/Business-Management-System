package audit

import (
	"net/http"
	"strconv"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for viewing audit logs.
type Handler struct {
	service Service
}

// NewHandler creates a new audit Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage, _ := strconv.Atoi(q.Get("per_page"))
	if perPage < 1 || perPage > 100 {
		perPage = 20
	}

	items, meta, err := h.service.List(r.Context(), tc.BusinessID, q.Get("action"), q.Get("entity_type"), page, perPage)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Paginated(w, http.StatusOK, items, meta.Page, meta.Limit, meta.Total)
}
