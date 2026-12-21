import { apiClient } from '@/lib/api-client';
import type { PaginationMeta } from '@/features/categories/api/category-api';

export interface PaymentMethodDTO {
  id: string;
  business_id: string;
  code: string;
  name: string;
  status: string;
}

export interface POSProductDTO {
  id: string;
  business_id: string;
  category_id: string | null;
  category_name?: string | null;
  name: string;
  sku: string | null;
  barcode: string | null;
  image_url: string | null;
  selling_price: number;
  unit: string;
  minimum_stock: string;
  stock_quantity: string;
}

export interface SaleItemDTO {
  id: string;
  sale_id: string;
  product_id: string;
  product_name_snapshot: string;
  sku_snapshot: string | null;
  unit_snapshot: string;
  quantity: string;
  selling_price_snapshot: number;
  cost_price_snapshot: number;
  discount_amount: number;
  subtotal: number;
  is_restocked: boolean | null;
}

export interface PaymentDTO {
  id: string;
  payment_method_id: string;
  payment_method_code: string;
  payment_method_name: string;
  amount: number;
  cash_received: number | null;
  change_amount: number;
  reference_number: string | null;
  notes: string | null;
  status: string;
}

export interface SaleSummaryDTO {
  id: string;
  business_id: string;
  store_id: string;
  cashier_id: string;
  cashier_name: string;
  customer_id?: string | null;
  customer_name?: string | null;
  transaction_number: string;
  item_count: number;
  subtotal: number;
  discount_amount: number;
  tax_percentage_snapshot: string;
  tax_amount: number;
  grand_total: number;
  status: 'COMPLETED' | 'VOIDED';
  created_at: string;
}

export interface SaleDetailDTO {
  id: string;
  business_id: string;
  business_name: string;
  business_address?: string;
  business_phone?: string;
  store_id: string;
  store_name: string;
  cashier_id: string;
  cashier_name: string;
  customer_id?: string | null;
  customer_name?: string | null;
  customer_phone?: string | null;
  transaction_number: string;
  subtotal: number;
  discount_amount: number;
  tax_percentage_snapshot: string;
  tax_amount: number;
  grand_total: number;
  total_paid: number;
  total_change: number;
  notes?: string;
  status: 'COMPLETED' | 'VOIDED';
  voided_at?: string;
  voided_by_name?: string;
  void_reason?: string;
  items: SaleItemDTO[];
  payments: PaymentDTO[];
  created_at: string;
}

export interface SalesListResponse {
  success: boolean;
  data: SaleSummaryDTO[];
  meta: PaginationMeta;
}

export interface CheckoutPayload {
  customer_id?: string | null;
  promo_code?: string | null;
  redeem_points?: number;
  discount_type: 'NONE' | 'FIXED' | 'PERCENTAGE';
  discount_value: string;
  notes?: string;
  items: {
    product_id: string;
    quantity: string;
    discount_amount: number;
  }[];
  payments: {
    payment_method_id: string;
    amount: number;
    cash_received: number | null;
    reference_number: string | null;
    notes: string | null;
  }[];
}

export interface VoidSalePayload {
  reason: string;
  items: {
    sale_item_id: string;
    restock: boolean;
  }[];
}

export async function listPaymentMethodsApi(): Promise<PaymentMethodDTO[]> {
  const res = await apiClient.get<{ data: PaymentMethodDTO[] }>('/payment-methods');
  return res.data.data;
}

export async function listPOSProductsApi(params: {
  search?: string;
  category_id?: string;
}): Promise<POSProductDTO[]> {
  const res = await apiClient.get<{ data: POSProductDTO[] }>('/pos/products', { params });
  return res.data.data;
}

export async function checkoutApi(
  payload: CheckoutPayload,
  idempotencyKey: string,
): Promise<SaleDetailDTO> {
  const res = await apiClient.post<{ data: SaleDetailDTO }>('/pos/checkout', payload, {
    headers: {
      'Idempotency-Key': idempotencyKey,
    },
  });
  return res.data.data;
}

export async function listTransactionsApi(params: {
  search?: string;
  cashier_id?: string;
  status?: string;
  start_date?: string;
  end_date?: string;
  sort_dir?: string;
  page?: number;
  limit?: number;
}): Promise<SalesListResponse> {
  const res = await apiClient.get<SalesListResponse>('/transactions', { params });
  return res.data;
}

export async function getTransactionApi(id: string): Promise<SaleDetailDTO> {
  const res = await apiClient.get<{ data: SaleDetailDTO }>(`/transactions/${id}`);
  return res.data.data;
}

export async function voidTransactionApi(
  id: string,
  payload: VoidSalePayload,
): Promise<SaleDetailDTO> {
  const res = await apiClient.post<{ data: SaleDetailDTO }>(`/transactions/${id}/void`, payload);
  return res.data.data;
}
