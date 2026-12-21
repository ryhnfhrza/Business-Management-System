import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Clock, Lock, Send, Unlock } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useBusinessStore } from '@/stores/business-store';
import { useStores } from '@/features/stores/hooks/use-stores';
import { formatDateTimeID, formatRupiah } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { getApiErrorMessage } from '@/lib/api-client';
import { enterpriseApi } from '../api/enterprise-api';

export function ShiftsPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { activeStoreId } = useBusinessStore();
  const { data: stores = [] } = useStores();
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';

  const activeShiftQuery = useQuery({
    queryKey: ['active-shift', effectiveStoreId],
    queryFn: enterpriseApi.getActiveShift,
  });
  const shiftsQuery = useQuery({
    queryKey: ['shifts', effectiveStoreId],
    queryFn: () => enterpriseApi.listShifts(effectiveStoreId || undefined),
  });
  const accountsQuery = useQuery({
    queryKey: ['cash-accounts'],
    queryFn: enterpriseApi.listAccounts,
    retry: false,
  });

  const [openingCash, setOpeningCash] = useState('300000');
  const [openNotes, setOpenNotes] = useState('');
  const [actualCash, setActualCash] = useState('');
  const [depositAccountId, setDepositAccountId] = useState('');
  const [closeNotes, setCloseNotes] = useState('');

  const openMut = useMutation({
    mutationFn: () =>
      enterpriseApi.openShift({
        store_id: effectiveStoreId || undefined,
        opening_cash: Number(openingCash) || 0,
        notes: openNotes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['active-shift'] });
      void qc.invalidateQueries({ queryKey: ['shifts'] });
      setOpenNotes('');
    },
  });

  const closeMut = useMutation({
    mutationFn: (shiftId: string) =>
      enterpriseApi.closeShift(shiftId, {
        actual_cash: Number(actualCash) || 0,
        deposit_account_id: depositAccountId || undefined,
        notes: closeNotes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['active-shift'] });
      void qc.invalidateQueries({ queryKey: ['shifts'] });
      void qc.invalidateQueries({ queryKey: ['cash-accounts'] });
      setActualCash('');
      setCloseNotes('');
    },
  });

  const activeShift = activeShiftQuery.data;

  const movementsQuery = useQuery({
    queryKey: ['shift-cash-movements', activeShift?.id],
    queryFn: () => enterpriseApi.listShiftCashMovements(activeShift!.id),
    enabled: Boolean(activeShift?.id),
  });

  const [moveType, setMoveType] = useState<'CASH_DROP' | 'CASH_IN' | 'CASH_OUT'>('CASH_DROP');
  const [moveAmount, setMoveAmount] = useState('');
  const [moveAccountId, setMoveAccountId] = useState('');
  const [moveNotes, setMoveNotes] = useState('');

  const moveMut = useMutation({
    mutationFn: () =>
      enterpriseApi.recordShiftCashMovement(activeShift!.id, {
        movement_type: moveType,
        amount: Number(moveAmount) || 0,
        target_account_id: moveType === 'CASH_DROP' && moveAccountId ? moveAccountId : undefined,
        notes: moveNotes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['active-shift'] });
      void qc.invalidateQueries({ queryKey: ['shift-cash-movements', activeShift?.id] });
      void qc.invalidateQueries({ queryKey: ['cash-accounts'] });
      setMoveAmount('');
      setMoveNotes('');
    },
  });

  return (
    <div className="space-y-6">
      <div>
        <h1 className="text-2xl font-bold tracking-tight">{tr('Shift Kasir & Setoran Laci', 'Cashier Shifts & Cash Drawer')}</h1>
        <p className="text-sm text-muted-foreground">
          {tr('Buka shift dengan modal awal laci, pantau penjualan tunai/non-tunai, dan tutup shift dengan rekonsiliasi uang fisik.', 'Open a shift with starting drawer cash, track cash/non-cash sales, and close shift with physical cash reconciliation.')}
        </p>
      </div>

      {activeShift ? (
        <Card className="border-emerald-500/40">
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-lg text-emerald-700 dark:text-emerald-400">
              <Unlock className="h-5 w-5" /> {tr('Shift Sedang Terbuka', 'Active Open Shift')} ({activeShift.store_name})
            </CardTitle>
            <CardDescription>
              {tr('Dibuka oleh', 'Opened by')} {activeShift.cashier_name} • {formatDateTimeID(activeShift.opened_at)}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="grid gap-3 sm:grid-cols-2 lg:grid-cols-6 tabular-nums">
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{tr('Modal Awal Laci', 'Opening Cash')}</div>
                <div className="text-base font-semibold">{formatRupiah(activeShift.opening_cash)}</div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{tr('Penjualan Tunai', 'Cash Sales')} ({activeShift.transaction_count} trx)</div>
                <div className="text-base font-semibold">{formatRupiah(activeShift.total_cash_sales)}</div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{tr('Kas Masuk (+)', 'Cash In (+)')}</div>
                <div className="text-base font-semibold text-emerald-700 dark:text-emerald-400">
                  {formatRupiah(activeShift.total_cash_in ?? 0)}
                </div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{tr('Setor ke Owner (-)', 'Owner Deposit (-)')}</div>
                <div className="text-base font-semibold text-amber-700 dark:text-amber-400">
                  {formatRupiah(activeShift.total_cash_drop ?? 0)}
                </div>
              </div>
              <div className="rounded-lg border p-3">
                <div className="text-xs text-muted-foreground">{tr('Kas Keluar (-)', 'Cash Out (-)')}</div>
                <div className="text-base font-semibold text-red-700 dark:text-red-400">
                  {formatRupiah(activeShift.total_cash_out ?? 0)}
                </div>
              </div>
              <div className="rounded-lg bg-aloe text-black p-3">
                <div className="text-xs text-black/75">{tr('Ekspektasi Uang di Laci', 'Expected Drawer Cash')}</div>
                <div className="text-base font-bold">{formatRupiah(activeShift.expected_cash)}</div>
              </div>
            </div>

            <div className="border-t pt-4 space-y-3">
              <div className="text-sm font-semibold">Setor ke Owner / Mutasi Kas Tengah Shift</div>
              <p className="text-xs text-muted-foreground">
                Catat setoran tunai ke Owner agar saldo ekspektasi laci berkurang otomatis dan tidak dianggap minus saat tutup shift.
              </p>
              {moveMut.isError && <p className="text-xs text-destructive">{getApiErrorMessage(moveMut.error)}</p>}
              <div className="grid gap-3 md:grid-cols-5">
                <select
                  value={moveType}
                  onChange={(e) => setMoveType(e.target.value as 'CASH_DROP' | 'CASH_IN' | 'CASH_OUT')}
                  className="flex h-11 rounded-md border border-border bg-card px-3 text-sm"
                >
                  <option value="CASH_DROP">Setor ke Owner (Cash Drop)</option>
                  <option value="CASH_IN">Tambah Modal Kas (+)</option>
                  <option value="CASH_OUT">Kas Keluar Laci (-)</option>
                </select>
                <Input
                  type="number"
                  placeholder="Nominal (Rp)"
                  value={moveAmount}
                  onChange={(e) => setMoveAmount(e.target.value)}
                />
                {moveType === 'CASH_DROP' ? (
                  <select
                    value={moveAccountId}
                    onChange={(e) => setMoveAccountId(e.target.value)}
                    className="flex h-11 rounded-md border border-border bg-card px-3 text-sm"
                  >
                    <option value="">Akun Tujuan (Opsional)</option>
                    {(accountsQuery.data || []).map((a) => (
                      <option key={a.id} value={a.id}>{a.name}</option>
                    ))}
                  </select>
                ) : (
                  <div className="hidden md:block" />
                )}
                <Input
                  placeholder="Catatan (mis. Setor siang ke Owner)"
                  value={moveNotes}
                  onChange={(e) => setMoveNotes(e.target.value)}
                />
                <Button
                  type="button"
                  variant="outline"
                  disabled={!moveAmount || Number(moveAmount) <= 0 || moveMut.isPending}
                  onClick={() => moveMut.mutate()}
                >
                  <Send className="h-4 w-4" /> {moveMut.isPending ? 'Menyimpan...' : 'Catat Mutasi'}
                </Button>
              </div>

              {(movementsQuery.data?.length ?? 0) > 0 && (
                <div className="rounded-lg border divide-y text-xs">
                  {movementsQuery.data?.map((mv) => (
                    <div key={mv.id} className="flex flex-wrap items-center justify-between gap-2 px-3 py-2">
                      <div className="flex items-center gap-2">
                        <Badge variant={mv.movement_type === 'CASH_IN' ? 'mint' : 'shade'}>
                          {mv.movement_type === 'CASH_DROP' ? 'Setor Owner' : mv.movement_type === 'CASH_IN' ? 'Kas Masuk' : 'Kas Keluar'}
                        </Badge>
                        <span className="font-medium">{mv.notes || '-'}</span>
                        {mv.target_account_name && (
                          <span className="text-muted-foreground">→ {mv.target_account_name}</span>
                        )}
                      </div>
                      <div className="flex items-center gap-3 tabular-nums">
                        <span className="font-mono font-semibold">{formatRupiah(mv.amount)}</span>
                        <span className="text-muted-foreground">{formatDateTimeID(mv.created_at)}</span>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>

            <div className="border-t pt-4 space-y-3">
              <div className="text-sm font-semibold">{tr('Tutup Shift & Hitung Setoran Laci', 'Close Shift & Reconcile Drawer')}</div>
              {closeMut.isError && <p className="text-xs text-destructive">{getApiErrorMessage(closeMut.error)}</p>}
              <div className="grid gap-3 md:grid-cols-4">
                <Input
                  type="number"
                  placeholder={tr('Uang Fisik Aktual di Laci (Rp)', 'Actual Physical Cash (Rp)')}
                  value={actualCash}
                  onChange={(e) => setActualCash(e.target.value)}
                />
                <select
                  value={depositAccountId}
                  onChange={(e) => setDepositAccountId(e.target.value)}
                  className="h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="">{tr('Setor ke Akun Kas/Bank (Opsional)', 'Deposit to Account (Optional)')}</option>
                  {(accountsQuery.data || []).map((a) => (
                    <option key={a.id} value={a.id}>{a.name}</option>
                  ))}
                </select>
                <Input placeholder={tr('Catatan tutup shift', 'Closing notes')} value={closeNotes} onChange={(e) => setCloseNotes(e.target.value)} />
                <Button variant="destructive" onClick={() => closeMut.mutate(activeShift.id)} disabled={closeMut.isPending || actualCash === ''}>
                  <Lock className="h-4 w-4 mr-1.5" /> {tr('Tutup Shift', 'Close Shift')}
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
      ) : (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Clock className="h-4 w-4" /> {tr('Buka Shift Kasir Baru', 'Open New Cashier Shift')}
            </CardTitle>
            <CardDescription>{tr('Masukkan modal awal uang kembalian di laci kasir sebelum melayani transaksi.', 'Enter starting drawer cash before serving transactions.')}</CardDescription>
          </CardHeader>
          <CardContent className="grid gap-3 md:grid-cols-3">
            {openMut.isError && <p className="text-xs text-destructive md:col-span-3">{getApiErrorMessage(openMut.error)}</p>}
            <Input type="number" placeholder={tr('Modal Awal Laci (Rp)', 'Opening Cash (Rp)')} value={openingCash} onChange={(e) => setOpeningCash(e.target.value)} />
            <Input placeholder={tr('Catatan buka shift (opsional)', 'Opening notes (optional)')} value={openNotes} onChange={(e) => setOpenNotes(e.target.value)} />
            <Button onClick={() => openMut.mutate()} disabled={openMut.isPending}>
              Buka Shift Sekarang
            </Button>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Riwayat Shift &amp; Rekonsiliasi Kasir</CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-2 pr-3">Kasir</th>
                <th className="py-2 pr-3">Cabang</th>
                <th className="py-2 pr-3">Status</th>
                <th className="py-2 pr-3 text-right">Modal Awal</th>
                <th className="py-2 pr-3 text-right">Ekspektasi Laci</th>
                <th className="py-2 pr-3 text-right">Fisik Aktual</th>
                <th className="py-2 text-right">Selisih</th>
              </tr>
            </thead>
            <tbody>
              {(shiftsQuery.data || []).map((s) => (
                <tr key={s.id} className="border-b last:border-0">
                  <td className="py-2.5 pr-3 font-medium">
                    <div>{s.cashier_name}</div>
                    <div className="text-xs text-muted-foreground">{formatDateTimeID(s.opened_at)}</div>
                  </td>
                  <td className="py-2.5 pr-3">{s.store_name}</td>
                  <td className="py-2.5 pr-3">
                    <span className={`rounded px-2 py-0.5 text-xs font-medium ${s.status === 'OPEN' ? 'bg-emerald-100 text-emerald-800' : 'bg-slate-100 text-slate-800'}`}>
                      {s.status}
                    </span>
                  </td>
                  <td className="py-2.5 pr-3 text-right">{formatRupiah(s.opening_cash)}</td>
                  <td className="py-2.5 pr-3 text-right">{formatRupiah(s.expected_cash)}</td>
                  <td className="py-2.5 pr-3 text-right">{s.actual_cash != null ? formatRupiah(s.actual_cash) : '-'}</td>
                  <td className={`py-2.5 text-right font-semibold ${(s.cash_difference || 0) < 0 ? 'text-red-600' : 'text-emerald-600'}`}>
                    {s.cash_difference != null ? formatRupiah(s.cash_difference) : '-'}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>
    </div>
  );
}
