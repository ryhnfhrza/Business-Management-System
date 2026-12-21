import { apiClient } from '@/lib/api-client';

export type ReportPeriod =
  | 'today'
  | 'yesterday'
  | 'last_7_days'
  | 'last_30_days'
  | 'this_month'
  | 'last_month'
  | 'this_year'
  | 'custom';

export interface PeriodFilter {
  period: ReportPeriod;
  store_id?: string;
  start_date?: string;
  end_date?: string;
  cashier_id?: string;
  category_id?: string;
}

export interface PeriodComparison {
  previous_net_sales: number;
  previous_total_revenue: number;
  previous_total_expenses: number;
  previous_estimated_net_profit: number;
  net_sales_change_pct: number;
  total_revenue_change_pct: number;
  total_expenses_change_pct: number;
  net_profit_change_pct: number;
}

export interface FinancialSummaryDTO {
  period: string;
  start_date: string;
  end_date: string;
  net_sales: number;
  other_income: number;
  total_revenue: number;
  total_expenses: number;
  estimated_net_profit: number;
  total_tax: number;
  completed_sales_count: number;
  voided_sales_count: number;
  income_count: number;
  expense_count: number;
  comparison?: PeriodComparison;
  disclaimer: string;
}

export interface TrendPoint {
  date: string;
  net_sales: number;
  grand_total: number;
  other_income: number;
  expenses: number;
}

export interface CategoryBreakdownItem {
  category_id: string;
  category_name: string;
  entry_count: number;
  total_amount: number;
  percentage: number;
}

export interface PaymentMethodItem {
  code: string;
  name: string;
  payment_count: number;
  total_amount: number;
  percentage: number;
}

export interface TopProductItem {
  product_id: string;
  product_name: string;
  sku: string;
  quantity_sold: string;
  total_sales: number;
}

export interface LowStockItem {
  product_id: string;
  product_name: string;
  sku: string;
  unit: string;
  quantity: string;
  minimum_stock: string;
}

export interface RecentSaleItem {
  id: string;
  transaction_number: string;
  cashier_name: string;
  grand_total: number;
  status: string;
  created_at: string;
}

export interface RecentFinanceItem {
  id: string;
  document_number: string;
  category_name: string;
  description: string;
  amount: number;
  entry_date: string;
  status: string;
}

export interface DashboardSummaryDTO {
  summary: FinancialSummaryDTO;
  sales_trend: TrendPoint[];
  expense_by_category: CategoryBreakdownItem[];
  payment_method_distribution: PaymentMethodItem[];
  top_selling_products: TopProductItem[];
  low_stock_summary: {
    total_products: number;
    low_stock_count: number;
    out_of_stock_count: number;
    items: LowStockItem[];
  };
  recent_sales: RecentSaleItem[];
  recent_incomes: RecentFinanceItem[];
  recent_expenses: RecentFinanceItem[];
}

export interface SalesReportDTO {
  period: string;
  start_date: string;
  end_date: string;
  total_transactions: number;
  completed_count: number;
  voided_count: number;
  gross_subtotal: number;
  total_discount: number;
  net_sales: number;
  total_tax: number;
  grand_total: number;
  average_transaction_value: number;
  total_items_sold: string;
  sales_by_day: TrendPoint[];
  sales_by_payment_method: PaymentMethodItem[];
  best_selling_products: TopProductItem[];
}

export interface CategoryReportDTO {
  period: string;
  start_date: string;
  end_date: string;
  total_count: number;
  total_amount: number;
  by_category: CategoryBreakdownItem[];
}

export interface ProfitLossReportDTO {
  period: string;
  start_date: string;
  end_date: string;
  revenue: {
    net_sales: number;
    other_income: number;
    total_revenue: number;
  };
  estimated_cogs: number;
  gross_profit: number;
  gross_margin_pct: number;
  expenses: {
    total_expenses: number;
    by_category: CategoryBreakdownItem[];
  };
  estimated_net_profit: number;
  total_tax_collected: number;
  disclaimer: string;
}

export interface ProductPerformanceDTO {
  period: string;
  start_date: string;
  end_date: string;
  best_selling: {
    product_id: string;
    product_name: string;
    sku: string;
    category_name: string;
    quantity_sold: string;
    total_sales: number;
    transaction_count: number;
  }[];
  least_selling: {
    product_id: string;
    product_name: string;
    sku: string;
    category_name: string;
    quantity_sold: string;
    total_sales: number;
    transaction_count: number;
  }[];
  by_category: {
    category_id: string;
    category_name: string;
    quantity_sold: string;
    total_sales: number;
    transaction_count: number;
    percentage: number;
  }[];
}

export interface InventoryAnalyticsDTO {
  total_items: number;
  low_stock_count: number;
  out_of_stock_count: number;
  items: {
    product_id: string;
    product_name: string;
    sku: string;
    category_name: string;
    store_id: string;
    store_name: string;
    unit: string;
    quantity: string;
    minimum_stock: string;
    stock_status: 'IN_STOCK' | 'LOW_STOCK' | 'OUT_OF_STOCK';
  }[];
  valuation_supported: boolean;
  valuation_note: string;
}

export interface PurchaseAnalyticsDTO {
  period: string;
  start_date: string;
  end_date: string;
  total_transactions: number;
  total_purchase: number;
  total_items_purchased: string;
  total_goods_received: string;
  total_payments: number;
  outstanding_balance: number;
  by_supplier: {
    supplier_id: string;
    supplier_name: string;
    transaction_count: number;
    total_purchase: number;
    total_paid: number;
    outstanding: number;
  }[];
  by_store: {
    store_id: string;
    store_name: string;
    transaction_count: number;
    total_purchase: number;
    total_paid: number;
  }[];
  top_products: {
    product_id: string;
    product_name: string;
    sku: string;
    quantity_purchased: string;
    quantity_received: string;
    total_cost: number;
  }[];
}

export interface CustomerAnalyticsDTO {
  period: string;
  start_date: string;
  end_date: string;
  total_customers: number;
  active_customers: number;
  new_customers_in_period: number;
  customers_with_transactions: number;
  top_customers: {
    customer_id: string;
    customer_name: string;
    phone: string;
    transaction_count: number;
    total_net_sales: number;
    last_transaction_at: string;
  }[];
}

export interface StoreComparisonDTO {
  period: string;
  start_date: string;
  end_date: string;
  stores: {
    rank: number;
    store_id: string;
    store_name: string;
    store_code: string;
    transaction_count: number;
    net_sales: number;
    average_transaction_value: number;
    total_products_sold: string;
    other_income: number;
    expenses: number;
    estimated_net_profit: number;
  }[];
}

export interface CashierPerformanceDTO {
  period: string;
  start_date: string;
  end_date: string;
  cashiers: {
    cashier_id: string;
    cashier_name: string;
    completed_count: number;
    voided_count: number;
    total_net_sales: number;
    average_transaction_value: number;
  }[];
}

export interface CashFlowReportDTO {
  start_date: string;
  end_date: string;
  sales_cash_inflow: number;
  sales_non_cash_inflow: number;
  other_income_inflow: number;
  total_inflow: number;
  expense_outflow: number;
  purchase_outflow: number;
  total_outflow: number;
  net_cash_flow: number;
  total_account_balance: number;
  accounts: {
    id: string;
    name: string;
    account_type: string;
    store_name: string;
    current_balance: number;
  }[];
  daily_series: {
    date: string;
    inflow: number;
    outflow: number;
    net_flow: number;
  }[];
}

export const reportApi = {
  getDashboardSummary: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: DashboardSummaryDTO }>('/dashboard/summary', { params });
    return res.data.data;
  },
  getSalesReport: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: SalesReportDTO }>('/reports/sales', { params });
    return res.data.data;
  },
  getIncomeReport: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: CategoryReportDTO }>('/reports/income', { params });
    return res.data.data;
  },
  getExpenseReport: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: CategoryReportDTO }>('/reports/expenses', { params });
    return res.data.data;
  },
  getProfitLossReport: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: ProfitLossReportDTO }>('/reports/profit-loss', { params });
    return res.data.data;
  },
  getProductPerformance: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: ProductPerformanceDTO }>('/reports/products/performance', { params });
    return res.data.data;
  },
  getInventoryAnalytics: async (storeId?: string) => {
    const res = await apiClient.get<{ data: InventoryAnalyticsDTO }>('/reports/inventory/analytics', {
      params: storeId ? { store_id: storeId } : undefined,
    });
    return res.data.data;
  },
  getPurchaseAnalytics: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: PurchaseAnalyticsDTO }>('/reports/purchases/analytics', { params });
    return res.data.data;
  },
  getCustomerAnalytics: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: CustomerAnalyticsDTO }>('/reports/customers/analytics', { params });
    return res.data.data;
  },
  getStoreComparison: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: StoreComparisonDTO }>('/reports/stores/comparison', { params });
    return res.data.data;
  },
  getCashierPerformance: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: CashierPerformanceDTO }>('/reports/cashiers/performance', { params });
    return res.data.data;
  },
  getCashFlowReport: async (params: PeriodFilter) => {
    const res = await apiClient.get<{ data: CashFlowReportDTO }>('/reports/cash-flow', { params });
    return res.data.data;
  },
  exportCSV: async (reportType: string, params: PeriodFilter) => {
    const res = await apiClient.get<Blob>(`/reports/exports/${reportType}`, {
      params,
      responseType: 'blob',
    });
    const url = window.URL.createObjectURL(res.data);
    const a = document.createElement('a');
    a.href = url;
    a.download = `report-${reportType}.csv`;
    document.body.appendChild(a);
    a.click();
    a.remove();
    window.URL.revokeObjectURL(url);
  },
};
