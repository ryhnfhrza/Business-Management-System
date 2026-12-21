import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Eye, Plus, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useStores } from '@/features/stores/hooks/use-stores';
import { useT } from '@/lib/i18n';
import { formatShortDate } from '@/lib/format';
import { useTransfers } from '../hooks/use-transfers';

const STATUS_BADGE: Record<string, string> = {
  DRAFT: 'bg-slate-100 text-slate-800',
  IN_TRANSIT: 'bg-amber-100 text-amber-800',
  COMPLETED: 'bg-emerald-100 text-emerald-800',
  CANCELLED: 'bg-red-100 text-red-800',
};

export function TransfersPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [storeId, setStoreId] = useState('');
  const [status, setStatus] = useState('');
  const [page, setPage] = useState(1);

  const { data: stores = [] } = useStores();
  const { data, isLoading } = useTransfers({
    search: search || undefined,
    store_id: storeId || undefined,
    status: status || undefined,
    page,
    limit: 15,
  });

  const items = data?.items || [];
  const meta = data?.meta;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Transfer Stok Antar Toko', 'Inter-Store Stock Transfers')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Pindahkan stok produk dari satu cabang ke cabang lainnya dalam bisnis yang sama.', 'Move product stock between branches within the same business.')}
          </p>
        </div>
        <Link to="/app/stock-transfers/create">
          <Button>
            <Plus className="h-4 w-4 mr-2" />
            {tr('Buat Transfer Stok', 'Create Stock Transfer')}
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
                placeholder={tr('Cari nomor transfer...', 'Search transfer number...')}
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>

            <div className="flex flex-wrap gap-2">
              <select
                value={storeId}
                onChange={(e) => {
                  setStoreId(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">{tr('Semua Toko', 'All Stores')}</option>
                {stores.map((s) => (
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
                <option value="IN_TRANSIT">IN_TRANSIT</option>
                <option value="COMPLETED">COMPLETED</option>
                <option value="CANCELLED">CANCELLED</option>
              </select>
            </div>
          </div>
        </CardHeader>

        <CardContent>
          {isLoading ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat daftar transfer stok...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Belum ada transfer stok.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">{tr('No. Transfer', 'Transfer No.')}</th>
                    <th className="py-2 pr-3">{tr('Tanggal', 'Date')}</th>
                    <th className="py-2 pr-3">{tr('Dari Toko', 'From Store')}</th>
                    <th className="py-2 pr-3">{tr('Ke Toko', 'To Store')}</th>
                    <th className="py-2 pr-3 text-right">{tr('Item', 'Items')}</th>
                    <th className="py-2 pr-3">Status</th>
                    <th className="py-2 text-right">{tr('Aksi', 'Actions')}</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((t) => (
                    <tr key={t.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs font-medium">
                        <Link to={`/app/stock-transfers/${t.id}`} className="text-primary hover:underline">
                          {t.transfer_number}
                        </Link>
                      </td>
                      <td className="py-2.5 pr-3">{formatShortDate(t.transfer_date)}</td>
                      <td className="py-2.5 pr-3">{t.from_store_name}</td>
                      <td className="py-2.5 pr-3">{t.to_store_name}</td>
                      <td className="py-2.5 pr-3 text-right">{t.item_count}</td>
                      <td className="py-2.5 pr-3">
                        <span
                          className={`inline-flex rounded px-2 py-0.5 text-xs font-medium ${
                            STATUS_BADGE[t.status] || 'bg-muted'
                          }`}
                        >
                          {t.status}
                        </span>
                      </td>
                      <td className="py-2.5 text-right">
                        <Link to={`/app/stock-transfers/${t.id}`}>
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
