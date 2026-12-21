import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { AlertCircle, CheckCircle2, FolderPlus, Pencil, Search, Tags, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { useMe } from '@/features/auth/hooks/use-auth';
import type { CategoryDTO } from '../api/category-api';
import {
  useCategories,
  useCreateCategory,
  useDeleteCategory,
  useUpdateCategory,
} from '../hooks/use-categories';

const categorySchema = z.object({
  name: z.string().min(1, 'Nama kategori wajib diisi').max(100, 'Maksimal 100 karakter'),
  description: z.string().optional(),
  status: z.enum(['ACTIVE', 'INACTIVE']).optional(),
});

type CategoryValues = z.infer<typeof categorySchema>;

export function CategoriesPage() {
  const { tr } = useT();
  const { data: me } = useMe();
  const perms = me?.active_permissions || [];
  const canCreate = perms.includes('product.create');
  const canUpdate = perms.includes('product.update');
  const canDelete = perms.includes('product.delete');

  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(1);
  const [editing, setEditing] = useState<CategoryDTO | null>(null);
  const [confirmDeactivate, setConfirmDeactivate] = useState<CategoryDTO | null>(null);

  const listQuery = useCategories({ search: search || undefined, status: statusFilter || undefined, page, limit: 20 });
  const createMutation = useCreateCategory();
  const updateMutation = useUpdateCategory();
  const deleteMutation = useDeleteCategory();

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    formState: { errors },
  } = useForm<CategoryValues>({
    resolver: zodResolver(categorySchema),
    defaultValues: { status: 'ACTIVE' },
  });

  const startEdit = (cat: CategoryDTO) => {
    setEditing(cat);
    setValue('name', cat.name);
    setValue('description', cat.description || '');
    setValue('status', cat.status);
  };

  const cancelEdit = () => {
    setEditing(null);
    reset({ name: '', description: '', status: 'ACTIVE' });
  };

  const onSubmit = async (vals: CategoryValues) => {
    try {
      if (editing) {
        await updateMutation.mutateAsync({
          id: editing.id,
          payload: {
            name: vals.name,
            description: vals.description,
            status: vals.status || editing.status,
          },
        });
        cancelEdit();
      } else {
        await createMutation.mutateAsync({
          name: vals.name,
          description: vals.description,
        });
        reset({ name: '', description: '', status: 'ACTIVE' });
      }
    } catch {
      // Handled via mutation error state
    }
  };

  const handleDeactivate = async () => {
    if (!confirmDeactivate) return;
    await deleteMutation.mutateAsync(confirmDeactivate.id);
    setConfirmDeactivate(null);
  };

  const activeError = createMutation.error || updateMutation.error || deleteMutation.error;

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">{tr('Kategori Produk', 'Product Categories')}</h1>
        <p className="text-sm text-muted-foreground">
          {tr('Kelola pengelompokan produk bisnis Anda', 'Manage your business product categories')}
        </p>
      </div>

      <div className="grid gap-6 md:grid-cols-3">
        {(canCreate || (canUpdate && editing)) && (
          <Card className="md:col-span-1 h-fit">
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <FolderPlus className="h-5 w-5" />
                <span>{editing ? tr('Edit Kategori', 'Edit Category') : tr('Tambah Kategori', 'Add Category')}</span>
              </CardTitle>
              <CardDescription>
                {editing ? tr(`Mengubah kategori "${editing.name}"`, `Editing category "${editing.name}"`) : tr('Buat kategori baru untuk produk', 'Create a new product category')}
              </CardDescription>
            </CardHeader>
            <CardContent>
              <form onSubmit={handleSubmit(onSubmit)} className="space-y-3">
                {activeError && (
                  <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-xs text-destructive">
                    <AlertCircle className="h-4 w-4 shrink-0" />
                    <span>{getApiErrorMessage(activeError)}</span>
                  </div>
                )}

                {(createMutation.isSuccess || updateMutation.isSuccess) && !editing && (
                  <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-xs text-emerald-700">
                    <CheckCircle2 className="h-4 w-4 shrink-0" />
                    <span>Kategori berhasil disimpan.</span>
                  </div>
                )}

                <div className="space-y-1">
                  <label className="text-sm font-medium">{tr('Nama Kategori', 'Category Name')}</label>
                  <input
                    {...register('name')}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    placeholder="Contoh: Minuman"
                  />
                  {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
                </div>

                <div className="space-y-1">
                  <label className="text-sm font-medium">Deskripsi (Opsional)</label>
                  <textarea
                    {...register('description')}
                    rows={2}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    placeholder="Keterangan kategori..."
                  />
                </div>

                {editing && (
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

                <div className="flex gap-2">
                  <Button
                    type="submit"
                    className="flex-1"
                    disabled={createMutation.isPending || updateMutation.isPending}
                  >
                    {editing ? 'Simpan Perubahan' : 'Tambah Kategori'}
                  </Button>
                  {editing && (
                    <Button type="button" variant="outline" onClick={cancelEdit}>
                      Batal
                    </Button>
                  )}
                </div>
              </form>
            </CardContent>
          </Card>
        )}

        <Card className={canCreate || (canUpdate && editing) ? 'md:col-span-2' : 'md:col-span-3'}>
          <CardHeader>
            <div className="flex flex-col sm:flex-row sm:items-center justify-between gap-3">
              <CardTitle className="flex items-center gap-2">
                <Tags className="h-5 w-5" />
                <span>Daftar Kategori</span>
              </CardTitle>
              <div className="flex gap-2">
                <div className="relative">
                  <Search className="h-4 w-4 absolute left-2.5 top-2.5 text-muted-foreground" />
                  <input
                    value={search}
                    onChange={(e) => {
                      setSearch(e.target.value);
                      setPage(1);
                    }}
                    placeholder="Cari kategori..."
                    className="pl-8 pr-3 py-1.5 rounded-md border border-input bg-background text-sm w-44"
                  />
                </div>
                <select
                  value={statusFilter}
                  onChange={(e) => {
                    setStatusFilter(e.target.value);
                    setPage(1);
                  }}
                  className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
                >
                  <option value="">Semua Status</option>
                  <option value="ACTIVE">ACTIVE</option>
                  <option value="INACTIVE">INACTIVE</option>
                </select>
              </div>
            </div>
          </CardHeader>
          <CardContent>
            {listQuery.isLoading && (
              <p className="text-sm text-muted-foreground">Memuat kategori...</p>
            )}
            {listQuery.isError && (
              <p className="text-sm text-destructive">{getApiErrorMessage(listQuery.error)}</p>
            )}
            {listQuery.data && listQuery.data.data.length === 0 && (
              <p className="text-sm text-muted-foreground py-6 text-center">
                Belum ada kategori produk.
              </p>
            )}
            {listQuery.data && listQuery.data.data.length > 0 && (
              <>
                <div className="overflow-x-auto">
                  <table className="w-full text-sm">
                    <thead>
                      <tr className="border-b text-left text-muted-foreground">
                        <th className="py-2 pr-4">Nama</th>
                        <th className="py-2 pr-4">Produk</th>
                        <th className="py-2 pr-4">Status</th>
                        {(canUpdate || canDelete) && <th className="py-2 text-right">Aksi</th>}
                      </tr>
                    </thead>
                    <tbody>
                      {listQuery.data.data.map((cat) => (
                        <tr key={cat.id} className="border-b last:border-0">
                          <td className="py-3 pr-4">
                            <div className="font-medium">{cat.name}</div>
                            {cat.description && (
                              <div className="text-xs text-muted-foreground">{cat.description}</div>
                            )}
                          </td>
                          <td className="py-3 pr-4">{cat.product_count}</td>
                          <td className="py-3 pr-4">
                            <span
                              className={`rounded px-2 py-0.5 text-xs font-medium ${
                                cat.status === 'ACTIVE'
                                  ? 'bg-emerald-500/10 text-emerald-700'
                                  : 'bg-destructive/10 text-destructive'
                              }`}
                            >
                              {cat.status}
                            </span>
                          </td>
                          {(canUpdate || canDelete) && (
                            <td className="py-3 text-right space-x-1">
                              {canUpdate && (
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  onClick={() => startEdit(cat)}
                                  aria-label={`Edit ${cat.name}`}
                                >
                                  <Pencil className="h-4 w-4" />
                                </Button>
                              )}
                              {canDelete && cat.status === 'ACTIVE' && (
                                <Button
                                  size="sm"
                                  variant="ghost"
                                  className="text-destructive"
                                  onClick={() => setConfirmDeactivate(cat)}
                                  aria-label={`Nonaktifkan ${cat.name}`}
                                >
                                  <Trash2 className="h-4 w-4" />
                                </Button>
                              )}
                            </td>
                          )}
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

      {confirmDeactivate && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4">
          <Card className="w-full max-w-md">
            <CardHeader>
              <CardTitle>Nonaktifkan Kategori?</CardTitle>
              <CardDescription>
                Kategori <strong>{confirmDeactivate.name}</strong> akan diubah menjadi INACTIVE.
                Produk yang sudah ada tetap aman.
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
