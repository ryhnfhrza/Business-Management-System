package report

import (
	"net/http"

	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/response"
)

// Handler handles HTTP requests for financial summary, dashboard, and reports.
type Handler struct {
	service Service
}

// NewHandler creates a new report Handler.
func NewHandler(service Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) GetFinancialSummary(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetFinancialSummary(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Financial summary retrieved", res)
}

func (h *Handler) GetDashboardSummary(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetDashboardSummary(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Dashboard summary retrieved", res)
}

func (h *Handler) GetSalesReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetSalesReport(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
		q.Get("cashier_id"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Sales report retrieved", res)
}

func (h *Handler) GetIncomeReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetIncomeReport(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
		q.Get("category_id"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Income report retrieved", res)
}

func (h *Handler) GetExpenseReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetExpenseReport(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
		q.Get("category_id"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Expense report retrieved", res)
}

func (h *Handler) GetProfitLossReport(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	q := r.URL.Query()
	res, err := h.service.GetProfitLossReport(
		r.Context(),
		tc.BusinessID,
		q.Get("store_id"),
		q.Get("period"),
		q.Get("start_date"),
		q.Get("end_date"),
	)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Profit and loss report retrieved", res)
}
