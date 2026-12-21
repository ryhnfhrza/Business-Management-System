import { useState } from 'react';
import { Link } from 'react-router-dom';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Eye, Pencil, Plus, Power, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useT } from '@/lib/i18n';
import { formatShortDate } from '@/lib/format';
import {
  useCreateSupplier,
  useSuppliers,
  useUpdateSupplier,
  useUpdateSupplierStatus,
} from '../hooks/use-suppliers';
import type { SupplierDTO } from '../api/supplier-api';

const supplierSchema = z.object({
  name: z.string().trim().min(1, 'Nama supplier wajib diisi').max(150),
  contact_person: z.string().max(150).optional(),
  phone: z.string().max(30).optional(),
  email: z.union([z.literal(''), z.string().email('Format email tidak valid')]).optional(),
  address: z.string().optional(),
  notes: z.string().optional(),
});

type SupplierFormValues = z.infer<typeof supplierSchema>;

export function SuppliersPage() {
  const { tr } = useT();
  const { data: me } = useMe();
  const perms = me?.active_permissions || [];
  const canCreate = perms.includes('supplier.create');
  const canUpdate = perms.includes('supplier.update');
  const canManageStatus = perms.includes('supplier.manage_status');

  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [sortBy, setSortBy] = useState('created_desc');
  const [page, setPage] = useState(1);

  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<SupplierDTO | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const { data, isLoading } = useSuppliers({
    search: search || undefined,
    status: statusFilter || undefined,
    sort_by: sortBy,
    page,
    limit: 15,
  });

  const createMutation = useCreateSupplier();
  const updateMutation = useUpdateSupplier();
  const statusMutation = useUpdateSupplierStatus();

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<SupplierFormValues>({
    resolver: zodResolver(supplierSchema),
    defaultValues: { name: '', contact_person: '', phone: '', email: '', address: '', notes: '' },
  });

  const openCreate = () => {
    setEditing(null);
    setErrorMsg(null);
    reset({ name: '', contact_person: '', phone: '', email: '', address: '', notes: '' });
    setShowForm(true);
  };

  const openEdit = (s: SupplierDTO) => {
    setEditing(s);
    setErrorMsg(null);
    reset({
      name: s.name,
      contact_person: s.contact_person || '',
      phone: s.phone || '',
      email: s.email || '',
      address: s.address || '',
      notes: s.notes || '',
    });
    setShowForm(true);
  };

  const onSubmit = async (values: SupplierFormValues) => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      if (editing) {
        await updateMutation.mutateAsync({ id: editing.id, payload: values });
        setFeedback(`Supplier ${editing.name} berhasil diperbarui.`);
      } else {
        const created = await createMutation.mutateAsync(values);
        setFeedback(`Supplier ${created.name} (${created.supplier_code}) berhasil ditambahkan.`);
      }
      setShowForm(false);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menyimpan data supplier.');
    }
  };

  const handleToggleStatus = async (s: SupplierDTO) => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      await statusMutation.mutateAsync({ id: s.id, is_active: !s.is_active });
      setFeedback(`Supplier ${s.name} ${!s.is_active ? 'diaktifkan' : 'dinonaktifkan'}.`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mengubah status supplier.');
    }
  };

  const items = data?.items || [];
  const meta = data?.meta;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Manajemen Pemasok (Suppliers)', 'Suppliers')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Kelola master data pemasok barang dan kontak supplier bisnis Anda.', 'Manage your business suppliers and contact details.')}
          </p>
        </div>
        {canCreate && (
          <Button onClick={openCreate}>
            <Plus className="h-4 w-4 mr-2" />
            {tr('Tambah Supplier', 'Add Supplier')}
          </Button>
        )}
      </div>

      {feedback && (
        <div className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
          {feedback}
        </div>
      )}
      {errorMsg && (
        <div className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {errorMsg}
        </div>
      )}

      {showForm && (
        <Card>
          <CardHeader>
            <CardTitle>{editing ? tr(`Edit Supplier (${editing.supplier_code})`, `Edit Supplier (${editing.supplier_code})`) : tr('Tambah Supplier Baru', 'Add New Supplier')}</CardTitle>
            <CardDescription>{tr('Kode supplier (SUP-0001) dibuat otomatis oleh sistem.', 'Supplier code (SUP-0001) is generated automatically.')}</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label>Nama Supplier *</Label>
                <Input placeholder="Contoh: PT Kopi Nusantara Jaya" {...register('name')} />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>

              <div className="space-y-2">
                <Label>Contact Person</Label>
                <Input placeholder="Nama PIC / Sales" {...register('contact_person')} />
              </div>

              <div className="space-y-2">
                <Label>Nomor Telepon</Label>
                <Input placeholder="08123456789" {...register('phone')} />
              </div>

              <div className="space-y-2">
                <Label>Email</Label>
                <Input type="email" placeholder="supplier@example.com" {...register('email')} />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>

              <div className="space-y-2 md:col-span-2">
                <Label>Alamat</Label>
                <Input placeholder="Alamat gudang / kantor supplier" {...register('address')} />
              </div>

              <div className="space-y-2 md:col-span-2">
                <Label>Catatan</Label>
                <Input placeholder="Catatan jadwal pengiriman / produk yang dipasok (opsional)" {...register('notes')} />
              </div>

              <div className="md:col-span-2 flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? 'Menyimpan...' : editing ? 'Simpan Perubahan' : 'Simpan Supplier'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader className="pb-3">
          <div className="flex flex-wrap gap-3 items-center justify-between">
            <div className="relative w-full md:w-72">
              <Search className="h-4 w-4 absolute left-3 top-2.5 text-muted-foreground" />
              <Input
                className="pl-9"
                placeholder="Cari nama, PIC, telepon, kode..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>
            <div className="flex flex-wrap gap-2">
              <select
                value={statusFilter}
                onChange={(e) => {
                  setStatusFilter(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">Semua Status</option>
                <option value="ACTIVE">Aktif</option>
                <option value="INACTIVE">Nonaktif</option>
              </select>
              <select
                value={sortBy}
                onChange={(e) => {
                  setSortBy(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="created_desc">Terbaru</option>
                <option value="created_asc">Terlama</option>
                <option value="name_asc">Nama A-Z</option>
                <option value="name_desc">Nama Z-A</option>
              </select>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat data supplier...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Belum ada supplier yang sesuai.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Kode</th>
                    <th className="py-2 pr-3">Nama Supplier</th>
                    <th className="py-2 pr-3">Contact Person</th>
                    <th className="py-2 pr-3">Telepon</th>
                    <th className="py-2 pr-3">Email</th>
                    <th className="py-2 pr-3">Status</th>
                    <th className="py-2 pr-3">Dibuat</th>
                    <th className="py-2 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((s) => (
                    <tr key={s.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs">{s.supplier_code}</td>
                      <td className="py-2.5 pr-3 font-medium">
                        <Link to={`/app/suppliers/${s.id}`} className="hover:underline text-primary">
                          {s.name}
                        </Link>
                      </td>
                      <td className="py-2.5 pr-3">{s.contact_person || '-'}</td>
                      <td className="py-2.5 pr-3">{s.phone || '-'}</td>
                      <td className="py-2.5 pr-3">{s.email || '-'}</td>
                      <td className="py-2.5 pr-3">
                        <span
                          className={
                            s.is_active
                              ? 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-emerald-100 text-emerald-800'
                              : 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-slate-100 text-slate-700'
                          }
                        >
                          {s.is_active ? 'Aktif' : 'Nonaktif'}
                        </span>
                      </td>
                      <td className="py-2.5 pr-3 text-xs">{formatShortDate(s.created_at)}</td>
                      <td className="py-2.5 text-right space-x-1">
                        <Link to={`/app/suppliers/${s.id}`}>
                          <Button size="icon" variant="ghost" title="Detail">
                            <Eye className="h-4 w-4" />
                          </Button>
                        </Link>
                        {canUpdate && (
                          <Button size="icon" variant="ghost" onClick={() => openEdit(s)} title="Edit">
                            <Pencil className="h-4 w-4" />
                          </Button>
                        )}
                        {canManageStatus && (
                          <Button
                            size="icon"
                            variant="ghost"
                            onClick={() => handleToggleStatus(s)}
                            title={s.is_active ? 'Nonaktifkan' : 'Aktifkan'}
                          >
                            <Power className={`h-4 w-4 ${s.is_active ? 'text-amber-600' : 'text-emerald-600'}`} />
                          </Button>
                        )}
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
