import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { ArrowRightLeft, Landmark, Plus, Wallet } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useStores } from '@/features/stores/hooks/use-stores';
import { formatDateTimeID, formatRupiah } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { getApiErrorMessage } from '@/lib/api-client';
import { enterpriseApi } from '../api/enterprise-api';

export function CashAccountsPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { data: stores = [] } = useStores();
  const accountsQuery = useQuery({ queryKey: ['cash-accounts'], queryFn: enterpriseApi.listAccounts });

  const [selectedAccountId, setSelectedAccountId] = useState<string>('');
  const mutationsQuery = useQuery({
    queryKey: ['cash-account-mutations', selectedAccountId],
    queryFn: () => enterpriseApi.listMutations(selectedAccountId),
    enabled: Boolean(selectedAccountId),
  });

  const [name, setName] = useState('');
  const [accountType, setAccountType] = useState<'CASH' | 'BANK' | 'E_WALLET' | 'QRIS'>('BANK');
  const [accountNumber, setAccountNumber] = useState('');
  const [storeId, setStoreId] = useState('');
  const [openingBalance, setOpeningBalance] = useState('0');

  const [fromId, setFromId] = useState('');
  const [toId, setToId] = useState('');
  const [trfAmount, setTrfAmount] = useState('');
  const [trfNotes, setTrfNotes] = useState('');

  const createMut = useMutation({
    mutationFn: () =>
      enterpriseApi.createAccount({
        store_id: storeId || undefined,
        name,
        account_type: accountType,
        account_number: accountNumber || undefined,
        opening_balance: Number(openingBalance) || 0,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['cash-accounts'] });
      setName('');
      setAccountNumber('');
      setOpeningBalance('0');
    },
  });

  const trfMut = useMutation({
    mutationFn: () =>
      enterpriseApi.transferAccounts({
        from_account_id: fromId,
        to_account_id: toId,
        amount: Number(trfAmount) || 0,
        notes: trfNotes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['cash-accounts'] });
      void qc.invalidateQueries({ queryKey: ['cash-account-mutations'] });
      setTrfAmount('');
      setTrfNotes('');
    },
  });

  const accounts = accountsQuery.data || [];
  const totalBalance = accounts.reduce((sum, a) => sum + a.current_balance, 0);

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Manajemen Saldo Akun Kas & Bank', 'Cash & Bank Accounts')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Pantau saldo kas laci cabang, rekening bank, settlement QRIS, dan transfer antar akun.', 'Monitor branch cash drawers, bank accounts, QRIS settlements, and account transfers.')}
          </p>
        </div>
        <Card className="px-4 py-2">
          <div className="text-xs text-muted-foreground">{tr('Total Saldo Seluruh Akun', 'Total Balance Across Accounts')}</div>
          <div className="text-xl font-bold text-emerald-600">{formatRupiah(totalBalance)}</div>
        </Card>
      </div>

      <div className="grid gap-4 md:grid-cols-3">
        {accounts.map((a) => (
          <Card
            key={a.id}
            className={`cursor-pointer transition-colors ${selectedAccountId === a.id ? 'border-primary ring-1 ring-primary' : ''}`}
            onClick={() => setSelectedAccountId(a.id)}
          >
            <CardHeader className="pb-2 flex flex-row items-center justify-between">
              <div>
                <CardDescription>{a.account_type} • {a.store_name}</CardDescription>
                <CardTitle className="text-base">{a.name}</CardTitle>
              </div>
              {a.account_type === 'BANK' ? <Landmark className="h-5 w-5 text-blue-600" /> : <Wallet className="h-5 w-5 text-emerald-600" />}
            </CardHeader>
            <CardContent>
              <div className="text-2xl font-bold">{formatRupiah(a.current_balance)}</div>
              {a.account_number && <div className="text-xs text-muted-foreground mt-1">No: {a.account_number}</div>}
            </CardContent>
          </Card>
        ))}
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Plus className="h-4 w-4" /> Tambah Akun Kas / Bank
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {createMut.isError && <p className="text-xs text-destructive">{getApiErrorMessage(createMut.error)}</p>}
            <Input placeholder="Nama Akun (misal: BCA Operasional / Kas Kemang)" value={name} onChange={(e) => setName(e.target.value)} />
            <div className="grid grid-cols-2 gap-2">
              <select value={accountType} onChange={(e) => setAccountType(e.target.value as 'CASH' | 'BANK' | 'E_WALLET' | 'QRIS')} className="h-9 rounded-md border bg-background px-3 text-sm">
                <option value="CASH">Kas Tunai (CASH)</option>
                <option value="BANK">Rekening Bank (BANK)</option>
                <option value="QRIS">Settlement QRIS</option>
                <option value="E_WALLET">E-Wallet</option>
              </select>
              <select value={storeId} onChange={(e) => setStoreId(e.target.value)} className="h-9 rounded-md border bg-background px-3 text-sm">
                <option value="">Pusat / Semua Cabang</option>
                {stores.map((s) => (
                  <option key={s.id} value={s.id}>{s.name}</option>
                ))}
              </select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <Input placeholder="No. Rekening (opsional)" value={accountNumber} onChange={(e) => setAccountNumber(e.target.value)} />
              <Input type="number" placeholder="Saldo Awal (Rp)" value={openingBalance} onChange={(e) => setOpeningBalance(e.target.value)} />
            </div>
            <Button onClick={() => createMut.mutate()} disabled={createMut.isPending || !name.trim()}>
              Simpan Akun
            </Button>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <ArrowRightLeft className="h-4 w-4" /> Transfer Saldo Antar Akun
            </CardTitle>
          </CardHeader>
          <CardContent className="space-y-3">
            {trfMut.isError && <p className="text-xs text-destructive">{getApiErrorMessage(trfMut.error)}</p>}
            {trfMut.isSuccess && <p className="text-xs text-emerald-600">Transfer saldo berhasil dicatat.</p>}
            <div className="grid grid-cols-2 gap-2">
              <select value={fromId} onChange={(e) => setFromId(e.target.value)} className="h-9 rounded-md border bg-background px-3 text-sm">
                <option value="">Dari Akun...</option>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>{a.name} ({formatRupiah(a.current_balance)})</option>
                ))}
              </select>
              <select value={toId} onChange={(e) => setToId(e.target.value)} className="h-9 rounded-md border bg-background px-3 text-sm">
                <option value="">Ke Akun...</option>
                {accounts.map((a) => (
                  <option key={a.id} value={a.id}>{a.name}</option>
                ))}
              </select>
            </div>
            <div className="grid grid-cols-2 gap-2">
              <Input type="number" placeholder="Nominal (Rp)" value={trfAmount} onChange={(e) => setTrfAmount(e.target.value)} />
              <Input placeholder="Catatan (misal: Setoran bank)" value={trfNotes} onChange={(e) => setTrfNotes(e.target.value)} />
            </div>
            <Button onClick={() => trfMut.mutate()} disabled={trfMut.isPending || !fromId || !toId || Number(trfAmount) <= 0}>
              Transfer Saldo
            </Button>
          </CardContent>
        </Card>
      </div>

      {selectedAccountId && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Riwayat Mutasi Akun</CardTitle>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="py-2 pr-3">Waktu</th>
                  <th className="py-2 pr-3">Tipe</th>
                  <th className="py-2 pr-3">Keterangan</th>
                  <th className="py-2 pr-3 text-right">Nominal</th>
                  <th className="py-2 text-right">Saldo Akhir</th>
                </tr>
              </thead>
              <tbody>
                {(mutationsQuery.data || []).map((m) => (
                  <tr key={m.id} className="border-b last:border-0">
                    <td className="py-2 pr-3 text-xs">{formatDateTimeID(m.created_at)}</td>
                    <td className="py-2 pr-3 font-mono text-xs">{m.mutation_type}</td>
                    <td className="py-2 pr-3">{m.notes || m.reference_type}</td>
                    <td className="py-2 pr-3 text-right font-medium">{formatRupiah(m.amount)}</td>
                    <td className="py-2 text-right font-semibold">{formatRupiah(m.balance_after)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}
    </div>
  );
}
