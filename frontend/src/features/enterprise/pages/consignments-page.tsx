import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { CheckCircle2, PackageCheck, Plus } from 'lucide-react';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { PageHeader } from '@/components/ui/page-header';
import { getApiErrorMessage } from '@/lib/api-client';
import { useT } from '@/lib/i18n';
import { formatDateTimeID, formatRupiah } from '@/lib/format';
import { formatQuantity } from '@/lib/format';
import { useBusinessStore } from '@/stores/business-store';
import { useStores } from '@/features/stores/hooks/use-stores';
import { useSuppliers } from '@/features/suppliers/hooks/use-suppliers';
import { QuickCreateSupplierModal } from '@/features/suppliers/components/quick-create-supplier-modal';
import { useProducts } from '@/features/products/hooks/use-products';
import { enterpriseApi, type ConsignmentDTO } from '../api/enterprise-api';

export function ConsignmentsPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { activeStoreId } = useBusinessStore();
  const { data: stores = [] } = useStores();
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';

  const consignmentsQuery = useQuery({
    queryKey: ['consignments', effectiveStoreId],
    queryFn: () => enterpriseApi.listConsignments(effectiveStoreId || undefined),
  });
  const suppliersQuery = useSuppliers({ status: 'ACTIVE', page: 1, limit: 100 });
  const productsQuery = useProducts({ status: 'ACTIVE', page: 1, limit: 100 });
  const accountsQuery = useQuery({
    queryKey: ['cash-accounts'],
    queryFn: enterpriseApi.listAccounts,
    retry: false,
  });

  const [supplierId, setSupplierId] = useState('');
  const [productId, setProductId] = useState('');
  const [quantity, setQuantity] = useState('10');
  const [unitCost, setUnitCost] = useState('15000');
  const [notes, setNotes] = useState('');

  const [settling, setSettling] = useState<ConsignmentDTO | null>(null);
  const [settleInputs, setSettleInputs] = useState<Record<string, { sold: string; returned: string }>>({});
  const [cashAccountId, setCashAccountId] = useState('');
  const [newSupplierOpen, setNewSupplierOpen] = useState(false);

  const createMut = useMutation({
    mutationFn: () =>
      enterpriseApi.createConsignment({
        store_id: effectiveStoreId || undefined,
        supplier_id: supplierId,
        notes: notes || undefined,
        items: [{ product_id: productId, quantity, unit_cost: Number(unitCost) || 0 }],
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['consignments'] });
      setNotes('');
    },
  });

  const settleMut = useMutation({
    mutationFn: () => {
      if (!settling) throw new Error('No consignment selected');
      return enterpriseApi.settleConsignment(settling.id, {
        cash_account_id: cashAccountId || undefined,
        items: settling.items.map((it) => ({
          item_id: it.id,
          qty_sold: settleInputs[it.id]?.sold || '0',
          qty_returned: settleInputs[it.id]?.returned || '0',
        })),
      });
    },
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['consignments'] });
      setSettling(null);
    },
  });

  const openSettleModal = (c: ConsignmentDTO) => {
    const initial: Record<string, { sold: string; returned: string }> = {};
    c.items.forEach((it) => {
      const rem = Math.max(0, Number(it.qty_received) - Number(it.qty_sold) - Number(it.qty_returned));
      initial[it.id] = { sold: String(rem), returned: '0' };
    });
    setSettleInputs(initial);
    setSettling(c);
  };

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <PageHeader
        title={tr('Konsinyasi (Titip Jual)', 'Consignments')}
        description={tr('Catat barang titipan dari pemasok, stok masuk otomatis, serta settlement terjual & retur.', 'Track supplier consignment stock, automatic stock-in, sales settlement, and returns.')}
      />

      <div className="grid gap-6 lg:grid-cols-12 items-start">
        <Card className="lg:col-span-4">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <Plus className="h-4 w-4" />
              <span>{tr('Terima Barang Konsinyasi', 'Receive Consignment')}</span>
            </CardTitle>
            <CardDescription>{tr('Stok cabang aktif akan bertambah otomatis (STOCK_IN)', 'Active branch stock increases automatically (STOCK_IN)')}</CardDescription>
          </CardHeader>
          <CardContent className="space-y-3">
            {createMut.isError && (
              <p className="text-xs text-destructive">{getApiErrorMessage(createMut.error)}</p>
            )}
            <div className="space-y-1">
              <div className="flex items-center justify-between">
                <Label>Pemasok</Label>
                <button
                  type="button"
                  onClick={() => setNewSupplierOpen(true)}
                  className="inline-flex items-center gap-1 text-xs font-medium text-foreground underline underline-offset-2 hover:opacity-75"
                >
                  <Plus className="h-3 w-3" /> Tambah Pemasok
                </button>
              </div>
              <select
                value={supplierId}
                onChange={(e) => setSupplierId(e.target.value)}
                className="flex h-11 w-full rounded-md border border-border bg-card px-3 text-sm"
              >
                <option value="">-- Pilih Pemasok --</option>
                {suppliersQuery.data?.items.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </div>
            <div className="space-y-1">
              <Label>Produk</Label>
              <select
                value={productId}
                onChange={(e) => setProductId(e.target.value)}
                className="flex h-11 w-full rounded-md border border-border bg-card px-3 text-sm"
              >
                <option value="">-- Pilih Produk --</option>
                {productsQuery.data?.data.map((p) => (
                  <option key={p.id} value={p.id}>
                    {p.name} ({p.unit})
                  </option>
                ))}
              </select>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-1">
                <Label>Qty Titip</Label>
                <Input value={quantity} onChange={(e) => setQuantity(e.target.value)} />
              </div>
              <div className="space-y-1">
                <Label>Harga Modal (Rp)</Label>
                <Input type="number" value={unitCost} onChange={(e) => setUnitCost(e.target.value)} />
              </div>
            </div>
            <div className="space-y-1">
              <Label>Catatan (Opsional)</Label>
              <Input value={notes} onChange={(e) => setNotes(e.target.value)} placeholder="Titip jual 2 minggu..." />
            </div>
            <Button
              className="w-full"
              disabled={!supplierId || !productId || createMut.isPending}
              onClick={() => createMut.mutate()}
            >
              {createMut.isPending ? 'Menyimpan...' : 'Simpan Konsinyasi'}
            </Button>
          </CardContent>
        </Card>

        <Card className="lg:col-span-8 min-w-0">
          <CardHeader>
            <CardTitle className="flex items-center gap-2">
              <PackageCheck className="h-5 w-5" />
              <span>{tr('Daftar Konsinyasi', 'Consignment List')}</span>
            </CardTitle>
          </CardHeader>
          <CardContent>
            {consignmentsQuery.isLoading ? (
              <p className="text-sm text-muted-foreground">Memuat data konsinyasi...</p>
            ) : (consignmentsQuery.data?.length ?? 0) === 0 ? (
              <p className="text-sm text-muted-foreground py-6 text-center">Belum ada catatan konsinyasi.</p>
            ) : (
              <div className="space-y-3">
                {consignmentsQuery.data?.map((c) => (
                  <div key={c.id} className="rounded-lg border p-4 space-y-2">
                    <div className="flex flex-wrap items-center justify-between gap-2">
                      <div>
                        <span className="font-mono font-semibold text-sm">{c.consignment_number}</span>
                        <span className="mx-2 text-muted-foreground">•</span>
                        <span className="text-sm font-medium">{c.supplier_name}</span>
                        <span className="ml-2 text-xs text-muted-foreground">({c.store_name})</span>
                      </div>
                      <div className="flex items-center gap-2">
                        <Badge variant={c.status === 'ACTIVE' ? 'mint' : 'shade'}>{c.status}</Badge>
                        {c.status === 'ACTIVE' && (
                          <Button size="sm" variant="outline" onClick={() => openSettleModal(c)}>
                            <CheckCircle2 className="h-3.5 w-3.5" />
                            Settlement / Retur
                          </Button>
                        )}
                      </div>
                    </div>
                    <div className="text-xs text-muted-foreground">
                      {formatDateTimeID(c.created_at)} • Oleh {c.created_by_name}
                    </div>
                    <div className="overflow-x-auto pt-1">
                      <table className="w-full text-xs">
                        <thead>
                          <tr className="border-b text-left text-muted-foreground">
                            <th className="py-1.5 pr-3">Produk</th>
                            <th className="py-1.5 pr-3 text-right">Diterima</th>
                            <th className="py-1.5 pr-3 text-right">Terjual</th>
                            <th className="py-1.5 pr-3 text-right">Retur</th>
                            <th className="py-1.5 text-right">Modal/Unit</th>
                          </tr>
                        </thead>
                        <tbody>
                          {c.items.map((it) => (
                            <tr key={it.id} className="border-b last:border-0">
                              <td className="py-1.5 pr-3 font-medium">{it.product_name}</td>
                              <td className="py-1.5 pr-3 text-right font-mono tabular-nums">{formatQuantity(it.qty_received)}</td>
                              <td className="py-1.5 pr-3 text-right font-mono tabular-nums">{formatQuantity(it.qty_sold)}</td>
                              <td className="py-1.5 pr-3 text-right font-mono tabular-nums">{formatQuantity(it.qty_returned)}</td>
                              <td className="py-1.5 text-right font-mono tabular-nums">{formatRupiah(it.unit_cost)}</td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </CardContent>
        </Card>
      </div>

      {settling && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/60 p-4" role="dialog" aria-modal="true">
          <Card className="w-full max-w-lg">
            <CardHeader>
              <CardTitle>Settlement Konsinyasi — {settling.consignment_number}</CardTitle>
              <CardDescription>Masukkan jumlah barang terjual dan jumlah yang diretur ke pemasok.</CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              {settleMut.isError && (
                <p className="text-xs text-destructive">{getApiErrorMessage(settleMut.error)}</p>
              )}
              {settling.items.map((it) => (
                <div key={it.id} className="rounded-md border p-3 space-y-2 text-sm">
                  <div className="font-medium">{it.product_name}</div>
                  <div className="grid grid-cols-2 gap-3">
                    <div className="space-y-1">
                      <Label className="text-xs">Qty Terjual</Label>
                      <Input
                        value={settleInputs[it.id]?.sold || '0'}
                        onChange={(e) =>
                          setSettleInputs((prev) => ({
                            ...prev,
                            [it.id]: { ...prev[it.id], sold: e.target.value },
                          }))
                        }
                      />
                    </div>
                    <div className="space-y-1">
                      <Label className="text-xs">Qty Retur</Label>
                      <Input
                        value={settleInputs[it.id]?.returned || '0'}
                        onChange={(e) =>
                          setSettleInputs((prev) => ({
                            ...prev,
                            [it.id]: { ...prev[it.id], returned: e.target.value },
                          }))
                        }
                      />
                    </div>
                  </div>
                </div>
              ))}
              <div className="space-y-1">
                <Label>Bayar dari Akun Kas/Bank (Opsional)</Label>
                <select
                  value={cashAccountId}
                  onChange={(e) => setCashAccountId(e.target.value)}
                  className="flex h-11 w-full rounded-md border border-border bg-card px-3 text-sm"
                >
                  <option value="">-- Tidak potong saldo akun --</option>
                  {accountsQuery.data?.map((a) => (
                    <option key={a.id} value={a.id}>
                      {a.name} ({formatRupiah(a.current_balance)})
                    </option>
                  ))}
                </select>
              </div>
              <div className="flex justify-end gap-2">
                <Button variant="outline" onClick={() => setSettling(null)}>
                  Batal
                </Button>
                <Button disabled={settleMut.isPending} onClick={() => settleMut.mutate()}>
                  {settleMut.isPending ? 'Memproses...' : 'Simpan Settlement'}
                </Button>
              </div>
            </CardContent>
          </Card>
        </div>
      )}

      <QuickCreateSupplierModal
        open={newSupplierOpen}
        onClose={() => setNewSupplierOpen(false)}
        onCreated={(id) => setSupplierId(id)}
      />
    </div>
  );
}
