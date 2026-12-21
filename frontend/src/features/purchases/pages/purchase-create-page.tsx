import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { ArrowLeft, Plus, Trash2 } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { useProducts } from '@/features/products/hooks/use-products';
import { useSuppliers } from '@/features/suppliers/hooks/use-suppliers';
import { QuickCreateSupplierModal } from '@/features/suppliers/components/quick-create-supplier-modal';
import { formatRupiah, todayInputDate } from '@/lib/format';
import { useCreatePurchase } from '../hooks/use-purchases';

interface DraftLine {
  product_id: string;
  product_name: string;
  unit: string;
  quantity: string;
  unit_cost: number;
}

export function PurchaseCreatePage() {
  const navigate = useNavigate();
  const createMutation = useCreatePurchase();
  const { data: supData } = useSuppliers({ status: 'ACTIVE', limit: 100 });
  const { data: prodData } = useProducts({ status: 'ACTIVE', limit: 100 });

  const [supplierId, setSupplierId] = useState('');
  const [purchaseDate, setPurchaseDate] = useState(todayInputDate());
  const [notes, setNotes] = useState('');
  const [selectedProdId, setSelectedProdId] = useState('');
  const [lines, setLines] = useState<DraftLine[]>([]);
  const [errorMsg, setErrorMsg] = useState<string | null>(null);
  const [newSupplierOpen, setNewSupplierOpen] = useState(false);

  const suppliers = supData?.items || [];
  const products = prodData?.data || [];

  const addProductLine = () => {
    const prod = products.find((p) => p.id === selectedProdId);
    if (!prod) return;
    if (lines.some((l) => l.product_id === prod.id)) {
      setErrorMsg('Produk sudah ada di daftar pembelian.');
      return;
    }
    setErrorMsg(null);
    setLines((prev) => [
      ...prev,
      {
        product_id: prod.id,
        product_name: prod.name,
        unit: prod.unit,
        quantity: '1',
        unit_cost: prod.purchase_price || 0,
      },
    ]);
    setSelectedProdId('');
  };

  const updateLine = (idx: number, patch: Partial<DraftLine>) => {
    setLines((prev) => prev.map((l, i) => (i === idx ? { ...l, ...patch } : l)));
  };

  const removeLine = (idx: number) => {
    setLines((prev) => prev.filter((_, i) => i !== idx));
  };

  const grandTotal = lines.reduce((sum, l) => {
    const q = Number(l.quantity) || 0;
    return sum + Math.round(q * (l.unit_cost || 0));
  }, 0);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorMsg(null);

    if (!supplierId) {
      setErrorMsg('Supplier wajib dipilih.');
      return;
    }
    if (!purchaseDate) {
      setErrorMsg('Tanggal pembelian wajib diisi.');
      return;
    }
    if (lines.length === 0) {
      setErrorMsg('Minimal satu produk harus ditambahkan.');
      return;
    }
    for (const l of lines) {
      if ((Number(l.quantity) || 0) <= 0) {
        setErrorMsg(`Kuantitas untuk ${l.product_name} harus lebih dari 0.`);
        return;
      }
      if (l.unit_cost < 0) {
        setErrorMsg(`Harga beli untuk ${l.product_name} tidak boleh negatif.`);
        return;
      }
    }

    try {
      const created = await createMutation.mutateAsync({
        supplier_id: supplierId,
        purchase_date: purchaseDate,
        notes: notes.trim() || undefined,
        items: lines.map((l) => ({
          product_id: l.product_id,
          quantity: l.quantity,
          unit_cost: l.unit_cost,
        })),
      });
      navigate(`/app/purchases/${created.id}`);
    } catch (err: unknown) {
      setErrorMsg((err as Error)?.message || 'Gagal menyimpan transaksi pembelian.');
    }
  };

  return (
    <div className="space-y-6 max-w-4xl">
      <div className="flex items-center gap-3">
        <Link to="/app/purchases">
          <Button variant="outline" size="sm">
            <ArrowLeft className="h-4 w-4 mr-1" />
            Kembali
          </Button>
        </Link>
        <div>
          <h1 className="text-2xl font-bold tracking-tight">Buat Transaksi Pembelian</h1>
          <p className="text-sm text-muted-foreground">
            Transaksi disimpan sebagai DRAFT; stok bertambah setelah Goods Receipt dicatat.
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
            <CardTitle className="text-base">Informasi Pembelian</CardTitle>
          </CardHeader>
          <CardContent className="grid gap-4 md:grid-cols-2">
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <Label>Supplier *</Label>
                <button
                  type="button"
                  onClick={() => setNewSupplierOpen(true)}
                  className="inline-flex items-center gap-1 text-xs font-medium text-foreground underline underline-offset-2 hover:opacity-75"
                >
                  <Plus className="h-3 w-3" /> Tambah Supplier
                </button>
              </div>
              <select
                value={supplierId}
                onChange={(e) => setSupplierId(e.target.value)}
                className="flex h-11 w-full rounded-md border border-border bg-card px-3 text-sm"
              >
                <option value="">-- Pilih Supplier Aktif --</option>
                {suppliers.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name} ({s.supplier_code})
                  </option>
                ))}
              </select>
            </div>

            <div className="space-y-2">
              <Label>Tanggal Pembelian *</Label>
              <Input type="date" value={purchaseDate} onChange={(e) => setPurchaseDate(e.target.value)} />
            </div>

            <div className="space-y-2 md:col-span-2">
              <Label>Catatan</Label>
              <Input
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                placeholder="Catatan pembelian (opsional)"
              />
            </div>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Daftar Produk</CardTitle>
            <CardDescription>Pilih produk aktif dan tentukan kuantitas serta harga beli satuan.</CardDescription>
          </CardHeader>
          <CardContent className="space-y-4">
            <div className="flex gap-2">
              <select
                value={selectedProdId}
                onChange={(e) => setSelectedProdId(e.target.value)}
                className="flex-1 h-9 rounded-md border bg-background px-3 text-sm"
              >
                <option value="">-- Pilih Produk untuk Ditambahkan --</option>
                {products.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} ({p.sku || p.unit})
                  </option>
                ))}
              </select>
              <Button type="button" variant="outline" onClick={addProductLine} disabled={!selectedProdId}>
                <Plus className="h-4 w-4 mr-1" />
                Tambah
              </Button>
            </div>

            {lines.length === 0 ? (
              <div className="py-8 text-center text-sm text-muted-foreground">Belum ada produk dipilih.</div>
            ) : (
              <div className="overflow-x-auto">
                <table className="w-full text-sm">
                  <thead>
                    <tr className="border-b text-left text-muted-foreground">
                      <th className="py-2 pr-3">Produk</th>
                      <th className="py-2 pr-3 w-28">Kuantitas</th>
                      <th className="py-2 pr-3 w-36">Harga Beli (Rp)</th>
                      <th className="py-2 pr-3 text-right">Subtotal</th>
                      <th className="py-2 w-10"></th>
                    </tr>
                  </thead>
                  <tbody>
                    {lines.map((l, idx) => {
                      const sub = Math.round((Number(l.quantity) || 0) * (l.unit_cost || 0));
                      return (
                        <tr key={l.product_id} className="border-b last:border-0">
                          <td className="py-2 pr-3 font-medium">
                            {l.product_name} <span className="text-xs text-muted-foreground">({l.unit})</span>
                          </td>
                          <td className="py-2 pr-3">
                            <Input
                              type="number"
                              step="any"
                              min="0.001"
                              value={l.quantity}
                              onChange={(e) => updateLine(idx, { quantity: e.target.value })}
                            />
                          </td>
                          <td className="py-2 pr-3">
                            <Input
                              type="number"
                              min={0}
                              value={l.unit_cost}
                              onChange={(e) => updateLine(idx, { unit_cost: Number(e.target.value) || 0 })}
                            />
                          </td>
                          <td className="py-2 pr-3 text-right font-semibold">{formatRupiah(sub)}</td>
                          <td className="py-2 text-right">
                            <Button
                              type="button"
                              size="icon"
                              variant="ghost"
                              className="text-destructive"
                              onClick={() => removeLine(idx)}
                            >
                              <Trash2 className="h-4 w-4" />
                            </Button>
                          </td>
                        </tr>
                      );
                    })}
                  </tbody>
                </table>
              </div>
            )}

            <div className="flex justify-between items-center border-t pt-4">
              <span className="text-sm text-muted-foreground">Grand Total Pembelian</span>
              <span className="text-xl font-bold">{formatRupiah(grandTotal)}</span>
            </div>
          </CardContent>
        </Card>

        <div className="flex justify-end gap-2">
          <Link to="/app/purchases">
            <Button type="button" variant="outline">
              Batal
            </Button>
          </Link>
          <Button type="submit" disabled={createMutation.isPending}>
            {createMutation.isPending ? 'Menyimpan...' : 'Simpan Pembelian'}
          </Button>
        </div>
      </form>

      <QuickCreateSupplierModal
        open={newSupplierOpen}
        onClose={() => setNewSupplierOpen(false)}
        onCreated={(id) => setSupplierId(id)}
      />
    </div>
  );
}
