import { useState } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useQuery } from '@tanstack/react-query';
import { Camera, Clock, Minus, PauseCircle, PlayCircle, Plus, Search, ShoppingBag, ShoppingCart, Tag, Trash2, X } from 'lucide-react';
import { BarcodeScannerModal } from '@/components/ui/barcode-scanner-modal';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { formatQuantity, formatRupiah } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { useBusinessStore } from '@/stores/business-store';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useCategories } from '@/features/categories/hooks/use-categories';
import type { POSCustomerDTO } from '@/features/customers/api/customer-api';
import { enterpriseApi } from '@/features/enterprise/api/enterprise-api';
import { ProductImage } from '@/features/products/components/product-image';
import { CheckoutModal } from '../components/checkout-modal';
import { CustomerPicker } from '../components/customer-picker';
import { usePOSProducts } from '../hooks/use-pos';
import { roundHalfUp, useCartStore, type DiscountType } from '../stores/cart-store';

export function POSPage() {
  const { tr } = useT();
  const navigate = useNavigate();
  const { data: me } = useMe();
  const { activeStoreId } = useBusinessStore();
  const activeBiz = me?.businesses.find((b) => b.id === me.active_business_id);
  const taxPct = Number(activeBiz?.tax_percentage || '0');

  const [search, setSearch] = useState('');
  const [scannerOpen, setScannerOpen] = useState(false);
  const [categoryId, setCategoryId] = useState('');
  const [selectedCustomer, setSelectedCustomer] = useState<POSCustomerDTO | null>(null);
  const [promoInput, setPromoInput] = useState('');
  const [appliedPromo, setAppliedPromo] = useState<{ code: string; name: string; discount: number } | null>(null);
  const [promoError, setPromoError] = useState<string | null>(null);
  const [redeemPoints, setRedeemPoints] = useState(0);
  const [checkoutOpen, setCheckoutOpen] = useState(false);

  const activeShiftQuery = useQuery({
    queryKey: ['active-shift'],
    queryFn: enterpriseApi.getActiveShift,
    retry: false,
  });
  const loyaltySettingsQuery = useQuery({
    queryKey: ['loyalty-settings'],
    queryFn: enterpriseApi.getLoyaltySettings,
    retry: false,
  });

  const productsQuery = usePOSProducts({
    search: search || undefined,
    category_id: categoryId || undefined,
  });
  const categoriesQuery = useCategories({ status: 'ACTIVE', page: 1, limit: 100 });

  const {
    items,
    discountType,
    discountValue,
    notes,
    heldCarts,
    addItem,
    updateQuantity,
    removeItem,
    setDiscount,
    setNotes,
    clearCart,
    holdCurrentCart,
    resumeHeldCart,
    removeHeldCart,
  } = useCartStore();

  const handleHoldOrder = () => {
    const label = selectedCustomer?.name || window.prompt('Label pesanan yang ditahan (opsional):', '') || '';
    holdCurrentCart(label);
    setSelectedCustomer(null);
  };

  const subtotal = items.reduce((sum, item) => {
    const gross = roundHalfUp(item.quantity * item.sellingPrice);
    return sum + (gross - item.discountAmount);
  }, 0);

  let discountAmount = 0;
  const numDiscVal = Number(discountValue) || 0;
  if (discountType === 'FIXED') {
    discountAmount = Math.min(subtotal, Math.max(0, Math.floor(numDiscVal)));
  } else if (discountType === 'PERCENTAGE') {
    const pct = Math.min(100, Math.max(0, numDiscVal));
    discountAmount = Math.min(subtotal, roundHalfUp((subtotal * pct) / 100));
  } else if (appliedPromo) {
    discountAmount = Math.min(subtotal, appliedPromo.discount);
  }
  const redeemRate = loyaltySettingsQuery.data?.redeem_value_per_point ?? 100;
  const pointDiscountPreview = selectedCustomer && redeemPoints > 0 ? Math.min(subtotal - discountAmount, redeemPoints * redeemRate) : 0;
  discountAmount = Math.min(subtotal, discountAmount + pointDiscountPreview);

  const handleApplyPromo = async () => {
    setPromoError(null);
    if (!promoInput.trim()) return;
    try {
      const res = await enterpriseApi.validatePromo(promoInput.trim(), subtotal, activeStoreId || undefined);
      setAppliedPromo({ code: res.code, name: res.name, discount: res.discount_amount });
      setDiscount('NONE', '0');
    } catch (err: unknown) {
      setAppliedPromo(null);
      setPromoError((err as Error)?.message || 'Voucher tidak valid.');
    }
  };

  const taxableAmount = Math.max(0, subtotal - discountAmount);
  const taxAmount = roundHalfUp((taxableAmount * taxPct) / 100);
  const grandTotal = taxableAmount + taxAmount;

  return (
    <div className="max-w-7xl mx-auto space-y-4">
      <div className="flex flex-wrap items-center justify-between gap-2 rounded-lg border bg-card px-4 py-2 text-xs">
        <div className="flex items-center gap-2">
          <Clock className="h-4 w-4 text-primary" />
          {activeShiftQuery.data ? (
            <span>
              Shift Terbuka: <strong>{activeShiftQuery.data.store_name}</strong> • Modal Awal {formatRupiah(activeShiftQuery.data.opening_cash)}
            </span>
          ) : (
            <span className="text-amber-700 dark:text-amber-400">
              Belum ada shift kasir terbuka untuk sesi ini (opsional).
            </span>
          )}
        </div>
        <Link to="/app/shifts" className="font-medium text-primary hover:underline">
          {activeShiftQuery.data ? 'Tutup Shift / Setoran' : 'Buka Shift Kasir'}
        </Link>
      </div>

      <div className="grid gap-6 lg:grid-cols-12">
      {/* Left: Product Catalog */}
      <div className="lg:col-span-7 space-y-4">
        <div className="flex flex-col sm:flex-row gap-2">
          <div className="relative flex-1 flex gap-2">
            <div className="relative flex-1">
              <Search className="h-4 w-4 absolute left-3 top-3 text-muted-foreground" />
              <input
                value={search}
                onChange={(e) => setSearch(e.target.value)}
                onKeyDown={(e) => {
                  if (e.key === 'Enter' && search.trim() && productsQuery.data?.length) {
                    const q = search.trim().toLowerCase();
                    const exact = productsQuery.data.find(
                      (p) => (p.barcode && p.barcode.toLowerCase() === q) || (p.sku && p.sku.toLowerCase() === q),
                    ) || (productsQuery.data.length === 1 ? productsQuery.data[0] : undefined);
                    if (exact && Number(exact.stock_quantity) > 0) {
                      e.preventDefault();
                      addItem(exact);
                      setSearch('');
                    }
                  }
                }}
                placeholder={tr('Cari nama produk, SKU, atau scan barcode...', 'Search product name, SKU, or scan barcode...')}
                className="h-10 w-full pl-9 pr-3 py-2 rounded-lg border border-input bg-card text-sm"
              />
            </div>
            <Button
              type="button"
              variant="outline"
              size="icon"
              className="h-10 w-10 shrink-0"
              title="Scan Barcode Kamera"
              aria-label="Scan Barcode Kamera"
              onClick={() => setScannerOpen(true)}
            >
              <Camera className="h-4 w-4" />
            </Button>
          </div>
          <select
            aria-label="Filter kategori produk"
            value={categoryId}
            onChange={(e) => setCategoryId(e.target.value)}
            className="h-10 rounded-lg border border-input bg-card px-3 py-2 text-sm"
          >
            <option value="">{tr('Semua Kategori', 'All Categories')}</option>
            {categoriesQuery.data?.data.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </div>

        {productsQuery.isLoading && (
          <p className="text-sm text-muted-foreground">Memuat katalog POS...</p>
        )}

        {productsQuery.data && productsQuery.data.length === 0 && (
          <Card>
            <CardContent className="py-10 text-center text-sm text-muted-foreground">
              Tidak ada produk aktif ditemukan.
            </CardContent>
          </Card>
        )}

        {productsQuery.data && productsQuery.data.length > 0 && (
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {productsQuery.data.map((p) => {
              const stockNum = Number(p.stock_quantity);
              const outOfStock = stockNum <= 0;

              return (
                <button
                  key={p.id}
                  type="button"
                  disabled={outOfStock}
                  onClick={() => addItem(p)}
                  className={`text-left rounded-xl border bg-card p-3.5 transition-all flex flex-col justify-between ${
                    outOfStock
                      ? 'opacity-50 cursor-not-allowed'
                      : 'hover:border-primary hover:shadow-sm cursor-pointer'
                  }`}
                >
                  <div className="flex gap-3">
                    <ProductImage src={p.image_url} alt={p.name} className="h-14 w-14 shrink-0 rounded-lg" />
                    <div className="min-w-0 flex-1">
                      <div className="font-semibold text-sm truncate">{p.name}</div>
                      <div className="text-xs font-mono text-muted-foreground truncate">
                        {p.sku || p.unit}
                      </div>
                      <div className="mt-1 font-bold text-sm text-primary tabular-nums">
                        {formatRupiah(p.selling_price)}
                      </div>
                    </div>
                  </div>
                  <div className="mt-2.5 pt-2 border-t flex items-center justify-between text-xs">
                    <span className="text-muted-foreground truncate">{p.category_name || 'Umum'}</span>
                    <span
                      className={`font-mono font-medium tabular-nums shrink-0 ${
                        outOfStock ? 'text-destructive' : 'text-emerald-700 dark:text-emerald-400'
                      }`}
                    >
                      Stok: {formatQuantity(p.stock_quantity)} {p.unit}
                    </span>
                  </div>
                </button>
              );
            })}
          </div>
        )}
      </div>

      {/* Right: Shopping Cart */}
      <div className="lg:col-span-5">
        <Card variant="elevated" className="sticky top-20">
          <CardHeader className="pb-3 flex flex-row items-center justify-between gap-2">
            <CardTitle className="flex items-center gap-2 text-lg">
              <ShoppingCart className="h-5 w-5" />
              <span>{tr('Keranjang', 'Cart')} ({items.length})</span>
            </CardTitle>
            {items.length > 0 && (
              <div className="flex items-center gap-1">
                <Button variant="outline" size="sm" onClick={handleHoldOrder} title="Tahan pesanan untuk layani antrean lain">
                  <PauseCircle className="h-3.5 w-3.5 mr-1" />
                  {tr('Tahan', 'Hold')}
                </Button>
                <Button variant="ghost" size="sm" className="text-destructive" onClick={clearCart}>
                  {tr('Kosongkan', 'Clear')}
                </Button>
              </div>
            )}
          </CardHeader>
          <CardContent className="space-y-4">
            {heldCarts.length > 0 && (
              <div className="rounded-md border border-amber-500/30 bg-amber-500/10 p-2.5 space-y-1.5">
                <div className="text-xs font-semibold text-amber-800 dark:text-amber-300">
                  Pesanan Ditahan ({heldCarts.length})
                </div>
                <div className="space-y-1 max-h-28 overflow-y-auto">
                  {heldCarts.map((h) => (
                    <div key={h.id} className="flex items-center justify-between gap-2 rounded bg-background/80 px-2 py-1 text-xs">
                      <span className="truncate font-medium">
                        {h.label} ({h.items.length} item • {h.heldAt})
                      </span>
                      <div className="flex items-center gap-1 shrink-0">
                        <Button
                          type="button"
                          size="sm"
                          variant="ghost"
                          className="h-6 px-2 text-xs text-primary"
                          onClick={() => resumeHeldCart(h.id)}
                        >
                          <PlayCircle className="h-3 w-3 mr-1" />
                          Lanjut
                        </Button>
                        <Button
                          type="button"
                          size="icon"
                          variant="ghost"
                          className="h-6 w-6 text-destructive"
                          onClick={() => removeHeldCart(h.id)}
                        >
                          <X className="h-3 w-3" />
                        </Button>
                      </div>
                    </div>
                  ))}
                </div>
              </div>
            )}

            <CustomerPicker selectedCustomer={selectedCustomer} onSelect={setSelectedCustomer} />

            {items.length === 0 ? (
              <div className="py-10 text-center text-sm text-muted-foreground space-y-2">
                <ShoppingBag className="h-8 w-8 mx-auto opacity-40" />
                <p>Pilih produk di sebelah kiri untuk memulai transaksi</p>
              </div>
            ) : (
              <>
                <div className="max-h-72 overflow-y-auto divide-y">
                  {items.map((item) => {
                    const lineTotal =
                      roundHalfUp(item.quantity * item.sellingPrice) - item.discountAmount;
                    return (
                      <div key={item.productId} className="py-2.5 flex items-center gap-2 text-sm">
                        <div className="flex-1 min-w-0">
                          <div className="font-medium truncate">{item.name}</div>
                          <div className="text-xs text-muted-foreground">
                            {formatRupiah(item.sellingPrice)} / {item.unit}
                          </div>
                        </div>

                        <div className="flex items-center gap-1">
                          <Button
                            type="button"
                            size="icon"
                            variant="outline"
                            aria-label={`Kurangi jumlah ${item.name}`}
                            className="h-9 w-9"
                            onClick={() => updateQuantity(item.productId, item.quantity - 1)}
                          >
                            <Minus className="h-3.5 w-3.5" />
                          </Button>
                          <input
                            type="number"
                            step="any"
                            aria-label={`Jumlah ${item.name}`}
                            value={item.quantity}
                            onChange={(e) =>
                              updateQuantity(item.productId, Number(e.target.value) || 0)
                            }
                            className="w-12 h-9 text-center rounded-md border border-input bg-card py-1 text-xs font-mono tabular-nums"
                          />
                          <Button
                            type="button"
                            size="icon"
                            variant="outline"
                            aria-label={`Tambah jumlah ${item.name}`}
                            className="h-9 w-9"
                            disabled={item.quantity >= item.maxStock}
                            onClick={() => updateQuantity(item.productId, item.quantity + 1)}
                          >
                            <Plus className="h-3.5 w-3.5" />
                          </Button>
                        </div>

                        <div className="w-24 text-right font-semibold tabular-nums">
                          {formatRupiah(lineTotal)}
                        </div>

                        <Button
                          type="button"
                          size="icon"
                          variant="ghost"
                          aria-label={`Hapus ${item.name} dari keranjang`}
                          className="h-9 w-9 text-destructive"
                          onClick={() => removeItem(item.productId)}
                        >
                          <Trash2 className="h-4 w-4" />
                        </Button>
                      </div>
                    );
                  })}
                </div>

                <div className="space-y-2 pt-2 border-t text-sm">
                  <div className="flex gap-2 items-center">
                    <span className="text-muted-foreground w-20">Diskon</span>
                    <select
                      value={discountType}
                      onChange={(e) => setDiscount(e.target.value as DiscountType, discountValue)}
                      className="rounded border border-input bg-background px-2 py-1 text-xs"
                    >
                      <option value="NONE">Tidak Ada</option>
                      <option value="FIXED">Nominal (Rp)</option>
                      <option value="PERCENTAGE">Persen (%)</option>
                    </select>
                    {discountType !== 'NONE' && (
                      <input
                        type="number"
                        value={discountValue}
                        onChange={(e) => setDiscount(discountType, e.target.value)}
                        className="flex-1 rounded border border-input bg-background px-2 py-1 text-xs text-right font-mono"
                        placeholder="0"
                      />
                    )}
                  </div>

                  <div className="flex gap-1.5 items-center">
                    <Tag className="h-3.5 w-3.5 text-muted-foreground shrink-0" />
                    <input
                      value={promoInput}
                      onChange={(e) => setPromoInput(e.target.value.toUpperCase())}
                      placeholder="Kode Voucher / Promo..."
                      className="flex-1 rounded border border-input bg-background px-2 py-1 text-xs font-mono"
                    />
                    <Button type="button" size="sm" variant="outline" className="h-7 px-2 text-xs" onClick={handleApplyPromo}>
                      Pakai
                    </Button>
                    {appliedPromo && (
                      <Button type="button" size="icon" variant="ghost" className="h-7 w-7 text-destructive" onClick={() => { setAppliedPromo(null); setPromoInput(''); }}>
                        <X className="h-3 w-3" />
                      </Button>
                    )}
                  </div>
                  {appliedPromo && (
                    <p className="text-xs text-emerald-600">Voucher {appliedPromo.code} ({appliedPromo.name}): -{formatRupiah(appliedPromo.discount)}</p>
                  )}
                  {promoError && <p className="text-xs text-destructive">{promoError}</p>}

                  {selectedCustomer && (
                    <div className="flex gap-2 items-center">
                      <span className="text-xs text-muted-foreground">Tukar Poin:</span>
                      <input
                        type="number"
                        min={0}
                        value={redeemPoints || ''}
                        onChange={(e) => setRedeemPoints(Math.max(0, Math.floor(Number(e.target.value) || 0)))}
                        placeholder="0 pts"
                        className="w-24 rounded border border-input bg-background px-2 py-1 text-xs font-mono"
                      />
                    </div>
                  )}

                  <input
                    value={notes}
                    onChange={(e) => setNotes(e.target.value)}
                    placeholder="Catatan transaksi (opsional)..."
                    className="w-full rounded border border-input bg-background px-2.5 py-1.5 text-xs"
                  />
                </div>

                <div className="space-y-1.5 pt-3 border-t text-sm tabular-nums">
                  <div className="flex justify-between text-muted-foreground">
                    <span>Subtotal</span>
                    <span>{formatRupiah(subtotal)}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>{tr('Diskon', 'Discount')}</span>
                    <span>-{formatRupiah(discountAmount)}</span>
                  </div>
                  <div className="flex justify-between text-muted-foreground">
                    <span>{tr('Pajak', 'Tax')} ({taxPct}%)</span>
                    <span>{formatRupiah(taxAmount)}</span>
                  </div>
                  <div className="flex justify-between text-lg font-semibold pt-2 border-t text-foreground">
                    <span>Grand Total</span>
                    <span>{formatRupiah(grandTotal)}</span>
                  </div>
                </div>

                <Button
                  type="button"
                  size="lg"
                  className="w-full"
                  onClick={() => setCheckoutOpen(true)}
                >
                  Checkout ({formatRupiah(grandTotal)})
                </Button>
              </>
            )}
          </CardContent>
        </Card>
      </div>

      <CheckoutModal
        open={checkoutOpen}
        onClose={() => setCheckoutOpen(false)}
        customerId={selectedCustomer?.id}
        promoCode={appliedPromo?.code}
        redeemPoints={redeemPoints}
        subtotal={subtotal}
        discountAmount={discountAmount}
        taxAmount={taxAmount}
        grandTotal={grandTotal}
        onSuccess={(sale) => {
          setCheckoutOpen(false);
          setSelectedCustomer(null);
          setAppliedPromo(null);
          setPromoInput('');
          setRedeemPoints(0);
          navigate(`/app/transactions/${sale.id}`);
        }}
      />

      <BarcodeScannerModal
        open={scannerOpen}
        onClose={() => setScannerOpen(false)}
        onDetected={(code) => setSearch(code)}
      />
      </div>
    </div>
  );
}
