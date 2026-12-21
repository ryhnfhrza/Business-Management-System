import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { formatRupiah } from '@/lib/format';
import type { ProfitLossReportDTO } from '../api/report-api';

interface ProfitLossTabProps {
  data?: ProfitLossReportDTO;
  isLoading: boolean;
}

export function ProfitLossTab({ data, isLoading }: ProfitLossTabProps) {
  if (isLoading) {
    return (
      <Card>
        <CardContent className="py-8 text-center text-sm text-muted-foreground">
          Memuat laporan keuangan...
        </CardContent>
      </Card>
    );
  }
  if (!data) return null;

  const totalRev = data.revenue.total_revenue;
  const totalExp = data.expenses.total_expenses;
  const netProfit = data.estimated_net_profit;
  const profitMargin = totalRev > 0 ? (netProfit * 100) / totalRev : 0;
  const expenseRatio = totalRev > 0 ? (totalExp * 100) / totalRev : 0;

  return (
    <div className="space-y-6">
      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Pendapatan</CardDescription>
            <CardTitle className="text-xl">{formatRupiah(totalRev)}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Sales {formatRupiah(data.revenue.net_sales)} + Lainnya {formatRupiah(data.revenue.other_income)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Pengeluaran</CardDescription>
            <CardTitle className="text-xl text-red-600">{formatRupiah(totalExp)}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Rasio biaya: {expenseRatio.toFixed(1)}% dari pendapatan
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Estimasi Laba Bersih</CardDescription>
            <CardTitle className={`text-xl ${netProfit >= 0 ? 'text-emerald-600' : 'text-red-600'}`}>
              {formatRupiah(netProfit)}
            </CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Net Profit Margin: {profitMargin.toFixed(1)}%
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Pajak Terkumpul (PPN)</CardDescription>
            <CardTitle className="text-xl">{formatRupiah(data.total_tax_collected)}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Titipan pajak (tidak dihitung sebagai laba)
          </CardContent>
        </Card>
      </div>

      <div className="grid gap-6 lg:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle>Rincian Laba Rugi (Simple P&amp;L)</CardTitle>
            <CardDescription>
              Periode: {data.start_date} s/d {data.end_date}
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            <div className="space-y-2 border-b pb-4">
              <h3 className="font-semibold text-sm text-muted-foreground uppercase">Pendapatan (Revenue)</h3>
              <div className="flex justify-between text-sm">
                <span>Penjualan Bersih (Net Sales, Tax-Exclusive)</span>
                <span className="font-medium">{formatRupiah(data.revenue.net_sales)}</span>
              </div>
              <div className="flex justify-between text-sm">
                <span>Pemasukan Lain-Lain (Manual Income)</span>
                <span className="font-medium">{formatRupiah(data.revenue.other_income)}</span>
              </div>
              <div className="flex justify-between font-semibold pt-2 border-t">
                <span>Total Pendapatan</span>
                <span>{formatRupiah(data.revenue.total_revenue)}</span>
              </div>
            </div>

            <div className="space-y-2 border-b pb-4">
              <h3 className="font-semibold text-sm text-muted-foreground uppercase">Harga Pokok Penjualan (HPP / COGS)</h3>
              <div className="flex justify-between text-sm">
                <span>Estimasi Modal Produk Terjual (Snapshot HPP)</span>
                <span className="font-medium text-amber-600">-{formatRupiah(data.estimated_cogs)}</span>
              </div>
              <div className="flex justify-between font-semibold pt-2 border-t">
                <span>Laba Kotor (Gross Profit • Margin {data.gross_margin_pct.toFixed(1)}%)</span>
                <span className={data.gross_profit >= 0 ? 'text-emerald-600' : 'text-red-600'}>
                  {formatRupiah(data.gross_profit)}
                </span>
              </div>
            </div>

            <div className="space-y-2 border-b pb-4">
              <h3 className="font-semibold text-sm text-muted-foreground uppercase">Pengeluaran per Kategori</h3>
              {data.expenses.by_category.length === 0 ? (
                <p className="text-sm text-muted-foreground">Tidak ada pengeluaran pada periode ini.</p>
              ) : (
                data.expenses.by_category.map((cat) => {
                  const share = data.expenses.total_expenses > 0
                    ? (cat.total_amount * 100) / data.expenses.total_expenses
                    : 0;
                  return (
                    <div key={cat.category_id} className="flex justify-between text-sm">
                      <span>
                        {cat.category_name}{' '}
                        <span className="text-xs text-muted-foreground">
                          ({cat.entry_count} trx • {share.toFixed(1)}%)
                        </span>
                      </span>
                      <span className="font-medium">{formatRupiah(cat.total_amount)}</span>
                    </div>
                  );
                })
              )}
              <div className="flex justify-between font-semibold pt-2 border-t text-red-600">
                <span>Total Pengeluaran</span>
                <span>-{formatRupiah(data.expenses.total_expenses)}</span>
              </div>
            </div>

            <div className="rounded-lg bg-muted/50 p-4 space-y-2">
              <div className="flex justify-between text-lg font-bold">
                <span>Estimasi Laba Bersih</span>
                <span className={data.estimated_net_profit >= 0 ? 'text-emerald-600' : 'text-red-600'}>
                  {formatRupiah(data.estimated_net_profit)}
                </span>
              </div>
              <p className="text-xs text-muted-foreground pt-1">{data.disclaimer}</p>
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle>Komposisi Pengeluaran per Kategori</CardTitle>
            <CardDescription>Distribusi biaya operasional pada periode terpilih</CardDescription>
          </CardHeader>
          <CardContent className="h-80">
            {data.expenses.by_category.length === 0 ? (
              <div className="h-full flex items-center justify-center text-sm text-muted-foreground">
                Belum ada data pengeluaran untuk ditampilkan.
              </div>
            ) : (
              <ResponsiveContainer width="100%" height="100%">
                <BarChart data={data.expenses.by_category} layout="vertical" margin={{ left: 16 }}>
                  <CartesianGrid strokeDasharray="3 3" />
                  <XAxis type="number" tickFormatter={(v) => `Rp${Math.round(Number(v) / 1000)}k`} fontSize={12} />
                  <YAxis type="category" dataKey="category_name" width={110} fontSize={12} />
                  <Tooltip formatter={(val) => formatRupiah(Number(val))} />
                  <Bar dataKey="total_amount" name="Nominal" fill="#dc2626" radius={[0, 4, 4, 0]} />
                </BarChart>
              </ResponsiveContainer>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
