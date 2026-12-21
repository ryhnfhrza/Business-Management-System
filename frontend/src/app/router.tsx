import { createBrowserRouter, Navigate } from 'react-router-dom';
import { AppLayout } from '@/components/layout/app-layout';
import { ProtectedRoute } from '@/components/layout/protected-route';
import { LoginPage } from '@/features/auth/pages/login-page';
import { RegisterPage } from '@/features/auth/pages/register-page';
import { ChangePasswordPage } from '@/features/auth/pages/change-password-page';
import { ProfilePage } from '@/features/auth/pages/profile-page';
import { DashboardPage } from '@/features/dashboard/pages/dashboard-page';
import { POSPage } from '@/features/pos/pages/pos-page';
import { TransactionDetailPage } from '@/features/transactions/pages/transaction-detail-page';
import { TransactionsPage } from '@/features/transactions/pages/transactions-page';
import { BusinessSettingsPage } from '@/features/business/pages/business-settings-page';
import { CategoriesPage } from '@/features/categories/pages/categories-page';
import { InventoryOverviewPage } from '@/features/inventory/pages/inventory-overview-page';
import { LowStockPage } from '@/features/inventory/pages/low-stock-page';
import { StockAdjustmentPage } from '@/features/inventory/pages/stock-adjustment-page';
import { StockInPage } from '@/features/inventory/pages/stock-in-page';
import { StockMovementsPage } from '@/features/inventory/pages/stock-movements-page';
import { StockOutPage } from '@/features/inventory/pages/stock-out-page';
import { MembersPage } from '@/features/members/pages/members-page';
import { ProductDetailPage } from '@/features/products/pages/product-detail-page';
import { ProductFormPage } from '@/features/products/pages/product-form-page';
import { ProductListPage } from '@/features/products/pages/product-list-page';
import { IncomesPage } from '@/features/finance/pages/incomes-page';
import { ExpensesPage } from '@/features/finance/pages/expenses-page';
import { ReportsPage } from '@/features/reports/pages/reports-page';
import { AuditLogsPage } from '@/features/audit/pages/audit-logs-page';
import { CustomersPage } from '@/features/customers/pages/customers-page';
import { CustomerDetailPage } from '@/features/customers/pages/customer-detail-page';
import { SuppliersPage } from '@/features/suppliers/pages/suppliers-page';
import { SupplierDetailPage } from '@/features/suppliers/pages/supplier-detail-page';
import { PurchasesPage } from '@/features/purchases/pages/purchases-page';
import { PurchaseCreatePage } from '@/features/purchases/pages/purchase-create-page';
import { PurchaseDetailPage } from '@/features/purchases/pages/purchase-detail-page';
import { StoresPage } from '@/features/stores/pages/stores-page';
import { TransfersPage } from '@/features/transfers/pages/transfers-page';
import { TransferCreatePage } from '@/features/transfers/pages/transfer-create-page';
import { TransferDetailPage } from '@/features/transfers/pages/transfer-detail-page';
import { CashAccountsPage } from '@/features/enterprise/pages/cash-accounts-page';
import { BudgetsPage } from '@/features/enterprise/pages/budgets-page';
import { ShiftsPage } from '@/features/enterprise/pages/shifts-page';
import { PromosLoyaltyPage } from '@/features/enterprise/pages/promos-loyalty-page';
import { BatchesPage } from '@/features/enterprise/pages/batches-page';
import { BranchStaffPage } from '@/features/enterprise/pages/branch-staff-page';
import { ConsignmentsPage } from '@/features/enterprise/pages/consignments-page';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <Navigate to="/login" replace />,
  },
  {
    path: '/login',
    element: <LoginPage />,
  },
  {
    path: '/register',
    element: <RegisterPage />,
  },
  {
    path: '/change-password',
    element: <ChangePasswordPage />,
  },
  {
    path: '/app',
    element: <ProtectedRoute />,
    children: [
      {
        element: <AppLayout />,
        children: [
          {
            index: true,
            element: <Navigate to="/app/dashboard" replace />,
          },
          {
            element: <ProtectedRoute requiredPermission="dashboard.view" />,
            children: [{ path: 'dashboard', element: <DashboardPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="pos.create" />,
            children: [{ path: 'pos', element: <POSPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="transaction.view_own" />,
            children: [
              { path: 'transactions', element: <TransactionsPage /> },
              { path: 'transactions/:id', element: <TransactionDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="product.view" />,
            children: [
              { path: 'categories', element: <CategoriesPage /> },
              { path: 'products', element: <ProductListPage /> },
              { path: 'products/:id', element: <ProductDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="product.create" />,
            children: [{ path: 'products/create', element: <ProductFormPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="product.update" />,
            children: [{ path: 'products/:id/edit', element: <ProductFormPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="inventory.view" />,
            children: [
              { path: 'inventory', element: <InventoryOverviewPage /> },
              { path: 'inventory/movements', element: <StockMovementsPage /> },
              { path: 'inventory/low-stock', element: <LowStockPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="inventory.stock_in" />,
            children: [{ path: 'inventory/stock-in', element: <StockInPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="inventory.stock_out" />,
            children: [{ path: 'inventory/stock-out', element: <StockOutPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="inventory.adjust" />,
            children: [{ path: 'inventory/adjustments', element: <StockAdjustmentPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="finance.view" />,
            children: [
              { path: 'incomes', element: <IncomesPage /> },
              { path: 'expenses', element: <ExpensesPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="report.view" />,
            children: [{ path: 'reports', element: <ReportsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="audit.view" />,
            children: [{ path: 'audit-logs', element: <AuditLogsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="customer.view" />,
            children: [
              { path: 'customers', element: <CustomersPage /> },
              { path: 'customers/:id', element: <CustomerDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="supplier.view" />,
            children: [
              { path: 'suppliers', element: <SuppliersPage /> },
              { path: 'suppliers/:id', element: <SupplierDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="purchase.view" />,
            children: [
              { path: 'purchases', element: <PurchasesPage /> },
              { path: 'purchases/:id', element: <PurchaseDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="purchase.create" />,
            children: [{ path: 'purchases/create', element: <PurchaseCreatePage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="store.manage" />,
            children: [{ path: 'stores', element: <StoresPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="transfer.view" />,
            children: [
              { path: 'stock-transfers', element: <TransfersPage /> },
              { path: 'stock-transfers/:id', element: <TransferDetailPage /> },
            ],
          },
          {
            element: <ProtectedRoute requiredPermission="transfer.create" />,
            children: [{ path: 'stock-transfers/create', element: <TransferCreatePage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="business.manage" />,
            children: [{ path: 'settings/business', element: <BusinessSettingsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="member.view" />,
            children: [{ path: 'settings/members', element: <MembersPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="shift.manage" />,
            children: [{ path: 'shifts', element: <ShiftsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="account.view" />,
            children: [{ path: 'cash-accounts', element: <CashAccountsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="budget.view" />,
            children: [{ path: 'budgets', element: <BudgetsPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="promo.view" />,
            children: [{ path: 'promos', element: <PromosLoyaltyPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="batch.view" />,
            children: [{ path: 'inventory/batches', element: <BatchesPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="branch_staff.manage" />,
            children: [{ path: 'branch-staff', element: <BranchStaffPage /> }],
          },
          {
            element: <ProtectedRoute requiredPermission="consignment.view" />,
            children: [{ path: 'consignments', element: <ConsignmentsPage /> }],
          },
          {
            path: 'profile',
            element: <ProfilePage />,
          },
        ],
      },
    ],
  },
]);
