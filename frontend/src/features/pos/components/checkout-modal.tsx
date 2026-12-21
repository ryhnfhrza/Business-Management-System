import { useEffect, useState } from 'react';
import { AlertCircle, Plus, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { kickCashDrawer } from '@/lib/cash-drawer';
import { formatRupiah } from '@/lib/format';
import { useMe } from '@/features/auth/hooks/use-auth';
import type { PaymentMethodDTO, SaleDetailDTO } from '../api/pos-api';
import { useCheckout, usePaymentMethods } from '../hooks/use-pos';
import { useCartStore } from '../stores/cart-store';

interface PaymentRow {
  paymentMethodId: string;
  paidAmount: number;
  referenceNumber: string;
}

interface CheckoutModalProps {
  open: boolean;
  onClose: () => void;
  customerId?: string | null;
  promoCode?: string | null;
  redeemPoints?: number;
  subtotal: number;
  discountAmount: number;
  taxAmount: number;
  grandTotal: number;
  onSuccess: (sale: SaleDetailDTO) => void;
}

export function CheckoutModal({
  open,
  onClose,
  customerId,
  promoCode,
  redeemPoints,
  subtotal,
  discountAmount,
  taxAmount,
  grandTotal,
  onSuccess,
}: CheckoutModalProps) {
  const { data: me } = useMe();
  const activeBiz = me?.businesses.find((b) => b.id === me.active_business_id);
  const methodsQuery = usePaymentMethods();
  const checkoutMutation = useCheckout();
  const { items, discountType, discountValue, notes, clearCart } = useCartStore();

  const [idempotencyKey, setIdempotencyKey] = useState<string>(() => crypto.randomUUID());
  const [rows, setRows] = useState<PaymentRow[]>([]);

  const methods: PaymentMethodDTO[] = methodsQuery.data || [];

  useEffect(() => {
    if (open && methods.length > 0 && rows.length === 0) {
      setRows([
        {
          paymentMethodId: methods[0].id,
          paidAmount: grandTotal,
          referenceNumber: '',
        },
      ]);
      setIdempotencyKey(crypto.randomUUID());
    }
    if (!open) {
      setRows([]);
      checkoutMutation.reset();
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, methods.length, grandTotal]);

  if (!open) return null;

  const getMethodCode = (id: string) => methods.find((m) => m.id === id)?.code || '';

  const totalPaid = rows.reduce((sum, r) => sum + (Number(r.paidAmount) || 0), 0);
  const totalNonCash = rows.reduce(
    (sum, r) => (getMethodCode(r.paymentMethodId) !== 'CASH' ? sum + (Number(r.paidAmount) || 0) : sum),
    0,
  );
  const totalCashReceived = rows.reduce(
    (sum, r) => (getMethodCode(r.paymentMethodId) === 'CASH' ? sum + (Number(r.paidAmount) || 0) : sum),
    0,
  );

  const shortfall = Math.max(0, grandTotal - totalPaid);
  const change = Math.max(0, totalPaid - grandTotal);
  const nonCashOverpaid = totalNonCash > grandTotal;

  const canSubmit =
    rows.length > 0 &&
    rows.every((r) => r.paidAmount > 0) &&
    shortfall === 0 &&
    !nonCashOverpaid &&
    !checkoutMutation.isPending;

  const addSplitRow = () => {
    if (methods.length === 0) return;
    const nextMethod = methods.find((m) => m.code !== 'CASH') || methods[0];
    setRows((prev) => [
      ...prev,
      {
        paymentMethodId: nextMethod.id,
        paidAmount: shortfall,
        referenceNumber: '',
      },
    ]);
  };

  const updateRow = (idx: number, patch: Partial<PaymentRow>) => {
    setRows((prev) => prev.map((r, i) => (i === idx ? { ...r, ...patch } : r)));
  };

  const removeRow = (idx: number) => {
    setRows((prev) => prev.filter((_, i) => i !== idx));
  };

  const handleConfirm = async () => {
    // Convert each row's paidAmount into backend allocated `amount` + `cash_received`
    let remainingChange = change;
    const paymentsPayload = rows.map((r) => {
      const isCash = getMethodCode(r.paymentMethodId) === 'CASH';
      if (!isCash) {
        return {
          payment_method_id: r.paymentMethodId,
          amount: r.paidAmount,
          cash_received: null,
          reference_number: r.referenceNumber.trim() ? r.referenceNumber.trim() : null,
          notes: null,
        };
      }

      const deductChange = Math.min(r.paidAmount, remainingChange);
      remainingChange -= deductChange;
      const allocatedAmount = r.paidAmount - deductChange;

      return {
        payment_method_id: r.paymentMethodId,
        amount: allocatedAmount,
        cash_received: r.paidAmount,
        reference_number: null,
        notes: null,
      };
    });

    try {
      const sale = await checkoutMutation.mutateAsync({
        idempotencyKey,
        payload: {
          customer_id: customerId || undefined,
          promo_code: promoCode || undefined,
          redeem_points: redeemPoints && redeemPoints > 0 ? redeemPoints : undefined,
          discount_type: discountType,
          discount_value: discountValue || '0',
          notes: notes || undefined,
          items: items.map((i) => ({
            product_id: i.productId,
            quantity: String(i.quantity),
            discount_amount: i.discountAmount,
          })),
          payments: paymentsPayload.filter((p) => p.amount > 0),
        },
      });
      const hasCashPayment = rows.some((r) => {
        const m = methods.find((pm) => pm.id === r.paymentMethodId);
        return m?.code === 'CASH' && r.paidAmount > 0;
      });
      if (activeBiz?.auto_open_cash_drawer && hasCashPayment) {
        void kickCashDrawer();
      }
      clearCart();
      onSuccess(sale);
    } catch {
      // Displayed via checkoutMutation.error
    }
  };

  return (
    <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4 overflow-y-auto">
      <Card className="w-full max-w-lg my-auto">
        <CardHeader>
          <CardTitle>Pembayaran & Checkout</CardTitle>
          <CardDescription>
            Masukkan nominal yang dibayarkan pembeli pada tiap metode pembayaran.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {checkoutMutation.isError && (
            <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
              <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
              <span>{getApiErrorMessage(checkoutMutation.error)}</span>
            </div>
          )}

          <div className="rounded-md bg-muted p-3 text-sm space-y-1">
            <div className="flex justify-between text-muted-foreground">
              <span>Subtotal</span>
              <span>{formatRupiah(subtotal)}</span>
            </div>
            {discountAmount > 0 && (
              <div className="flex justify-between text-muted-foreground">
                <span>Diskon</span>
                <span>-{formatRupiah(discountAmount)}</span>
              </div>
            )}
            {taxAmount > 0 && (
              <div className="flex justify-between text-muted-foreground">
                <span>Pajak</span>
                <span>{formatRupiah(taxAmount)}</span>
              </div>
            )}
            <div className="flex justify-between font-bold text-base pt-1 border-t">
              <span>Total Tagihan</span>
              <span>{formatRupiah(grandTotal)}</span>
            </div>
          </div>

          <div className="space-y-3">
            <div className="flex items-center justify-between">
              <span className="text-sm font-medium">Metode Pembayaran</span>
              <Button type="button" size="sm" variant="outline" onClick={addSplitRow}>
                <Plus className="h-3.5 w-3.5 mr-1" />
                Tambah Metode (Split)
              </Button>
            </div>

            {rows.map((row, idx) => {
              const isCash = getMethodCode(row.paymentMethodId) === 'CASH';

              return (
                <div key={idx} className="rounded-md border p-3 space-y-2">
                  <div className="flex gap-2 items-end">
                    <div className="flex-1">
                      <label className="text-xs text-muted-foreground block mb-1">Metode</label>
                      <select
                        value={row.paymentMethodId}
                        onChange={(e) => updateRow(idx, { paymentMethodId: e.target.value })}
                        className="w-full rounded-md border border-input bg-background px-2.5 py-2 text-sm"
                      >
                        {methods.map((m) => (
                          <option key={m.id} value={m.id}>
                            {m.name}
                          </option>
                        ))}
                      </select>
                    </div>

                    <div className="w-40">
                      <div className="flex items-center justify-between mb-1">
                        <label className="text-xs text-muted-foreground">
                          {isCash ? 'Uang Diterima' : 'Nominal Bayar'}
                        </label>
                        {shortfall > 0 && (
                          <button
                            type="button"
                            onClick={() => updateRow(idx, { paidAmount: row.paidAmount + shortfall })}
                            className="text-[11px] text-primary hover:underline font-medium"
                          >
                            Uang Pas
                          </button>
                        )}
                      </div>
                      <input
                        type="number"
                        value={row.paidAmount || ''}
                        onChange={(e) =>
                          updateRow(idx, { paidAmount: Math.max(0, Math.floor(Number(e.target.value) || 0)) })
                        }
                        className="w-full rounded-md border border-input bg-background px-2.5 py-2 text-sm text-right font-mono"
                        placeholder="0"
                      />
                    </div>

                    {rows.length > 1 && (
                      <Button
                        type="button"
                        size="icon"
                        variant="ghost"
                        className="text-destructive h-9 w-9 shrink-0"
                        onClick={() => removeRow(idx)}
                      >
                        <Trash2 className="h-4 w-4" />
                      </Button>
                    )}
                  </div>

                  {!isCash && (
                    <input
                      value={row.referenceNumber}
                      onChange={(e) => updateRow(idx, { referenceNumber: e.target.value })}
                      placeholder="No. Referensi (opsional — dicatat manual)"
                      className="w-full rounded-md border border-input bg-background px-2.5 py-1.5 text-xs"
                    />
                  )}
                </div>
              );
            })}
          </div>

          <div className="rounded-md border p-3 text-sm space-y-1">
            <div className="flex justify-between">
              <span className="text-muted-foreground">Total Dibayar</span>
              <span className="font-semibold">{formatRupiah(totalPaid)}</span>
            </div>
            {shortfall > 0 ? (
              <div className="flex justify-between text-destructive font-semibold">
                <span>Kurang Bayar</span>
                <span>{formatRupiah(shortfall)}</span>
              </div>
            ) : nonCashOverpaid ? (
              <p className="text-xs text-destructive font-medium pt-1">
                Nominal pembayaran non-tunai ({formatRupiah(totalNonCash)}) tidak boleh melebihi
                total tagihan ({formatRupiah(grandTotal)}).
              </p>
            ) : (
              totalCashReceived > 0 && (
                <div className="flex justify-between text-emerald-600 font-bold">
                  <span>Kembalian</span>
                  <span>{formatRupiah(change)}</span>
                </div>
              )
            )}
          </div>

          <div className="flex justify-end gap-2 pt-1">
            <Button type="button" variant="outline" onClick={onClose}>
              Batal
            </Button>
            <Button type="button" disabled={!canSubmit} onClick={handleConfirm}>
              {checkoutMutation.isPending ? 'Memproses...' : 'Konfirmasi & Bayar'}
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
