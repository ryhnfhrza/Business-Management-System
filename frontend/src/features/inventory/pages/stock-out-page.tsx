import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, ArrowLeft, CheckCircle2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { formatQuantity } from '@/lib/format';
import { useInventoryList, useStockOut } from '../hooks/use-inventory';

const stockOutSchema = z.object({
  product_id: z.string().min(1, 'Produk wajib dipilih'),
  quantity: z
    .string()
    .regex(/^\d+(\.\d{1,3})?$/, 'Quantity maksimal 3 angka desimal')
    .refine((v) => Number(v) > 0, 'Quantity harus lebih besar dari 0'),
  notes: z.string().min(1, 'Alasan pengeluaran stok wajib diisi'),
});

type StockOutValues = z.infer<typeof stockOutSchema>;

export function StockOutPage() {
  const listQuery = useInventoryList({ page: 1, limit: 100 });
  const stockOutMutation = useStockOut();
  const [confirmData, setConfirmData] = useState<StockOutValues | null>(null);

  const {
    register,
    handleSubmit,
    watch,
    reset,
    formState: { errors },
  } = useForm<StockOutValues>({
    resolver: zodResolver(stockOutSchema),
  });

  const selectedProductId = watch('product_id');
  const qtyInput = watch('quantity');
  const selectedItem = listQuery.data?.data.find((i) => i.product_id === selectedProductId);

  const exceedsStock =
    selectedItem && qtyInput && !Number.isNaN(Number(qtyInput))
      ? Number(qtyInput) > Number(selectedItem.quantity)
      : false;

  const onConfirm = async () => {
    if (!confirmData) return;
    try {
      await stockOutMutation.mutateAsync(confirmData);
      setConfirmData(null);
      reset({ product_id: confirmData.product_id, quantity: '', notes: '' });
    } catch {
      setConfirmData(null);
    }
  };

  return (
    <div className="max-w-2xl mx-auto space-y-6">
      <div className="flex items-center gap-3">
        <Button asChild variant="ghost" size="icon">
          <Link to="/app/inventory">
            <ArrowLeft className="h-4 w-4" />
          </Link>
        </Button>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Stock Out (Stok Keluar)</h1>
          <p className="text-sm text-muted-foreground">
            Catat pengurangan stok non-penjualan (rusak, hilang, pemakaian internal)
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Form Pengeluaran Stok</CardTitle>
          <CardDescription>Stok tidak boleh menjadi negatif</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit((vals) => setConfirmData(vals))} className="space-y-4">
            {stockOutMutation.isError && (
              <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{getApiErrorMessage(stockOutMutation.error)}</span>
              </div>
            )}

            {stockOutMutation.isSuccess && (
              <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-sm text-emerald-700">
                <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" />
                <span>Stock out berhasil dicatat.</span>
              </div>
            )}

            <div className="space-y-1">
              <label className="text-sm font-medium">Pilih Produk *</label>
              <select
                {...register('product_id')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              >
                <option value="">-- Pilih Produk --</option>
                {listQuery.data?.data.map((item) => (
                  <option key={item.product_id} value={item.product_id}>
                    {item.product_name} ({item.sku || 'No SKU'}) — Stok: {formatQuantity(item.quantity)}{' '}
                    {item.unit}
                  </option>
                ))}
              </select>
              {errors.product_id && (
                <p className="text-xs text-destructive">{errors.product_id.message}</p>
              )}
            </div>

            {selectedItem && (
              <div className="rounded-md bg-muted p-3 text-sm flex justify-between">
                <span className="text-muted-foreground">Stok Tersedia:</span>
                <span className="font-mono font-semibold">
                  {formatQuantity(selectedItem.quantity)} {selectedItem.unit}
                </span>
              </div>
            )}

            <div className="space-y-1">
              <label className="text-sm font-medium">Jumlah Keluar *</label>
              <input
                {...register('quantity')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: 2 atau 0.500"
              />
              {errors.quantity && (
                <p className="text-xs text-destructive">{errors.quantity.message}</p>
              )}
              {exceedsStock && (
                <p className="text-xs text-destructive">
                  Jumlah melebihi stok tersedia ({formatQuantity(selectedItem?.quantity)})
                </p>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium">Alasan Pengeluaran *</label>
              <textarea
                {...register('notes')}
                rows={2}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: Kemasan rusak / kedaluwarsa"
              />
              {errors.notes && <p className="text-xs text-destructive">{errors.notes.message}</p>}
            </div>

            <Button type="submit" disabled={stockOutMutation.isPending || exceedsStock}>
              {stockOutMutation.isPending ? 'Menyimpan...' : 'Simpan Stock Out'}
            </Button>
          </form>
        </CardContent>
      </Card>

      {confirmData && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Konfirmasi Stock Out</CardTitle>
              <CardDescription>
                Kurangi <strong>{confirmData.quantity}</strong> {selectedItem?.unit || 'unit'} dari{' '}
                <strong>{selectedItem?.product_name}</strong>?
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setConfirmData(null)}>
                Batal
              </Button>
              <Button variant="destructive" disabled={stockOutMutation.isPending} onClick={onConfirm}>
                Ya, Kurangi Stok
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
