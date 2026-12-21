import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Target } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import { formatRupiah } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { enterpriseApi } from '../api/enterprise-api';

function currentMonthStr() {
  const now = new Date();
  return `${now.getFullYear()}-${String(now.getMonth() + 1).padStart(2, '0')}`;
}

export function BudgetsPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const canManage = (me?.active_permissions || []).includes('budget.manage');
  const { data: stores = [] } = useStores();

  const [month, setMonth] = useState(currentMonthStr());
  const budgetsQuery = useQuery({
    queryKey: ['store-budgets', month],
    queryFn: () => enterpriseApi.listBudgets(month),
  });

  const [storeId, setStoreId] = useState('');
  const [revTarget, setRevTarget] = useState('');
  const [expBudget, setExpBudget] = useState('');
  const [notes, setNotes] = useState('');

  const upsertMut = useMutation({
    mutationFn: () =>
      enterpriseApi.upsertBudget({
        store_id: storeId,
        budget_month: month,
        revenue_target: Number(revTarget) || 0,
        expense_budget: Number(expBudget) || 0,
        notes: notes || undefined,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['store-budgets', month] });
      setRevTarget('');
      setExpBudget('');
      setNotes('');
    },
  });

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Target Omzet & Anggaran Cabang', 'Branch Revenue Targets & Budgets')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Pantau pencapaian target penjualan bersih dan realisasi anggaran biaya per cabang.', 'Track net sales targets and expense budget utilization per branch.')}
          </p>
        </div>
        <Input type="month" className="w-44" value={month} onChange={(e) => setMonth(e.target.value)} />
      </div>

      {canManage && (
        <Card>
          <CardHeader>
            <CardTitle className="flex items-center gap-2 text-base">
              <Target className="h-4 w-4" /> {tr('Atur Target & Anggaran', 'Set Target & Budget')} ({month})
            </CardTitle>
          </CardHeader>
          <CardContent className="grid gap-3 md:grid-cols-5">
            <select value={storeId} onChange={(e) => setStoreId(e.target.value)} className="h-9 rounded-md border bg-background px-3 text-sm">
              <option value="">{tr('Pilih Cabang...', 'Select Branch...')}</option>
              {stores.map((s) => (
                <option key={s.id} value={s.id}>{s.name} ({s.code})</option>
              ))}
            </select>
            <Input type="number" placeholder={tr('Target Omzet (Rp)', 'Revenue Target (Rp)')} value={revTarget} onChange={(e) => setRevTarget(e.target.value)} />
            <Input type="number" placeholder={tr('Batas Anggaran Biaya (Rp)', 'Expense Budget (Rp)')} value={expBudget} onChange={(e) => setExpBudget(e.target.value)} />
            <Input placeholder={tr('Catatan', 'Notes')} value={notes} onChange={(e) => setNotes(e.target.value)} />
            <Button onClick={() => upsertMut.mutate()} disabled={upsertMut.isPending || !storeId}>
              {tr('Simpan Target', 'Save Target')}
            </Button>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-4 md:grid-cols-2">
        {(budgetsQuery.data || []).map((b) => (
          <Card key={b.store_id}>
            <CardHeader className="pb-2">
              <CardDescription>{b.store_code} • Bulan {b.budget_month}</CardDescription>
              <CardTitle className="text-lg">{b.store_name}</CardTitle>
            </CardHeader>
            <CardContent className="space-y-4">
              <div className="space-y-1">
                <div className="flex justify-between text-sm">
                  <span>Realisasi Omzet vs Target</span>
                  <span className="font-semibold">
                    {formatRupiah(b.actual_revenue)} / {formatRupiah(b.revenue_target)} ({b.revenue_achieve_pct.toFixed(1)}%)
                  </span>
                </div>
                <div className="h-2.5 w-full rounded-full bg-muted overflow-hidden">
                  <div
                    className="h-full bg-emerald-600 transition-all"
                    style={{ width: `${Math.min(100, b.revenue_achieve_pct)}%` }}
                  />
                </div>
              </div>

              <div className="space-y-1">
                <div className="flex justify-between text-sm">
                  <span>Realisasi Biaya vs Anggaran</span>
                  <span className="font-semibold">
                    {formatRupiah(b.actual_expense)} / {formatRupiah(b.expense_budget)} ({b.expense_usage_pct.toFixed(1)}%)
                  </span>
                </div>
                <div className="h-2.5 w-full rounded-full bg-muted overflow-hidden">
                  <div
                    className={`h-full transition-all ${b.expense_usage_pct > 100 ? 'bg-red-600' : 'bg-amber-500'}`}
                    style={{ width: `${Math.min(100, b.expense_usage_pct)}%` }}
                  />
                </div>
              </div>
            </CardContent>
          </Card>
        ))}
      </div>
    </div>
  );
}
