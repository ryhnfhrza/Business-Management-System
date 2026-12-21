import { useEffect, useState } from 'react';
import { Link, useNavigate, useParams } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, ArrowLeft, Camera, Plus } from 'lucide-react';
import { BarcodeScannerModal } from '@/components/ui/barcode-scanner-modal';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { getApiErrorMessage } from '@/lib/api-client';
import { useCategories, useCreateCategory } from '@/features/categories/hooks/use-categories';
import { ProductImage } from '../components/product-image';
import { useCreateProduct, useProduct, useUpdateProduct } from '../hooks/use-products';

const productSchema = z.object({
  name: z.string().min(1, 'Nama produk wajib diisi').max(150, 'Maksimal 150 karakter'),
  category_id: z.string().optional(),
  sku: z.string().max(100).optional(),
  barcode: z.string().max(100).optional(),
  description: z.string().optional(),
  image_url: z
    .string()
    .refine(
      (val) => !val || /^https?:\/\/.+/.test(val),
      'URL gambar harus diawali http:// atau https://',
    )
    .optional(),
  purchase_price: z.coerce
    .number()
    .int('Harga modal harus bilangan bulat Rupiah')
    .min(0, 'Harga modal tidak boleh negatif'),
  selling_price: z.coerce
    .number()
    .int('Harga jual harus bilangan bulat Rupiah')
    .min(0, 'Harga jual tidak boleh negatif'),
  unit: z.string().min(1, 'Satuan wajib diisi').max(30, 'Maksimal 30 karakter'),
  minimum_stock: z
    .string()
    .regex(/^\d+(\.\d{1,3})?$/, 'Minimum stok harus angka non-negatif')
    .optional()
    .or(z.literal('')),
  status: z.enum(['ACTIVE', 'INACTIVE']).optional(),
});

type ProductFormValues = z.infer<typeof productSchema>;

export function ProductFormPage() {
  const { id } = useParams<{ id: string }>();
  const isEdit = Boolean(id);
  const navigate = useNavigate();

  const productQuery = useProduct(id);
  const categoriesQuery = useCategories({ status: 'ACTIVE', page: 1, limit: 100 });
  const createCatMutation = useCreateCategory();
  const createMutation = useCreateProduct();
  const updateMutation = useUpdateProduct();

  const [scannerOpen, setScannerOpen] = useState(false);
  const [newCatOpen, setNewCatOpen] = useState(false);
  const [newCatName, setNewCatName] = useState('');

  const {
    register,
    handleSubmit,
    reset,
    watch,
    setValue,
    getValues,
    formState: { errors },
  } = useForm<ProductFormValues>({
    resolver: zodResolver(productSchema),
    defaultValues: {
      unit: 'pcs',
      purchase_price: 0,
      selling_price: 0,
      minimum_stock: '0',
      status: 'ACTIVE',
    },
  });

  useEffect(() => {
    if (isEdit && productQuery.data) {
      const p = productQuery.data;
      reset({
        name: p.name,
        category_id: p.category_id || '',
        sku: p.sku || '',
        barcode: p.barcode || '',
        description: p.description || '',
        image_url: p.image_url || '',
        purchase_price: p.purchase_price,
        selling_price: p.selling_price,
        unit: p.unit,
        minimum_stock: p.minimum_stock,
        status: p.status,
      });
    }
  }, [isEdit, productQuery.data, reset]);

  const previewUrl = watch('image_url');
  const activeError = createMutation.error || updateMutation.error;

  const onSubmit = async (vals: ProductFormValues) => {
    try {
      const payload = {
        name: vals.name,
        category_id: vals.category_id || null,
        sku: vals.sku || null,
        barcode: vals.barcode || null,
        description: vals.description || undefined,
        image_url: vals.image_url || null,
        purchase_price: vals.purchase_price,
        selling_price: vals.selling_price,
        unit: vals.unit,
        minimum_stock: vals.minimum_stock || '0',
      };

      if (isEdit && id) {
        await updateMutation.mutateAsync({
          id,
          payload: { ...payload, status: vals.status || 'ACTIVE' },
        });
        navigate(`/app/products/${id}`);
      } else {
        const created = await createMutation.mutateAsync(payload);
        navigate(`/app/products/${created.id}`);
      }
    } catch {
      // Handled via activeError
    }
  };

  if (isEdit && productQuery.isLoading) {
    return <p className="text-sm text-muted-foreground">Memuat data produk...</p>;
  }

  return (
    <div className="max-w-3xl mx-auto space-y-6">
      <div className="flex items-center gap-3">
        <Button asChild variant="ghost" size="icon">
          <Link to="/app/products">
            <ArrowLeft className="h-4 w-4" />
          </Link>
        </Button>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">
            {isEdit ? 'Edit Produk' : 'Tambah Produk Baru'}
          </h1>
          <p className="text-sm text-muted-foreground">
            {isEdit
              ? 'Perbarui informasi produk (stok dikelola terpisah di menu Inventory)'
              : 'Produk baru otomatis mendapatkan record inventory awal bernilai 0 pada toko utama'}
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Informasi Produk</CardTitle>
          <CardDescription>Gunakan nominal Rupiah penuh tanpa desimal</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
            {activeError && (
              <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                <span>{getApiErrorMessage(activeError)}</span>
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1">
                <label className="text-sm font-medium">Nama Produk *</label>
                <input
                  {...register('name')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  placeholder="Kopi Susu Gula Aren"
                />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>

              <div className="space-y-1">
                <div className="flex items-center justify-between">
                  <label className="text-sm font-medium">Kategori</label>
                  <button
                    type="button"
                    onClick={() => setNewCatOpen(true)}
                    className="inline-flex items-center gap-1 text-xs font-medium text-foreground underline underline-offset-2 hover:opacity-75"
                  >
                    <Plus className="h-3 w-3" /> Buat Kategori
                  </button>
                </div>
                <select
                  {...register('category_id')}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                >
                  <option value="">Tanpa Kategori</option>
                  {categoriesQuery.data?.data.map((cat) => (
                    <option key={cat.id} value={cat.id}>
                      {cat.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1">
                <div className="flex items-center justify-between">
                  <label className="text-sm font-medium">SKU (Opsional)</label>
                  <button
                    type="button"
                    onClick={() => {
                      const bc = getValues('barcode')?.trim();
                      if (bc) setValue('sku', bc);
                    }}
                    className="text-xs font-medium text-muted-foreground hover:text-foreground underline underline-offset-2"
                  >
                    Samakan dengan Barcode
                  </button>
                </div>
                <input
                  {...register('sku')}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm font-mono"
                  placeholder="KOP-001"
                />
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Barcode (Opsional — USB/BT/Kamera)</label>
                <div className="flex gap-2">
                  <input
                    {...register('barcode')}
                    onKeyDown={(e) => {
                      if (e.key === 'Enter') e.preventDefault();
                    }}
                    className="flex h-11 flex-1 rounded-md border border-border bg-card px-3 py-2 text-sm font-mono"
                    placeholder="8991234567890"
                  />
                  <Button
                    type="button"
                    variant="outline"
                    size="icon"
                    title="Scan Barcode via Kamera"
                    aria-label="Scan Barcode via Kamera"
                    onClick={() => setScannerOpen(true)}
                  >
                    <Camera className="h-4 w-4" />
                  </Button>
                </div>
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-3">
              <div className="space-y-1">
                <label className="text-sm font-medium">Harga Modal (Rp) *</label>
                <input
                  type="number"
                  {...register('purchase_price')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                />
                {errors.purchase_price && (
                  <p className="text-xs text-destructive">{errors.purchase_price.message}</p>
                )}
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Harga Jual (Rp) *</label>
                <input
                  type="number"
                  {...register('selling_price')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                />
                {errors.selling_price && (
                  <p className="text-xs text-destructive">{errors.selling_price.message}</p>
                )}
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Satuan *</label>
                <input
                  {...register('unit')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  placeholder="pcs / kg / cup"
                />
                {errors.unit && <p className="text-xs text-destructive">{errors.unit.message}</p>}
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div className="space-y-1">
                <label className="text-sm font-medium">Minimum Stok</label>
                <input
                  {...register('minimum_stock')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  placeholder="0"
                />
                {errors.minimum_stock && (
                  <p className="text-xs text-destructive">{errors.minimum_stock.message}</p>
                )}
              </div>

              {isEdit && (
                <div className="space-y-1">
                  <label className="text-sm font-medium">Status</label>
                  <select
                    {...register('status')}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  >
                    <option value="ACTIVE">ACTIVE</option>
                    <option value="INACTIVE">INACTIVE</option>
                  </select>
                </div>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium">URL Gambar Produk (Opsional)</label>
              <div className="flex items-center gap-3">
                <ProductImage src={previewUrl} alt="Preview" className="h-12 w-12 shrink-0" />
                <input
                  {...register('image_url')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  placeholder="https://example.com/product.jpg"
                />
              </div>
              {errors.image_url && (
                <p className="text-xs text-destructive">{errors.image_url.message}</p>
              )}
            </div>

            <div className="space-y-1">
              <label className="text-sm font-medium">Deskripsi (Opsional)</label>
              <textarea
                {...register('description')}
                rows={3}
                className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
              />
            </div>

            <div className="flex gap-2">
              <Button
                type="submit"
                disabled={createMutation.isPending || updateMutation.isPending}
              >
                {createMutation.isPending || updateMutation.isPending
                  ? 'Menyimpan...'
                  : isEdit
                    ? 'Simpan Perubahan'
                    : 'Buat Produk'}
              </Button>
              <Button asChild type="button" variant="outline">
                <Link to="/app/products">Batal</Link>
              </Button>
            </div>
          </form>
        </CardContent>
      </Card>

      <BarcodeScannerModal
        open={scannerOpen}
        onClose={() => setScannerOpen(false)}
        onDetected={(code) => {
          setValue('barcode', code);
          if (!getValues('sku')) {
            setValue('sku', code);
          }
        }}
      />

      {newCatOpen && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true">
          <Card className="w-full max-w-sm">
            <CardHeader>
              <CardTitle>Buat Kategori Baru</CardTitle>
              <CardDescription>Kategori langsung terpilih setelah dibuat</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {createCatMutation.isError && (
                <p className="text-xs text-destructive">{getApiErrorMessage(createCatMutation.error)}</p>
              )}
              <Input
                value={newCatName}
                onChange={(e) => setNewCatName(e.target.value)}
                placeholder="Nama kategori..."
              />
              <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" size="sm" onClick={() => setNewCatOpen(false)}>
                  Batal
                </Button>
                <Button
                  type="button"
                  size="sm"
                  disabled={newCatName.trim().length < 2 || createCatMutation.isPending}
                  onClick={async () => {
                    const created = await createCatMutation.mutateAsync({ name: newCatName.trim() });
                    setValue('category_id', created.id);
                    setNewCatName('');
                    setNewCatOpen(false);
                  }}
                >
                  {createCatMutation.isPending ? 'Menyimpan...' : 'Simpan'}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
