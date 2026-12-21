import { useState } from 'react';
import { Link } from 'react-router-dom';
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Legend,
  Line,
  LineChart,
  Pie,
  PieChart,
  ResponsiveContainer,
  Tooltip,
  XAxis,
  YAxis,
} from 'recharts';
import { AlertTriangle, ArrowDownRight, ArrowLeftRight, ArrowUpCircle, ArrowUpRight, BarChart3, DollarSign, Receipt, ShoppingCart, TrendingUp, Wallet } from 'lucide-react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useDashboardSummary } from '@/features/reports/hooks/use-reports';
import { useStores } from '@/features/stores/hooks/use-stores';
import type { ReportPeriod } from '@/features/reports/api/report-api';
import { useBusinessStore } from '@/stores/business-store';
import { getStoreAccent } from '@/lib/store-theme';
import { useT } from '@/lib/i18n';
import { formatQty, formatRupiah, formatShortDate } from '@/lib/format';

const CHART_COLORS = ['#000000', '#16a34a', '#52525b', '#0d9488', '#dc2626', '#71717a'];

const PERIOD_OPTIONS: { value: ReportPeriod; labelId: string; labelEn: string }[] = [
  { value: 'today', labelId: 'Hari Ini', labelEn: 'Today' },
  { value: 'yesterday', labelId: 'Kemarin', labelEn: 'Yesterday' },
  { value: 'last_7_days', labelId: '7 Hari Terakhir', labelEn: 'Last 7 Days' },
  { value: 'last_30_days', labelId: '30 Hari Terakhir', labelEn: 'Last 30 Days' },
  { value: 'this_month', labelId: 'Bulan Ini', labelEn: 'This Month' },
  { value: 'last_month', labelId: 'Bulan Lalu', labelEn: 'Last Month' },
  { value: 'this_year', labelId: 'Tahun Ini', labelEn: 'This Year' },
];

function ChangeBadge({ pct }: { pct?: number }) {
  if (pct === undefined) return null;
  const positive = pct >= 0;
  return (
    <span className={`inline-flex items-center text-xs font-medium tabular-nums ${positive ? 'text-emerald-700 dark:text-emerald-400' : 'text-red-700 dark:text-red-400'}`}>
      {positive ? <ArrowUpRight className="h-3.5 w-3.5" /> : <ArrowDownRight className="h-3.5 w-3.5" />}
      {Math.abs(pct).toFixed(1)}% vs periode lalu
    </span>
  );
}

export function DashboardPage() {
  const { locale, t, tr } = useT();
  const { data: me } = useMe();
  const [period, setPeriod] = useState<ReportPeriod>('this_month');
  const [storeId, setStoreId] = useState('');
  const { data: stores = [] } = useStores();
  const { activeStoreId } = useBusinessStore();
  const activeBiz = me?.businesses.find((b) => b.id === me.active_business_id);
  const permissions = me?.active_permissions || [];

  const effectiveStoreFilter = stores.length === 1 ? stores[0].id : storeId;
  const selectedStore = stores.find((s) => s.id === effectiveStoreFilter);
  const accent = getStoreAccent(stores, effectiveStoreFilter || activeStoreId);

  const { data, isLoading, isError } = useDashboardSummary({
    period,
    store_id: effectiveStoreFilter || undefined,
  });

  const handleScopeMode = (mode: 'all' | 'single') => {
    if (mode === 'all') {
      setStoreId('');
    } else {
      setStoreId(activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="font-display text-[clamp(1.375rem,1.2rem+0.9vw,1.75rem)] font-medium tracking-[0.015em]">
            {t.dashboard.title}
          </h1>
          <div className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>{activeBiz?.name}</span>
            <span>•</span>
            {selectedStore ? (
              <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${accent.badgeClass}`}>
                <span className={`h-1.5 w-1.5 rounded-full ${accent.dotClass}`} />
                {tr('Cabang', 'Branch')}: {selectedStore.name} ({selectedStore.code})
              </span>
            ) : (
              <span className="inline-flex items-center rounded-full border bg-muted px-2.5 py-0.5 text-xs font-medium text-foreground">
                {tr(`Semua Cabang (${stores.length} Toko)`, `All Branches (${stores.length} Stores)`)}
              </span>
            )}
            <span>•</span>
            <span>{tr('Pajak', 'Tax')}: {activeBiz?.tax_percentage || '0'}%</span>
          </div>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          {stores.length > 1 && (
            <>
              <div className="inline-flex rounded-full border bg-card p-1 text-xs">
                <button
                  type="button"
                  onClick={() => handleScopeMode('all')}
                  className={`rounded-full px-3 py-1.5 font-medium transition-colors ${!storeId ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}`}
                >
                  {t.dashboard.allBranches}
                </button>
                <button
                  type="button"
                  onClick={() => handleScopeMode('single')}
                  className={`rounded-full px-3 py-1.5 font-medium transition-colors ${storeId ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}`}
                >
                  {t.dashboard.perBranch}
                </button>
              </div>
              {storeId && (
                <select
                  aria-label="Pilih cabang"
                  value={storeId}
                  onChange={(e) => setStoreId(e.target.value)}
                  className="h-10 rounded-full border bg-card px-4 text-sm"
                >
                  {stores.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} ({s.code})
                    </option>
                  ))}
                </select>
              )}
            </>
          )}
          <select
            aria-label="Pilih periode laporan"
            value={period}
            onChange={(e) => setPeriod(e.target.value as ReportPeriod)}
            className="h-10 rounded-full border bg-card px-4 text-sm"
          >
            {PERIOD_OPTIONS.map((o) => (
              <option key={o.value} value={o.value}>
                {locale === 'en' ? o.labelEn : o.labelId}
              </option>
            ))}
          </select>
        </div>
      </div>

      {/* Quick Actions */}
      <div className="flex flex-wrap gap-2">
        {permissions.includes('pos.create') && (
          <Link to="/app/pos" className="inline-flex items-center gap-1.5 rounded-full border bg-card px-4 py-2 text-xs font-medium hover:bg-aloe hover:text-black hover:border-transparent transition-colors">
            <ShoppingCart className="h-3.5 w-3.5" aria-hidden="true" /> {tr('Buka POS Kasir', 'Open POS')}
          </Link>
        )}
        {permissions.includes('transfer.create') && (
          <Link to="/app/stock-transfers" className="inline-flex items-center gap-1.5 rounded-full border bg-card px-4 py-2 text-xs font-medium hover:bg-muted transition-colors">
            <ArrowLeftRight className="h-3.5 w-3.5" aria-hidden="true" /> {tr('Transfer Stok Cabang', 'Branch Stock Transfer')}
          </Link>
        )}
        {permissions.includes('finance.view') && (
          <Link to="/app/expenses" className="inline-flex items-center gap-1.5 rounded-full border bg-card px-4 py-2 text-xs font-medium hover:bg-muted transition-colors">
            <ArrowUpCircle className="h-3.5 w-3.5" aria-hidden="true" /> {tr('Catat Pengeluaran', 'Record Expense')}
          </Link>
        )}
        {permissions.includes('report.view') && (
          <Link to="/app/reports" className="inline-flex items-center gap-1.5 rounded-full border bg-card px-4 py-2 text-xs font-medium hover:bg-muted transition-colors">
            <BarChart3 className="h-3.5 w-3.5" aria-hidden="true" /> {tr('Analitik & Export Laporan', 'Analytics & Export')}
          </Link>
        )}
      </div>

      {isLoading ? (
        <div className="py-12 text-center text-sm text-muted-foreground">{tr('Memuat ringkasan dashboard...', 'Loading dashboard summary...')}</div>
      ) : isError || !data ? (
        <div className="py-12 text-center text-sm text-destructive">{tr('Gagal memuat data dashboard.', 'Failed to load dashboard data.')}</div>
      ) : (
        <>
          <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
            <Card>
              <CardHeader className="flex flex-row items-center justify-between pb-2">
                <CardDescription>{t.dashboard.netSales}</CardDescription>
                <TrendingUp className="h-4 w-4 text-muted-foreground" />
              </CardHeader>
              <CardContent>
                <div className="text-2xl font-bold tabular-nums">{formatRupiah(data.summary.net_sales)}</div>
                <ChangeBadge pct={data.summary.comparison?.net_sales_change_pct} />
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between pb-2">
                <CardDescription>{t.dashboard.totalRevenue}</CardDescription>
                <DollarSign className="h-4 w-4 text-muted-foreground" />
              </CardHeader>
              <CardContent>
                <div className="text-2xl font-bold tabular-nums">{formatRupiah(data.summary.total_revenue)}</div>
                <div className="text-xs text-muted-foreground tabular-nums">
                  {tr('Pemasukan lain', 'Other income')}: {formatRupiah(data.summary.other_income)}
                </div>
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between pb-2">
                <CardDescription>{t.dashboard.totalExpenses}</CardDescription>
                <Wallet className="h-4 w-4 text-muted-foreground" />
              </CardHeader>
              <CardContent>
                <div className="text-2xl font-bold tabular-nums text-red-700 dark:text-red-400">{formatRupiah(data.summary.total_expenses)}</div>
                <ChangeBadge pct={data.summary.comparison?.total_expenses_change_pct} />
              </CardContent>
            </Card>

            <Card variant="aloe">
              <CardHeader className="flex flex-row items-center justify-between pb-2">
                <CardDescription className="text-black/75">{t.dashboard.netProfit}</CardDescription>
                <Receipt className="h-4 w-4 text-black/70" />
              </CardHeader>
              <CardContent>
                <div
                  className={`text-2xl font-semibold tabular-nums ${
                    data.summary.estimated_net_profit >= 0
                      ? 'text-black'
                      : 'text-red-700'
                  }`}
                >
                  {formatRupiah(data.summary.estimated_net_profit)}
                </div>
                <div className="text-xs text-black/70 tabular-nums mt-0.5">
                  {tr('Pajak terpisah', 'Tax collected')}: {formatRupiah(data.summary.total_tax)}
                </div>
              </CardContent>
            </Card>
          </div>

          <div className="grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{tr('Tren Penjualan Harian (Net Sales)', 'Daily Sales Trend (Net Sales)')}</CardTitle>
                <CardDescription>
                  {data.summary.start_date} s/d {data.summary.end_date}
                </CardDescription>
              </CardHeader>
              <CardContent className="h-72">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={data.sales_trend}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="date" tickFormatter={(v) => String(v).slice(5)} fontSize={12} />
                    <YAxis fontSize={12} tickFormatter={(v) => `${Math.round(Number(v) / 1000)}k`} />
                    <Tooltip formatter={(value) => formatRupiah(Number(value))} />
                    <Legend />
                    <Line type="monotone" dataKey="net_sales" name="Net Sales" stroke="#16a34a" strokeWidth={2.5} dot={{ r: 3 }} />
                  </LineChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">{tr('Pendapatan vs Pengeluaran', 'Revenue vs Expenses')}</CardTitle>
                <CardDescription>{tr('Perbandingan harian Net Sales, Pemasukan Lain, dan Pengeluaran', 'Daily comparison of Net Sales, Other Income, and Expenses')}</CardDescription>
              </CardHeader>
              <CardContent className="h-72">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={data.sales_trend}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="date" tickFormatter={(v) => String(v).slice(5)} fontSize={12} />
                    <YAxis fontSize={12} tickFormatter={(v) => `${Math.round(Number(v) / 1000)}k`} />
                    <Tooltip formatter={(value) => formatRupiah(Number(value))} />
                    <Legend />
                    <Bar dataKey="net_sales" name="Penjualan" fill="#16a34a" />
                    <Bar dataKey="other_income" name="Pemasukan Lain" fill="#2563eb" />
                    <Bar dataKey="expenses" name="Pengeluaran" fill="#dc2626" />
                  </BarChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>
          </div>

          <div className="grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{tr('Pengeluaran per Kategori', 'Expenses by Category')}</CardTitle>
              </CardHeader>
              <CardContent className="h-64">
                {data.expense_by_category.length === 0 ? (
                  <div className="h-full flex items-center justify-center text-sm text-muted-foreground">
                    Belum ada pengeluaran pada periode ini.
                  </div>
                ) : (
                  <ResponsiveContainer width="100%" height="100%">
                    <PieChart>
                      <Pie
                        data={data.expense_by_category}
                        dataKey="total_amount"
                        nameKey="category_name"
                        cx="50%"
                        cy="50%"
                        outerRadius={80}
                        label={({ name, percent }) => `${name} (${((percent || 0) * 100).toFixed(0)}%)`}
                      >
                        {data.expense_by_category.map((_, idx) => (
                          <Cell key={idx} fill={CHART_COLORS[idx % CHART_COLORS.length]} />
                        ))}
                      </Pie>
                      <Tooltip formatter={(value) => formatRupiah(Number(value))} />
                    </PieChart>
                  </ResponsiveContainer>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">{tr('Distribusi Metode Pembayaran', 'Payment Method Distribution')}</CardTitle>
              </CardHeader>
              <CardContent>
                {data.payment_method_distribution.length === 0 ? (
                  <div className="py-10 text-center text-sm text-muted-foreground">Belum ada pembayaran pada periode ini.</div>
                ) : (
                  <div className="space-y-3">
                    {data.payment_method_distribution.map((pm) => (
                      <div key={pm.code} className="space-y-1">
                        <div className="flex justify-between text-sm">
                          <span className="font-medium">
                            {pm.name} ({pm.payment_count}x)
                          </span>
                          <span className="font-semibold">
                            {formatRupiah(pm.total_amount)} ({pm.percentage}%)
                          </span>
                        </div>
                        <div className="h-2 rounded-full bg-muted overflow-hidden">
                          <div className="h-full bg-primary" style={{ width: `${Math.min(100, pm.percentage)}%` }} />
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          <div className="grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-base">{tr('Produk Terlaris', 'Top Selling Products')}</CardTitle>
                <Link to="/app/reports" className="text-xs text-primary hover:underline">
                  {tr('Lihat Laporan →', 'View Reports →')}
                </Link>
              </CardHeader>
              <CardContent>
                {data.top_selling_products.length === 0 ? (
                  <p className="text-sm text-muted-foreground">Belum ada produk terjual.</p>
                ) : (
                  <div className="space-y-2.5">
                    {data.top_selling_products.map((p) => (
                      <div key={p.product_id} className="flex justify-between text-sm border-b pb-2 last:border-0">
                        <div>
                          <div className="font-medium">{p.product_name}</div>
                          <div className="text-xs text-muted-foreground">{p.sku || '-'}</div>
                        </div>
                        <div className="text-right">
                          <div className="font-semibold">{formatRupiah(p.total_sales)}</div>
                          <div className="text-xs text-muted-foreground">{formatQty(p.quantity_sold)} terjual</div>
                        </div>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <div className="flex items-center gap-2">
                  <AlertTriangle className="h-4 w-4 text-amber-600" />
                  <CardTitle className="text-base">{tr('Ringkasan Stok Menipis', 'Low Stock Summary')}</CardTitle>
                </div>
                <Link to="/app/inventory/low-stock" className="text-xs text-primary hover:underline">
                  {tr('Lihat Semua →', 'View All →')}
                </Link>
              </CardHeader>
              <CardContent>
                <div className="mb-3 flex gap-4 text-xs text-muted-foreground">
                  <span>Low Stock: {data.low_stock_summary.low_stock_count}</span>
                  <span>Habis: {data.low_stock_summary.out_of_stock_count}</span>
                </div>
                {data.low_stock_summary.items.length === 0 ? (
                  <p className="text-sm text-muted-foreground">Semua stok produk aman.</p>
                ) : (
                  <div className="space-y-2">
                    {data.low_stock_summary.items.map((item) => (
                      <div key={item.product_id} className="flex justify-between text-sm border-b pb-1.5 last:border-0">
                        <span>{item.product_name}</span>
                        <span className="font-medium text-amber-700">
                          {formatQty(item.quantity)} / min {formatQty(item.minimum_stock)} {item.unit}
                        </span>
                      </div>
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </div>

          <div className="grid gap-6 lg:grid-cols-3">
            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-base">{tr('Penjualan Terbaru', 'Recent Sales')}</CardTitle>
                <Link to="/app/transactions" className="text-xs text-primary hover:underline">
                  {tr('Semua →', 'All →')}
                </Link>
              </CardHeader>
              <CardContent className="space-y-2">
                {data.recent_sales.length === 0 ? (
                  <p className="text-sm text-muted-foreground">Belum ada transaksi.</p>
                ) : (
                  data.recent_sales.map((s) => (
                    <div key={s.id} className="flex justify-between text-sm border-b pb-1.5 last:border-0">
                      <div>
                        <div className="font-mono text-xs font-medium">{s.transaction_number}</div>
                        <div className="text-xs text-muted-foreground">{s.cashier_name}</div>
                      </div>
                      <div className="text-right font-semibold">{formatRupiah(s.grand_total)}</div>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-base">{tr('Pemasukan Lain Terbaru', 'Recent Other Income')}</CardTitle>
                <Link to="/app/incomes" className="text-xs text-primary hover:underline">
                  {tr('Semua →', 'All →')}
                </Link>
              </CardHeader>
              <CardContent className="space-y-2">
                {data.recent_incomes.length === 0 ? (
                  <p className="text-sm text-muted-foreground">Belum ada pemasukan manual.</p>
                ) : (
                  data.recent_incomes.map((i) => (
                    <div key={i.id} className="flex justify-between text-sm border-b pb-1.5 last:border-0">
                      <div className="min-w-0 pr-2">
                        <div className="font-mono text-xs font-medium">{i.document_number}</div>
                        <div className="text-xs text-muted-foreground truncate">{i.description}</div>
                      </div>
                      <div className="text-right font-semibold shrink-0">{formatRupiah(i.amount)}</div>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>

            <Card>
              <CardHeader className="flex flex-row items-center justify-between">
                <CardTitle className="text-base">{tr('Pengeluaran Terbaru', 'Recent Expenses')}</CardTitle>
                <Link to="/app/expenses" className="text-xs text-primary hover:underline">
                  {tr('Semua →', 'All →')}
                </Link>
              </CardHeader>
              <CardContent className="space-y-2">
                {data.recent_expenses.length === 0 ? (
                  <p className="text-sm text-muted-foreground">Belum ada pengeluaran.</p>
                ) : (
                  data.recent_expenses.map((e) => (
                    <div key={e.id} className="flex justify-between text-sm border-b pb-1.5 last:border-0">
                      <div className="min-w-0 pr-2">
                        <div className="font-mono text-xs font-medium">{e.document_number}</div>
                        <div className="text-xs text-muted-foreground truncate">
                          {e.category_name} • {formatShortDate(e.entry_date)}
                        </div>
                      </div>
                      <div className="text-right font-semibold text-red-700 shrink-0">{formatRupiah(e.amount)}</div>
                    </div>
                  ))
                )}
              </CardContent>
            </Card>
          </div>
        </>
      )}
    </div>
  );
}
