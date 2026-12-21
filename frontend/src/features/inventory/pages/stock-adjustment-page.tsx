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
import { useAdjustStock, useInventoryList } from '../hooks/use-inventory';

const adjustSchema = z.object({
  product_id: z.string().min(1, 'Produk wajib dipilih'),
  actual_quantity: z
    .string()
    .regex(/^\d+(\.\d{1,3})?$/, 'Quantity maksimal 3 angka desimal')
    .refine((v) => Number(v) >= 0, 'Stok fisik tidak boleh negatif'),
  notes: z.string().min(1, 'Alasan adjustment wajib diisi'),
});

type AdjustValues = z.infer<typeof adjustSchema>;

export function StockAdjustmentPage() {
  const listQuery = useInventoryList({ page: 1, limit: 100 });
  const adjustMutation = useAdjustStock();
  const [confirmData, setConfirmData] = useState<AdjustValues | null>(null);

  const {
    register,
    handleSubmit,
    watch,
    reset,
    formState: { errors },
  } = useForm<AdjustValues>({
    resolver: zodResolver(adjustSchema),
  });

  const selectedProductId = watch('product_id');
  const actualInput = watch('actual_quantity');
  const selectedItem = listQuery.data?.data.find((i) => i.product_id === selectedProductId);

  const hasValidActual =
    selectedItem && actualInput !== undefined && actualInput !== '' && !Number.isNaN(Number(actualInput));
  const diff = hasValidActual ? Number(actualInput) - Number(selectedItem.quantity) : 0;
  const isUnchanged = hasValidActual && diff === 0;

  const onConfirm = async () => {
    if (!confirmData) return;
    try {
      await adjustMutation.mutateAsync(confirmData);
      setConfirmData(null);
      reset({ product_id: confirmData.product_id, actual_quantity: '', notes: '' });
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
          <h1 className="text-2xl font-bold tracking-tight">Stock Adjustment (Stok Opname)</h1>
          <p className="text-sm text-muted-foreground">
            Sesuaikan stok sistem dengan hasil penghitungan fisik aktual
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Form Penyesuaian Stok</CardTitle>
          <CardDescription>
            Masukkan jumlah fisik aktual; sistem menghitung selisih secara otomatis
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit((vals) => setConfirmData(vals))} className="space-y-4">
            {adjustMutation.isError && (
              <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{getApiErrorMessage(adjustMutation.error)}</span>
              </div>
            )}

            {adjustMutation.isSuccess && (
              <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-sm text-emerald-700">
                <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" />
                <span>Penyesuaian stok berhasil disimpan.</span>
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
              <div className="rounded-md bg-muted p-3 text-sm space-y-1">
                <div className="flex justify-between">
                  <span className="text-muted-foreground">Stok Sistem Saat Ini:</span>
                  <span className="font-mono font-semibold">
                    {formatQuantity(selectedItem.quantity)} {selectedItem.unit}
                  </span>
                </div>
                {hasValidActual && (
                  <div className="flex justify-between">
                    <span className="text-muted-foreground">Estimasi Selisih & Stok Akhir:</span>
                    <span
                      className={`font-mono font-semibold ${
                        diff > 0 ? 'text-emerald-600' : diff < 0 ? 'text-destructive' : ''
                      }`}
                    >
                      {diff > 0 ? `+${formatQuantity(diff)}` : formatQuantity(diff)} →{' '}
                      {formatQuantity(actualInput)} {selectedItem.unit}
                    </span>
                  </div>
                )}
              </div>
            )}

            <div className="space-y-1">
              <label className="text-sm font-medium">Jumlah Stok Fisik Aktual *</label>
              <input
                {...register('actual_quantity')}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: 17"
              />
              {errors.actual_quantity && (
                <p className="text-xs text-destructive">{errors.actual_quantity.message}</p>
              )}
              {isUnchanged && (
                <p className="text-xs text-amber-600">
                  Stok fisik sama dengan stok sistem saat ini (tidak ada perubahan).
                </p>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium">Alasan Adjustment *</label>
              <textarea
                {...register('notes')}
                rows={2}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                placeholder="Contoh: Hasil stok opname bulanan"
              />
              {errors.notes && <p className="text-xs text-destructive">{errors.notes.message}</p>}
            </div>

            <Button type="submit" disabled={adjustMutation.isPending || isUnchanged}>
              {adjustMutation.isPending ? 'Menyimpan...' : 'Simpan Adjustment'}
            </Button>
          </form>
        </CardContent>
      </Card>

      {confirmData && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Konfirmasi Stock Adjustment</CardTitle>
              <CardDescription>
                Ubah stok <strong>{selectedItem?.product_name}</strong> dari{' '}
                <strong>{formatQuantity(selectedItem?.quantity)}</strong> menjadi{' '}
                <strong>{confirmData.actual_quantity}</strong> {selectedItem?.unit}?
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setConfirmData(null)}>
                Batal
              </Button>
              <Button disabled={adjustMutation.isPending} onClick={onConfirm}>
                Ya, Sesuaikan
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
