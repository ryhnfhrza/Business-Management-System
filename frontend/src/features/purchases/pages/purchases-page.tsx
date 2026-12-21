import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Eye, Plus, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useSuppliers } from '@/features/suppliers/hooks/use-suppliers';
import { useStores } from '@/features/stores/hooks/use-stores';
import { useBusinessStore } from '@/stores/business-store';
import { useT } from '@/lib/i18n';
import { formatRupiah, formatShortDate } from '@/lib/format';
import { usePurchases } from '../hooks/use-purchases';

const STATUS_BADGE: Record<string, string> = {
  DRAFT: 'bg-slate-100 text-slate-800',
  PARTIALLY_RECEIVED: 'bg-amber-100 text-amber-800',
  RECEIVED: 'bg-emerald-100 text-emerald-800',
  CANCELLED: 'bg-red-100 text-red-800',
};

const PAY_BADGE: Record<string, string> = {
  UNPAID: 'bg-red-100 text-red-800',
  PARTIALLY_PAID: 'bg-amber-100 text-amber-800',
  PAID: 'bg-emerald-100 text-emerald-800',
};

export function PurchasesPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [supplierId, setSupplierId] = useState('');
  const [status, setStatus] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [page, setPage] = useState(1);

  const { activeStoreId } = useBusinessStore();
  const { data: stores = [] } = useStores();
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';

  const { data: supData } = useSuppliers({ limit: 100 });
  const { data, isLoading } = usePurchases({
    store_id: effectiveStoreId || undefined,
    search: search || undefined,
    supplier_id: supplierId || undefined,
    status: status || undefined,
    start_date: startDate || undefined,
    end_date: endDate || undefined,
    page,
    limit: 15,
  });

  const items = data?.items || [];
  const meta = data?.meta;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Pembelian Barang (Purchases)', 'Purchases')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Kelola transaksi pembelian dari supplier, penerimaan barang (Goods Receipt), dan pembayaran.', 'Manage supplier purchase orders, goods receipts, and payments.')}
          </p>
        </div>
        <Link to="/app/purchases/create">
          <Button>
            <Plus className="h-4 w-4 mr-2" />
            {tr('Buat Pembelian', 'Create Purchase')}
          </Button>
        </Link>
      </div>

      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap gap-2 items-center justify-between">
            <div className="relative w-full md:w-64">
              <Search className="h-4 w-4 absolute left-3 top-2.5 text-muted-foreground" />
              <Input
                className="pl-9"
                placeholder={tr('Cari nomor pembelian...', 'Search purchase number...')}
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>

            <div className="flex flex-wrap gap-2 items-center">
              <select
                value={supplierId}
                onChange={(e) => {
                  setSupplierId(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">{tr('Semua Supplier', 'All Suppliers')}</option>
                {(supData?.items || []).map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>

              <select
                value={status}
                onChange={(e) => {
                  setStatus(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">{tr('Semua Status', 'All Status')}</option>
                <option value="DRAFT">DRAFT</option>
                <option value="PARTIALLY_RECEIVED">PARTIALLY_RECEIVED</option>
                <option value="RECEIVED">RECEIVED</option>
                <option value="CANCELLED">CANCELLED</option>
              </select>

              <Input
                type="date"
                className="w-36"
                value={startDate}
                onChange={(e) => {
                  setStartDate(e.target.value);
                  setPage(1);
                }}
              />
              <Input
                type="date"
                className="w-36"
                value={endDate}
                onChange={(e) => {
                  setEndDate(e.target.value);
                  setPage(1);
                }}
              />
            </div>
          </div>
        </CardHeader>

        <CardContent>
          {isLoading ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat daftar pembelian...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Belum ada transaksi pembelian.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">No. Pembelian</th>
                    <th className="py-2 pr-3">Tanggal</th>
                    <th className="py-2 pr-3">Supplier</th>
                    <th className="py-2 pr-3 text-right">Total</th>
                    <th className="py-2 pr-3 text-right">Terbayar</th>
                    <th className="py-2 pr-3">Status Barang</th>
                    <th className="py-2 pr-3">Pembayaran</th>
                    <th className="py-2 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((p) => (
                    <tr key={p.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs font-medium">
                        <Link to={`/app/purchases/${p.id}`} className="text-primary hover:underline">
                          {p.purchase_number}
                        </Link>
                      </td>
                      <td className="py-2.5 pr-3">{formatShortDate(p.purchase_date)}</td>
                      <td className="py-2.5 pr-3">{p.supplier_name}</td>
                      <td className="py-2.5 pr-3 text-right font-semibold">{formatRupiah(p.grand_total)}</td>
                      <td className="py-2.5 pr-3 text-right">{formatRupiah(p.paid_amount)}</td>
                      <td className="py-2.5 pr-3">
                        <span
                          className={`inline-flex rounded px-2 py-0.5 text-xs font-medium ${
                            STATUS_BADGE[p.status] || 'bg-muted'
                          }`}
                        >
                          {p.status}
                        </span>
                      </td>
                      <td className="py-2.5 pr-3">
                        <span
                          className={`inline-flex rounded px-2 py-0.5 text-xs font-medium ${
                            PAY_BADGE[p.payment_status] || 'bg-muted'
                          }`}
                        >
                          {p.payment_status}
                        </span>
                      </td>
                      <td className="py-2.5 text-right">
                        <Link to={`/app/purchases/${p.id}`}>
                          <Button size="icon" variant="ghost" title="Detail">
                            <Eye className="h-4 w-4" />
                          </Button>
                        </Link>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}

          {meta && meta.total_pages > 1 && (
            <div className="mt-4 flex items-center justify-between text-sm text-muted-foreground">
              <span>
                Halaman {meta.page} dari {meta.total_pages} (Total {meta.total})
              </span>
              <div className="flex gap-2">
                <Button variant="outline" size="sm" disabled={page <= 1} onClick={() => setPage((p) => p - 1)}>
                  Sebelumnya
                </Button>
                <Button
                  variant="outline"
                  size="sm"
                  disabled={page >= meta.total_pages}
                  onClick={() => setPage((p) => p + 1)}
                >
                  Berikutnya
                </Button>
              </div>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
