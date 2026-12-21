import { useState } from 'react';
import { Link } from 'react-router-dom';
import { Eye, Receipt, Search } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { PageHeader } from '@/components/ui/page-header';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { formatRupiah } from '@/lib/format';
import { useTransactions } from '@/features/pos/hooks/use-pos';

export function TransactionsPage() {
  const { tr } = useT();
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState('');
  const [startDate, setStartDate] = useState('');
  const [endDate, setEndDate] = useState('');
  const [sortDir, setSortDir] = useState<'desc' | 'asc'>('desc');
  const [page, setPage] = useState(1);

  const txQuery = useTransactions({
    search: search || undefined,
    status: statusFilter || undefined,
    start_date: startDate || undefined,
    end_date: endDate || undefined,
    sort_dir: sortDir,
    page,
    limit: 20,
  });

  return (
    <div className="max-w-6xl mx-auto space-y-6">
      <PageHeader
        title={tr('Riwayat Transaksi', 'Transaction History')}
        description={tr('Daftar transaksi penjualan POS dan status pembatalan', 'List of POS sales transactions and void status')}
        actions={
          <Button asChild size="sm">
            <Link to="/app/pos">{tr('Buka Kasir (POS)', 'Open POS')}</Link>
          </Button>
        }
      />

      <Card>
        <CardHeader>
          <CardTitle className="flex items-center gap-2 text-base">
            <Receipt className="h-4 w-4" />
            <span>{tr('Filter Transaksi', 'Filter Transactions')}</span>
          </CardTitle>
          <div className="flex flex-wrap gap-2 pt-2">
            <div className="relative flex-1 min-w-[200px]">
              <Search className="h-4 w-4 absolute left-3 top-3 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => {
                  setSearch(e.target.value);
                  setPage(1);
                }}
                placeholder={tr('Cari nomor transaksi (TRX-...)...', 'Search transaction number (TRX-...)...')}
                className="h-10 w-full pl-9 pr-3 py-2 rounded-md border border-border bg-card text-sm"
              />
            </div>

            <select
              aria-label="Filter status transaksi"
              value={statusFilter}
              onChange={(e) => {
                setStatusFilter(e.target.value);
                setPage(1);
              }}
              className="h-10 rounded-md border border-border bg-card px-3 py-2 text-sm"
            >
              <option value="">{tr('Semua Status', 'All Status')}</option>
              <option value="COMPLETED">COMPLETED</option>
              <option value="VOIDED">VOIDED</option>
            </select>

            <input
              type="date"
              aria-label="Tanggal mulai"
              value={startDate}
              onChange={(e) => {
                setStartDate(e.target.value);
                setPage(1);
              }}
              className="h-10 rounded-md border border-border bg-card px-3 py-2 text-sm"
            />
            <input
              type="date"
              aria-label="Tanggal selesai"
              value={endDate}
              onChange={(e) => {
                setEndDate(e.target.value);
                setPage(1);
              }}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            />

            <select
              value={sortDir}
              onChange={(e) => setSortDir(e.target.value as 'asc' | 'desc')}
              className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            >
              <option value="desc">Terbaru</option>
              <option value="asc">Terlama</option>
            </select>
          </div>
        </CardHeader>
        <CardContent>
          {txQuery.isLoading && (
            <p className="text-sm text-muted-foreground">Memuat riwayat transaksi...</p>
          )}
          {txQuery.isError && (
            <p className="text-sm text-destructive">{getApiErrorMessage(txQuery.error)}</p>
          )}
          {txQuery.data && txQuery.data.data.length === 0 && (
            <p className="text-sm text-muted-foreground py-8 text-center">
              Belum ada transaksi penjualan.
            </p>
          )}
          {txQuery.data && txQuery.data.data.length > 0 && (
            <>
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-4">{tr('No. Transaksi', 'Transaction No.')}</th>
                      <th className="py-2 pr-4">{tr('Tanggal', 'Date')}</th>
                      <th className="py-2 pr-4">{tr('Kasir', 'Cashier')}</th>
                      <th className="py-2 pr-4">{tr('Item', 'Items')}</th>
                      <th className="py-2 pr-4">Grand Total</th>
                      <th className="py-2 pr-4">Status</th>
                      <th className="py-2 text-right">{tr('Aksi', 'Actions')}</th>
                    </tr>
                  </thead>
                  <tbody>
                    {txQuery.data.data.map((s) => (
                      <tr key={s.id} className="border-b last:border-0">
                        <td className="py-3 pr-4 font-mono text-xs font-semibold">
                          <Link to={`/app/transactions/${s.id}`} className="hover:underline">
                            {s.transaction_number}
                          </Link>
                        </td>
                        <td className="py-3 pr-4 text-xs text-muted-foreground whitespace-nowrap">
                          {new Date(s.created_at).toLocaleString('id-ID')}
                        </td>
                        <td className="py-3 pr-4">{s.cashier_name}</td>
                        <td className="py-3 pr-4">{s.item_count}</td>
                        <td className="py-3 pr-4 font-semibold">{formatRupiah(s.grand_total)}</td>
                        <td className="py-3 pr-4">
                          <span
                            className={`rounded px-2 py-0.5 text-xs font-medium ${
                              s.status === 'COMPLETED'
                                ? 'bg-emerald-500/10 text-emerald-700'
                                : 'bg-destructive/10 text-destructive'
                            }`}
                          >
                            {s.status}
                          </span>
                        </td>
                        <td className="py-3 text-right">
                          <Button asChild size="sm" variant="ghost">
                            <Link to={`/app/transactions/${s.id}`}>
                              <Eye className="h-4 w-4 mr-1" />
                              Detail & Struk
                            </Link>
                          </Button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {txQuery.data.meta.total_pages > 1 && (
                <div className="flex items-center justify-between pt-4 text-sm">
                  <span className="text-muted-foreground">
                    Halaman {txQuery.data.meta.page} dari {txQuery.data.meta.total_pages}
                  </span>
                  <div className="space-x-2">
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={page <= 1}
                      onClick={() => setPage((p) => p - 1)}
                    >
                      Sebelumnya
                    </Button>
                    <Button
                      size="sm"
                      variant="outline"
                      disabled={page >= txQuery.data.meta.total_pages}
                      onClick={() => setPage((p) => p + 1)}
                    >
                      Berikutnya
                    </Button>
                  </div>
                </div>
              )}
            </>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
