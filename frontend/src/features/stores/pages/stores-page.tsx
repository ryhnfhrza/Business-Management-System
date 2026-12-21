import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Pencil, Plus, Power, Star } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useT } from '@/lib/i18n';
import {
  useCreateStore,
  useSetMainStore,
  useStores,
  useUpdateStore,
  useUpdateStoreStatus,
} from '../hooks/use-stores';
import type { StoreDTO } from '../api/store-api';

const storeSchema = z.object({
  name: z.string().trim().min(2, 'Nama toko minimal 2 karakter').max(150),
  code: z.string().trim().min(2, 'Kode toko minimal 2 karakter').max(50),
  address: z.string().optional(),
  phone: z.string().optional(),
  timezone: z.string().optional(),
});

type StoreFormValues = z.infer<typeof storeSchema>;

export function StoresPage() {
  const { tr } = useT();
  const { data: stores = [], isLoading } = useStores();
  const createMutation = useCreateStore();
  const updateMutation = useUpdateStore();
  const statusMutation = useUpdateStoreStatus();
  const setMainMutation = useSetMainStore();

  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<StoreDTO | null>(null);
  const [feedback, setFeedback] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors, isSubmitting },
  } = useForm<StoreFormValues>({
    resolver: zodResolver(storeSchema),
    defaultValues: { name: '', code: '', address: '', phone: '', timezone: 'Asia/Jakarta' },
  });

  const openCreate = () => {
    setEditing(null);
    setErrorMsg(null);
    reset({ name: '', code: '', address: '', phone: '', timezone: 'Asia/Jakarta' });
    setShowForm(true);
  };

  const openEdit = (s: StoreDTO) => {
    setEditing(s);
    setErrorMsg(null);
    reset({
      name: s.name,
      code: s.code,
      address: s.address || '',
      phone: s.phone || '',
      timezone: s.timezone || 'Asia/Jakarta',
    });
    setShowForm(true);
  };

  const onSubmit = async (values: StoreFormValues) => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      if (editing) {
        await updateMutation.mutateAsync({
          id: editing.id,
          payload: { name: values.name, address: values.address, phone: values.phone },
        });
        setFeedback(`Toko ${values.name} berhasil diperbarui.`);
      } else {
        const created = await createMutation.mutateAsync(values);
        setFeedback(`Toko ${created.name} (${created.code}) berhasil dibuat dan inventory produk diinisialisasi.`);
      }
      setShowForm(false);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menyimpan data toko.');
    }
  };

  const handleToggleStatus = async (s: StoreDTO) => {
    setErrorMsg(null);
    setFeedback(null);
    const next = s.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE';
    try {
      await statusMutation.mutateAsync({ id: s.id, status: next });
      setFeedback(`Toko ${s.name} diubah menjadi ${next}.`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mengubah status toko.');
    }
  };

  const handleSetMain = async (s: StoreDTO) => {
    if (!window.confirm(`Jadikan ${s.name} sebagai Toko Utama (Main Store)?`)) return;
    setErrorMsg(null);
    setFeedback(null);
    try {
      await setMainMutation.mutateAsync(s.id);
      setFeedback(`${s.name} sekarang menjadi Toko Utama.`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mengubah toko utama.');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Manajemen Toko & Cabang', 'Stores & Branches')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Kelola toko pusat dan cabang dalam bisnis Anda. Setiap toko memiliki stok inventory masing-masing.', 'Manage your main store and branches. Each store maintains its own inventory.')}
          </p>
        </div>
        <Button onClick={openCreate}>
          <Plus className="h-4 w-4 mr-2" />
          {tr('Tambah Cabang', 'Add Branch')}
        </Button>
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
            <CardTitle>{editing ? `Edit Toko (${editing.code})` : 'Tambah Toko / Cabang Baru'}</CardTitle>
            <CardDescription>
              Produk yang sudah ada akan otomatis memiliki record inventory (0) di cabang baru.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label>Nama Toko *</Label>
                <Input placeholder="Contoh: Cabang Makassar" {...register('name')} />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>
              <div className="space-y-2">
                <Label>Kode Toko *</Label>
                <Input placeholder="MKS-01" disabled={Boolean(editing)} {...register('code')} />
                {errors.code && <p className="text-xs text-destructive">{errors.code.message}</p>}
              </div>
              <div className="space-y-2">
                <Label>Nomor Telepon</Label>
                <Input placeholder="0411-123456" {...register('phone')} />
              </div>
              <div className="space-y-2">
                <Label>Timezone</Label>
                <Input placeholder="Asia/Jakarta" disabled={Boolean(editing)} {...register('timezone')} />
              </div>
              <div className="space-y-2 md:col-span-2">
                <Label>Alamat</Label>
                <Input placeholder="Alamat lengkap cabang" {...register('address')} />
              </div>
              <div className="md:col-span-2 flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? 'Menyimpan...' : 'Simpan Toko'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {isLoading ? (
        <div className="py-10 text-center text-sm text-muted-foreground">Memuat daftar toko...</div>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {stores.map((s) => (
            <Card key={s.id}>
              <CardHeader className="pb-2">
                <div className="flex items-start justify-between gap-2">
                  <div>
                    <CardTitle className="text-base flex items-center gap-2">
                      {s.name}
                      {s.is_primary && (
                        <span className="inline-flex items-center gap-1 rounded bg-primary/10 px-2 py-0.5 text-xs font-medium text-primary">
                          <Star className="h-3 w-3 fill-current" /> Utama
                        </span>
                      )}
                    </CardTitle>
                    <CardDescription className="font-mono text-xs">{s.code}</CardDescription>
                  </div>
                  <span
                    className={
                      s.status === 'ACTIVE'
                        ? 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-emerald-100 text-emerald-800'
                        : 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-slate-100 text-slate-700'
                    }
                  >
                    {s.status}
                  </span>
                </div>
              </CardHeader>
              <CardContent className="space-y-3 text-sm">
                <div className="text-xs text-muted-foreground space-y-1">
                  <div>Alamat: {s.address || '-'}</div>
                  <div>Telepon: {s.phone || '-'}</div>
                  <div>Timezone: {s.timezone}</div>
                </div>
                <div className="flex flex-wrap gap-2 pt-2 border-t">
                  <Button size="sm" variant="outline" onClick={() => openEdit(s)}>
                    <Pencil className="h-3.5 w-3.5 mr-1" />
                    Edit
                  </Button>
                  {!s.is_primary && s.status === 'ACTIVE' && (
                    <Button size="sm" variant="outline" onClick={() => handleSetMain(s)}>
                      <Star className="h-3.5 w-3.5 mr-1" />
                      Jadikan Utama
                    </Button>
                  )}
                  {!s.is_primary && (
                    <Button size="sm" variant="ghost" onClick={() => handleToggleStatus(s)}>
                      <Power className="h-3.5 w-3.5 mr-1" />
                      {s.status === 'ACTIVE' ? 'Nonaktifkan' : 'Aktifkan'}
                    </Button>
                  )}
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      )}
    </div>
  );
}
