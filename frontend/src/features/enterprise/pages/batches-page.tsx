import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CalendarClock, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useProducts } from '@/features/products/hooks/use-products';
import { useBusinessStore } from '@/stores/business-store';
import { useStores } from '@/features/stores/hooks/use-stores';
import { formatQty, todayInputDate } from '@/lib/format';
import { enterpriseApi } from '../api/enterprise-api';

const EXPIRY_BADGE: Record<string, string> = {
  EXPIRED: 'bg-red-100 text-red-800',
  EXPIRING_SOON: 'bg-amber-100 text-amber-800',
  SAFE: 'bg-emerald-100 text-emerald-800',
};

export function BatchesPage() {
  const qc = useQueryClient();
  const { data: me } = useMe();
  const canManage = (me?.active_permissions || []).includes('batch.manage');
  const { activeStoreId } = useBusinessStore();
  const { data: stores = [] } = useStores();
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';

  const batchesQuery = useQuery({
    queryKey: ['inventory-batches', effectiveStoreId],
    queryFn: () => enterpriseApi.listBatches(effectiveStoreId || undefined),
  });
  const productsQuery = useProducts({ status: 'ACTIVE', page: 1, limit: 100 });

  const [productId, setProductId] = useState('');
  const [batchNumber, setBatchNumber] = useState('');
  const [expiryDate, setExpiryDate] = useState(todayInputDate());
  const [quantity, setQuantity] = useState('10');
  const [notes, setNotes] = useState('');

  const createMut = useMutation({
    mutationFn: () =>
      enterpriseApi.createBatch({
        store_id: effectiveStoreId || undefined,
        product_id: productId,
        batch_number: batchNumber,
        expiry_date: expiryDate,
        quantity,
        notes: notes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['inventory-batches'] });
      setBatchNumber('');
      setNotes('');
    },
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">Batch &amp; Tanggal Kedaluwarsa (Expired Date)</h1>
        <p className="text-sm text-muted-foreground">
          Pantau masa kedaluwarsa batch bahan baku &amp; produk agar barang mendekati expired segera diprioritaskan.
        </p>
      </div>

      {canManage && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Plus className="h-4 w-4" /> Catat Batch &amp; Expired Date Baru
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-3 md:grid-cols-6">
            <select value={productId} onChange={(e) => setProductId(e.target.value)} className="h-9 rounded-md border bg-background px-3 text-sm md:col-span-2">
              <option value="">Pilih Produk...</option>
              {(productsQuery.data?.data || []).map((p) => (
                <option key={p.id} value={p.id}>{p.name} ({p.sku || '-'})</option>
              ))}
            </select>
            <Input placeholder="No. Batch (misal: B2612-A)" value={batchNumber} onChange={(e) => setBatchNumber(e.target.value)} />
            <Input type="date" value={expiryDate} onChange={(e) => setExpiryDate(e.target.value)} />
            <Input type="number" placeholder="Qty" value={quantity} onChange={(e) => setQuantity(e.target.value)} />
            <Button onClick={() => createMut.mutate()} disabled={createMut.isPending || !productId || !batchNumber.trim()}>
              Simpan Batch
            </Button>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <CalendarClock className="h-4 w-4" /> Daftar Batch &amp; Status Kedaluwarsa
          </CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-2 pr-3">Produk</th>
                <th className="py-2 pr-3">Cabang</th>
                <th className="py-2 pr-3">No. Batch</th>
                <th className="py-2 pr-3">Tgl Kedaluwarsa</th>
                <th className="py-2 pr-3 text-right">Kuantitas</th>
                <th className="py-2">Status</th>
              </tr>
            </thead>
            <tbody>
              {(batchesQuery.data || []).map((b) => (
                <tr key={b.id} className="border-b last:border-0">
                  <td className="py-2.5 pr-3 font-medium">{b.product_name}</td>
                  <td className="py-2.5 pr-3">{b.store_name}</td>
                  <td className="py-2.5 pr-3 font-mono text-xs">{b.batch_number}</td>
                  <td className="py-2.5 pr-3">
                    {b.expiry_date} ({b.days_to_expiry < 0 ? `Lewat ${Math.abs(b.days_to_expiry)} hr` : `${b.days_to_expiry} hr lagi`})
                  </td>
                  <td className="py-2.5 pr-3 text-right font-semibold">{formatQty(b.quantity)} {b.unit}</td>
                  <td className="py-2.5">
                    <span className={`rounded px-2 py-0.5 text-xs font-semibold ${EXPIRY_BADGE[b.expiry_status] || ''}`}>
                      {b.expiry_status}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>
    </div>
  );
}
