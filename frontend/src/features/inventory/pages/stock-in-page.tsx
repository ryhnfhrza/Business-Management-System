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
import { useInventoryList, useStockIn } from '../hooks/use-inventory';

const stockInSchema = z.object({
  product_id: z.string().min(1, 'Produk wajib dipilih'),
  quantity: z
    .string()
    .regex(/^\d+(\.\d{1,3})?$/, 'Quantity maksimal 3 angka desimal')
    .refine((v) => Number(v) > 0, 'Quantity harus lebih besar dari 0'),
  notes: z.string().optional(),
});

type StockInValues = z.infer<typeof stockInSchema>;

export function StockInPage() {
  const listQuery = useInventoryList({ page: 1, limit: 100 });
  const stockInMutation = useStockIn();
  const [confirmData, setConfirmData] = useState<StockInValues | null>(null);

  const {
    register,
    handleSubmit,
    watch,
    reset,
    formState: { errors },
  } = useForm<StockInValues>({
    resolver: zodResolver(stockInSchema),
  });

  const selectedProductId = watch('product_id');
  const selectedItem = listQuery.data?.data.find((i) => i.product_id === selectedProductId);

  const onConfirm = async () => {
    if (!confirmData) return;
    try {
      await stockInMutation.mutateAsync(confirmData);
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
          <h1 className="text-2xl font-bold tracking-tight">Stock In (Stok Masuk)</h1>
          <p className="text-sm text-muted-foreground">
            Tambahkan jumlah stok produk ke toko utama
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Form Tambah Stok</CardTitle>
          <CardDescription>Setiap penambahan tercatat otomatis di Stock Movements</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit((vals) => setConfirmData(vals))} className="space-y-4">
            {stockInMutation.isError && (
              <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{getApiErrorMessage(stockInMutation.error)}</span>
              </div>
            )}

            {stockInMutation.isSuccess && (
              <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-sm text-emerald-700">
                <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" />
                <span>Stok berhasil ditambahkan.</span>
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
                <span className="text-muted-foreground">Stok Saat Ini:</span>
                <span className="font-mono font-semibold">
                  {formatQuantity(selectedItem.quantity)} {selectedItem.unit}
                </span>
              </div>
            )}

            <div className="space-y-1">
              <label className="text-sm font-medium">Jumlah Masuk *</label>
              <input
                {...register('quantity')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: 10 atau 2.500"
              />
              {errors.quantity && (
                <p className="text-xs text-destructive">{errors.quantity.message}</p>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium">Catatan (Opsional)</label>
              <textarea
                {...register('notes')}
                rows={2}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: Restock mingguan dari supplier"
              />
            </div>

            <Button type="submit" disabled={stockInMutation.isPending}>
              {stockInMutation.isPending ? 'Menyimpan...' : 'Simpan Stock In'}
            </Button>
          </form>
        </CardContent>
      </Card>

      {confirmData && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Konfirmasi Stock In</CardTitle>
              <CardDescription>
                Tambahkan <strong>{confirmData.quantity}</strong>{' '}
                {selectedItem?.unit || 'unit'} ke produk{' '}
                <strong>{selectedItem?.product_name}</strong>?
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setConfirmData(null)}>
                Batal
              </Button>
              <Button disabled={stockInMutation.isPending} onClick={onConfirm}>
                Ya, Tambahkan
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
