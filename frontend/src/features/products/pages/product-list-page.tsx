import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Eye, PackagePlus, Pencil, Search, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { formatQuantity, formatRupiah } from '@/lib/format';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useCategories } from '@/features/categories/hooks/use-categories';
import type { ProductDTO } from '../api/product-api';
import { ProductImage } from '../components/product-image';
import { useDeleteProduct, useProducts } from '../hooks/use-products';

export function ProductListPage() {
  const { tr } = useT();
  const { data: me } = useMe();
  const perms = me?.active_permissions || [];
  const canCreate = perms.includes('product.create');
  const canUpdate = perms.includes('product.update');
  const canDelete = perms.includes('product.delete');

  const [search, setSearch] = useState('');
  const [categoryId, setCategoryId] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [sortBy, setSortBy] = useState('');
  const [page, setPage] = useState(1);
  const [confirmDeactivate, setConfirmDeactivate] = useState<ProductDTO | null>(null);

  const productsQuery = useProducts({
    search: search || undefined,
    category_id: categoryId || undefined,
    status: statusFilter || undefined,
    sort_by: sortBy || undefined,
    page,
    limit: 20,
  });
  const categoriesQuery = useCategories({ page: 1, limit: 100 });
  const deleteMutation = useDeleteProduct();

  const handleDeactivate = async () => {
    if (!confirmDeactivate) return;
    await deleteMutation.mutateAsync(confirmDeactivate.id);
    setConfirmDeactivate(null);
  };

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Daftar Produk', 'Product List')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Kelola katalog produk, SKU, barcode, dan harga', 'Manage product catalog, SKU, barcode, and pricing')}
          </p>
        </div>
        {canCreate && (
          <Button asChild>
            <Link to="/app/products/create">
              <PackagePlus className="h-4 w-4 mr-2" />
              {tr('Tambah Produk', 'Add Product')}
            </Link>
          </Button>
        )}
      </div>

      <Card>
        <CardHeader>
          <div className="flex flex-wrap gap-2">
            <div className="relative flex-1 min-w-[200px]">
              <Search className="h-4 w-4 absolute left-3 top-3 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder={tr('Cari nama, SKU, atau barcode...', 'Search name, SKU, or barcode...')}
                className="h-10 w-full pl-9 pr-3 py-2 rounded-lg border border-input bg-card text-sm"
              />
            </div>

            <select
              aria-label="Filter kategori"
              value={categoryId}
              onChange={(e) => {
                setCategoryId(e.target.value);
                setPage(1);
              }}
              className="h-10 rounded-lg border border-input bg-card px-3 py-2 text-sm"
            >
              <option value="">{tr('Semua Kategori', 'All Categories')}</option>
              {categoriesQuery.data?.data.map((cat) => (
                <option key={cat.id} value={cat.id}>
                  {cat.name}
                </option>
              ))}
            </select>

            <select
              aria-label="Filter status"
              value={statusFilter}
              onChange={(e) => {
                setStatusFilter(e.target.value);
                setPage(1);
              }}
              className="h-10 rounded-lg border border-input bg-card px-3 py-2 text-sm"
            >
              <option value="">{tr('Semua Status', 'All Status')}</option>
              <option value="ACTIVE">ACTIVE</option>
              <option value="INACTIVE">INACTIVE</option>
            </select>

            <select
              aria-label="Urutkan produk"
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value)}
              className="h-10 rounded-lg border border-input bg-card px-3 py-2 text-sm"
            >
              <option value="">Urutkan: Nama A-Z</option>
              <option value="name_desc">Nama Z-A</option>
              <option value="price_asc">Harga Termurah</option>
              <option value="price_desc">Harga Termahal</option>
              <option value="newest">Terbaru</option>
            </select>
          </div>
        </CardHeader>
        <CardContent>
          {productsQuery.isLoading && (
            <p className="text-sm text-muted-foreground">Memuat daftar produk...</p>
          )}
          {productsQuery.isError && (
            <p className="text-sm text-destructive">{getApiErrorMessage(productsQuery.error)}</p>
          )}
          {productsQuery.data && productsQuery.data.data.length === 0 && (
            <div className="text-center py-8 space-y-2">
              <p className="text-sm text-muted-foreground">Belum ada produk ditemukan.</p>
              {canCreate && (
                <Button asChild size="sm" variant="outline">
                  <Link to="/app/products/create">Tambah Produk Pertama</Link>
                </Button>
              )}
            </div>
          )}
          {productsQuery.data && productsQuery.data.data.length > 0 && (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-4">{tr('Produk', 'Product')}</th>
                      <th className="py-2 pr-4">SKU / Barcode</th>
                      <th className="py-2 pr-4">{tr('Kategori', 'Category')}</th>
                      <th className="py-2 pr-4">{tr('Harga Jual', 'Selling Price')}</th>
                      <th className="py-2 pr-4">{tr('Stok', 'Stock')}</th>
                      <th className="py-2 pr-4">Status</th>
                      <th className="py-2 text-right">{tr('Aksi', 'Actions')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {productsQuery.data.data.map((p) => (
                      <tr key={p.id} className="border-b last:border-0">
                        <td className="py-3 pr-4">
                          <div className="flex items-center gap-3">
                            <ProductImage src={p.image_url} alt={p.name} className="h-10 w-10 shrink-0" />
                            <div>
                              <Link
                                to={`/app/products/${p.id}`}
                                className="font-medium hover:underline"
                              >
                                {p.name}
                              </Link>
                              <div className="text-xs text-muted-foreground">{p.unit}</div>
                            </div>
                          </div>
                        </td>
                        <td className="py-3 pr-4 font-mono text-xs">
                          <div>{p.sku || '-'}</div>
                          {p.barcode && <div className="text-muted-foreground">{p.barcode}</div>}
                        </td>
                        <td className="py-3 pr-4">{p.category_name || '-'}</td>
                        <td className="py-3 pr-4 font-medium tabular-nums">{formatRupiah(p.selling_price)}</td>
                        <td className="py-3 pr-4 font-mono text-xs tabular-nums">{formatQuantity(p.stock_quantity)}</td>
                        <td className="py-3 pr-4">
                          <span
                            className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${
                              p.status === 'ACTIVE'
                                ? 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300'
                                : 'bg-destructive/10 text-destructive'
                            }`}
                          >
                            {p.status}
                          </span>
                        </td>
                        <td className="py-3 text-right space-x-1 whitespace-nowrap">
                          <Button asChild size="sm" variant="ghost">
                            <Link to={`/app/products/${p.id}`} aria-label={`Detail ${p.name}`}>
                              <Eye className="h-4 w-4" />
                            </Link>
                          </Button>
                          {canUpdate && (
                            <Button asChild size="sm" variant="ghost">
                              <Link to={`/app/products/${p.id}/edit`} aria-label={`Edit ${p.name}`}>
                                <Pencil className="h-4 w-4" />
                              </Link>
                            </Button>
                          )}
                          {canDelete && p.status === 'ACTIVE' && (
                            <Button
                              size="sm"
                              variant="ghost"
                              className="text-destructive"
                              onClick={() => setConfirmDeactivate(p)}
                              aria-label={`Nonaktifkan ${p.name}`}
                            >
                              <Trash2 className="h-4 w-4" />
                            </Button>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {productsQuery.data.meta.total_pages > 1 && (
                <div className="flex items-center justify-between pt-4 text-sm">
                  <span className="text-muted-foreground">
                    Halaman {productsQuery.data.meta.page} dari {productsQuery.data.meta.total_pages}{' '}
                    (Total {productsQuery.data.meta.total} produk)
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
                      disabled={page >= productsQuery.data.meta.total_pages}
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

      {confirmDeactivate && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Nonaktifkan Produk?</CardTitle>
              <CardDescription>
                Produk <strong>{confirmDeactivate.name}</strong> akan diubah menjadi INACTIVE dan
                tidak dapat dijual pada transaksi baru.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex justify-end gap-2">
              <Button variant="outline" onClick={() => setConfirmDeactivate(null)}>
                Batal
              </Button>
              <Button
                variant="destructive"
                disabled={deleteMutation.isPending}
                onClick={handleDeactivate}
              >
                {deleteMutation.isPending ? 'Memproses...' : 'Ya, Nonaktifkan'}
              </Button>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
