package report

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/response"
)

func (h *Handler) GetProductPerformance(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetProductPerformance(r.Context(), tc.BusinessID, q.Get("store_id"), q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Product performance retrieved", res)
}

func (h *Handler) GetInventoryAnalytics(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.service.GetInventoryAnalytics(r.Context(), tc.BusinessID, r.URL.Query().Get("store_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Inventory analytics retrieved", res)
}

func (h *Handler) GetPurchaseAnalytics(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetPurchaseAnalytics(r.Context(), tc.BusinessID, q.Get("store_id"), q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Purchase analytics retrieved", res)
}

func (h *Handler) GetCustomerAnalytics(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetCustomerAnalytics(r.Context(), tc.BusinessID, q.Get("store_id"), q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Customer analytics retrieved", res)
}

func (h *Handler) GetStoreComparison(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetStoreComparison(r.Context(), tc.BusinessID, q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Store comparison retrieved", res)
}

func (h *Handler) GetCashierPerformance(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetCashierPerformance(r.Context(), tc.BusinessID, q.Get("store_id"), q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Cashier performance retrieved", res)
}

func (h *Handler) GetCashFlowReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetCashFlowReport(r.Context(), tc.BusinessID, q.Get("store_id"), q.Get("period"), q.Get("start_date"), q.Get("end_date"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Cash flow report retrieved", res)
}

func (h *Handler) ExportReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	filename, data, err := h.service.ExportCSV(
		r.Context(),
		tc.BusinessID,
		chi.URLParam(r, "report_type"),
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
