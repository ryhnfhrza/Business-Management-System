import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Ban, Info, Pencil, Plus, Search, Tag } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { formatRupiah, formatShortDate, todayInputDate } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import { enterpriseApi } from '@/features/enterprise/api/enterprise-api';
import {
  useCreateIncome,
  useCreateIncomeCategory,
  useIncomeCategories,
  useIncomes,
  useUpdateIncome,
  useVoidIncome,
} from '../hooks/use-finance';
import type { IncomeDTO } from '../api/finance-api';

const incomeSchema = z.object({
  store_id: z.string().optional(),
  category_id: z.string().optional(),
  amount: z.coerce.number().int().positive('Nominal harus lebih dari 0'),
  description: z.string().trim().min(1, 'Deskripsi wajib diisi').max(255),
  income_date: z.string().min(1, 'Tanggal wajib diisi'),
  payment_method: z.string().optional(),
  cash_account_id: z.string().optional(),
});

type IncomeFormValues = z.infer<typeof incomeSchema>;

export function IncomesPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [storeFilter, setStoreFilter] = useState('');
  const [categoryFilter, setCategoryFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(1);

  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<IncomeDTO | null>(null);
  const [showCatModal, setShowCatModal] = useState(false);
  const [newCatName, setNewCatName] = useState('');
  const [feedback, setFeedback] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const { data: me } = useMe();
  const activeRole = me?.active_role || '';
  const isStoreManager = activeRole === 'STORE_MANAGER';

  const { data: stores = [] } = useStores();
  const { data: accounts = [] } = useQuery({
    queryKey: ['cash-accounts'],
    queryFn: enterpriseApi.listAccounts,
  });

  const { data: categories = [] } = useIncomeCategories();
  const { data: listData, isLoading } = useIncomes({
    store_id: isStoreManager ? undefined : storeFilter || undefined,
    search: search || undefined,
    category_id: categoryFilter || undefined,
    status: statusFilter || undefined,
    page,
    limit: 15,
  });

  const createMutation = useCreateIncome();
  const updateMutation = useUpdateIncome();
  const voidMutation = useVoidIncome();
  const createCatMutation = useCreateIncomeCategory();

  const {
    register,
    handleSubmit,
    reset,
    watch,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(incomeSchema),
    defaultValues: {
      store_id: '',
      category_id: '',
      amount: 0,
      description: '',
      income_date: todayInputDate(),
      payment_method: 'CASH',
      cash_account_id: '',
    },
  });

  const selectedFormStoreId = watch('store_id') || '';
  const validAccounts = accounts.filter(
    (a) => a.is_active && (!selectedFormStoreId ? !a.store_id : !a.store_id || a.store_id === selectedFormStoreId),
  );

  const openCreate = () => {
    setEditing(null);
    setErrorMsg(null);
    reset({
      store_id: isStoreManager ? stores[0]?.id || '' : '',
      category_id: categories[0]?.id || '',
      amount: 0,
      description: '',
      income_date: todayInputDate(),
      payment_method: 'CASH',
      cash_account_id: '',
    });
    setShowForm(true);
  };

  const openEdit = (item: IncomeDTO) => {
    setEditing(item);
    setErrorMsg(null);
    reset({
      store_id: item.store_id || '',
      category_id: item.category_id || '',
      amount: item.amount,
      description: item.description,
      income_date: item.income_date.slice(0, 10),
      payment_method: item.payment_method || 'CASH',
      cash_account_id: item.cash_account_id || '',
    });
    setShowForm(true);
  };

  const onSubmit = async (values: IncomeFormValues) => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      const payload = {
        ...values,
        store_id: editing ? undefined : isStoreManager ? stores[0]?.id || undefined : values.store_id || null,
        category_id: values.category_id || null,
        cash_account_id: editing ? undefined : values.cash_account_id || null,
      };
      if (editing) {
        await updateMutation.mutateAsync({ id: editing.id, payload });
        setFeedback(`Pemasukan ${editing.income_number} berhasil diperbarui.`);
      } else {
        const created = await createMutation.mutateAsync(payload);
        setFeedback(`Pemasukan ${created.income_number} berhasil dicatat.`);
      }
      setShowForm(false);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menyimpan pemasukan.');
    }
  };

  const handleVoid = async (item: IncomeDTO) => {
    if (!window.confirm(`Void pemasukan ${item.income_number}? Data tidak akan dihapus permanen.`)) return;
    setErrorMsg(null);
    setFeedback(null);
    try {
      await voidMutation.mutateAsync(item.id);
      setFeedback(`Pemasukan ${item.income_number} berhasil di-void.`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal melakukan void.');
    }
  };

  const handleCreateCategory = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newCatName.trim()) return;
    try {
      await createCatMutation.mutateAsync({ name: newCatName.trim() });
      setNewCatName('');
      setShowCatModal(false);
      setFeedback('Kategori pemasukan berhasil ditambahkan.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menambah kategori.');
    }
  };

  const items = listData?.items || [];
  const meta = listData?.meta;

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Pemasukan Lain-Lain (Manual Income)', 'Other Income')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Catat pemasukan di luar transaksi penjualan POS (mis. modal tambahan, sewa, jasa lain).', 'Record non-POS income such as additional capital, rent, or other services.')}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => setShowCatModal(true)}>
            <Tag className="h-4 w-4 mr-2" />
            {tr('Kategori Pemasukan', 'Income Categories')}
          </Button>
          <Button onClick={openCreate}>
            <Plus className="h-4 w-4 mr-2" />
            {tr('Catat Pemasukan', 'Record Income')}
          </Button>
        </div>
      </div>

      <div className="flex items-start gap-2 rounded-md border border-blue-200 bg-blue-50 px-4 py-3 text-sm text-blue-900">
        <Info className="h-4 w-4 mt-0.5 shrink-0" />
        <span>
          Pendapatan penjualan dari POS dihitung langsung dari tabel transaksi penjualan dan tidak dicatat ulang di sini agar tidak terjadi duplikasi pendapatan.
        </span>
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
            <CardTitle>{editing ? `Edit ${editing.income_number}` : 'Catat Pemasukan Manual'}</CardTitle>
            <CardDescription>Nomor dokumen INC-YYYYMMDD-0001 dibuat otomatis oleh sistem.</CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleSubmit(onSubmit)} className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label>Cakupan / Cabang</Label>
                {editing ? (
                  <Input
                    disabled
                    value={
                      editing.store_id
                        ? stores.find((s) => s.id === editing.store_id)?.name || editing.store_id
                        : 'Pusat / Level Bisnis'
                    }
                  />
                ) : isStoreManager ? (
                  <Input disabled value={stores[0]?.name || 'Cabang Anda'} />
                ) : (
                  <select
                    {...register('store_id')}
                    className="w-full h-9 rounded-md border bg-background px-3 text-sm"
                  >
                    <option value="">Pusat / Level Bisnis</option>
                    {stores.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name} ({s.code})
                      </option>
                    ))}
                  </select>
                )}
              </div>

              <div className="space-y-2">
                <Label>Akun Kas / Bank (Opsional)</Label>
                <select
                  {...register('cash_account_id')}
                  disabled={Boolean(editing)}
                  className="w-full h-9 rounded-md border bg-background px-3 text-sm disabled:opacity-60"
                >
                  <option value="">-- Tidak dihubungkan ke akun kas --</option>
                  {validAccounts.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.name} ({a.store_name || 'Pusat'})
                    </option>
                  ))}
                </select>
              </div>

              <div className="space-y-2">
                <Label>Kategori</Label>
                <select
                  {...register('category_id')}
                  className="w-full h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="">-- Tanpa Kategori --</option>
                  {categories
                    .filter((c) => c.is_active)
                    .map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                </select>
              </div>

              <div className="space-y-2">
                <Label>Tanggal Pemasukan</Label>
                <Input type="date" {...register('income_date')} />
                {errors.income_date && <p className="text-xs text-destructive">{errors.income_date.message}</p>}
              </div>

              <div className="space-y-2">
                <Label>Nominal (Rp)</Label>
                <Input type="number" min={1} {...register('amount')} />
                {errors.amount && <p className="text-xs text-destructive">{errors.amount.message}</p>}
              </div>

              <div className="space-y-2">
                <Label>Metode Pembayaran</Label>
                <select
                  {...register('payment_method')}
                  className="w-full h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="CASH">Tunai (CASH)</option>
                  <option value="BANK_TRANSFER">Transfer Bank</option>
                  <option value="QRIS">QRIS</option>
                  <option value="E_WALLET">E-Wallet</option>
                  <option value="OTHER">Lainnya</option>
                </select>
              </div>

              <div className="space-y-2 md:col-span-2">
                <Label>Deskripsi / Keterangan</Label>
                <Input placeholder="Contoh: Setoran modal tambahan owner" {...register('description')} />
                {errors.description && <p className="text-xs text-destructive">{errors.description.message}</p>}
              </div>

              <div className="md:col-span-2 flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? 'Menyimpan...' : editing ? 'Simpan Perubahan' : 'Simpan Pemasukan'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {showCatModal && (
        <Card>
          <CardHeader>
            <CardTitle>Tambah Kategori Pemasukan</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreateCategory} className="flex flex-wrap gap-2 items-end">
              <div className="flex-1 min-w-[200px] space-y-1">
                <Label>Nama Kategori</Label>
                <Input
                  value={newCatName}
                  onChange={(e) => setNewCatName(e.target.value)}
                  placeholder="Contoh: Pendapatan Sewa"
                />
              </div>
              <Button type="submit" disabled={createCatMutation.isPending}>
                Tambah
              </Button>
              <Button type="button" variant="outline" onClick={() => setShowCatModal(false)}>
                Tutup
              </Button>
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
                placeholder="Cari nomor atau deskripsi..."
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
              />
            </div>
            <div className="flex flex-wrap gap-2">
              {!isStoreManager && stores.length > 0 && (
                <select
                  value={storeFilter}
                  onChange={(e) => {
                    setStoreFilter(e.target.value);
                    setPage(1);
                  }}
                  className="h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="">Semua Cabang (ALL)</option>
                  {stores.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name}
                    </option>
                  ))}
                </select>
              )}
              <select
                value={categoryFilter}
                onChange={(e) => {
                  setCategoryFilter(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">Semua Kategori</option>
                {categories.map((c) => (
                  <option key={c.id} value={c.id}>
                    {c.name}
                  </option>
                ))}
              </select>
              <select
                value={statusFilter}
                onChange={(e) => {
                  setStatusFilter(e.target.value);
                  setPage(1);
                }}
                className="h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">Semua Status</option>
                <option value="ACTIVE">ACTIVE</option>
                <option value="VOIDED">VOIDED</option>
              </select>
            </div>
          </div>
        </CardHeader>
        <CardContent>
          {isLoading ? (
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat data pemasukan...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">
              Belum ada pemasukan manual yang tercatat.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">No. Dokumen</th>
                    <th className="py-2 pr-3">Tanggal</th>
                    <th className="py-2 pr-3">Cakupan</th>
                    <th className="py-2 pr-3">Kategori</th>
                    <th className="py-2 pr-3">Deskripsi</th>
                    <th className="py-2 pr-3 text-right">Nominal</th>
                    <th className="py-2 pr-3">Status</th>
                    <th className="py-2 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody>
                  {items.map((item) => (
                    <tr key={item.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs font-medium">{item.income_number}</td>
                      <td className="py-2.5 pr-3">{formatShortDate(item.income_date)}</td>
                      <td className="py-2.5 pr-3 text-xs">
                        {item.store_id
                          ? stores.find((s) => s.id === item.store_id)?.name || item.store_id
                          : 'Pusat / Level Bisnis'}
                      </td>
                      <td className="py-2.5 pr-3">{item.category_name || '-'}</td>
                      <td className="py-2.5 pr-3 max-w-xs truncate">{item.description}</td>
                      <td className="py-2.5 pr-3 text-right font-semibold">{formatRupiah(item.amount)}</td>
                      <td className="py-2.5 pr-3">
                        <span
                          className={
                            item.status === 'ACTIVE'
                              ? 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-emerald-100 text-emerald-800'
                              : 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-red-100 text-red-800'
                          }
                        >
                          {item.status}
                        </span>
                      </td>
                      <td className="py-2.5 text-right space-x-1">
                        {item.status === 'ACTIVE' && (
                          <>
                            <Button size="icon" variant="ghost" onClick={() => openEdit(item)} title="Edit">
                              <Pencil className="h-4 w-4" />
                            </Button>
                            <Button
                              size="icon"
                              variant="ghost"
                              className="text-destructive"
                              onClick={() => handleVoid(item)}
                              title="Void"
                            >
                              <Ban className="h-4 w-4" />
                            </Button>
                          </>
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
