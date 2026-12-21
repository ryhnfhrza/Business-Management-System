import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowLeft, Plus, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useProducts } from '@/features/products/hooks/use-products';
import { useStores } from '@/features/stores/hooks/use-stores';
import { todayInputDate } from '@/lib/format';
import { useCreateTransfer } from '../hooks/use-transfers';

interface DraftLine {
  product_id: string;
  product_name: string;
  unit: string;
  quantity: string;
}

export function TransferCreatePage() {
  const navigate = useNavigate();
  const createMutation = useCreateTransfer();
  const { data: stores = [] } = useStores();
  const { data: prodData } = useProducts({ status: 'ACTIVE', limit: 100 });

  const activeStores = stores.filter((s) => s.status === 'ACTIVE');
  const products = prodData?.data || [];

  const [fromStoreId, setFromStoreId] = useState('');
  const [toStoreId, setToStoreId] = useState('');
  const [transferDate, setTransferDate] = useState(todayInputDate());
  const [notes, setNotes] = useState('');
  const [selectedProdId, setSelectedProdId] = useState('');
  const [lines, setLines] = useState<DraftLine[]>([]);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);

  const addLine = () => {
    const prod = products.find((p) => p.id === selectedProdId);
    if (!prod) return;
    if (lines.some((l) => l.product_id === prod.id)) {
      setErrorMsg('Produk sudah ada dalam daftar transfer.');
      return;
    }
    setErrorMsg(null);
    setLines((prev) => [
      ...prev,
      { product_id: prod.id, product_name: prod.name, unit: prod.unit, quantity: '1' },
    ]);
    setSelectedProdId('');
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);
    if (!fromStoreId || !toStoreId) {
      setErrorMsg('Toko asal dan toko tujuan wajib dipilih.');
      return;
    }
    if (fromStoreId === toStoreId) {
      setErrorMsg('Toko asal dan toko tujuan harus berbeda.');
      return;
    }
    if (lines.length === 0) {
      setErrorMsg('Minimal satu produk harus ditambahkan.');
      return;
    }
    try {
      const created = await createMutation.mutateAsync({
        from_store_id: fromStoreId,
        to_store_id: toStoreId,
        transfer_date: transferDate,
        notes: notes.trim() || undefined,
        items: lines.map((l) => ({ product_id: l.product_id, quantity: l.quantity })),
      });
      navigate(`/app/stock-transfers/${created.id}`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal membuat transfer stok.');
    }
  };

  return (
    <div className="space-y-6 max-w-3xl">
      <div className="flex items-center gap-3">
        <Link to="/app/stock-transfers">
          <Button variant="outline" size="sm">
            <ArrowLeft className="h-4 w-4 mr-1" />
            Kembali
          </Button>
        </Link>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Buat Transfer Stok Antar Toko</h1>
          <p className="text-sm text-muted-foreground">
            Transfer disimpan sebagai DRAFT; stok asal berkurang saat Dispatch dan stok tujuan bertambah saat Receive.
          </p>
        </div>
      </div>

      {errorMsg && (
        <div className="rounded-md border border-destructive/30 bg-destructive/10 px-4 py-3 text-sm text-destructive">
          {errorMsg}
        </div>
      )}

      <form onSubmit={handleSubmit} className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Rute &amp; Tanggal Transfer</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4 md:grid-cols-2">
            <div className="space-y-2">
              <Label>Dari Toko (Asal) *</Label>
              <select
                value={fromStoreId}
                onChange={(e) => setFromStoreId(e.target.value)}
                className="w-full h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">-- Pilih Toko Asal --</option>
                {activeStores.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} ({s.code})
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-2">
              <Label>Ke Toko (Tujuan) *</Label>
              <select
                value={toStoreId}
                onChange={(e) => setToStoreId(e.target.value)}
                className="w-full h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">-- Pilih Toko Tujuan --</option>
                {activeStores.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} ({s.code})
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-2">
              <Label>Tanggal Transfer *</Label>
              <Input type="date" value={transferDate} onChange={(e) => setTransferDate(e.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>Catatan</Label>
              <Input value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Opsional" />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Produk yang Ditransfer</CardTitle>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex gap-2">
              <select
                value={selectedProdId}
                onChange={(e) => setSelectedProdId(e.target.value)}
                className="flex-1 h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">-- Pilih Produk --</option>
                {products.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} ({p.unit})
                  </option>
                ))}
              </select>
              <Button type="button" variant="outline" onClick={addLine} disabled={!selectedProdId}>
                <Plus className="h-4 w-4 mr-1" />
                Tambah
              </Button>
            </div>

            {lines.length > 0 && (
              <div className="divide-y">
                {lines.map((l, idx) => (
                  <div key={l.product_id} className="py-2 flex items-center gap-3 text-sm">
                    <div className="flex-1 font-medium">
                      {l.product_name} ({l.unit})
                    </div>
                    <Input
                      type="number"
                      step="any"
                      min="0.001"
                      className="w-32"
                      value={l.quantity}
                      onChange={(e) =>
                        setLines((prev) =>
                          prev.map((x, i) => (i === idx ? { ...x, quantity: e.target.value } : x)),
                        )
                      }
                    />
                    <Button
                      type="button"
                      size="icon"
                      variant="ghost"
                      className="text-destructive"
                      onClick={() => setLines((prev) => prev.filter((_, i) => i !== idx))}
                    >
                      <Trash2 className="h-4 w-4" />
                    </Button>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>

        <div className="flex justify-end gap-2">
          <Link to="/app/stock-transfers">
            <Button type="button" variant="outline">
              Batal
            </Button>
          </Link>
          <Button type="submit" disabled={createMutation.isPending}>
            {createMutation.isPending ? 'Menyimpan...' : 'Simpan Draft Transfer'}
          </Button>
        </div>
      </form>
    </div>
  );
}
