import { useEffect, useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { AlertCircle, ArrowLeft, Ban, Printer } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { getApiErrorMessage } from '@/lib/api-client';
import { formatQuantity } from '@/lib/format';
import { formatRupiah } from '@/lib/format';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useTransaction, useVoidTransaction } from '@/features/pos/hooks/use-pos';

export function TransactionDetailPage() {
  const { id } = useParams<{ id: string }>();
  const { data: me } = useMe();
  const canVoid = me?.active_permissions?.includes('transaction.void');

  const txQuery = useTransaction(id);
  const voidMutation = useVoidTransaction();

  const [paperWidth, setPaperWidth] = useState<'58mm' | '80mm'>('80mm');
  const [voidOpen, setVoidOpen] = useState(false);
  const [voidReason, setVoidReason] = useState('');
  const [restockMap, setRestockMap] = useState<Record<string, boolean>>({});

  useEffect(() => {
    if (txQuery.data?.items) {
      const initial: Record<string, boolean> = {};
      for (const item of txQuery.data.items) {
        initial[item.id] = true;
      }
      setRestockMap(initial);
    }
  }, [txQuery.data?.items]);

  if (txQuery.isLoading) {
    return <p className="text-sm text-muted-foreground">Memuat detail transaksi...</p>;
  }

  if (txQuery.isError || !txQuery.data) {
    return (
      <div className="max-w-2xl mx-auto space-y-4">
        <p className="text-sm text-destructive">{getApiErrorMessage(txQuery.error)}</p>
        <Button asChild variant="outline">
          <Link to="/app/transactions">Kembali ke Riwayat Transaksi</Link>
        </Button>
      </div>
    );
  }

  const sale = txQuery.data;

  const handleVoidSubmit = async () => {
    if (!voidReason.trim()) return;
    try {
      await voidMutation.mutateAsync({
        id: sale.id,
        payload: {
          reason: voidReason.trim(),
          items: sale.items.map((it) => ({
            sale_item_id: it.id,
            restock: Boolean(restockMap[it.id]),
          })),
        },
      });
      setVoidOpen(false);
      setVoidReason('');
    } catch {
      // Displayed via voidMutation.error
    }
  };

  return (
    <div className="max-w-4xl mx-auto space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3 print:hidden">
        <div className="flex items-center gap-3">
          <Button asChild variant="ghost" size="icon">
            <Link to="/app/transactions">
              <ArrowLeft className="h-4 w-4" />
            </Link>
          </Button>
          <div>
            <h1 className="text-2xl font-bold tracking-tight font-mono">
              {sale.transaction_number}
            </h1>
            <p className="text-sm text-muted-foreground">
              Status:{' '}
              <span
                className={`font-semibold ${
                  sale.status === 'COMPLETED' ? 'text-emerald-600' : 'text-destructive'
                }`}
              >
                {sale.status}
              </span>
            </p>
          </div>
        </div>

        <div className="flex items-center gap-2">
          <select
            value={paperWidth}
            onChange={(e) => setPaperWidth(e.target.value as '58mm' | '80mm')}
            className="rounded-md border border-input bg-background px-2.5 py-1.5 text-sm"
            aria-label="Ukuran kertas struk"
          >
            <option value="80mm">Thermal 80mm</option>
            <option value="58mm">Thermal 58mm</option>
          </select>

          <Button variant="outline" size="sm" onClick={() => window.print()}>
            <Printer className="h-4 w-4 mr-1.5" />
            Cetak Struk
          </Button>

          {canVoid && sale.status === 'COMPLETED' && (
            <Button variant="destructive" size="sm" onClick={() => setVoidOpen(true)}>
              <Ban className="h-4 w-4 mr-1.5" />
              Void Transaksi
            </Button>
          )}
        </div>
      </div>

      {sale.status === 'VOIDED' && (
        <div className="rounded-md border border-destructive/40 bg-destructive/10 p-4 text-sm text-destructive print:hidden">
          <div className="font-semibold">Transaksi Telah Dibatalkan (VOIDED)</div>
          <div>Alasan: {sale.void_reason}</div>
          {sale.voided_by_name && <div>Dibatalkan oleh: {sale.voided_by_name}</div>}
        </div>
      )}

      {/* Printable Receipt Card */}
      <div className="flex justify-center">
        <div
          className={`bg-white text-black border rounded-lg p-5 shadow-sm font-mono text-xs print:border-0 print:shadow-none print:p-0 ${
            paperWidth === '58mm' ? 'w-[280px]' : 'w-[360px]'
          }`}
        >
          <div className="text-center space-y-0.5 pb-3 border-b border-dashed border-gray-400">
            <div className="font-bold text-sm">{sale.business_name}</div>
            <div className="text-[11px]">{sale.store_name}</div>
            {sale.business_address && <div className="text-[11px]">{sale.business_address}</div>}
            {sale.business_phone && <div className="text-[11px]">Telp: {sale.business_phone}</div>}
          </div>

          <div className="py-2 space-y-0.5 border-b border-dashed border-gray-400 text-[11px]">
            <div className="flex justify-between">
              <span>No:</span>
              <span>{sale.transaction_number}</span>
            </div>
            <div className="flex justify-between">
              <span>Tgl:</span>
              <span>{new Date(sale.created_at).toLocaleString('id-ID')}</span>
            </div>
            <div className="flex justify-between">
              <span>Kasir:</span>
              <span>{sale.cashier_name}</span>
            </div>
          </div>

          <div className="py-2 space-y-1.5 border-b border-dashed border-gray-400">
            {sale.items.map((item) => (
              <div key={item.id}>
                <div className="font-semibold">
                  {item.product_name_snapshot}
                  {sale.status === 'VOIDED' && item.is_restocked !== null && (
                    <span className="ml-1 text-[10px] font-normal">
                      ({item.is_restocked ? 'Restocked' : 'No Restock'})
                    </span>
                  )}
                </div>
                <div className="flex justify-between text-[11px]">
                  <span>
                    {formatQuantity(item.quantity)} {item.unit_snapshot} ×{' '}
                    {formatRupiah(item.selling_price_snapshot)}
                  </span>
                  <span>{formatRupiah(item.subtotal)}</span>
                </div>
              </div>
            ))}
          </div>

          <div className="py-2 space-y-0.5 border-b border-dashed border-gray-400">
            <div className="flex justify-between">
              <span>Subtotal</span>
              <span>{formatRupiah(sale.subtotal)}</span>
            </div>
            {sale.discount_amount > 0 && (
              <div className="flex justify-between">
                <span>Diskon</span>
                <span>-{formatRupiah(sale.discount_amount)}</span>
              </div>
            )}
            {sale.tax_amount > 0 && (
              <div className="flex justify-between">
                <span>Pajak ({sale.tax_percentage_snapshot}%)</span>
                <span>{formatRupiah(sale.tax_amount)}</span>
              </div>
            )}
            <div className="flex justify-between font-bold text-sm pt-1">
              <span>TOTAL</span>
              <span>{formatRupiah(sale.grand_total)}</span>
            </div>
          </div>

          <div className="py-2 space-y-1 border-b border-dashed border-gray-400 text-[11px]">
            {sale.payments.map((p) => (
              <div key={p.id}>
                <div className="flex justify-between">
                  <span>{p.payment_method_name}</span>
                  <span>{formatRupiah(p.amount)}</span>
                </div>
                {p.cash_received !== null && (
                  <div className="flex justify-between text-gray-600 pl-2">
                    <span>Tunai Diterima</span>
                    <span>{formatRupiah(p.cash_received)}</span>
                  </div>
                )}
                {p.change_amount > 0 && (
                  <div className="flex justify-between text-gray-600 pl-2">
                    <span>Kembalian</span>
                    <span>{formatRupiah(p.change_amount)}</span>
                  </div>
                )}
                {p.reference_number && (
                  <div className="text-gray-600 pl-2">Ref: {p.reference_number}</div>
                )}
              </div>
            ))}
          </div>

          <div className="pt-3 text-center text-[11px]">
            {sale.status === 'VOIDED' ? '*** TRANSAKSI DIBATALKAN ***' : 'Terima kasih atas kunjungan Anda'}
          </div>
        </div>
      </div>

      {/* Void Modal with Per-Item Restock */}
      {voidOpen && (
        <div className="fixed inset-0 z-50 bg-black/50 flex items-center justify-center p-4 print:hidden">
          <Card className="w-full max-w-lg">
            <CardHeader>
              <CardTitle>Void Transaksi {sale.transaction_number}</CardTitle>
              <CardDescription>
                Masukkan alasan pembatalan dan tentukan apakah tiap item dikembalikan ke stok.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {voidMutation.isError && (
                <div className="flex items-start gap-2 rounded-md border border-destructive/50 bg-destructive/10 p-3 text-sm text-destructive">
                  <AlertCircle className="h-4 w-4 mt-0.5 shrink-0" />
                  <span>{getApiErrorMessage(voidMutation.error)}</span>
                </div>
              )}

              <div className="space-y-1">
                <label className="text-sm font-medium">Alasan Pembatalan *</label>
                <textarea
                  value={voidReason}
                  onChange={(e) => setVoidReason(e.target.value)}
                  rows={2}
                  className="w-full rounded-md border border-input bg-background px-3 py-2 text-sm"
                  placeholder="Contoh: Pelanggan membatalkan pesanan / salah input kasir"
                />
              </div>

              <div className="space-y-2">
                <div className="text-sm font-medium">Keputusan Restock Per Item</div>
                <div className="divide-y rounded-md border">
                  {sale.items.map((item) => (
                    <label
                      key={item.id}
                      className="flex items-center justify-between p-2.5 text-sm cursor-pointer"
                    >
                      <div>
                        <div className="font-medium">{item.product_name_snapshot}</div>
                        <div className="text-xs text-muted-foreground">
                          Qty: {formatQuantity(item.quantity)} {item.unit_snapshot}
                        </div>
                      </div>
                      <div className="flex items-center gap-2 text-xs">
                        <input
                          type="checkbox"
                          checked={Boolean(restockMap[item.id])}
                          onChange={(e) =>
                            setRestockMap((prev) => ({ ...prev, [item.id]: e.target.checked }))
                          }
                        />
                        <span>Kembalikan ke stok</span>
                      </div>
                    </label>
                  ))}
                </div>
              </div>

              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setVoidOpen(false)}>
                  Batal
                </Button>
                <Button
                  variant="destructive"
                  disabled={!voidReason.trim() || voidMutation.isPending}
                  onClick={handleVoidSubmit}
                >
                  {voidMutation.isPending ? 'Memproses...' : 'Konfirmasi Void'}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
