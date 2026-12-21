import { useState } from 'react';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { Download, Printer } from 'lucide-react';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';
import { formatDateTimeID, formatQty, formatRupiah } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { getStoreAccent } from '@/lib/store-theme';
import { useBusinessStore } from '@/stores/business-store';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import { ProfitLossTab } from '../components/profit-loss-tab';
import {
  useCashFlowReport,
  useCashierPerformance,
  useCustomerAnalytics,
  useExpenseReport,
  useIncomeReport,
  useInventoryAnalytics,
  useProductPerformance,
  useProfitLossReport,
  usePurchaseAnalytics,
  useSalesReport,
  useStoreComparison,
} from '../hooks/use-reports';
import { reportApi, type ReportPeriod } from '../api/report-api';

type ReportTab =
  | 'profit_loss'
  | 'cash_flow'
  | 'sales'
  | 'products'
  | 'inventory'
  | 'purchases'
  | 'customers'
  | 'stores'
  | 'cashiers'
  | 'income'
  | 'expenses';

const PERIOD_OPTIONS: { value: ReportPeriod; label: string }[] = [
  { value: 'today', label: 'Hari Ini' },
  { value: 'yesterday', label: 'Kemarin' },
  { value: 'last_7_days', label: '7 Hari Terakhir' },
  { value: 'last_30_days', label: '30 Hari Terakhir' },
  { value: 'this_month', label: 'Bulan Ini' },
  { value: 'last_month', label: 'Bulan Lalu' },
  { value: 'this_year', label: 'Tahun Ini' },
  { value: 'custom', label: 'Kustom' },
];

const EXPORT_TYPE_MAP: Partial<Record<ReportTab, string>> = {
  profit_loss: 'financial',
  cash_flow: 'cash_flow',
  sales: 'sales',
  products: 'products',
  inventory: 'inventory',
  purchases: 'purchases',
  customers: 'customers',
  stores: 'stores',
  cashiers: 'cashiers',
  income: 'incomes',
  expenses: 'expenses',
};

const TAB_LABELS: Record<ReportTab, string> = {
  profit_loss: 'Laporan Laba Rugi & Keuangan',
  cash_flow: 'Laporan Alur Kas (Cash Flow)',
  sales: 'Laporan Penjualan',
  products: 'Performa Produk',
  inventory: 'Analitik Stok & Inventori',
  purchases: 'Laporan Pembelian',
  customers: 'Analitik Pelanggan',
  stores: 'Perbandingan Performa Cabang',
  cashiers: 'Performa Kasir',
  income: 'Laporan Pemasukan Lain',
  expenses: 'Laporan Pengeluaran',
};

export function ReportsPage() {
  const { tr } = useT();
  const [tab, setTab] = useState<ReportTab>('profit_loss');
  const [period, setPeriod] = useState<ReportPeriod>('this_month');
  const [storeId, setStoreId] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [exporting, setExporting] = useState(false);

  const { data: me } = useMe();
  const { data: stores = [] } = useStores();
  const { activeStoreId } = useBusinessStore();
  const activeBiz = me?.businesses.find((b) => b.id === me.active_business_id);
  const effectiveStoreFilter = stores.length === 1 ? stores[0].id : storeId;
  const selectedStore = stores.find((s) => s.id === effectiveStoreFilter);
  const accent = getStoreAccent(stores, effectiveStoreFilter || activeStoreId);

  const filter = {
    period,
    store_id: effectiveStoreFilter || undefined,
    start_date: period === 'custom' ? startDate : undefined,
    end_date: period === 'custom' ? endDate : undefined,
  };

  const plQuery = useProfitLossReport(filter, tab === 'profit_loss');
  const cashFlowQuery = useCashFlowReport(filter, tab === 'cash_flow');
  const salesQuery = useSalesReport(filter, tab === 'sales');
  const incomeQuery = useIncomeReport(filter, tab === 'income');
  const expenseQuery = useExpenseReport(filter, tab === 'expenses');
  const prodQuery = useProductPerformance(filter, tab === 'products');
  const invQuery = useInventoryAnalytics(effectiveStoreFilter || undefined, tab === 'inventory');
  const purQuery = usePurchaseAnalytics(filter, tab === 'purchases');
  const custQuery = useCustomerAnalytics(filter, tab === 'customers');
  const storeCompQuery = useStoreComparison(filter, tab === 'stores');
  const cashierQuery = useCashierPerformance(filter, tab === 'cashiers');

  const handleScopeMode = (mode: 'all' | 'single') => {
    if (mode === 'all') {
      setStoreId('');
    } else {
      setStoreId(activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '');
    }
  };

  const exportType = EXPORT_TYPE_MAP[tab];

  const handleExport = async () => {
    if (!exportType) return;
    setExporting(true);
    try {
      await reportApi.exportCSV(exportType, filter);
    } finally {
      setExporting(false);
    }
  };

  return (
    <div className="space-y-6">
      {/* Executive Print / PDF Header */}
      <div className="hidden print:block border-b-2 border-slate-800 pb-4 mb-4">
        <div className="flex items-start justify-between">
          <div>
            <h1 className="text-xl font-bold text-slate-900">{activeBiz?.name || 'Laporan Bisnis'}</h1>
            <p className="text-sm font-semibold text-slate-700">{TAB_LABELS[tab]}</p>
            <p className="text-xs text-slate-600 mt-1">
              Cakupan: {selectedStore ? `${selectedStore.name} (${selectedStore.code})` : `Semua Cabang (${stores.length} Toko)`}
              {' • '}
              Periode: {PERIOD_OPTIONS.find((o) => o.value === period)?.label || period}
              {period === 'custom' && startDate && endDate ? ` (${startDate} s/d ${endDate})` : ''}
            </p>
          </div>
          <div className="text-right text-xs text-slate-500">
            <p>Dicetak oleh: {me?.user.name || '-'}</p>
            <p>Tanggal cetak: {new Date().toLocaleString('id-ID')}</p>
          </div>
        </div>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-4 print:hidden">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Laporan & Analitik Bisnis', 'Business Reports & Analytics')}</h1>
          <div className="mt-1 flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>{tr('Cakupan:', 'Scope:')}</span>
            {selectedStore ? (
              <span className={`inline-flex items-center gap-1.5 rounded-full border px-2.5 py-0.5 text-xs font-medium ${accent.badgeClass}`}>
                <span className={`h-1.5 w-1.5 rounded-full ${accent.dotClass}`} />
                {selectedStore.name} ({selectedStore.code})
              </span>
            ) : (
              <span className="inline-flex items-center rounded-full border bg-muted px-2.5 py-0.5 text-xs font-medium text-foreground">
                {tr(`Semua Cabang (${stores.length} Toko)`, `All Branches (${stores.length} Stores)`)}
              </span>
            )}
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
                  {tr('Semua Cabang', 'All Branches')}
                </button>
                <button
                  type="button"
                  onClick={() => handleScopeMode('single')}
                  className={`rounded-full px-3 py-1.5 font-medium transition-colors ${storeId ? 'bg-primary text-primary-foreground' : 'text-muted-foreground hover:text-foreground'}`}
                >
                  {tr('Per Cabang', 'By Branch')}
                </button>
              </div>
              {storeId && (
                <select
                  aria-label="Pilih cabang laporan"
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
            {PERIOD_OPTIONS.map((opt) => (
              <option key={opt.value} value={opt.value}>
                {opt.label}
              </option>
            ))}
          </select>
          {period === 'custom' && (
            <>
              <Input type="date" className="w-36" value={startDate} onChange={(e) => setStartDate(e.target.value)} />
              <span className="text-sm text-muted-foreground">s/d</span>
              <Input type="date" className="w-36" value={endDate} onChange={(e) => setEndDate(e.target.value)} />
            </>
          )}
          {exportType && (
            <Button variant="outline" size="sm" onClick={handleExport} disabled={exporting}>
              <Download className="h-4 w-4 mr-1.5" />
              {exporting ? tr('Mengekspor...', 'Exporting...') : 'Export CSV'}
            </Button>
          )}
          <Button variant="outline" size="sm" onClick={() => window.print()}>
            <Printer className="h-4 w-4 mr-1.5" />
            {tr('Export PDF / Cetak', 'Export PDF / Print')}
          </Button>
        </div>
      </div>

      <div className="flex flex-wrap gap-2 border-b pb-2 print:hidden">
        {(
          [
            ['profit_loss', tr('Laba Rugi', 'Profit & Loss')],
            ['cash_flow', tr('Alur Kas', 'Cash Flow')],
            ['sales', tr('Penjualan', 'Sales')],
            ['products', tr('Performa Produk', 'Product Performance')],
            ['inventory', tr('Analitik Stok', 'Inventory Analytics')],
            ['purchases', tr('Pembelian', 'Purchases')],
            ['customers', tr('Pelanggan', 'Customers')],
            ['stores', tr('Perbandingan Toko', 'Store Comparison')],
            ['cashiers', tr('Performa Kasir', 'Cashier Performance')],
            ['income', tr('Pemasukan Lain', 'Other Income')],
            ['expenses', tr('Pengeluaran', 'Expenses')],
          ] as [ReportTab, string][]
        ).map(([key, label]) => (
          <Button
            key={key}
            variant={tab === key ? 'default' : 'outline'}
            size="sm"
            onClick={() => setTab(key)}
          >
            {label}
          </Button>
        ))}
      </div>

      {tab === 'profit_loss' && (
        <ProfitLossTab data={plQuery.data} isLoading={plQuery.isLoading} />
      )}

      {tab === 'cash_flow' && cashFlowQuery.data && (
        <div className="space-y-6">
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4 tabular-nums">
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>{tr('Total Kas Masuk (Inflow)', 'Total Cash Inflow')}</CardDescription>
                <CardTitle className="text-2xl text-emerald-700 dark:text-emerald-400">
                  {formatRupiah(cashFlowQuery.data.total_inflow)}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground space-y-0.5">
                <div>{tr('Tunai', 'Cash')}: {formatRupiah(cashFlowQuery.data.sales_cash_inflow)}</div>
                <div>{tr('Non-Tunai', 'Non-Cash')}: {formatRupiah(cashFlowQuery.data.sales_non_cash_inflow)}</div>
                <div>{tr('Lainnya', 'Other')}: {formatRupiah(cashFlowQuery.data.other_income_inflow)}</div>
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>{tr('Total Kas Keluar (Outflow)', 'Total Cash Outflow')}</CardDescription>
                <CardTitle className="text-2xl text-red-700 dark:text-red-400">
                  {formatRupiah(cashFlowQuery.data.total_outflow)}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground space-y-0.5">
                <div>{tr('Pengeluaran', 'Expenses')}: {formatRupiah(cashFlowQuery.data.expense_outflow)}</div>
                <div>{tr('Pembayaran Supplier', 'Supplier Payments')}: {formatRupiah(cashFlowQuery.data.purchase_outflow)}</div>
              </CardContent>
            </Card>
            <Card variant="aloe">
              <CardHeader className="pb-2">
                <CardDescription className="text-black/75">{tr('Arus Kas Bersih (Net Flow)', 'Net Cash Flow')}</CardDescription>
                <CardTitle className="text-2xl text-black">
                  {formatRupiah(cashFlowQuery.data.net_cash_flow)}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-black/75">
                {tr('Periode', 'Period')} {cashFlowQuery.data.start_date} - {cashFlowQuery.data.end_date}
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>{tr('Total Saldo Akun Kas & Bank', 'Total Cash & Bank Balance')}</CardDescription>
                <CardTitle className="text-2xl">
                  {formatRupiah(cashFlowQuery.data.total_account_balance)}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                {cashFlowQuery.data.accounts.length} {tr('akun aktif', 'active accounts')}
              </CardContent>
            </Card>
          </div>

          {(cashFlowQuery.data.daily_series?.length ?? 0) > 0 && (
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Grafik Alur Kas Harian (Masuk vs Keluar)</CardTitle>
              </CardHeader>
              <CardContent className="h-72">
                <ResponsiveContainer width="100%" height="100%">
                  <BarChart data={cashFlowQuery.data.daily_series}>
                    <CartesianGrid strokeDasharray="3 3" />
                    <XAxis dataKey="date" tickFormatter={(v) => String(v).slice(5)} fontSize={12} />
                    <YAxis fontSize={12} tickFormatter={(v) => `${Math.round(Number(v) / 1000)}k`} />
                    <Tooltip formatter={(val) => formatRupiah(Number(val))} />
                    <Bar dataKey="inflow" name="Kas Masuk" fill="#16a34a" radius={[4, 4, 0, 0]} />
                    <Bar dataKey="outflow" name="Kas Keluar" fill="#dc2626" radius={[4, 4, 0, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              </CardContent>
            </Card>
          )}

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Posisi Saldo per Akun Kas &amp; Bank</CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-xs uppercase text-muted-foreground">
                    <th className="py-2 pr-4">Akun</th>
                    <th className="py-2 pr-4">Tipe</th>
                    <th className="py-2 pr-4">Cabang</th>
                    <th className="py-2 text-right">Saldo Saat Ini</th>
                  </tr>
                </thead>
                <tbody>
                  {cashFlowQuery.data.accounts.map((a) => (
                    <tr key={a.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-4 font-medium">{a.name}</td>
                      <td className="py-2.5 pr-4 text-xs font-mono">{a.account_type}</td>
                      <td className="py-2.5 pr-4 text-muted-foreground">{a.store_name}</td>
                      <td className="py-2.5 text-right font-mono font-semibold tabular-nums">
                        {formatRupiah(a.current_balance)}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'sales' && salesQuery.data && (
        <div className="space-y-6">
          <div className="grid gap-4 md:grid-cols-4">
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Penjualan Bersih (Net Sales)</CardDescription>
                <CardTitle className="text-xl">{formatRupiah(salesQuery.data.net_sales)}</CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                Gross {formatRupiah(salesQuery.data.gross_subtotal)} - Diskon {formatRupiah(salesQuery.data.total_discount)}
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Transaksi Aktif / Void</CardDescription>
                <CardTitle className="text-xl">
                  {salesQuery.data.completed_count} / {salesQuery.data.voided_count}
                </CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                Item terjual: {formatQty(salesQuery.data.total_items_sold)}
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Rata-rata Transaksi</CardDescription>
                <CardTitle className="text-xl">{formatRupiah(salesQuery.data.average_transaction_value)}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Grand Total (Termasuk Pajak)</CardDescription>
                <CardTitle className="text-xl">{formatRupiah(salesQuery.data.grand_total)}</CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                Pajak: {formatRupiah(salesQuery.data.total_tax)}
              </CardContent>
            </Card>
          </div>
          <div className="grid gap-6 md:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Metode Pembayaran (Berdasarkan Nilai Payment)</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                {salesQuery.data.sales_by_payment_method.map((pm) => (
                  <div key={pm.code} className="flex justify-between text-sm">
                    <span>
                      {pm.name} ({pm.payment_count}x)
                    </span>
                    <span className="font-semibold">
                      {formatRupiah(pm.total_amount)} ({pm.percentage}%)
                    </span>
                  </div>
                ))}
              </CardContent>
            </Card>
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Produk Terlaris</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2">
                {salesQuery.data.best_selling_products.map((p) => (
                  <div key={p.product_id} className="flex justify-between text-sm">
                    <span>{p.product_name}</span>
                    <span className="font-semibold">
                      {formatRupiah(p.total_sales)} ({formatQty(p.quantity_sold)})
                    </span>
                  </div>
                ))}
              </CardContent>
            </Card>
          </div>
        </div>
      )}

      {tab === 'products' && prodQuery.data && (
        <div className="space-y-6">
          <div className="grid gap-6 lg:grid-cols-2">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Produk Terlaris (Best Selling)</CardTitle>
              </CardHeader>
              <CardContent className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-2">Produk</th>
                      <th className="py-2 pr-2">Kategori</th>
                      <th className="py-2 pr-2 text-right">Qty</th>
                      <th className="py-2 text-right">Penjualan</th>
                    </tr>
                  </thead>
                  <tbody>
                    {prodQuery.data.best_selling.map((p) => (
                      <tr key={p.product_id} className="border-b last:border-0">
                        <td className="py-2 pr-2 font-medium">{p.product_name}</td>
                        <td className="py-2 pr-2 text-xs">{p.category_name}</td>
                        <td className="py-2 pr-2 text-right">{formatQty(p.quantity_sold)}</td>
                        <td className="py-2 text-right font-semibold">{formatRupiah(p.total_sales)}</td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">Penjualan per Kategori</CardTitle>
              </CardHeader>
              <CardContent className="space-y-2.5">
                {prodQuery.data.by_category.map((c) => (
                  <div key={c.category_name} className="flex justify-between text-sm border-b pb-2 last:border-0">
                    <div>
                      <div className="font-medium">{c.category_name}</div>
                      <div className="text-xs text-muted-foreground">{formatQty(c.quantity_sold)} unit terjual</div>
                    </div>
                    <div className="text-right">
                      <div className="font-semibold">{formatRupiah(c.total_sales)}</div>
                      <div className="text-xs text-muted-foreground">{c.percentage}%</div>
                    </div>
                  </div>
                ))}
              </CardContent>
            </Card>
          </div>
        </div>
      )}

      {tab === 'inventory' && invQuery.data && (
        <div className="space-y-4">
          <div className="grid gap-4 md:grid-cols-3">
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Total Baris Inventory</CardDescription>
                <CardTitle className="text-xl">{invQuery.data.total_items}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Low Stock</CardDescription>
                <CardTitle className="text-xl text-amber-600">{invQuery.data.low_stock_count}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Out of Stock (0)</CardDescription>
                <CardTitle className="text-xl text-red-600">{invQuery.data.out_of_stock_count}</CardTitle>
              </CardHeader>
            </Card>
          </div>
          <div className="rounded-md border bg-muted/40 px-4 py-3 text-xs text-muted-foreground">
            {invQuery.data.valuation_note}
          </div>
          <Card>
            <CardContent className="pt-4 overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Produk</th>
                    <th className="py-2 pr-3">Toko</th>
                    <th className="py-2 pr-3 text-right">Stok</th>
                    <th className="py-2 pr-3 text-right">Minimum</th>
                    <th className="py-2">Status</th>
                  </tr>
                </thead>
                <tbody>
                  {invQuery.data.items.map((it) => (
                    <tr key={`${it.store_id}-${it.product_id}`} className="border-b last:border-0">
                      <td className="py-2 pr-3 font-medium">{it.product_name}</td>
                      <td className="py-2 pr-3">{it.store_name}</td>
                      <td className="py-2 pr-3 text-right font-semibold">
                        {formatQty(it.quantity)} {it.unit}
                      </td>
                      <td className="py-2 pr-3 text-right">{formatQty(it.minimum_stock)}</td>
                      <td className="py-2 text-xs font-medium">{it.stock_status}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'purchases' && purQuery.data && (
        <div className="space-y-6">
          <div className="grid gap-4 md:grid-cols-4">
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Total Nilai Pembelian</CardDescription>
                <CardTitle className="text-xl">{formatRupiah(purQuery.data.total_purchase)}</CardTitle>
              </CardHeader>
              <CardContent className="text-xs text-muted-foreground">
                {purQuery.data.total_transactions} transaksi valid
              </CardContent>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Dipesan / Diterima</CardDescription>
                <CardTitle className="text-xl">
                  {formatQty(purQuery.data.total_items_purchased)} / {formatQty(purQuery.data.total_goods_received)}
                </CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Total Pembayaran Supplier</CardDescription>
                <CardTitle className="text-xl">{formatRupiah(purQuery.data.total_payments)}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Sisa Tagihan Pembelian</CardDescription>
                <CardTitle className="text-xl text-amber-600">
                  {formatRupiah(purQuery.data.outstanding_balance)}
                </CardTitle>
              </CardHeader>
            </Card>
          </div>
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Pembelian per Supplier</CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Supplier</th>
                    <th className="py-2 pr-3 text-right">Transaksi</th>
                    <th className="py-2 pr-3 text-right">Total Pembelian</th>
                    <th className="py-2 pr-3 text-right">Terbayar</th>
                    <th className="py-2 text-right">Sisa Tagihan</th>
                  </tr>
                </thead>
                <tbody>
                  {purQuery.data.by_supplier.map((s) => (
                    <tr key={s.supplier_id} className="border-b last:border-0">
                      <td className="py-2 pr-3 font-medium">{s.supplier_name}</td>
                      <td className="py-2 pr-3 text-right">{s.transaction_count}</td>
                      <td className="py-2 pr-3 text-right font-semibold">{formatRupiah(s.total_purchase)}</td>
                      <td className="py-2 pr-3 text-right">{formatRupiah(s.total_paid)}</td>
                      <td className="py-2 text-right">{formatRupiah(s.outstanding)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'customers' && custQuery.data && (
        <div className="space-y-6">
          <div className="grid gap-4 md:grid-cols-4">
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Total Pelanggan</CardDescription>
                <CardTitle className="text-xl">{custQuery.data.total_customers}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Pelanggan Aktif</CardDescription>
                <CardTitle className="text-xl">{custQuery.data.active_customers}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Pelanggan Baru (Periode)</CardDescription>
                <CardTitle className="text-xl">{custQuery.data.new_customers_in_period}</CardTitle>
              </CardHeader>
            </Card>
            <Card>
              <CardHeader className="pb-2">
                <CardDescription>Bertransaksi di Periode</CardDescription>
                <CardTitle className="text-xl">{custQuery.data.customers_with_transactions}</CardTitle>
              </CardHeader>
            </Card>
          </div>
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Top Pelanggan (Transaksi Aktif)</CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Pelanggan</th>
                    <th className="py-2 pr-3">Telepon</th>
                    <th className="py-2 pr-3 text-right">Frekuensi</th>
                    <th className="py-2 pr-3 text-right">Total Net Sales</th>
                    <th className="py-2">Transaksi Terakhir</th>
                  </tr>
                </thead>
                <tbody>
                  {custQuery.data.top_customers.map((c) => (
                    <tr key={c.customer_id} className="border-b last:border-0">
                      <td className="py-2 pr-3 font-medium">{c.customer_name}</td>
                      <td className="py-2 pr-3">{c.phone || '-'}</td>
                      <td className="py-2 pr-3 text-right">{c.transaction_count}x</td>
                      <td className="py-2 pr-3 text-right font-semibold">{formatRupiah(c.total_net_sales)}</td>
                      <td className="py-2 text-xs">{formatDateTimeID(c.last_transaction_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'stores' && storeCompQuery.data && (
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Grafik Perbandingan Net Sales Antar Toko</CardTitle>
            </CardHeader>
            <CardContent className="h-64">
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={storeCompQuery.data.stores}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis dataKey="store_name" fontSize={12} />
                  <YAxis fontSize={12} tickFormatter={(v) => `${Math.round(Number(v) / 1000)}k`} />
                  <Tooltip formatter={(value) => formatRupiah(Number(value))} />
                  <Bar dataKey="net_sales" name="Net Sales" fill="#2563eb" />
                  <Bar dataKey="estimated_net_profit" name="Estimasi Laba" fill="#16a34a" />
                </BarChart>
              </ResponsiveContainer>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="pt-4 overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">#</th>
                    <th className="py-2 pr-3">Toko</th>
                    <th className="py-2 pr-3 text-right">Transaksi</th>
                    <th className="py-2 pr-3 text-right">Net Sales</th>
                    <th className="py-2 pr-3 text-right">Rata-rata</th>
                    <th className="py-2 pr-3 text-right">Produk Terjual</th>
                    <th className="py-2 text-right">Estimasi Laba</th>
                  </tr>
                </thead>
                <tbody>
                  {storeCompQuery.data.stores.map((st) => (
                    <tr key={st.store_id} className="border-b last:border-0">
                      <td className="py-2 pr-3 font-bold">{st.rank}</td>
                      <td className="py-2 pr-3 font-medium">
                        {st.store_name} <span className="text-xs text-muted-foreground">({st.store_code})</span>
                      </td>
                      <td className="py-2 pr-3 text-right">{st.transaction_count}</td>
                      <td className="py-2 pr-3 text-right font-semibold">{formatRupiah(st.net_sales)}</td>
                      <td className="py-2 pr-3 text-right">{formatRupiah(st.average_transaction_value)}</td>
                      <td className="py-2 pr-3 text-right">{formatQty(st.total_products_sold)}</td>
                      <td className="py-2 text-right font-semibold">{formatRupiah(st.estimated_net_profit)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'cashiers' && cashierQuery.data && (
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Performa Kasir (Data Aktual Transaksi)</CardTitle>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b text-left text-muted-foreground">
                  <th className="py-2 pr-3">Kasir</th>
                  <th className="py-2 pr-3 text-right">Transaksi Aktif</th>
                  <th className="py-2 pr-3 text-right">Transaksi Void</th>
                  <th className="py-2 pr-3 text-right">Total Net Sales</th>
                  <th className="py-2 text-right">Rata-rata Transaksi</th>
                </tr>
              </thead>
              <tbody>
                {cashierQuery.data.cashiers.map((c) => (
                  <tr key={c.cashier_id} className="border-b last:border-0">
                    <td className="py-2 pr-3 font-medium">{c.cashier_name}</td>
                    <td className="py-2 pr-3 text-right">{c.completed_count}</td>
                    <td className="py-2 pr-3 text-right text-red-600">{c.voided_count}</td>
                    <td className="py-2 pr-3 text-right font-semibold">{formatRupiah(c.total_net_sales)}</td>
                    <td className="py-2 text-right">{formatRupiah(c.average_transaction_value)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      {tab === 'income' && incomeQuery.data && (
        <Card>
          <CardHeader>
            <CardTitle>Laporan Pemasukan Lain-Lain (Manual Income)</CardTitle>
            <CardDescription>
              Total: {formatRupiah(incomeQuery.data.total_amount)} ({incomeQuery.data.total_count} entri)
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {incomeQuery.data.by_category.map((c) => (
              <div key={c.category_name} className="flex justify-between border-b pb-2 last:border-0 text-sm">
                <span>
                  {c.category_name} ({c.entry_count})
                </span>
                <span className="font-semibold">
                  {formatRupiah(c.total_amount)} ({c.percentage}%)
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      )}

      {tab === 'expenses' && expenseQuery.data && (
        <Card>
          <CardHeader>
            <CardTitle>Laporan Pengeluaran</CardTitle>
            <CardDescription>
              Total: {formatRupiah(expenseQuery.data.total_amount)} ({expenseQuery.data.total_count} entri)
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {expenseQuery.data.by_category.map((c) => (
              <div key={c.category_name} className="flex justify-between border-b pb-2 last:border-0 text-sm">
                <span>
                  {c.category_name} ({c.entry_count})
                </span>
                <span className="font-semibold">
                  {formatRupiah(c.total_amount)} ({c.percentage}%)
                </span>
              </div>
            ))}
          </CardContent>
        </Card>
      )}
    </div>
  );
}
