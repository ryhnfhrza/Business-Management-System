import { Link, useParams } from 'react-router-dom';
import { ArrowLeft, Pencil } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { formatRupiah } from '@/lib/format';
import { formatQuantity } from '@/lib/format';
import { useMe } from '@/features/auth/hooks/use-auth';
import { ProductImage } from '../components/product-image';
import { useProduct } from '../hooks/use-products';

export function ProductDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: me } = useMe();
  const canUpdate = me?.active_permissions?.includes('product.update');
  const { data: product, isLoading, isError, error } = useProduct(id);

  if (isLoading) {
    return <p className="text-sm text-muted-foreground">Memuat detail produk...</p>;
  }

  if (isError || !product) {
    return (
      <div className="max-w-2xl mx-auto space-y-4">
        <p className="text-sm text-destructive">{getApiErrorMessage(error)}</p>
        <Button asChild variant="outline">
          <Link to="/app/products">Kembali ke Daftar Produk</Link>
        </Button>
      </div>
    );
  }

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div className="flex items-center justify-between gap-3">
        <div className="flex items-center gap-3">
          <Button asChild variant="ghost" size="icon">
            <Link to="/app/products">
              <ArrowLeft className="h-4 w-4" />
            </Link>
          </Button>
          <div>
            <h1 className="text-2xl font-bold tracking-tight">{product.name}</h1>
            <p className="text-sm text-muted-foreground">
              Kategori: {product.category_name || 'Tanpa Kategori'}
            </p>
          </div>
        </div>
        {canUpdate && (
          <Button asChild>
            <Link to={`/app/products/${product.id}/edit`}>
              <Pencil className="h-4 w-4 mr-2" />
              Edit Produk
            </Link>
          </Button>
        )}
      </div>

      <Card>
        <CardHeader className="flex flex-row items-center gap-4">
          <ProductImage src={product.image_url} alt={product.name} className="h-20 w-20 shrink-0" />
          <div>
            <CardTitle>{product.name}</CardTitle>
            <CardDescription>
              Status: <span className="font-semibold">{product.status}</span>
            </CardDescription>
          </div>
        </CardHeader>
        <CardContent className="grid gap-4 sm:grid-cols-2 text-sm">
          <div>
            <div className="text-muted-foreground">SKU</div>
            <div className="font-mono">{product.sku || '-'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Barcode</div>
            <div className="font-mono">{product.barcode || '-'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Harga Modal</div>
            <div className="font-medium">{formatRupiah(product.purchase_price)}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Harga Jual</div>
            <div className="font-semibold text-base">{formatRupiah(product.selling_price)}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Satuan</div>
            <div>{product.unit}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Stok Tersedia (Read-Only)</div>
            <div className="font-mono">
              {formatQuantity(product.stock_quantity)} {product.unit} (Min:{' '}
              {formatQuantity(product.minimum_stock)})
            </div>
          </div>
          <div className="sm:col-span-2">
            <div className="text-muted-foreground">Deskripsi</div>
            <div>{product.description || '-'}</div>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
