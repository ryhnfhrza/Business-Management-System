import { useEffect } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, Building2, CheckCircle2, Plus } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { PageHeader } from '@/components/ui/page-header';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { connectCashDrawerPrinter, hasConnectedCashDrawer, isWebSerialSupported } from '@/lib/cash-drawer';
import { useBusinessStore } from '@/stores/business-store';
import { AUTH_ME_QUERY_KEY, useMe } from '@/features/auth/hooks/use-auth';
import {
  createBusinessApi,
  getBusinessApi,
  listStoresApi,
  updateBusinessApi,
} from '../api/business-api';

const updateBizSchema = z.object({
  name: z.string().min(2, 'Nama bisnis minimal 2 karakter'),
  category: z.string().min(1, 'Kategori wajib diisi'),
  business_model: z.enum(['RETAIL', 'CAFE', 'CLINIC', 'INGREDIENT_SHOP', 'SERVICE']).default('RETAIL'),
  enable_consignment: z.boolean().default(false),
  enable_batch_expiry: z.boolean().default(false),
  auto_open_cash_drawer: z.boolean().default(false),
  description: z.string().optional(),
  phone: z.string().optional(),
  email: z.string().email('Email tidak valid').optional().or(z.literal('')),
  address: z.string().optional(),
  tax_percentage: z.string().regex(/^\d+(\.\d{1,2})?$/, 'Format pajak harus angka (mis. 0.00 atau 11)'),
});

const createBizSchema = z.object({
  name: z.string().min(2, 'Nama bisnis minimal 2 karakter'),
  category: z.string().min(1, 'Kategori wajib diisi'),
  phone: z.string().optional(),
  address: z.string().optional(),
});

type UpdateBizValues = z.infer<typeof updateBizSchema>;
type CreateBizValues = z.infer<typeof createBizSchema>;

export function BusinessSettingsPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const { activeBusinessId, setActiveBusinessId } = useBusinessStore();

  const businessQuery = useQuery({
    queryKey: ['business', activeBusinessId],
    queryFn: () => getBusinessApi(activeBusinessId!),
    enabled: Boolean(activeBusinessId),
  });

  const storesQuery = useQuery({
    queryKey: ['stores', activeBusinessId],
    queryFn: listStoresApi,
    enabled: Boolean(activeBusinessId),
  });

  const updateMutation = useMutation({
    mutationFn: (payload: UpdateBizValues) => updateBusinessApi(activeBusinessId!, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['business', activeBusinessId] });
      void qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
    },
  });

  const createMutation = useMutation({
    mutationFn: createBusinessApi,
    onSuccess: (created) => {
      setActiveBusinessId(created.id);
      void qc.invalidateQueries({ queryKey: AUTH_ME_QUERY_KEY });
      createForm.reset();
    },
  });

  const updateForm = useForm<UpdateBizValues>({
    resolver: zodResolver(updateBizSchema),
  });

  const createForm = useForm<CreateBizValues>({
    resolver: zodResolver(createBizSchema),
    defaultValues: { category: 'Retail' },
  });

  useEffect(() => {
    if (businessQuery.data) {
      updateForm.reset({
        name: businessQuery.data.name,
        category: businessQuery.data.category || 'Retail',
        business_model: (businessQuery.data.business_model as UpdateBizValues['business_model']) || 'RETAIL',
        enable_consignment: Boolean(businessQuery.data.enable_consignment),
        enable_batch_expiry: Boolean(businessQuery.data.enable_batch_expiry),
        auto_open_cash_drawer: Boolean(businessQuery.data.auto_open_cash_drawer),
        description: businessQuery.data.description || '',
        phone: businessQuery.data.phone || '',
        email: businessQuery.data.email || '',
        address: businessQuery.data.address || '',
        tax_percentage: businessQuery.data.tax_percentage,
      });
    }
  }, [businessQuery.data, updateForm]);

  const canManage = me?.active_permissions?.includes('business.manage');

  return (
    <div className="max-w-5xl mx-auto space-y-6">
      <PageHeader
        title={tr('Pengaturan Bisnis & Toko', 'Business & Store Settings')}
        description={tr('Kelola profil bisnis, model usaha (Retail/Cafe/Klinik/Toko Bahan), fitur opsional, dan pajak', 'Manage business profile, business model, optional modules, and tax settings')}
      />

      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Building2 className="h-5 w-5" />
              <span>Profil Bisnis Aktif</span>
            </CardTitle>
            <CardDescription>
              Currency: {businessQuery.data?.currency || 'IDR'} | Timezone:{' '}
              {businessQuery.data?.timezone || 'Asia/Jakarta'}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {businessQuery.isLoading ? (
              <p className="text-sm text-muted-foreground">Memuat profil bisnis...</p>
            ) : (
              <form
                onSubmit={updateForm.handleSubmit((vals) => updateMutation.mutate(vals))}
                className="space-y-3"
              >
                {updateMutation.isError && (
                  <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                    <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                    <span>{getApiErrorMessage(updateMutation.error)}</span>
                  </div>
                )}

                {updateMutation.isSuccess && (
                  <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-sm text-emerald-700">
                    <CheckCircle2 className="h-4 w-4 mt-0.5 shrink-0" />
                    <span>Bisnis berhasil diperbarui.</span>
                  </div>
                )}

                <div className="space-y-1">
                  <label className="text-sm font-medium">Nama Bisnis</label>
                  <input
                    {...updateForm.register('name')}
                    disabled={!canManage}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  />
                  {updateForm.formState.errors.name && (
                    <p className="text-xs text-destructive">
                      {updateForm.formState.errors.name.message}
                    </p>
                  )}
                </div>

                <div className="grid gap-3 grid-cols-2">
                  <div className="space-y-1">
                    <label className="text-sm font-medium">Kategori</label>
                    <input
                      {...updateForm.register('category')}
                      disabled={!canManage}
                      className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    />
                  </div>
                  <div className="space-y-1">
                    <label className="text-sm font-medium">Pajak (%)</label>
                    <input
                      {...updateForm.register('tax_percentage')}
                      disabled={!canManage}
                      className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    />
                  </div>
                </div>

                <div className="space-y-1">
                  <label className="text-sm font-medium">Telepon</label>
                  <input
                    {...updateForm.register('phone')}
                    disabled={!canManage}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  />
                </div>

                <div className="space-y-1">
                  <label className="text-sm font-medium">Alamat</label>
                  <input
                    {...updateForm.register('address')}
                    disabled={!canManage}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  />
                </div>

                <div className="space-y-1">
                  <label className="text-sm font-medium">{tr('Model Bisnis (Menyesuaikan Tampilan & Fitur)', 'Business Model (Adapts Layout & Modules)')}</label>
                  <select
                    {...updateForm.register('business_model')}
                    disabled={!canManage}
                    className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                  >
                    <option value="RETAIL">Retail / Minimarket</option>
                    <option value="CAFE">Cafe / Resto / F&amp;B</option>
                    <option value="CLINIC">{tr('Klinik / Apotek', 'Clinic / Pharmacy')}</option>
                    <option value="INGREDIENT_SHOP">{tr('Toko Bahan / Grosir', 'Ingredient / Wholesale')}</option>
                    <option value="SERVICE">{tr('Jasa / Barbershop / Bengkel', 'Service / Workshop')}</option>
                  </select>
                </div>

                <div className="rounded-lg border p-3.5 space-y-2.5 bg-muted/30">
                  <p className="text-xs font-semibold uppercase tracking-wider text-muted-foreground">
                    {tr('Modul & Perangkat Opsional', 'Optional Modules & Hardware')}
                  </p>
                  <label className="flex items-center gap-2.5 text-sm cursor-pointer">
                    <input type="checkbox" {...updateForm.register('enable_consignment')} disabled={!canManage} />
                    <span>{tr('Aktifkan Fitur Konsinyasi (Titip Jual)', 'Enable Consignment Module')}</span>
                  </label>
                  <label className="flex items-center gap-2.5 text-sm cursor-pointer">
                    <input type="checkbox" {...updateForm.register('enable_batch_expiry')} disabled={!canManage} />
                    <span>{tr('Aktifkan Batch & Tanggal Kedaluwarsa (Expired Date)', 'Enable Batch & Expiry Date Tracking')}</span>
                  </label>
                  <label className="flex items-center gap-2.5 text-sm cursor-pointer">
                    <input type="checkbox" {...updateForm.register('auto_open_cash_drawer')} disabled={!canManage} />
                    <span>{tr('Auto-buka Laci Kasir saat Pembayaran Tunai', 'Auto-Open Cash Drawer on Cash Payment')}</span>
                  </label>
                  {isWebSerialSupported() && (
                    <div className="pt-1">
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        onClick={async () => {
                          const ok = await connectCashDrawerPrinter();
                          window.alert(ok ? 'Printer / Laci Kasir berhasil terhubung.' : 'Koneksi dibatalkan atau gagal.');
                        }}
                      >
                        {hasConnectedCashDrawer() ? 'Laci Kasir Terhubung (Ganti Port)' : 'Hubungkan Printer / Laci Kasir (USB Serial)'}
                      </Button>
                    </div>
                  )}
                </div>

                {canManage && (
                  <Button type="submit" disabled={updateMutation.isPending}>
                    {updateMutation.isPending ? 'Menyimpan...' : 'Simpan Bisnis'}
                  </Button>
                )}
              </form>
            )}
          </CardContent>
        </Card>

        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle>Toko Utama</CardTitle>
              <CardDescription>MVP menggunakan 1 toko utama per bisnis</CardDescription>
            </CardHeader>
            <CardContent>
              {storesQuery.isLoading ? (
                <p className="text-sm text-muted-foreground">Memuat toko...</p>
              ) : (
                <div className="space-y-2 text-sm">
                  {storesQuery.data?.map((store) => (
                    <div key={store.id} className="rounded-md border p-3 space-y-1">
                      <div className="flex items-center justify-between font-medium">
                        <span>{store.name}</span>
                        <span className="text-xs font-mono bg-secondary px-2 py-0.5 rounded">
                          {store.code}
                        </span>
                      </div>
                      <p className="text-xs text-muted-foreground">
                        {store.address || 'Alamat belum diisi'}
                      </p>
                    </div>
                  ))}
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="flex items-center gap-2">
                <Plus className="h-4 w-4" />
                <span>Buat Bisnis Baru</span>
              </CardTitle>
              <CardDescription>Tambahkan bisnis lain pada akun Anda</CardDescription>
            </CardHeader>
            <CardContent>
              <form
                onSubmit={createForm.handleSubmit((vals) => createMutation.mutate(vals))}
                className="space-y-3"
              >
                {createMutation.isError && (
                  <div className="text-xs text-destructive">
                    {getApiErrorMessage(createMutation.error)}
                  </div>
                )}
                <div className="space-y-1">
                  <label className="text-sm font-medium">Nama Bisnis Baru</label>
                  <input
                    {...createForm.register('name')}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                    placeholder="Kedai Kopi Baru"
                  />
                </div>
                <div className="space-y-1">
                  <label className="text-sm font-medium">Kategori</label>
                  <input
                    {...createForm.register('category')}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  />
                </div>
                <Button type="submit" variant="outline" disabled={createMutation.isPending}>
                  {createMutation.isPending ? 'Membuat...' : 'Tambah Bisnis'}
                </Button>
              </form>
            </CardContent>
          </Card>
        </div>
      </div>
    </div>
  );
}
