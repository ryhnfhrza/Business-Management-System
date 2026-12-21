import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ArrowLeft, Ban, CreditCard, PackageCheck } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { formatDateTimeID, formatQty, formatRupiah, formatShortDate, todayInputDate } from '@/lib/format';
import {
  useCancelPurchase,
  usePurchase,
  useReceivePurchase,
  useRecordPurchasePayment,
} from '../hooks/use-purchases';

export function PurchaseDetailPage() {
  const { id = '' } = useParams();
  const { data: purchase, isLoading } = usePurchase(id);
  const receiveMutation = useReceivePurchase(id);
  const paymentMutation = useRecordPurchasePayment(id);
  const cancelMutation = useCancelPurchase(id);

  const [showReceive, setShowReceive] = useState(false);
  const [receiveQtys, setReceiveQtys] = useState<Record<string, string>>({});
  const [receiveNotes, setReceiveNotes] = useState('');

  const [showPayment, setShowPayment] = useState(false);
  const [payAmount, setPayAmount] = useState(0);
  const [payDate, setPayDate] = useState(todayInputDate());
  const [payMethod, setPayMethod] = useState('BANK_TRANSFER');
  const [payRef, setPayRef] = useState('');
  const [payNotes, setPayNotes] = useState('');

  const [feedback, setFeedback] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  if (isLoading) {
    return <div className="py-10 text-center text-sm text-muted-foreground">Memuat detail pembelian...</div>;
  }
  if (!purchase) {
    return <div className="py-10 text-center text-sm text-destructive">Transaksi pembelian tidak ditemukan.</div>;
  }

  const canReceive = purchase.status === 'DRAFT' || purchase.status === 'PARTIALLY_RECEIVED';
  const canPay = purchase.status !== 'CANCELLED' && purchase.remaining_amount > 0;
  const canCancel = purchase.status === 'DRAFT' && purchase.paid_amount === 0;

  const openReceive = () => {
    const initial: Record<string, string> = {};
    for (const it of purchase.items) {
      if (Number(it.remaining_quantity) > 0) {
        initial[it.id] = it.remaining_quantity;
      }
    }
    setReceiveQtys(initial);
    setReceiveNotes('');
    setErrorMsg(null);
    setShowReceive(true);
    setShowPayment(false);
  };

  const openPayment = () => {
    setPayAmount(purchase.remaining_amount);
    setPayDate(todayInputDate());
    setPayMethod('BANK_TRANSFER');
    setPayRef('');
    setPayNotes('');
    setErrorMsg(null);
    setShowPayment(true);
    setShowReceive(false);
  };

  const submitReceive = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);
    setFeedback(null);
    const itemsPayload = Object.entries(receiveQtys)
      .filter(([, q]) => Number(q) > 0)
      .map(([purchase_item_id, quantity_received]) => ({ purchase_item_id, quantity_received }));
    if (itemsPayload.length === 0) {
      setErrorMsg('Minimal satu barang harus memiliki kuantitas penerimaan > 0.');
      return;
    }
    try {
      await receiveMutation.mutateAsync({
        notes: receiveNotes.trim() || undefined,
        items: itemsPayload,
      });
      setShowReceive(false);
      setFeedback('Penerimaan barang berhasil dicatat dan stok inventory telah ditambahkan.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mencatat penerimaan barang.');
    }
  };

  const submitPayment = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);
    setFeedback(null);
    if (payAmount <= 0 || payAmount > purchase.remaining_amount) {
      setErrorMsg('Nominal pembayaran harus > 0 dan tidak melebihi sisa tagihan.');
      return;
    }
    try {
      await paymentMutation.mutateAsync({
        payment_date: payDate,
        amount: payAmount,
        payment_method: payMethod,
        reference_number: payRef.trim() || undefined,
        notes: payNotes.trim() || undefined,
      });
      setShowPayment(false);
      setFeedback('Pembayaran kepada supplier berhasil dicatat.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mencatat pembayaran.');
    }
  };

  const handleCancel = async () => {
    const reason = window.prompt('Masukkan alasan pembatalan pembelian:');
    if (!reason || !reason.trim()) return;
    setErrorMsg(null);
    setFeedback(null);
    try {
      await cancelMutation.mutateAsync(reason.trim());
      setFeedback('Pembelian berhasil dibatalkan.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal membatalkan pembelian.');
    }
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <Link to="/app/purchases">
            <Button variant="outline" size="sm">
              <ArrowLeft className="h-4 w-4 mr-1" />
              Kembali
            </Button>
          </Link>
          <div>
            <h1 className="text-2xl font-bold tracking-tight font-mono">{purchase.purchase_number}</h1>
            <p className="text-sm text-muted-foreground">
              Supplier: {purchase.supplier_name} • Tanggal: {formatShortDate(purchase.purchase_date)}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          {canReceive && (
            <Button onClick={openReceive}>
              <PackageCheck className="h-4 w-4 mr-2" />
              Terima Barang (Goods Receipt)
            </Button>
          )}
          {canPay && (
            <Button variant="outline" onClick={openPayment}>
              <CreditCard className="h-4 w-4 mr-2" />
              Catat Pembayaran
            </Button>
          )}
          {canCancel && (
            <Button variant="destructive" onClick={handleCancel} disabled={cancelMutation.isPending}>
              <Ban className="h-4 w-4 mr-2" />
              Batalkan
            </Button>
          )}
        </div>
      </div>

      {feedback && (
        <div className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-900">
          {feedback}
        </div>
      )}
      {errorMsg && (
        <div className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {errorMsg}
        </div>
      )}

      <div className="grid gap-4 md:grid-cols-4">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Status Barang</CardDescription>
            <CardTitle className="text-lg">{purchase.status}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Status Pembayaran</CardDescription>
            <CardTitle className="text-lg">{purchase.payment_status}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Grand Total</CardDescription>
            <CardTitle className="text-lg">{formatRupiah(purchase.grand_total)}</CardTitle>
          </CardHeader>
          <CardContent className="text-xs text-muted-foreground">
            Terbayar: {formatRupiah(purchase.paid_amount)}
          </CardContent>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Sisa Tagihan</CardDescription>
            <CardTitle className="text-lg text-amber-700">{formatRupiah(purchase.remaining_amount)}</CardTitle>
          </CardHeader>
        </Card>
      </div>

      {showReceive && (
        <Card className="border-primary/40">
          <CardHeader>
            <CardTitle className="text-base">Form Penerimaan Barang (Goods Receipt)</CardTitle>
            <CardDescription>
              Stok inventory akan otomatis bertambah dengan movement STOCK_IN setelah penerimaan disimpan.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={submitReceive} className="space-y-4">
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-3">Produk</th>
                      <th className="py-2 pr-3 text-right">Dipesan</th>
                      <th className="py-2 pr-3 text-right">Sisa Belum Diterima</th>
                      <th className="py-2 w-40">Jumlah Diterima</th>
                    </tr>
                  </thead>
                  <tbody>
                    {purchase.items
                      .filter((it) => Number(it.remaining_quantity) > 0)
                      .map((it) => (
                        <tr key={it.id} className="border-b last:border-0">
                          <td className="py-2 pr-3 font-medium">
                            {it.product_name} ({it.unit})
                          </td>
                          <td className="py-2 pr-3 text-right">{formatQty(it.quantity)}</td>
                          <td className="py-2 pr-3 text-right">{formatQty(it.remaining_quantity)}</td>
                          <td className="py-2">
                            <Input
                              type="number"
                              step="any"
                              min="0"
                              max={it.remaining_quantity}
                              value={receiveQtys[it.id] || ''}
                              onChange={(e) => setReceiveQtys((p) => ({ ...p, [it.id]: e.target.value }))}
                            />
                          </td>
                        </tr>
                      ))}
                  </tbody>
                </table>
              </div>
              <div className="space-y-2">
                <Label>Catatan Penerimaan</Label>
                <Input
                  value={receiveNotes}
                  onChange={(e) => setReceiveNotes(e.target.value)}
                  placeholder="Contoh: Diterima dalam kondisi baik"
                />
              </div>
              <div className="flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowReceive(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={receiveMutation.isPending}>
                  {receiveMutation.isPending ? 'Memproses...' : 'Konfirmasi Penerimaan Barang'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      {showPayment && (
        <Card className="border-primary/40">
          <CardHeader>
            <CardTitle className="text-base">Catat Pembayaran ke Supplier</CardTitle>
            <CardDescription>
              Sisa tagihan: {formatRupiah(purchase.remaining_amount)}. Pembayaran tidak mengubah stok atau expense.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <form onSubmit={submitPayment} className="grid gap-4 md:grid-cols-2">
              <div className="space-y-2">
                <Label>Nominal Pembayaran (Rp) *</Label>
                <Input
                  type="number"
                  min={1}
                  max={purchase.remaining_amount}
                  value={payAmount}
                  onChange={(e) => setPayAmount(Number(e.target.value) || 0)}
                />
              </div>
              <div className="space-y-2">
                <Label>Tanggal Pembayaran *</Label>
                <Input type="date" value={payDate} onChange={(e) => setPayDate(e.target.value)} />
              </div>
              <div className="space-y-2">
                <Label>Metode Pembayaran *</Label>
                <select
                  value={payMethod}
                  onChange={(e) => setPayMethod(e.target.value)}
                  className="w-full h-9 rounded-md border bg-background px-3 text-sm"
                >
                  <option value="CASH">Tunai (CASH)</option>
                  <option value="BANK_TRANSFER">Transfer Bank</option>
                  <option value="QRIS">QRIS</option>
                  <option value="DEBIT_CARD">Kartu Debit</option>
                  <option value="E_WALLET">E-Wallet</option>
                  <option value="OTHER">Lainnya</option>
                </select>
              </div>
              <div className="space-y-2">
                <Label>Nomor Referensi</Label>
                <Input
                  value={payRef}
                  onChange={(e) => setPayRef(e.target.value)}
                  placeholder="No. bukti transfer / referensi"
                />
              </div>
              <div className="space-y-2 md:col-span-2">
                <Label>Catatan</Label>
                <Input value={payNotes} onChange={(e) => setPayNotes(e.target.value)} placeholder="Opsional" />
              </div>
              <div className="md:col-span-2 flex justify-end gap-2">
                <Button type="button" variant="outline" onClick={() => setShowPayment(false)}>
                  Batal
                </Button>
                <Button type="submit" disabled={paymentMutation.isPending}>
                  {paymentMutation.isPending ? 'Menyimpan...' : 'Simpan Pembayaran'}
                </Button>
              </div>
            </form>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Item Pembelian</CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-2 pr-3">Produk</th>
                <th className="py-2 pr-3 text-right">Dipesan</th>
                <th className="py-2 pr-3 text-right">Diterima</th>
                <th className="py-2 pr-3 text-right">Sisa</th>
                <th className="py-2 pr-3 text-right">Harga Beli</th>
                <th className="py-2 text-right">Subtotal</th>
              </tr>
            </thead>
            <tbody>
              {purchase.items.map((it) => (
                <tr key={it.id} className="border-b last:border-0">
                  <td className="py-2.5 pr-3 font-medium">
                    {it.product_name} <span className="text-xs text-muted-foreground">({it.unit})</span>
                  </td>
                  <td className="py-2.5 pr-3 text-right">{formatQty(it.quantity)}</td>
                  <td className="py-2.5 pr-3 text-right text-emerald-700 font-medium">
                    {formatQty(it.received_quantity)}
                  </td>
                  <td className="py-2.5 pr-3 text-right">{formatQty(it.remaining_quantity)}</td>
                  <td className="py-2.5 pr-3 text-right">{formatRupiah(it.unit_cost)}</td>
                  <td className="py-2.5 text-right font-semibold">{formatRupiah(it.subtotal)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      <div className="grid gap-6 md:grid-cols-2">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Riwayat Penerimaan Barang (Receipts)</CardTitle>
          </CardHeader>
          <CardContent>
            {purchase.receipts.length === 0 ? (
              <p className="text-sm text-muted-foreground">Belum ada penerimaan barang.</p>
            ) : (
              <div className="space-y-3">
                {purchase.receipts.map((r) => (
                  <div key={r.id} className="rounded border p-3 text-sm space-y-1">
                    <div className="flex justify-between font-medium">
                      <span className="font-mono text-xs">{r.receipt_number}</span>
                      <span className="text-xs text-muted-foreground">{formatDateTimeID(r.received_at)}</span>
                    </div>
                    <div className="text-xs text-muted-foreground">Diterima oleh: {r.received_by_name}</div>
                    <ul className="text-xs list-disc pl-4 pt-1">
                      {r.items.map((ri) => (
                        <li key={ri.id}>
                          {ri.product_name}: +{formatQty(ri.quantity_received)} {ri.unit}
                        </li>
                      ))}
                    </ul>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Riwayat Pembayaran Supplier</CardTitle>
          </CardHeader>
          <CardContent>
            {purchase.payments.length === 0 ? (
              <p className="text-sm text-muted-foreground">Belum ada pembayaran tercatat.</p>
            ) : (
              <div className="space-y-3">
                {purchase.payments.map((p) => (
                  <div key={p.id} className="rounded border p-3 text-sm flex justify-between items-start">
                    <div>
                      <div className="font-medium">{p.payment_method}</div>
                      <div className="text-xs text-muted-foreground">
                        {formatShortDate(p.payment_date)} • {p.created_by_name}
                      </div>
                      {p.reference_number && (
                        <div className="text-xs text-muted-foreground">Ref: {p.reference_number}</div>
                      )}
                    </div>
                    <div className="font-semibold">{formatRupiah(p.amount)}</div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
