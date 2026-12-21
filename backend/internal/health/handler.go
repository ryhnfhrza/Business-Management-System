package health

import (
	"net/http"

	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for the health module.
type Handler struct {
	service Service
}

// NewHandler creates a new health HTTP handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

// GetHealth handles GET /api/v1/health.
func (h *Handler) GetHealth(w http.ResponseWriter, r *http.Request) {
	result, healthy := h.service.Check(r.Context())
	if !healthy {
		response.JSON(w, http.StatusServiceUnavailable, response.SuccessBody{
			Success: false,
			Message: "Service degraded",
			Data:    result,
		})
		return
	}

	response.Success(w, http.StatusOK, "Service is healthy", result)
}
