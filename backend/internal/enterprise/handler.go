package enterprise

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"

	"business-management-saas/backend/internal/authorization"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) resolveStore(r *http.Request, bodyStoreID string, requireActive bool) (string, error) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	reqStoreID := strings.TrimSpace(bodyStoreID)
	if reqStoreID == "" {
		reqStoreID = strings.TrimSpace(r.URL.Query().Get("store_id"))
	}
	if reqStoreID == "" {
		reqStoreID = strings.TrimSpace(r.Header.Get("X-Store-ID"))
	}
	st, err := authorization.ResolveStore(r.Context(), h.svc.db, tc.BusinessID, ac.UserID, tc.RoleName, reqStoreID, requireActive)
	if err != nil {
		return "", err
	}
	return st.ID, nil
}

// --- Accounts ---

func (h *Handler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.svc.ListAccounts(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Accounts retrieved", res)
}

func (h *Handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateCashAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	res, err := h.svc.CreateAccount(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Account created", res)
}

func (h *Handler) TransferAccounts(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req TransferAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	if err := h.svc.TransferBetweenAccounts(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Account transfer completed", nil)
}

func (h *Handler) ListMutations(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.svc.ListAccountMutations(r.Context(), tc.BusinessID, chi.URLParam(r, "account_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Account mutations retrieved", res)
}

// --- Budgets ---

func (h *Handler) ListBudgets(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	ac, _ := authorization.GetAuthContext(r.Context())
	storeNull, err := authorization.ResolveOptionalStoreFilter(r.Context(), h.svc.db, tc.BusinessID, ac.UserID, tc.RoleName, r.URL.Query().Get("store_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.ListBudgets(r.Context(), tc.BusinessID, r.URL.Query().Get("month"), storeNull.String)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Budgets retrieved", res)
}

func (h *Handler) UpsertBudget(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req UpsertStoreBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	if err := h.svc.UpsertBudget(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Budget saved", nil)
}

// --- Shifts ---

func (h *Handler) GetActiveShift(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	storeID, err := h.resolveStore(r, "", false)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.GetActiveShift(r.Context(), tc.BusinessID, storeID, ac.UserID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Active shift retrieved", res)
}

func (h *Handler) OpenShift(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req OpenShiftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	storeID, err := h.resolveStore(r, req.StoreID, true)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.OpenShift(r.Context(), tc.BusinessID, storeID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Shift opened", res)
}

func (h *Handler) CloseShift(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CloseShiftRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	res, err := h.svc.CloseShift(r.Context(), tc.BusinessID, chi.URLParam(r, "shift_id"), ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Shift closed", res)
}

func (h *Handler) ListShifts(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	ac, _ := authorization.GetAuthContext(r.Context())
	storeNull, err := authorization.ResolveOptionalStoreFilter(r.Context(), h.svc.db, tc.BusinessID, ac.UserID, tc.RoleName, r.URL.Query().Get("store_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.ListShifts(r.Context(), tc.BusinessID, storeNull.String)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Shifts retrieved", res)
}

// --- Promotions ---

func (h *Handler) ListPromotions(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	activeOnly := r.URL.Query().Get("active_only") == "true"
	res, err := h.svc.ListPromotions(r.Context(), tc.BusinessID, activeOnly)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Promotions retrieved", res)
}

func (h *Handler) CreatePromotion(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreatePromotionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	res, err := h.svc.CreatePromotion(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Promotion created", res)
}

func (h *Handler) TogglePromotion(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	var req struct {
		IsActive bool `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	if err := h.svc.TogglePromotion(r.Context(), tc.BusinessID, chi.URLParam(r, "promo_id"), req.IsActive); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Promotion status updated", nil)
}

func (h *Handler) ValidatePromo(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	var req ValidatePromoRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	res, err := h.svc.ValidatePromo(r.Context(), tc.BusinessID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Promo valid", res)
}

// --- Loyalty ---

func (h *Handler) GetLoyaltySettings(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.svc.GetLoyaltySettings(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Loyalty settings retrieved", res)
}

func (h *Handler) UpdateLoyaltySettings(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req LoyaltySettingsDTO
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	res, err := h.svc.UpdateLoyaltySettings(r.Context(), tc.BusinessID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Loyalty settings updated", res)
}

func (h *Handler) ListLoyaltyMembers(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.svc.ListLoyaltyMembers(r.Context(), tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Loyalty members retrieved", res)
}

// --- Batches ---

func (h *Handler) ListBatches(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	ac, _ := authorization.GetAuthContext(r.Context())
	storeNull, err := authorization.ResolveOptionalStoreFilter(r.Context(), h.svc.db, tc.BusinessID, ac.UserID, tc.RoleName, r.URL.Query().Get("store_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.ListBatches(r.Context(), tc.BusinessID, storeNull.String)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Batches retrieved", res)
}

func (h *Handler) CreateBatch(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	storeID, err := h.resolveStore(r, req.StoreID, true)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.CreateBatch(r.Context(), tc.BusinessID, storeID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Batch created", res)
}

// --- Branch Staff & Schedules ---

func (h *Handler) ListBranchStaff(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	storeID, err := h.resolveStore(r, "", false)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.ListBranchStaff(r.Context(), tc.BusinessID, storeID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Branch staff retrieved", res)
}

func (h *Handler) UpdateBranchCashierStatus(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	storeID, err := h.resolveStore(r, "", false)
	if err != nil {
		response.Error(w, err)
		return
	}
	if err := h.svc.UpdateBranchCashierStatus(r.Context(), tc.BusinessID, storeID, ac.UserID, chi.URLParam(r, "membership_id"), req.Status, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Cashier status updated", nil)
}

func (h *Handler) ListSchedules(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	ac, _ := authorization.GetAuthContext(r.Context())
	storeNull, err := authorization.ResolveOptionalStoreFilter(r.Context(), h.svc.db, tc.BusinessID, ac.UserID, tc.RoleName, r.URL.Query().Get("store_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.ListSchedules(r.Context(), tc.BusinessID, storeNull.String)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Schedules retrieved", res)
}

func (h *Handler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateScheduleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	storeID, err := h.resolveStore(r, req.StoreID, true)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.CreateSchedule(r.Context(), tc.BusinessID, storeID, ac.UserID, req)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Schedule created", res)
}

func (h *Handler) UpdateScheduleStatus(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req struct {
		Status string `json:"status"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request"))
		return
	}
	if err := h.svc.UpdateScheduleStatus(r.Context(), tc.BusinessID, chi.URLParam(r, "schedule_id"), ac.UserID, req.Status, extractIP(r)); err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Schedule status updated", nil)
}

// --- Upload Receipt ---

func (h *Handler) UploadReceipt(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	url, err := SaveReceiptUpload(r, tc.BusinessID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Receipt uploaded", map[string]string{"url": url})
}

func (h *Handler) ServeReceipt(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	filename := filepath.Base(strings.TrimSpace(chi.URLParam(r, "filename")))
	if filename == "" || filename == "." || filename == ".." {
		response.Error(w, apperrors.NotFound("File tidak ditemukan"))
		return
	}
	targetPath := filepath.Join("uploads", "receipts", tc.BusinessID, filename)
	info, err := os.Stat(targetPath)
	if err != nil || info.IsDir() {
		response.Error(w, apperrors.NotFound("File tidak ditemukan"))
		return
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	http.ServeFile(w, r, targetPath)
}

// --- Shift Cash Movements ---

func (h *Handler) ListShiftCashMovements(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	res, err := h.svc.ListShiftCashMovements(r.Context(), tc.BusinessID, chi.URLParam(r, "shift_id"))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Shift cash movements retrieved", res)
}

func (h *Handler) RecordShiftCashMovement(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req RecordShiftCashMovementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.svc.RecordShiftCashMovement(r.Context(), tc.BusinessID, chi.URLParam(r, "shift_id"), ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Shift cash movement recorded", res)
}

// --- Consignments ---

func (h *Handler) ListConsignments(w http.ResponseWriter, r *http.Request) {
	tc, _ := authorization.GetTenantContext(r.Context())
	storeID := strings.TrimSpace(r.URL.Query().Get("store_id"))
	res, err := h.svc.ListConsignments(r.Context(), tc.BusinessID, storeID)
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Consignments retrieved", res)
}

func (h *Handler) CreateConsignment(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req CreateConsignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	storeID, err := h.resolveStore(r, req.StoreID, true)
	if err != nil {
		response.Error(w, err)
		return
	}
	res, err := h.svc.CreateConsignment(r.Context(), tc.BusinessID, storeID, ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusCreated, "Consignment created", res)
}

func (h *Handler) SettleConsignment(w http.ResponseWriter, r *http.Request) {
	ac, _ := authorization.GetAuthContext(r.Context())
	tc, _ := authorization.GetTenantContext(r.Context())
	var req SettleConsignmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, apperrors.ValidationError("Invalid JSON request body"))
		return
	}
	res, err := h.svc.SettleConsignment(r.Context(), tc.BusinessID, chi.URLParam(r, "consignment_id"), ac.UserID, req, extractIP(r))
	if err != nil {
		response.Error(w, err)
		return
	}
	response.Success(w, http.StatusOK, "Consignment settled", res)
}

func extractIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
