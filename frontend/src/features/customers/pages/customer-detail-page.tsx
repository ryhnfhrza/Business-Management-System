import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { formatDateTimeID, formatRupiah } from '@/lib/format';
import { useCustomer, useCustomerSales, useCustomerSummary } from '../hooks/use-customers';

export function CustomerDetailPage() {
  const { id = '' } = useParams();
  const [page, setPage] = useState(1);

  const { data: customer, isLoading } = useCustomer(id);
  const { data: summary } = useCustomerSummary(id);
  const { data: salesData, isLoading: loadingSales } = useCustomerSales(id, page);

  if (isLoading) {
    return <div className="py-10 text-center text-sm text-muted-foreground">Memuat detail pelanggan...</div>;
  }

  if (!customer) {
    return <div className="py-10 text-center text-sm text-destructive">Pelanggan tidak ditemukan.</div>;
  }

  const sales = salesData?.items || [];
  const meta = salesData?.meta;

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Link to="/app/customers">
          <Button variant="outline" size="sm">
            <ArrowLeft className="h-4 w-4 mr-1" />
            Kembali
          </Button>
        </Link>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{customer.name}</h1>
          <p className="text-sm text-muted-foreground">
            {customer.customer_code} • {customer.is_active ? 'Aktif' : 'Nonaktif'}
          </p>
        </div>
      </div>

      <div className="grid gap-4 md:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Transaksi Aktif</CardDescription>
            <CardTitle className="text-xl">{summary?.active_transactions_count ?? 0}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Transaksi void: {summary?.voided_transactions_count ?? 0}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Nilai Transaksi Aktif</CardDescription>
            <CardTitle className="text-xl">{formatRupiah(summary?.total_active_spent ?? 0)}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Transaksi Terakhir</CardDescription>
            <CardTitle className="text-base">
              {summary?.last_transaction_at ? formatDateTimeID(summary.last_transaction_at) : '-'}
            </CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Terdaftar Sejak</CardDescription>
            <CardTitle className="text-base">{formatDateTimeID(customer.created_at)}</CardTitle>
          </CardHeader>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Informasi Pelanggan</CardTitle>
        </CardHeader>
        <CardContent className="grid gap-3 md:grid-cols-2 text-sm">
          <div>
            <span className="text-muted-foreground">Telepon:</span>{' '}
            <span className="font-medium">{customer.phone || '-'}</span>
          </div>
          <div>
            <span className="text-muted-foreground">Email:</span>{' '}
            <span className="font-medium">{customer.email || '-'}</span>
          </div>
          <div className="md:col-span-2">
            <span className="text-muted-foreground">Alamat:</span>{' '}
            <span className="font-medium">{customer.address || '-'}</span>
          </div>
          <div className="md:col-span-2">
            <span className="text-muted-foreground">Catatan:</span>{' '}
            <span className="font-medium">{customer.notes || '-'}</span>
          </div>
          <div>
            <span className="text-muted-foreground">Terakhir Diubah:</span>{' '}
            <span>{formatDateTimeID(customer.updated_at)}</span>
          </div>
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Riwayat Transaksi Penjualan</CardTitle>
          <CardDescription>Transaksi void tetap ditampilkan dan tidak dihitung dalam total aktif.</CardDescription>
        </CardHeader>
        <CardContent>
          {loadingSales ? (
            <div className="py-8 text-center text-sm text-muted-foreground">Memuat riwayat transaksi...</div>
          ) : sales.length === 0 ? (
            <div className="py-8 text-center text-sm text-muted-foreground">Belum ada transaksi untuk pelanggan ini.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">No. Transaksi</th>
                    <th className="py-2 pr-3">Tanggal</th>
                    <th className="py-2 pr-3">Kasir</th>
                    <th className="py-2 pr-3 text-right">Item</th>
                    <th className="py-2 pr-3 text-right">Total</th>
                    <th className="py-2">Status</th>
                  </tr>
                </thead>
                <tbody>
                  {sales.map((s) => (
                    <tr key={s.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs">
                        <Link to={`/app/transactions/${s.id}`} className="text-primary hover:underline">
                          {s.transaction_number}
                        </Link>
                      </td>
                      <td className="py-2.5 pr-3 text-xs">{formatDateTimeID(s.created_at)}</td>
                      <td className="py-2.5 pr-3">{s.cashier_name}</td>
                      <td className="py-2.5 pr-3 text-right">{s.item_count}</td>
                      <td className="py-2.5 pr-3 text-right font-semibold">{formatRupiah(s.grand_total)}</td>
                      <td className="py-2.5">
                        <span
                          className={
                            s.status === 'COMPLETED'
                              ? 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-emerald-100 text-emerald-800'
                              : 'inline-flex rounded px-2 py-0.5 text-xs font-medium bg-red-100 text-red-800'
                          }
                        >
                          {s.status}
                        </span>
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
                Halaman {meta.page} dari {meta.total_pages}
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
