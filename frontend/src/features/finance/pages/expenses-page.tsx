import { useState } from 'react';
import { useQuery } from '@tanstack/react-query';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { Ban, Pencil, Plus, Search, Tag } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { formatRupiah, formatShortDate, todayInputDate } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import {
  useCreateExpense,
  useCreateExpenseCategory,
  useExpenseCategories,
  useExpenses,
  useUpdateExpense,
  useVoidExpense,
} from '../hooks/use-finance';
import type { ExpenseDTO } from '../api/finance-api';
import { enterpriseApi } from '@/features/enterprise/api/enterprise-api';

const expenseSchema = z.object({
  store_id: z.string().optional(),
  category_id: z.string().min(1, 'Kategori pengeluaran wajib dipilih'),
  amount: z.coerce.number().int().positive('Nominal harus lebih dari 0'),
  description: z.string().trim().min(1, 'Deskripsi wajib diisi').max(255),
  expense_date: z.string().min(1, 'Tanggal wajib diisi'),
  payment_method: z.string().optional(),
  cash_account_id: z.string().optional(),
  attachment_url: z.string().optional(),
});

type ExpenseFormValues = z.infer<typeof expenseSchema>;

export function ExpensesPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [storeFilter, setStoreFilter] = useState('');
  const [categoryFilter, setCategoryFilter] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [page, setPage] = useState(1);

  const [showForm, setShowForm] = useState(false);
  const [editing, setEditing] = useState<ExpenseDTO | null>(null);
  const [showCatModal, setShowCatModal] = useState(false);
  const [newCatName, setNewCatName] = useState('');
  const [uploadingReceipt, setUploadingReceipt] = useState(false);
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

  const { data: categories = [] } = useExpenseCategories();
  const { data: listData, isLoading } = useExpenses({
    store_id: isStoreManager ? undefined : storeFilter || undefined,
    search: search || undefined,
    category_id: categoryFilter || undefined,
    status: statusFilter || undefined,
    page,
    limit: 15,
  });

  const createMutation = useCreateExpense();
  const updateMutation = useUpdateExpense();
  const voidMutation = useVoidExpense();
  const createCatMutation = useCreateExpenseCategory();

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: { errors, isSubmitting },
  } = useForm({
    resolver: zodResolver(expenseSchema),
    defaultValues: {
      store_id: '',
      category_id: '',
      amount: 0,
      description: '',
      expense_date: todayInputDate(),
      payment_method: 'CASH',
      cash_account_id: '',
      attachment_url: '',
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
      expense_date: todayInputDate(),
      payment_method: 'CASH',
      cash_account_id: '',
    });
    setShowForm(true);
  };

  const openEdit = (item: ExpenseDTO) => {
    setEditing(item);
    setErrorMsg(null);
    reset({
      store_id: item.store_id || '',
      category_id: item.category_id,
      amount: item.amount,
      description: item.description,
      expense_date: item.expense_date.slice(0, 10),
      payment_method: item.payment_method || 'CASH',
      cash_account_id: item.cash_account_id || '',
    });
    setShowForm(true);
  };

  const onSubmit = async (values: ExpenseFormValues) => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      const payload = {
        ...values,
        store_id: editing ? undefined : isStoreManager ? stores[0]?.id || undefined : values.store_id || null,
        cash_account_id: editing ? undefined : values.cash_account_id || null,
      };
      if (editing) {
        await updateMutation.mutateAsync({ id: editing.id, payload });
        setFeedback(`Pengeluaran ${editing.expense_number} berhasil diperbarui.`);
      } else {
        const created = await createMutation.mutateAsync(payload);
        setFeedback(`Pengeluaran ${created.expense_number} berhasil dicatat.`);
      }
      setShowForm(false);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menyimpan pengeluaran.');
    }
  };

  const handleVoid = async (item: ExpenseDTO) => {
    if (!window.confirm(`Void pengeluaran ${item.expense_number}? Data tidak akan dihapus permanen.`)) return;
    setErrorMsg(null);
    setFeedback(null);
    try {
      await voidMutation.mutateAsync(item.id);
      setFeedback(`Pengeluaran ${item.expense_number} berhasil di-void.`);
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
      setFeedback('Kategori pengeluaran berhasil ditambahkan.');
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
          <h1 className="text-2xl font-bold tracking-tight">{tr('Pengeluaran Bisnis (Expenses)', 'Business Expenses')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Catat biaya operasional bisnis seperti sewa, listrik, gaji, bahan baku, dan pemasaran.', 'Record operational expenses such as rent, utilities, payroll, supplies, and marketing.')}
          </p>
        </div>
        <div className="flex items-center gap-2">
          <Button variant="outline" onClick={() => setShowCatModal(true)}>
            <Tag className="h-4 w-4 mr-2" />
            {tr('Kategori Pengeluaran', 'Expense Categories')}
          </Button>
          <Button onClick={openCreate}>
            <Plus className="h-4 w-4 mr-2" />
            {tr('Catat Pengeluaran', 'Record Expense')}
          </Button>
        </div>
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
            <CardTitle>{editing ? `Edit ${editing.expense_number}` : 'Catat Pengeluaran Baru'}</CardTitle>
            <CardDescription>Nomor dokumen EXP-YYYYMMDD-0001 dibuat otomatis oleh sistem.</CardDescription>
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
                <Label>Kategori Pengeluaran</Label>
                <select
                  {...register('category_id')}
                  className="w-full h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="">-- Pilih Kategori --</option>
                  {categories
                    .filter((c) => c.is_active)
                    .map((c) => (
                      <option key={c.id} value={c.id}>
                        {c.name}
                      </option>
                    ))}
                </select>
                {errors.category_id && <p className="text-xs text-destructive">{errors.category_id.message}</p>}
              </div>

              <div className="space-y-2">
                <Label>Tanggal Pengeluaran</Label>
                <Input type="date" {...register('expense_date')} />
                {errors.expense_date && <p className="text-xs text-destructive">{errors.expense_date.message}</p>}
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
                  <option value="DEBIT_CARD">Kartu Debit</option>
                  <option value="E_WALLET">E-Wallet</option>
                  <option value="OTHER">Lainnya</option>
                </select>
              </div>

              <div className="space-y-2 md:col-span-2">
                <Label>Deskripsi / Keterangan</Label>
                <Input placeholder="Contoh: Pembayaran tagihan listrik PLN bulan ini" {...register('description')} />
                {errors.description && <p className="text-xs text-destructive">{errors.description.message}</p>}
              </div>

              <div className="space-y-2 md:col-span-2">
                <Label>Bukti Nota / Kwitansi (JPG, PNG, PDF - Maks. 5MB)</Label>
                <div className="flex flex-wrap items-center gap-2">
                  <Input
                    type="file"
                    accept="image/*,.pdf"
                    disabled={uploadingReceipt}
                    onChange={async (e) => {
                      const file = e.target.files?.[0];
                      if (!file) return;
                      setUploadingReceipt(true);
                      try {
                        const url = await enterpriseApi.uploadReceipt(file);
                        setValue('attachment_url', url);
                        setFeedback('Bukti nota berhasil diunggah.');
                      } catch (err: unknown) {
                        setErrorMsg((err as Error)?.message || 'Gagal mengunggah bukti nota.');
                      } finally {
                        setUploadingReceipt(false);
                      }
                    }}
                    className="max-w-xs"
                  />
                  <Input placeholder="Atau URL lampiran..." {...register('attachment_url')} className="flex-1 min-w-[200px]" />
                </div>
              </div>

              <div className="md:col-span-2 flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowForm(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={isSubmitting}>
                  {isSubmitting ? 'Menyimpan...' : editing ? 'Simpan Perubahan' : 'Simpan Pengeluaran'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {showCatModal && (
        <Card>
          <CardHeader>
            <CardTitle>Tambah Kategori Pengeluaran</CardTitle>
          </CardHeader>
          <CardContent>
            <form onSubmit={handleCreateCategory} className="flex flex-wrap gap-2 items-end">
              <div className="flex-1 min-w-[200px] space-y-1">
                <Label>Nama Kategori</Label>
                <Input
                  value={newCatName}
                  onChange={(e) => setNewCatName(e.target.value)}
                  placeholder="Contoh: Biaya Internet"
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
            <div className="py-10 text-center text-sm text-muted-foreground">Memuat data pengeluaran...</div>
          ) : items.length === 0 ? (
            <div className="py-10 text-center text-sm text-muted-foreground">
              Belum ada pengeluaran yang tercatat.
            </div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">No. Dokumen</th>
                    <th className="py-2 pr-3">Tanggal</th>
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
                      <td className="py-2.5 pr-3 font-mono text-xs font-medium">{item.expense_number}</td>
                      <td className="py-2.5 pr-3">{formatShortDate(item.expense_date)}</td>
                      <td className="py-2.5 pr-3">{item.category_name}</td>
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
