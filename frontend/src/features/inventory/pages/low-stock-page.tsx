import { useState } from 'react';
import { Link } from 'react-router-dom';
import { AlertTriangle, ArrowDownCircle, ArrowLeft, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { formatQuantity } from '@/lib/format';
import { useLowStockList } from '../hooks/use-inventory';

export function LowStockPage() {
  const [search, setSearch] = useState('');
  const [page, setPage] = useState(1);

  const lowStockQuery = useLowStockList({
    search: search || undefined,
    page,
    limit: 20,
  });

  return (
    <div className="max-w-5xl mx-auto space-y-6">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Button asChild variant="ghost" size="icon">
            <Link to="/app/inventory">
              <ArrowLeft className="h-4 w-4" />
            </Link>
          </Button>
          <div>
            <h1 className="text-2xl font-bold tracking-tight flex items-center gap-2">
              <AlertTriangle className="h-6 w-6 text-amber-500" />
              <span>Produk Stok Rendah</span>
            </h1>
            <p className="text-sm text-muted-foreground">
              Produk aktif dengan stok saat ini kurang dari atau sama dengan minimum stok
            </p>
          </div>
        </div>
        <Button asChild size="sm">
          <Link to="/app/inventory/stock-in">
            <ArrowDownCircle className="h-4 w-4 mr-1.5" />
            Tambah Stok (Stock In)
          </Link>
        </Button>
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
            <CardTitle>Daftar Low Stock</CardTitle>
            <div className="relative w-full sm:w-64">
              <Search className="h-4 w-4 absolute left-2.5 top-2.5 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder="Cari produk atau SKU..."
                className="w-full pl-8 pr-3 py-1.5 rounded-md border border-input bg-background text-sm"
              />
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {lowStockQuery.isLoading && (
            <p className="text-sm text-muted-foreground">Memuat daftar low stock...</p>
          )}
          {lowStockQuery.isError && (
            <p className="text-sm text-destructive">{getApiErrorMessage(lowStockQuery.error)}</p>
          )}
          {lowStockQuery.data && lowStockQuery.data.data.length === 0 && (
            <p className="text-sm text-muted-foreground py-6 text-center">
              Semua produk aktif berada di atas batas minimum stok.
            </p>
          )}
          {lowStockQuery.data && lowStockQuery.data.data.length > 0 && (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-4">Produk</th>
                      <th className="py-2 pr-4">SKU</th>
                      <th className="py-2 pr-4">Stok Saat Ini</th>
                      <th className="py-2 pr-4">Minimum Stok</th>
                      <th className="py-2">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    {lowStockQuery.data.data.map((item) => (
                      <tr key={item.id} className="border-b last:border-0">
                        <td className="py-3 pr-4 font-medium">
                          {item.product_name}{' '}
                          <span className="text-xs text-muted-foreground">({item.unit})</span>
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs">{item.sku || '-'}</td>
                        <td className="py-3 pr-4 font-mono font-semibold text-destructive">
                          {formatQuantity(item.quantity)}
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs">{formatQuantity(item.minimum_stock)}</td>
                        <td className="py-3">
                          {item.is_out_of_stock ? (
                            <span className="rounded bg-destructive/10 text-destructive px-2 py-0.5 text-xs font-medium">
                              OUT OF STOCK
                            </span>
                          ) : (
                            <span className="rounded bg-amber-500/15 text-amber-700 px-2 py-0.5 text-xs font-medium">
                              LOW STOCK
                            </span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {lowStockQuery.data.meta.total_pages > 1 && (
                <div className="flex items-center justify-between pt-4 text-sm">
                  <span className="text-muted-foreground">
                    Halaman {lowStockQuery.data.meta.page} dari{' '}
                    {lowStockQuery.data.meta.total_pages}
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
                      disabled={page >= lowStockQuery.data.meta.total_pages}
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
