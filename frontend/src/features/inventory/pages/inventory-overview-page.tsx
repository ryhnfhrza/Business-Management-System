import { useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertTriangle, ArrowDownCircle, ArrowUpCircle, ClipboardCheck, History, Package, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { PageHeader } from '@/components/ui/page-header';
import { useT } from '@/lib/i18n';
import { getApiErrorMessage } from '@/lib/api-client';
import { formatQuantity } from '@/lib/format';
import { useInventoryList, useInventorySummary } from '../hooks/use-inventory';

export function InventoryOverviewPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);

  const summaryQuery = useInventorySummary();
  const listQuery = useInventoryList({
    search: search || undefined,
    page,
    limit: 20,
  });

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <PageHeader
        title={tr('Manajemen Inventori', 'Inventory Management')}
        description={tr('Pantau stok produk, lakukan Stock In, Stock Out, dan Adjustment', 'Monitor product stock, Stock In, Stock Out, and Adjustments')}
        actions={
          <>
            <Button asChild size="sm">
              <Link to="/app/inventory/stock-in">
                <ArrowDownCircle className="h-4 w-4" />
                Stock In
              </Link>
            </Button>
            <Button asChild size="sm" variant="outline">
              <Link to="/app/inventory/stock-out">
                <ArrowUpCircle className="h-4 w-4" />
                Stock Out
              </Link>
            </Button>
            <Button asChild size="sm" variant="outline">
              <Link to="/app/inventory/adjustments">
                <ClipboardCheck className="h-4 w-4" />
                Adjustment
              </Link>
            </Button>
            <Button asChild size="sm" variant="ghost">
              <Link to="/app/inventory/movements">
                <History className="h-4 w-4" />
                {tr('Riwayat', 'History')}
              </Link>
            </Button>
          </>
        }
      />

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground flex items-center justify-between">
              <span>{tr('Total Produk Aktif', 'Total Active Products')}</span>
              <Package className="h-4 w-4" />
            </CardTitle>
          </CardHeader>
          <CardContent className="text-2xl font-semibold tabular-nums">
            {summaryQuery.data?.total_products ?? '-'}
          </CardContent>
        </Card>

        <Card variant="aloe">
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-black/75">
              {tr('Stok Tersedia', 'In Stock')}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-2xl font-semibold tabular-nums text-black">
            {summaryQuery.data?.in_stock_count ?? '-'}
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground flex items-center justify-between">
              <span>{tr('Stok Rendah', 'Low Stock')}</span>
              <AlertTriangle className="h-4 w-4 text-amber-500" />
            </CardTitle>
          </CardHeader>
          <CardContent className="flex items-baseline justify-between">
            <span className="text-2xl font-bold text-amber-600">
              {summaryQuery.data?.low_stock_count ?? '-'}
            </span>
            <Link to="/app/inventory/low-stock" className="text-xs text-primary hover:underline">
              Lihat daftar
            </Link>
          </CardContent>
        </Card>

        <Card>
          <CardHeader className="pb-2">
            <CardTitle className="text-sm font-medium text-muted-foreground">
              Stok Habis (0)
            </CardTitle>
          </CardHeader>
          <CardContent className="text-2xl font-bold text-destructive">
            {summaryQuery.data?.out_of_stock_count ?? '-'}
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <CardTitle>Daftar Stok Produk</CardTitle>
            <div className="relative w-full sm:w-72">
              <Search className="h-4 w-4 absolute left-2.5 top-2.5 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari nama produk, SKU, barcode..."
                className="w-full pl-8 pr-3 py-1.5 rounded-md border border-input bg-background text-sm"
              />
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {listQuery.isLoading && (
            <p className="text-sm text-muted-foreground">Memuat data inventori...</p>
          )}
          {listQuery.isError && (
            <p className="text-sm text-destructive">{getApiErrorMessage(listQuery.error)}</p>
          )}
          {listQuery.data && listQuery.data.data.length === 0 && (
            <p className="text-sm text-muted-foreground py-6 text-center">
              Tidak ada produk ditemukan.
            </p>
          )}
          {listQuery.data && listQuery.data.data.length > 0 && (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-4">Produk</th>
                      <th className="py-2 pr-4">SKU</th>
                      <th className="py-2 pr-4">Stok Saat Ini</th>
                      <th className="py-2 pr-4">Minimum Stok</th>
                      <th className="py-2 pr-4">Status Stok</th>
                    </tr>
                  </thead>
                  <tbody>
                    {listQuery.data.data.map((item) => (
                      <tr key={item.id} className="border-b last:border-0">
                        <td className="py-3 pr-4 font-medium">
                          {item.product_name}{' '}
                          <span className="text-xs text-muted-foreground">({item.unit})</span>
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs">{item.sku || '-'}</td>
                        <td className="py-3 pr-4 font-mono font-semibold">{formatQuantity(item.quantity)}</td>
                        <td className="py-3 pr-4 font-mono text-xs">{formatQuantity(item.minimum_stock)}</td>
                        <td className="py-3 pr-4">
                          {item.is_out_of_stock ? (
                            <span className="rounded bg-destructive/10 text-destructive px-2 py-0.5 text-xs font-medium">
                              OUT OF STOCK
                            </span>
                          ) : item.is_low_stock ? (
                            <span className="rounded bg-amber-500/15 text-amber-700 px-2 py-0.5 text-xs font-medium">
                              LOW STOCK
                            </span>
                          ) : (
                            <span className="rounded bg-emerald-500/10 text-emerald-700 px-2 py-0.5 text-xs font-medium">
                              AMAN
                            </span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {listQuery.data.meta.total_pages > 1 && (
                <div className="flex items-center justify-between pt-4 text-sm">
                  <span className="text-muted-foreground">
                    Halaman {listQuery.data.meta.page} dari {listQuery.data.meta.total_pages}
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
                      disabled={page >= listQuery.data.meta.total_pages}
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
