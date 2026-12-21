import { Link, useParams } from 'react-router-dom';
import { ArrowLeft } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { useSupplierPurchases } from '@/features/purchases/hooks/use-purchases';
import { formatDateTimeID, formatRupiah, formatShortDate } from '@/lib/format';
import { useSupplier } from '../hooks/use-suppliers';

export function SupplierDetailPage() {
  const { id = '' } = useParams();
  const { data: supplier, isLoading } = useSupplier(id);
  const { data: supPurchases } = useSupplierPurchases(id, 1);

  if (isLoading) {
    return <div className="py-10 text-center text-sm text-muted-foreground">Memuat detail supplier...</div>;
  }

  if (!supplier) {
    return <div className="py-10 text-center text-sm text-destructive">Supplier tidak ditemukan.</div>;
  }

  return (
    <div className="space-y-6">
      <div className="flex items-center gap-3">
        <Link to="/app/suppliers">
          <Button variant="outline" size="sm">
            <ArrowLeft className="h-4 w-4 mr-1" />
            Kembali
          </Button>
        </Link>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{supplier.name}</h1>
          <p className="text-sm text-muted-foreground">
            {supplier.supplier_code} • {supplier.is_active ? 'Aktif' : 'Nonaktif'}
          </p>
        </div>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Informasi Master Supplier</CardTitle>
          <CardDescription>Data kontak dan catatan pemasok.</CardDescription>
        </CardHeader>
        <CardContent className="grid gap-4 md:grid-cols-2 text-sm">
          <div>
            <div className="text-muted-foreground">Contact Person</div>
            <div className="font-medium">{supplier.contact_person || '-'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Status</div>
            <div className="font-medium">{supplier.is_active ? 'Aktif' : 'Nonaktif'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Nomor Telepon</div>
            <div className="font-medium">{supplier.phone || '-'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Email</div>
            <div className="font-medium">{supplier.email || '-'}</div>
          </div>
          <div className="md:col-span-2">
            <div className="text-muted-foreground">Alamat</div>
            <div className="font-medium">{supplier.address || '-'}</div>
          </div>
          <div className="md:col-span-2">
            <div className="text-muted-foreground">Catatan</div>
            <div className="font-medium">{supplier.notes || '-'}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Dibuat Pada</div>
            <div>{formatDateTimeID(supplier.created_at)}</div>
          </div>
          <div>
            <div className="text-muted-foreground">Terakhir Diubah</div>
            <div>{formatDateTimeID(supplier.updated_at)}</div>
          </div>
        </CardContent>
      </Card>

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Transaksi Pembelian</CardDescription>
            <CardTitle className="text-xl">{supPurchases?.summary.total_purchases_count ?? 0}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Nilai Pembelian</CardDescription>
            <CardTitle className="text-xl">{formatRupiah(supPurchases?.summary.total_purchase_amount ?? 0)}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Total Terbayar ke Supplier</CardDescription>
            <CardTitle className="text-xl">{formatRupiah(supPurchases?.summary.total_paid_amount ?? 0)}</CardTitle>
          </CardHeader>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Riwayat Pembelian dari Supplier</CardTitle>
        </CardHeader>
        <CardContent>
          {!supPurchases?.items.length ? (
            <div className="py-6 text-center text-sm text-muted-foreground">Belum ada transaksi pembelian.</div>
          ) : (
            <div className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">No. Pembelian</th>
                    <th className="py-2 pr-3">Tanggal</th>
                    <th className="py-2 pr-3 text-right">Total</th>
                    <th className="py-2 pr-3">Status</th>
                    <th className="py-2">Pembayaran</th>
                  </tr>
                </thead>
                <tbody>
                  {supPurchases.items.map((p) => (
                    <tr key={p.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono text-xs">
                        <Link to={`/app/purchases/${p.id}`} className="text-primary hover:underline">
                          {p.purchase_number}
                        </Link>
                      </td>
                      <td className="py-2.5 pr-3">{formatShortDate(p.purchase_date)}</td>
                      <td className="py-2.5 pr-3 text-right font-semibold">{formatRupiah(p.grand_total)}</td>
                      <td className="py-2.5 pr-3 text-xs">{p.status}</td>
                      <td className="py-2.5 text-xs">{p.payment_status}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          )}
        </CardContent>
      </Card>
    </div>
  );
}
