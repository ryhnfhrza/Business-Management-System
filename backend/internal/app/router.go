package app

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"business-management-saas/backend/configs"
	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/auth"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/internal/business"
	"business-management-saas/backend/internal/category"
	"business-management-saas/backend/internal/customer"
	"business-management-saas/backend/internal/enterprise"
	"business-management-saas/backend/internal/finance"
	"business-management-saas/backend/internal/health"
	"business-management-saas/backend/internal/inventory"
	"business-management-saas/backend/internal/membership"
	"business-management-saas/backend/internal/pos"
	"business-management-saas/backend/internal/product"
	"business-management-saas/backend/internal/purchase"
	"business-management-saas/backend/internal/report"
	"business-management-saas/backend/internal/supplier"
	"business-management-saas/backend/internal/transfer"
	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
)

// NewRouter builds the complete Modular Monolith HTTP router with all middlewares and Phase 2 routes.
func NewRouter(cfg *configs.Config, sqlDB *sql.DB, log *slog.Logger) http.Handler {
	logger.SetDefaultSecurityLogger(log)
	if resolver, err := middleware.NewTrustedProxyResolver(cfg.TrustedProxies); err == nil {
		middleware.SetDefaultClientIPResolver(resolver)
	}
	rateLimiter := middleware.NewAuthRateLimiter(5, 15*time.Minute)
	auditSvc := audit.NewService(sqlDB)

	healthRepo := health.NewRepository(sqlDB)
	healthService := health.NewService(healthRepo, cfg.AppName, cfg.AppEnv)
	healthHandler := health.NewHandler(healthService)

	authService := auth.NewService(sqlDB, cfg.SessionTTL(), rateLimiter, auditSvc)
	authHandler := auth.NewHandler(authService, cfg.AppEnv)

	bizService := business.NewService(sqlDB, auditSvc)
	bizHandler := business.NewHandler(bizService)

	memberService := membership.NewService(sqlDB, auditSvc)
	memberHandler := membership.NewHandler(memberService)

	catRepo := category.NewRepository(sqlDB)
	catService := category.NewService(sqlDB, catRepo, auditSvc)
	catHandler := category.NewHandler(catService)

	prodRepo := product.NewRepository(sqlDB)
	prodService := product.NewService(sqlDB, prodRepo, auditSvc)
	prodHandler := product.NewHandler(prodService)

	invRepo := inventory.NewRepository(sqlDB)
	invService := inventory.NewService(sqlDB, invRepo, auditSvc)
	invHandler := inventory.NewHandler(invService)

	posRepo := pos.NewRepository(sqlDB)
	posService := pos.NewService(sqlDB, posRepo, auditSvc)
	posHandler := pos.NewHandler(posService)

	finRepo := finance.NewRepository(sqlDB)
	finService := finance.NewService(sqlDB, finRepo, auditSvc)
	finHandler := finance.NewHandler(finService)

	repService := report.NewService(sqlDB)
	repHandler := report.NewHandler(repService)

	auditHandler := audit.NewHandler(auditSvc)

	custRepo := customer.NewRepository(sqlDB)
	custService := customer.NewService(sqlDB, custRepo, auditSvc)
	custHandler := customer.NewHandler(custService)

	supRepo := supplier.NewRepository(sqlDB)
	supService := supplier.NewService(sqlDB, supRepo, auditSvc)
	supHandler := supplier.NewHandler(supService)

	purRepo := purchase.NewRepository(sqlDB)
	purService := purchase.NewService(sqlDB, purRepo, auditSvc)
	purHandler := purchase.NewHandler(purService)

	trfRepo := transfer.NewRepository(sqlDB)
	trfService := transfer.NewService(sqlDB, trfRepo, auditSvc)
	trfHandler := transfer.NewHandler(trfService)

	entService := enterprise.NewService(sqlDB, auditSvc)
	entHandler := enterprise.NewHandler(entService)

	authzMW := authorization.NewMiddleware(sqlDB)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.SecurityHeadersWithConfig(middleware.SecurityHeadersConfig{
		IsProduction: cfg.AppEnv == "production",
	}))
	r.Use(middleware.Recovery(log))
	r.Use(middleware.RequestLogger(log))
	r.Use(middleware.CORS(cfg.FrontendURL))
	r.Use(middleware.MaxBodySize(2 << 20))

	r.Route("/api/v1", func(r chi.Router) {
		// Public endpoints (no session, no CSRF needed yet)
		r.Get("/health", healthHandler.GetHealth)
		r.Post("/auth/register", authHandler.Register)
		r.Post("/auth/login", authHandler.Login)

		// Authenticated endpoints (require valid session cookie + CSRF on mutating methods)
		r.Group(func(r chi.Router) {
			r.Use(authzMW.Authenticate)
			r.Use(middleware.CSRFProtect)

			r.Post("/auth/logout", authHandler.Logout)
			r.Get("/auth/me", authHandler.Me)
			r.Post("/auth/change-password", authHandler.ChangePassword)

			// Operational endpoints blocked until must_change_password == false
			r.Group(func(r chi.Router) {
				r.Use(authzMW.RequirePasswordChanged)

				r.Patch("/auth/profile", authHandler.UpdateProfile)
				r.Post("/businesses", bizHandler.Create)
				r.Get("/businesses", bizHandler.List)

				// Tenant-scoped endpoints (require valid X-Business-ID membership)
				r.Group(func(r chi.Router) {
					r.Use(authzMW.RequireTenant)

					r.With(authzMW.RequirePermission("business.view")).Get("/businesses/{business_id}", bizHandler.GetActive)
					r.With(authzMW.RequirePermission("business.manage")).Patch("/businesses/{business_id}", bizHandler.UpdateActive)

					r.With(authzMW.RequirePermission("store.view")).Get("/stores", bizHandler.ListStores)
					r.With(authzMW.RequirePermission("store.manage")).Post("/stores", bizHandler.CreateStore)
					r.With(authzMW.RequirePermission("store.view")).Get("/stores/{store_id}", bizHandler.GetStore)
					r.With(authzMW.RequirePermission("store.manage")).Patch("/stores/{store_id}", bizHandler.UpdateStore)
					r.With(authzMW.RequirePermission("store.manage")).Put("/stores/{store_id}", bizHandler.UpdateStore)
					r.With(authzMW.RequirePermission("store.manage")).Patch("/stores/{store_id}/status", bizHandler.UpdateStoreStatus)
					r.With(authzMW.RequirePermission("store.manage")).Patch("/stores/{store_id}/main", bizHandler.SetMainStore)

					r.With(authzMW.RequirePermission("member.view")).Get("/businesses/{business_id}/members", memberHandler.List)
					r.With(authzMW.RequirePermission("member.manage")).Post("/businesses/{business_id}/members", memberHandler.CreateCashier)
					r.With(authzMW.RequirePermission("member.manage")).Patch("/businesses/{business_id}/members/{member_id}", memberHandler.UpdateStatus)
					r.With(authzMW.RequirePermission("member.view")).Get("/businesses/{business_id}/members/{member_id}/stores", memberHandler.GetStoreAccess)
					r.With(authzMW.RequirePermission("member.manage")).Put("/businesses/{business_id}/members/{member_id}/stores", memberHandler.UpdateStoreAccess)
					r.With(authzMW.RequirePermission("member.view")).Get("/businesses/{business_id}/members/{member_id}/permissions", memberHandler.GetPermissions)
					r.With(authzMW.RequirePermission("member.manage")).Put("/businesses/{business_id}/members/{member_id}/permissions", memberHandler.UpdatePermissions)

					r.With(authzMW.RequirePermission("product.view")).Get("/categories", catHandler.List)
					r.With(authzMW.RequirePermission("product.view")).Get("/categories/{category_id}", catHandler.GetByID)
					r.With(authzMW.RequirePermission("product.create")).Post("/categories", catHandler.Create)
					r.With(authzMW.RequirePermission("product.update")).Patch("/categories/{category_id}", catHandler.Update)
					r.With(authzMW.RequirePermission("product.delete")).Delete("/categories/{category_id}", catHandler.Delete)

					r.With(authzMW.RequirePermission("product.view")).Get("/products", prodHandler.List)
					r.With(authzMW.RequirePermission("product.view")).Get("/products/{product_id}", prodHandler.GetByID)
					r.With(authzMW.RequirePermission("product.create")).Post("/products", prodHandler.Create)
					r.With(authzMW.RequirePermission("product.update")).Patch("/products/{product_id}", prodHandler.Update)
					r.With(authzMW.RequirePermission("product.delete")).Delete("/products/{product_id}", prodHandler.Delete)

					r.With(authzMW.RequirePermission("inventory.view")).Get("/inventory/summary", invHandler.Summary)
					r.With(authzMW.RequirePermission("inventory.view")).Get("/inventory/low-stock", invHandler.LowStock)
					r.With(authzMW.RequirePermission("inventory.view")).Get("/inventory/movements", invHandler.ListMovements)
					r.With(authzMW.RequirePermission("inventory.view")).Get("/inventory", invHandler.List)
					r.With(authzMW.RequirePermission("inventory.view")).Get("/inventory/{product_id}", invHandler.GetByProduct)
					r.With(authzMW.RequirePermission("inventory.stock_in")).Post("/inventory/stock-in", invHandler.StockIn)
					r.With(authzMW.RequirePermission("inventory.stock_out")).Post("/inventory/stock-out", invHandler.StockOut)
					r.With(authzMW.RequirePermission("inventory.adjust")).Post("/inventory/adjustments", invHandler.Adjust)

					r.With(authzMW.RequirePermission("pos.create")).Get("/payment-methods", posHandler.ListPaymentMethods)
					r.With(authzMW.RequirePermission("pos.create")).Get("/pos/products", posHandler.ListPOSProducts)
					r.With(authzMW.RequirePermission("pos.create")).Post("/pos/checkout", posHandler.Checkout)

					r.Get("/transactions", posHandler.ListTransactions)
					r.Get("/transactions/{transaction_id}", posHandler.GetTransaction)
					r.With(authzMW.RequirePermission("transaction.void")).Post("/transactions/{transaction_id}/void", posHandler.VoidTransaction)

					// Finance: Categories, Incomes, Expenses, Overview
					r.With(authzMW.RequirePermission("finance.view")).Get("/finance/overview", repHandler.GetFinancialSummary)

					r.With(authzMW.RequirePermission("finance.view")).Get("/income-categories", finHandler.ListIncomeCategories)
					r.With(authzMW.RequirePermission("income.create")).Post("/income-categories", finHandler.CreateIncomeCategory)
					r.With(authzMW.RequirePermission("income.update")).Patch("/income-categories/{category_id}", finHandler.UpdateIncomeCategory)

					r.With(authzMW.RequirePermission("finance.view")).Get("/expense-categories", finHandler.ListExpenseCategories)
					r.With(authzMW.RequirePermission("expense.create")).Post("/expense-categories", finHandler.CreateExpenseCategory)
					r.With(authzMW.RequirePermission("expense.update")).Patch("/expense-categories/{category_id}", finHandler.UpdateExpenseCategory)

					r.With(authzMW.RequirePermission("finance.view")).Get("/incomes", finHandler.ListIncomes)
					r.With(authzMW.RequirePermission("finance.view")).Get("/incomes/{income_id}", finHandler.GetIncome)
					r.With(authzMW.RequirePermission("income.create")).Post("/incomes", finHandler.CreateIncome)
					r.With(authzMW.RequirePermission("income.update")).Patch("/incomes/{income_id}", finHandler.UpdateIncome)
					r.With(authzMW.RequirePermission("income.void")).Post("/incomes/{income_id}/void", finHandler.VoidIncome)

					r.With(authzMW.RequirePermission("finance.view")).Get("/expenses", finHandler.ListExpenses)
					r.With(authzMW.RequirePermission("finance.view")).Get("/expenses/{expense_id}", finHandler.GetExpense)
					r.With(authzMW.RequirePermission("expense.create")).Post("/expenses", finHandler.CreateExpense)
					r.With(authzMW.RequirePermission("expense.update")).Patch("/expenses/{expense_id}", finHandler.UpdateExpense)
					r.With(authzMW.RequirePermission("expense.void")).Post("/expenses/{expense_id}/void", finHandler.VoidExpense)

					// Dashboard & Reports
					r.With(authzMW.RequirePermission("dashboard.view")).Get("/dashboard/summary", repHandler.GetDashboardSummary)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/sales", repHandler.GetSalesReport)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/income", repHandler.GetIncomeReport)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/expenses", repHandler.GetExpenseReport)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/profit-loss", repHandler.GetProfitLossReport)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/products/performance", repHandler.GetProductPerformance)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/inventory/analytics", repHandler.GetInventoryAnalytics)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/purchases/analytics", repHandler.GetPurchaseAnalytics)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/customers/analytics", repHandler.GetCustomerAnalytics)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/stores/comparison", repHandler.GetStoreComparison)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/cashiers/performance", repHandler.GetCashierPerformance)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/cash-flow", repHandler.GetCashFlowReport)
					r.With(authzMW.RequirePermission("report.view")).Get("/reports/exports/{report_type}", repHandler.ExportReport)

					// Audit Logs
					r.With(authzMW.RequirePermission("audit.view")).Get("/audit-logs", auditHandler.List)

					// Customers & POS Customer Lookup
					r.With(authzMW.RequirePermission("pos.create")).Get("/pos/customers", custHandler.ListForPOS)
					r.With(authzMW.RequirePermission("customer.view")).Get("/customers", custHandler.List)
					r.With(authzMW.RequirePermission("customer.create")).Post("/customers", custHandler.Create)
					r.With(authzMW.RequirePermission("customer.view")).Get("/customers/{customer_id}", custHandler.GetByID)
					r.With(authzMW.RequirePermission("customer.update")).Put("/customers/{customer_id}", custHandler.Update)
					r.With(authzMW.RequirePermission("customer.manage_status")).Patch("/customers/{customer_id}/status", custHandler.UpdateStatus)
					r.With(authzMW.RequirePermission("customer.view")).Get("/customers/{customer_id}/sales", custHandler.GetSalesHistory)
					r.With(authzMW.RequirePermission("customer.view")).Get("/customers/{customer_id}/summary", custHandler.GetSummary)

					// Suppliers
					r.With(authzMW.RequirePermission("supplier.view")).Get("/suppliers", supHandler.List)
					r.With(authzMW.RequirePermission("supplier.create")).Post("/suppliers", supHandler.Create)
					r.With(authzMW.RequirePermission("supplier.view")).Get("/suppliers/{supplier_id}", supHandler.GetByID)
					r.With(authzMW.RequirePermission("supplier.update")).Put("/suppliers/{supplier_id}", supHandler.Update)
					r.With(authzMW.RequirePermission("supplier.manage_status")).Patch("/suppliers/{supplier_id}/status", supHandler.UpdateStatus)
					r.With(authzMW.RequirePermission("purchase.view")).Get("/suppliers/{supplier_id}/purchases", purHandler.ListBySupplier)

					// Purchases, Goods Receipt & Supplier Payments
					r.With(authzMW.RequirePermission("purchase.view")).Get("/purchases", purHandler.List)
					r.With(authzMW.RequirePermission("purchase.create")).Post("/purchases", purHandler.Create)
					r.With(authzMW.RequirePermission("purchase.view")).Get("/purchases/{purchase_id}", purHandler.GetByID)
					r.With(authzMW.RequirePermission("purchase.update")).Put("/purchases/{purchase_id}", purHandler.Update)
					r.With(authzMW.RequirePermission("purchase.cancel")).Post("/purchases/{purchase_id}/cancel", purHandler.Cancel)
					r.With(authzMW.RequirePermission("purchase.receive")).Post("/purchases/{purchase_id}/receive", purHandler.Receive)
					r.With(authzMW.RequirePermission("purchase.view")).Get("/purchases/{purchase_id}/receipts", purHandler.ListReceipts)
					r.With(authzMW.RequirePermission("purchase.view")).Get("/purchases/{purchase_id}/payments", purHandler.ListPayments)
					r.With(authzMW.RequirePermission("purchase.pay")).Post("/purchases/{purchase_id}/payments", purHandler.RecordPayment)

					// Stock Transfers
					r.With(authzMW.RequirePermission("transfer.view")).Get("/stock-transfers", trfHandler.List)
					r.With(authzMW.RequirePermission("transfer.create")).Post("/stock-transfers", trfHandler.Create)
					r.With(authzMW.RequirePermission("transfer.view")).Get("/stock-transfers/{transfer_id}", trfHandler.GetByID)
					r.With(authzMW.RequirePermission("transfer.manage")).Post("/stock-transfers/{transfer_id}/dispatch", trfHandler.Dispatch)
					r.With(authzMW.RequirePermission("transfer.manage")).Post("/stock-transfers/{transfer_id}/receive", trfHandler.Receive)
					r.With(authzMW.RequirePermission("transfer.manage")).Post("/stock-transfers/{transfer_id}/cancel", trfHandler.Cancel)

					// Enterprise Operations: Cash Accounts, Budgets, Shifts, Promos, Loyalty, Batches, Branch Schedules, Receipt Upload
					r.With(authzMW.RequirePermission("account.view")).Get("/cash-accounts", entHandler.ListAccounts)
					r.With(authzMW.RequirePermission("account.manage")).Post("/cash-accounts", entHandler.CreateAccount)
					r.With(authzMW.RequirePermission("account.manage")).Post("/cash-accounts/transfer", entHandler.TransferAccounts)
					r.With(authzMW.RequirePermission("account.view")).Get("/cash-accounts/{account_id}/mutations", entHandler.ListMutations)

					r.With(authzMW.RequirePermission("budget.view")).Get("/budgets", entHandler.ListBudgets)
					r.With(authzMW.RequirePermission("budget.manage")).Put("/budgets", entHandler.UpsertBudget)

					r.With(authzMW.RequirePermission("shift.manage")).Get("/shifts/active", entHandler.GetActiveShift)
					r.With(authzMW.RequirePermission("shift.manage")).Post("/shifts/open", entHandler.OpenShift)
					r.With(authzMW.RequirePermission("shift.manage")).Post("/shifts/{shift_id}/close", entHandler.CloseShift)
					r.With(authzMW.RequirePermission("shift.manage")).Get("/shifts", entHandler.ListShifts)
					r.With(authzMW.RequirePermission("shift.manage")).Get("/shifts/{shift_id}/cash-movements", entHandler.ListShiftCashMovements)
					r.With(authzMW.RequirePermission("shift.manage")).Post("/shifts/{shift_id}/cash-movements", entHandler.RecordShiftCashMovement)

					r.With(authzMW.RequirePermission("consignment.view")).Get("/consignments", entHandler.ListConsignments)
					r.With(authzMW.RequirePermission("consignment.manage")).Post("/consignments", entHandler.CreateConsignment)
					r.With(authzMW.RequirePermission("consignment.manage")).Post("/consignments/{consignment_id}/settle", entHandler.SettleConsignment)

					r.With(authzMW.RequirePermission("promo.view")).Get("/promotions", entHandler.ListPromotions)
					r.With(authzMW.RequirePermission("promo.manage")).Post("/promotions", entHandler.CreatePromotion)
					r.With(authzMW.RequirePermission("promo.manage")).Patch("/promotions/{promo_id}/status", entHandler.TogglePromotion)
					r.With(authzMW.RequirePermission("pos.create")).Post("/pos/validate-promo", entHandler.ValidatePromo)

					r.With(authzMW.RequirePermission("customer.view")).Get("/loyalty/settings", entHandler.GetLoyaltySettings)
					r.With(authzMW.RequirePermission("loyalty.manage")).Put("/loyalty/settings", entHandler.UpdateLoyaltySettings)
					r.With(authzMW.RequirePermission("customer.view")).Get("/loyalty/members", entHandler.ListLoyaltyMembers)

					r.With(authzMW.RequirePermission("batch.view")).Get("/inventory/batches", entHandler.ListBatches)
					r.With(authzMW.RequirePermission("batch.manage")).Post("/inventory/batches", entHandler.CreateBatch)

					r.With(authzMW.RequirePermission("branch_staff.manage")).Get("/branch-staff", entHandler.ListBranchStaff)
					r.With(authzMW.RequirePermission("branch_staff.manage")).Patch("/branch-staff/{membership_id}/status", entHandler.UpdateBranchCashierStatus)
					r.With(authzMW.RequirePermission("branch_staff.manage")).Get("/branch-schedules", entHandler.ListSchedules)
					r.With(authzMW.RequirePermission("branch_staff.manage")).Post("/branch-schedules", entHandler.CreateSchedule)
					r.With(authzMW.RequirePermission("branch_staff.manage")).Patch("/branch-schedules/{schedule_id}/status", entHandler.UpdateScheduleStatus)

					r.With(authzMW.RequirePermission("expense.create")).Post("/uploads/receipts", entHandler.UploadReceipt)
					r.With(authzMW.RequirePermission("finance.view")).Get("/uploads/receipts/{filename}", entHandler.ServeReceipt)
				})
			})
		})
	})

	return r
}
