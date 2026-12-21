import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { AlertCircle, CheckCircle2, Shield, UserPlus, Users } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { PasswordInput } from '@/components/ui/password-input';
import { PageHeader } from '@/components/ui/page-header';
import { apiClient, getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { useBusinessStore } from '@/stores/business-store';
import { useMe } from '@/features/auth/hooks/use-auth';
import type { StoreDTO } from '@/features/business/api/business-api';
import {
  createCashierApi,
  getMemberPermissionsApi,
  listMembersApi,
  updateMemberPermissionsApi,
  updateMemberStatusApi,
  type MemberDTO,
} from '../api/members-api';

const cashierSchema = z.object({
  name: z.string().min(2, 'Nama minimal 2 karakter').max(120, 'Nama maksimal 120 karakter'),
  email: z.string().email('Format email tidak valid').max(255, 'Email maksimal 255 karakter'),
  temporary_password: z.string().min(8, 'Password sementara minimal 8 karakter').max(128, 'Password maksimal 128 karakter'),
  role: z.enum(['CASHIER', 'WAREHOUSE', 'FINANCE', 'STORE_MANAGER']).default('CASHIER'),
  store_id: z.string().optional(),
});

type CashierValues = z.infer<typeof cashierSchema>;

export function MembersPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const activeBusinessId = useBusinessStore((s) => s.activeBusinessId);
  const [targetBusinessId, setTargetBusinessId] = useState('');
  const effectiveTargetBizId = targetBusinessId || activeBusinessId || '';

  const targetStoresQuery = useQuery({
    queryKey: ['member-form-stores', effectiveTargetBizId],
    queryFn: async () => {
      const res = await apiClient.get<{ data: StoreDTO[] }>('/stores', {
        headers: { 'X-Business-ID': effectiveTargetBizId },
      });
      return res.data.data;
    },
    enabled: Boolean(effectiveTargetBizId),
  });
  const stores = targetStoresQuery.data || [];

  const [permTarget, setPermTarget] = useState<MemberDTO | null>(null);
  const [selectedPerms, setSelectedPerms] = useState<string[]>([]);

  const permQuery = useQuery({
    queryKey: ['member-permissions', activeBusinessId, permTarget?.membership_id],
    queryFn: async () => {
      const data = await getMemberPermissionsApi(activeBusinessId!, permTarget!.membership_id);
      setSelectedPerms(data.effective_permissions);
      return data;
    },
    enabled: Boolean(activeBusinessId && permTarget?.membership_id),
  });

  const savePermMutation = useMutation({
    mutationFn: () =>
      updateMemberPermissionsApi(activeBusinessId!, permTarget!.membership_id, selectedPerms),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['member-permissions'] });
      setPermTarget(null);
    },
  });

  const membersQuery = useQuery({
    queryKey: ['members', activeBusinessId],
    queryFn: () => listMembersApi(activeBusinessId!),
    enabled: Boolean(activeBusinessId),
  });

  const createMutation = useMutation({
    mutationFn: (payload: CashierValues) => createCashierApi(effectiveTargetBizId, payload),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['members'] });
      reset();
    },
  });

  const statusMutation = useMutation({
    mutationFn: ({ memberId, status }: { memberId: string; status: 'ACTIVE' | 'INACTIVE' }) =>
      updateMemberStatusApi(activeBusinessId!, memberId, status),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['members', activeBusinessId] });
    },
  });

  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<CashierValues>({
    resolver: zodResolver(cashierSchema),
    defaultValues: { role: 'CASHIER', store_id: '' },
  });

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <PageHeader
        title={tr('Manajemen Anggota & Divisi', 'Members & Roles Management')}
        description={tr('Buat akun staff (Kasir, Gudang/Stok, Keuangan, atau Kepala Cabang) dan atur hak akses.', 'Create staff accounts (Cashier, Warehouse, Finance, Store Manager) and manage permissions.')}
      />

      <div className="grid gap-6 lg:grid-cols-12 items-start">
        <Card className="lg:col-span-4">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <UserPlus className="h-5 w-5" />
              <span>Tambah Anggota</span>
            </CardTitle>
            <CardDescription>Pilih divisi/role dan cabang tugas</CardDescription>
          </CardHeader>
          <CardContent>
            <form
              onSubmit={handleSubmit((vals) => createMutation.mutate(vals))}
              className="space-y-3"
            >
              {createMutation.isError && (
                <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-xs text-destructive">
                  <AlertCircle className="h-4 w-4 shrink-0" />
                  <span>{getApiErrorMessage(createMutation.error)}</span>
                </div>
              )}

              {createMutation.isSuccess && (
                <div className="flex items-start gap-2 rounded-md border border-emerald-500/50 bg-emerald-500/10 p-3 text-xs text-emerald-700 dark:text-emerald-300">
                  <CheckCircle2 className="h-4 w-4 shrink-0" />
                  <span>Akun Anggota berhasil dibuat.</span>
                </div>
              )}

              {(me?.businesses?.length ?? 0) > 1 && (
                <div className="space-y-1">
                  <label className="text-sm font-medium">Perusahaan Penempatan</label>
                  <select
                    value={effectiveTargetBizId}
                    onChange={(e) => setTargetBusinessId(e.target.value)}
                    className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                  >
                    {me?.businesses.map((b) => (
                      <option key={b.id} value={b.id}>
                        {b.name}
                      </option>
                    ))}
                  </select>
                </div>
              )}

              <div className="space-y-1">
                <label className="text-sm font-medium">Nama Lengkap</label>
                <input
                  {...register('name')}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                  placeholder="Budi Santoso"
                />
                {errors.name && <p className="text-xs text-destructive">{errors.name.message}</p>}
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Email</label>
                <input
                  type="email"
                  {...register('email')}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 py-2 text-sm"
                  placeholder="budi@tokomaju.com"
                />
                {errors.email && <p className="text-xs text-destructive">{errors.email.message}</p>}
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Password Sementara</label>
                <PasswordInput
                  {...register('temporary_password')}
                  placeholder="Minimal 8 karakter"
                />
                {errors.temporary_password && (
                  <p className="text-xs text-destructive">{errors.temporary_password.message}</p>
                )}
              </div>

              <div className="space-y-1">
                <label className="text-sm font-medium">Role / Divisi</label>
                <select
                  {...register('role')}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                >
                  <option value="CASHIER">Kasir (CASHIER)</option>
                  <option value="WAREHOUSE">Stok &amp; Gudang (WAREHOUSE)</option>
                  <option value="FINANCE">Manajemen Keuangan (FINANCE)</option>
                  <option value="STORE_MANAGER">Kepala Cabang (STORE_MANAGER)</option>
                </select>
              </div>

              {stores.length > 0 && (
                <div className="space-y-1">
                  <label className="text-sm font-medium">Cabang Penugasan</label>
                  <select
                    {...register('store_id')}
                    className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  >
                    <option value="">Otomatis (Cabang Utama / Semua)</option>
                    {stores.map((s) => (
                      <option key={s.id} value={s.id}>
                        {s.name} ({s.code})
                      </option>
                    ))}
                  </select>
                </div>
              )}

              <Button type="submit" className="w-full" disabled={createMutation.isPending}>
                {createMutation.isPending ? 'Membuat...' : 'Buat Akun Anggota'}
              </Button>
            </form>
          </CardContent>
        </Card>

        <Card className="lg:col-span-8 min-w-0">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Users className="h-5 w-5" />
              <span>{tr('Daftar Anggota Bisnis', 'Business Members')}</span>
            </CardTitle>
          </CardHeader>
          <CardContent>
            {membersQuery.isLoading ? (
              <p className="text-sm text-muted-foreground">Memuat anggota...</p>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-xs uppercase tracking-wider text-muted-foreground">
                      <th className="py-2.5 pr-4 font-medium">{tr('Anggota', 'Member')}</th>
                      <th className="py-2.5 pr-4 font-medium">Role</th>
                      <th className="py-2.5 pr-4 font-medium">Status</th>
                      <th className="py-2.5 text-right font-medium">{tr('Aksi', 'Actions')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {membersQuery.data?.map((m) => (
                      <tr key={m.membership_id} className="border-b last:border-0">
                        <td className="py-3 pr-4">
                          <div className="font-medium text-foreground">
                            {m.name}
                            {m.must_change_password && (
                              <span className="ml-2 text-xs font-normal text-amber-600 dark:text-amber-400">
                                (Perlu ganti pwd)
                              </span>
                            )}
                          </div>
                          <div className="text-xs text-muted-foreground">{m.email}</div>
                        </td>
                        <td className="py-3 pr-4 whitespace-nowrap">
                          <Badge variant="shade">{m.role}</Badge>
                        </td>
                        <td className="py-3 pr-4 whitespace-nowrap">
                          <Badge variant={m.status === 'ACTIVE' ? 'mint' : 'destructive'}>
                            {m.status}
                          </Badge>
                        </td>
                        <td className="py-3 text-right whitespace-nowrap space-x-1.5">
                          {m.role !== 'OWNER' && (
                            <>
                              <Button
                                size="sm"
                                variant="ghost"
                                onClick={() => setPermTarget(m)}
                              >
                                <Shield className="h-3.5 w-3.5" />
                                Hak Akses
                              </Button>
                              <Button
                                size="sm"
                                variant="outline"
                                disabled={statusMutation.isPending}
                                onClick={() =>
                                  statusMutation.mutate({
                                    memberId: m.membership_id,
                                    status: m.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE',
                                  })
                                }
                              >
                                {m.status === 'ACTIVE' ? 'Nonaktifkan' : 'Aktifkan'}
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
          </CardContent>
        </Card>
      </div>

      {permTarget && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true">
          <Card className="w-full max-w-lg max-h-[85vh] flex flex-col">
            <CardHeader>
              <CardTitle>Kelola Hak Akses — {permTarget.name}</CardTitle>
              <CardDescription>
                Role dasar: <strong>{permTarget.role}</strong>. Centang atau hapus centang izin khusus untuk anggota ini.
              </CardDescription>
            </CardHeader>
            <CardContent className="flex-1 overflow-y-auto space-y-2">
              {permQuery.isLoading ? (
                <p className="text-sm text-muted-foreground">Memuat daftar izin...</p>
              ) : (
                permQuery.data?.all_permissions.map((p) => {
                  const checked = selectedPerms.includes(p.code);
                  const fromRole = permQuery.data.role_permissions.includes(p.code);
                  return (
                    <label
                      key={p.code}
                      className="flex items-start gap-2.5 rounded-lg border p-2.5 text-sm cursor-pointer hover:bg-muted/40"
                    >
                      <input
                        type="checkbox"
                        className="mt-1"
                        checked={checked}
                        onChange={(e) => {
                          if (e.target.checked) {
                            setSelectedPerms((prev) => [...prev, p.code]);
                          } else {
                            setSelectedPerms((prev) => prev.filter((c) => c !== p.code));
                          }
                        }}
                      />
                      <div className="min-w-0 flex-1">
                        <div className="font-mono text-xs font-semibold flex items-center gap-2">
                          <span>{p.code}</span>
                          {fromRole && <Badge variant="shade">Default Role</Badge>}
                        </div>
                        <div className="text-xs text-muted-foreground">{p.description}</div>
                      </div>
                    </label>
                  );
                })
              )}
            </CardContent>
            <div className="border-t p-4 flex justify-end gap-2">
              <Button variant="outline" size="sm" onClick={() => setPermTarget(null)}>
                Batal
              </Button>
              <Button
                size="sm"
                disabled={savePermMutation.isPending}
                onClick={() => savePermMutation.mutate()}
              >
                {savePermMutation.isPending ? 'Menyimpan...' : 'Simpan Hak Akses'}
              </Button>
            </div>
          </Card>
        </div>
      )}
    </div>
  );
}
