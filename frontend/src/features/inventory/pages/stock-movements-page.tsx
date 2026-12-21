import { useState } from 'react';
import { Link } from 'react-router-dom';
import { ArrowLeft, History, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { formatQuantity } from '@/lib/format';
import { useInventoryList, useStockMovements } from '../hooks/use-inventory';

export function StockMovementsPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [productId, setProductId] = useState('');
  const [movementType, setMovementType] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [sortDir, setSortDir] = useState<'desc' | 'asc'>('desc');
  const [page, setPage] = useState(1);

  const inventoryQuery = useInventoryList({ page: 1, limit: 100 });
  const movementsQuery = useStockMovements({
    search: search || undefined,
    product_id: productId || undefined,
    movement_type: movementType || undefined,
    start_date: startDate || undefined,
    end_date: endDate || undefined,
    sort_dir: sortDir,
    page,
    limit: 20,
  });

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <div className="flex items-center gap-3">
        <Button asChild variant="ghost" size="icon">
          <Link to="/app/inventory">
            <ArrowLeft className="h-4 w-4" />
          </Link>
        </Button>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Riwayat Pergerakan Stok', 'Stock Movement History')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Catatan append-only seluruh perubahan stok (Stock In, Stock Out, Adjustment)', 'Append-only log of all stock changes (Stock In, Stock Out, Adjustment)')}
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <History className="h-4 w-4" />
            <span>{tr('Filter Riwayat', 'Filter History')}</span>
          </CardTitle>
          <div className="flex flex-wrap gap-2 pt-2">
            <div className="relative flex-1 min-w-[180px]">
              <Search className="h-4 w-4 absolute left-2.5 top-2.5 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder={tr('Cari nama produk / SKU...', 'Search product name / SKU...')}
                className="w-full pl-8 pr-3 py-1.5 rounded-md border border-input bg-background text-sm"
              />
            </div>

            <select
              value={productId}
              onChange={(e) => {
                setProductId(e.target.value);
                setPage(1);
              }}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            >
              <option value="">{tr('Semua Produk', 'All Products')}</option>
              {inventoryQuery.data?.data.map((i) => (
                <option key={i.product_id} value={i.product_id}>
                  {i.product_name}
                </option>
              ))}
            </select>

            <select
              value={movementType}
              onChange={(e) => {
                setMovementType(e.target.value);
                setPage(1);
              }}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            >
              <option value="">{tr('Semua Tipe', 'All Types')}</option>
              <option value="STOCK_IN">STOCK_IN</option>
              <option value="STOCK_OUT">STOCK_OUT</option>
              <option value="ADJUSTMENT">ADJUSTMENT</option>
              <option value="SALE">SALE</option>
              <option value="SALE_VOID">SALE_VOID</option>
            </select>

            <input
              type="date"
              value={startDate}
              onChange={(e) => {
                setStartDate(e.target.value);
                setPage(1);
              }}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
              aria-label="Tanggal mulai"
            />
            <input
              type="date"
              value={endDate}
              onChange={(e) => {
                setEndDate(e.target.value);
                setPage(1);
              }}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
              aria-label="Tanggal akhir"
            />

            <select
              value={sortDir}
              onChange={(e) => setSortDir(e.target.value as 'asc' | 'desc')}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            >
              <option value="desc">{tr('Terbaru', 'Newest')}</option>
              <option value="asc">{tr('Terlama', 'Oldest')}</option>
            </select>
          </div>
        </CardHeader>
        <CardContent>
          {movementsQuery.isLoading && (
            <p className="text-sm text-muted-foreground">Memuat riwayat stok...</p>
          )}
          {movementsQuery.isError && (
            <p className="text-sm text-destructive">{getApiErrorMessage(movementsQuery.error)}</p>
          )}
          {movementsQuery.data && movementsQuery.data.data.length === 0 && (
            <p className="text-sm text-muted-foreground py-6 text-center">
              Belum ada pergerakan stok tercatat.
            </p>
          )}
          {movementsQuery.data && movementsQuery.data.data.length > 0 && (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-4">Waktu</th>
                      <th className="py-2 pr-4">Produk</th>
                      <th className="py-2 pr-4">Tipe</th>
                      <th className="py-2 pr-4">Perubahan</th>
                      <th className="py-2 pr-4">Sebelum → Sesudah</th>
                      <th className="py-2 pr-4">Catatan</th>
                      <th className="py-2">User</th>
                    </tr>
                  </thead>
                  <tbody>
                    {movementsQuery.data.data.map((m) => (
                      <tr key={m.id} className="border-b last:border-0">
                        <td className="py-3 pr-4 text-xs text-muted-foreground whitespace-nowrap">
                          {new Date(m.created_at).toLocaleString('id-ID')}
                        </td>
                        <td className="py-3 pr-4">
                          <div className="font-medium">{m.product_name}</div>
                          <div className="text-xs font-mono text-muted-foreground">
                            {m.sku || '-'}
                          </div>
                        </td>
                        <td className="py-3 pr-4">
                          <span className="rounded bg-secondary px-2 py-0.5 text-xs font-mono font-medium">
                            {m.movement_type}
                          </span>
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs font-semibold">
                          {Number(m.difference) > 0
                            ? `+${formatQuantity(m.difference)}`
                            : formatQuantity(m.difference)}{' '}
                          {m.unit}
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs">
                          {formatQuantity(m.quantity_before)} → {formatQuantity(m.quantity_after)}
                        </td>
                        <td className="py-3 pr-4 text-xs text-muted-foreground max-w-xs">
                          {m.notes || '-'}
                        </td>
                        <td className="py-3 text-xs">{m.created_by_name}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {movementsQuery.data.meta.total_pages > 1 && (
                <div className="flex items-center justify-between pt-4 text-sm">
                  <span className="text-muted-foreground">
                    Halaman {movementsQuery.data.meta.page} dari{' '}
                    {movementsQuery.data.meta.total_pages}
                  </span>
                  <div className="space-x-2">
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={page <= 1}
                      onClick={() => setPage((p) => p - 1)}
                    >
                      Sebelumnya
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={page >= movementsQuery.data.meta.total_pages}
                      onClick={() => setPage((p) => p + 1)}
                    >
                      Berikutnya
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
