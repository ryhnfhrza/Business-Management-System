import { useState } from 'react';
import { Link, useParams } from 'react-router-dom';
import { ArrowLeft, Ban, CheckCircle2, Printer, Send } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { formatDateTimeID, formatQty, formatShortDate } from '@/lib/format';
import {
  useCancelTransfer,
  useDispatchTransfer,
  useReceiveTransfer,
  useTransfer,
} from '../hooks/use-transfers';

export function TransferDetailPage() {
  const { id = '' } = useParams();
  const { data: transfer, isLoading } = useTransfer(id);
  const dispatchMutation = useDispatchTransfer(id);
  const receiveMutation = useReceiveTransfer(id);
  const cancelMutation = useCancelTransfer(id);

  const [feedback, setFeedback] = useState<string | null>(null);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  if (isLoading) {
    return <div className="py-10 text-center text-sm text-muted-foreground">Memuat detail transfer...</div>;
  }
  if (!transfer) {
    return <div className="py-10 text-center text-sm text-destructive">Transfer stok tidak ditemukan.</div>;
  }

  const handleDispatch = async () => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      await dispatchMutation.mutateAsync();
      setFeedback('Transfer dikirim (IN_TRANSIT). Stok toko asal telah dikurangi.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal mengirim transfer.');
    }
  };

  const handleReceive = async () => {
    setErrorMsg(null);
    setFeedback(null);
    try {
      await receiveMutation.mutateAsync();
      setFeedback('Transfer diterima (COMPLETED). Stok toko tujuan telah ditambahkan.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menerima transfer.');
    }
  };

  const handleCancel = async () => {
    const reason = window.prompt('Masukkan alasan pembatalan transfer:');
    if (!reason || !reason.trim()) return;
    setErrorMsg(null);
    setFeedback(null);
    try {
      await cancelMutation.mutateAsync(reason.trim());
      setFeedback('Transfer stok berhasil dibatalkan.');
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal membatalkan transfer.');
    }
  };

  return (
    <div className="space-y-6">
      {/* Surat Jalan Print Header */}
      <div className="hidden print:block border-b-2 border-slate-800 pb-4 mb-4">
        <h1 className="text-xl font-bold text-slate-900">SURAT JALAN TRANSFER STOK</h1>
        <p className="text-sm font-mono font-semibold text-slate-700">{transfer.transfer_number}</p>
        <p className="text-xs text-slate-600 mt-1">
          Tanggal: {formatShortDate(transfer.transfer_date)} • Dari: {transfer.from_store_name} → Tujuan: {transfer.to_store_name}
        </p>
      </div>

      <div className="flex flex-wrap items-center justify-between gap-4 print:hidden">
        <div className="flex items-center gap-3">
          <Link to="/app/stock-transfers">
            <Button variant="outline" size="sm">
              <ArrowLeft className="h-4 w-4 mr-1" />
              Kembali
            </Button>
          </Link>
          <div>
            <h1 className="text-2xl font-bold tracking-tight font-mono">{transfer.transfer_number}</h1>
            <p className="text-sm text-muted-foreground">
              {transfer.from_store_name} → {transfer.to_store_name} • {formatShortDate(transfer.transfer_date)}
            </p>
          </div>
        </div>

        <div className="flex flex-wrap gap-2">
          <Button variant="outline" onClick={() => window.print()}>
            <Printer className="h-4 w-4 mr-2" />
            Cetak Surat Jalan
          </Button>
          {transfer.status === 'DRAFT' && (
            <Button onClick={handleDispatch} disabled={dispatchMutation.isPending}>
              <Send className="h-4 w-4 mr-2" />
              Kirim (Dispatch)
            </Button>
          )}
          {transfer.status === 'IN_TRANSIT' && (
            <Button onClick={handleReceive} disabled={receiveMutation.isPending}>
              <CheckCircle2 className="h-4 w-4 mr-2" />
              Terima Barang (Receive)
            </Button>
          )}
          {(transfer.status === 'DRAFT' || transfer.status === 'IN_TRANSIT') && (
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

      <div className="grid gap-4 md:grid-cols-3">
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Status Transfer</CardDescription>
            <CardTitle className="text-lg">{transfer.status}</CardTitle>
          </CardHeader>
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Toko Asal</CardDescription>
            <CardTitle className="text-lg">{transfer.from_store_name}</CardTitle>
          </CardHeader>
          {transfer.dispatched_at && (
            <CardContent className="text-xs text-muted-foreground">
              Dikirim: {formatDateTimeID(transfer.dispatched_at)}
            </CardContent>
          )}
        </Card>
        <Card>
          <CardHeader className="pb-2">
            <CardDescription>Toko Tujuan</CardDescription>
            <CardTitle className="text-lg">{transfer.to_store_name}</CardTitle>
          </CardHeader>
          {transfer.received_at && (
            <CardContent className="text-xs text-muted-foreground">
              Diterima: {formatDateTimeID(transfer.received_at)}
            </CardContent>
          )}
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle className="text-base">Daftar Produk</CardTitle>
        </CardHeader>
        <CardContent className="overflow-x-auto">
          <table className="w-full text-sm">
            <thead>
              <tr className="border-b text-left text-muted-foreground">
                <th className="py-2 pr-3">Produk</th>
                <th className="py-2 pr-3">SKU</th>
                <th className="py-2 text-right">Kuantitas</th>
              </tr>
            </thead>
            <tbody>
              {transfer.items.map((it) => (
                <tr key={it.id} className="border-b last:border-0">
                  <td className="py-2.5 pr-3 font-medium">{it.product_name}</td>
                  <td className="py-2.5 pr-3 font-mono text-xs">{it.sku || '-'}</td>
                  <td className="py-2.5 text-right font-semibold">
                    {formatQty(it.quantity)} {it.unit}
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </CardContent>
      </Card>

      <div className="hidden print:grid grid-cols-3 gap-8 pt-10 text-center text-xs text-slate-700">
        <div>
          <p className="font-semibold mb-14">Pengirim ({transfer.from_store_name})</p>
          <div className="border-t border-slate-400 pt-1">Nama &amp; Tanda Tangan</div>
        </div>
        <div>
          <p className="font-semibold mb-14">Kurir / Pengantar</p>
          <div className="border-t border-slate-400 pt-1">Nama &amp; Tanda Tangan</div>
        </div>
        <div>
          <p className="font-semibold mb-14">Penerima ({transfer.to_store_name})</p>
          <div className="border-t border-slate-400 pt-1">Nama &amp; Tanda Tangan</div>
        </div>
      </div>
    </div>
  );
}
