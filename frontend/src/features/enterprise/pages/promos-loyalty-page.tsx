import { useState } from 'react';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { Award, Plus, Tag } from 'lucide-react';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import { Badge } from '@/components/ui/badge';
import { formatRupiah, todayInputDate } from '@/lib/format';
import { useT } from '@/lib/i18n';
import { getApiErrorMessage } from '@/lib/api-client';
import { enterpriseApi } from '../api/enterprise-api';

const DAY_LABELS = [
  { id: '1', label: 'Sen' },
  { id: '2', label: 'Sel' },
  { id: '3', label: 'Rab' },
  { id: '4', label: 'Kam' },
  { id: '5', label: 'Jum' },
  { id: '6', label: 'Sab' },
  { id: '0', label: 'Min' },
];

export function PromosLoyaltyPage() {
  const { tr } = useT();
  const qc = useQueryClient();
  const { data: me } = useMe();
  const perms = me?.active_permissions || [];
  const canManagePromo = perms.includes('promo.manage');
  const canManageLoyalty = perms.includes('loyalty.manage');

  const [tab, setTab] = useState<'promos' | 'loyalty'>('promos');
  const { data: stores = [] } = useStores();
  const promosQuery = useQuery({ queryKey: ['promotions'], queryFn: () => enterpriseApi.listPromotions(false) });
  const loyaltySettingsQuery = useQuery({ queryKey: ['loyalty-settings'], queryFn: enterpriseApi.getLoyaltySettings });
  const loyaltyMembersQuery = useQuery({ queryKey: ['loyalty-members'], queryFn: enterpriseApi.listLoyaltyMembers });

  // Create promo state
  const [code, setCode] = useState('');
  const [name, setName] = useState('');
  const [storeId, setStoreId] = useState('');
  const [promoType, setPromoType] = useState<'PERCENTAGE' | 'FIXED' | 'BUNDLE'>('PERCENTAGE');
  const [discountValue, setDiscountValue] = useState('10');
  const [minPurchase, setMinPurchase] = useState('0');
  const [selectedDays, setSelectedDays] = useState<string[]>([]);
  const [startDate, setStartDate] = useState(todayInputDate());
  const [endDate, setEndDate] = useState(todayInputDate());

  const createPromoMut = useMutation({
    mutationFn: () =>
      enterpriseApi.createPromotion({
        store_id: storeId || undefined,
        code: code || undefined,
        name,
        promo_type: promoType,
        discount_value: Number(discountValue) || 0,
        min_purchase: Number(minPurchase) || 0,
        applicable_days: selectedDays.length > 0 ? selectedDays.join(',') : undefined,
        start_date: startDate,
        end_date: endDate,
      }),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['promotions'] });
      setCode('');
      setName('');
    },
  });

  const togglePromoMut = useMutation({
    mutationFn: ({ id, active }: { id: string; active: boolean }) => enterpriseApi.togglePromotion(id, active),
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['promotions'] }),
  });

  const [earnPerPt, setEarnPerPt] = useState('10000');
  const [redeemVal, setRedeemVal] = useState('100');
  const saveLoyaltyMut = useMutation({
    mutationFn: () => {
      const cur = loyaltySettingsQuery.data;
      return enterpriseApi.updateLoyaltySettings({
        business_id: cur?.business_id || '',
        is_enabled: true,
        earn_amount_per_point: Number(earnPerPt) || 10000,
        redeem_value_per_point: Number(redeemVal) || 100,
        silver_min_points: cur?.silver_min_points || 100,
        gold_min_points: cur?.gold_min_points || 500,
        platinum_min_points: cur?.platinum_min_points || 1500,
      });
    },
    onSuccess: () => void qc.invalidateQueries({ queryKey: ['loyalty-settings'] }),
  });

  const toggleDay = (d: string) => {
    setSelectedDays((prev) => (prev.includes(d) ? prev.filter((x) => x !== d) : [...prev, d]));
  };

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight">{tr('Promo, Voucher & Loyalitas Member', 'Promotions, Vouchers & Loyalty')}</h1>
          <p className="text-sm text-muted-foreground">
            {tr('Kelola kode voucher, promo hari tertentu, harga paket, serta poin dan tier member pelanggan.', 'Manage voucher codes, day-specific promos, bundles, and customer loyalty points & tiers.')}
          </p>
        </div>
        <div className="flex gap-2">
          <Button variant={tab === 'promos' ? 'default' : 'outline'} size="sm" onClick={() => setTab('promos')}>
            <Tag className="h-4 w-4 mr-1.5" /> {tr('Promo & Voucher', 'Promos & Vouchers')}
          </Button>
          <Button variant={tab === 'loyalty' ? 'default' : 'outline'} size="sm" onClick={() => setTab('loyalty')}>
            <Award className="h-4 w-4 mr-1.5" /> {tr('Poin & Tier Member', 'Points & Tiers')}
          </Button>
        </div>
      </div>

      {tab === 'promos' && (
        <div className="space-y-6">
          {canManagePromo && (
            <Card>
              <CardHeader>
                <CardTitle className="flex items-center gap-2 text-base">
                  <Plus className="h-4 w-4" /> Buat Promo / Voucher Baru
                </CardTitle>
              </CardHeader>
              <CardContent className="space-y-3">
                {createPromoMut.isError && <p className="text-xs text-destructive">{getApiErrorMessage(createPromoMut.error)}</p>}
                <div className="grid gap-3 md:grid-cols-4">
                  <Input placeholder="Kode Voucher (misal: JUMATHEMAT)" value={code} onChange={(e) => setCode(e.target.value.toUpperCase())} />
                  <Input placeholder="Nama Promo" value={name} onChange={(e) => setName(e.target.value)} />
                  <select value={promoType} onChange={(e) => setPromoType(e.target.value as 'PERCENTAGE' | 'FIXED' | 'BUNDLE')} className="h-9 rounded-md border bg-background px-3 text-sm">
                    <option value="PERCENTAGE">Diskon Persentase (%)</option>
                    <option value="FIXED">Potongan Nominal (Rp)</option>
                    <option value="BUNDLE">Harga Paket / Bundle (Rp)</option>
                  </select>
                  <Input type="number" placeholder="Nilai Diskon (% atau Rp)" value={discountValue} onChange={(e) => setDiscountValue(e.target.value)} />
                </div>
                <div className="grid gap-3 md:grid-cols-5">
                  <Input type="number" placeholder="Min. Belanja (Rp)" value={minPurchase} onChange={(e) => setMinPurchase(e.target.value)} />
                  <select
                    value={storeId}
                    onChange={(e) => setStoreId(e.target.value)}
                    className="flex h-11 rounded-md border border-border bg-card px-3 text-sm"
                  >
                    <option value="">Berlaku Semua Cabang</option>
                    {stores.map((s) => (
                      <option key={s.id} value={s.id}>
                        Khusus: {s.name} ({s.code})
                      </option>
                    ))}
                  </select>
                  <Input type="date" value={startDate} onChange={(e) => setStartDate(e.target.value)} />
                  <Input type="date" value={endDate} onChange={(e) => setEndDate(e.target.value)} />
                  <Button onClick={() => createPromoMut.mutate()} disabled={createPromoMut.isPending || !name.trim()}>
                    Simpan Promo
                  </Button>
                </div>
                <div className="flex flex-wrap items-center gap-2 text-xs">
                  <span className="text-muted-foreground">Hari Berlaku (kosong = semua hari):</span>
                  {DAY_LABELS.map((d) => (
                    <button
                      key={d.id}
                      type="button"
                      onClick={() => toggleDay(d.id)}
                      className={`rounded border px-2 py-1 ${selectedDays.includes(d.id) ? 'bg-primary text-primary-foreground' : 'bg-background'}`}
                    >
                      {d.label}
                    </button>
                  ))}
                </div>
              </CardContent>
            </Card>
          )}

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Daftar Promo &amp; Voucher</CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Kode</th>
                    <th className="py-2 pr-3">Nama Promo</th>
                    <th className="py-2 pr-3">Tipe &amp; Nilai</th>
                    <th className="py-2 pr-3">Periode</th>
                    <th className="py-2 pr-3 text-right">Terpakai</th>
                    <th className="py-2">Status</th>
                  </tr>
                </thead>
                <tbody>
                  {(promosQuery.data || []).map((p) => (
                    <tr key={p.id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-mono font-semibold">{p.code || '-'}</td>
                      <td className="py-2.5 pr-3">
                        <div className="flex flex-wrap items-center gap-1.5">
                          <span>{p.name}</span>
                          <Badge variant={p.store_id ? 'mint' : 'shade'}>
                            {p.store_name || 'Semua Cabang'}
                          </Badge>
                        </div>
                        {p.min_purchase > 0 && <div className="text-xs text-muted-foreground">Min. {formatRupiah(p.min_purchase)}</div>}
                      </td>
                      <td className="py-2.5 pr-3">
                        {p.promo_type === 'PERCENTAGE' ? `${p.discount_value}%` : formatRupiah(p.discount_value)} ({p.promo_type})
                      </td>
                      <td className="py-2.5 pr-3 text-xs">{p.start_date} s/d {p.end_date}</td>
                      <td className="py-2.5 pr-3 text-right">{p.used_count}{p.usage_limit ? ` / ${p.usage_limit}` : ''}</td>
                      <td className="py-2.5">
                        {canManagePromo ? (
                          <Button
                            size="sm"
                            variant="outline"
                            onClick={() => togglePromoMut.mutate({ id: p.id, active: !p.is_active })}
                          >
                            {p.is_active ? 'Aktif' : 'Nonaktif'}
                          </Button>
                        ) : (
                          <span>{p.is_active ? 'Aktif' : 'Nonaktif'}</span>
                        )}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}

      {tab === 'loyalty' && (
        <div className="space-y-6">
          <Card>
            <CardHeader>
              <CardTitle className="text-base">Aturan Poin &amp; Tier Loyalitas</CardTitle>
              <CardDescription>
                Tier saat ini: Bronze (0+) • Silver ({loyaltySettingsQuery.data?.silver_min_points ?? 100}+) • Gold ({loyaltySettingsQuery.data?.gold_min_points ?? 500}+) • Platinum ({loyaltySettingsQuery.data?.platinum_min_points ?? 1500}+)
              </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-3 md:grid-cols-3">
              <div>
                <label className="text-xs text-muted-foreground">Belanja per 1 Poin (Rp)</label>
                <Input type="number" value={earnPerPt} onChange={(e) => setEarnPerPt(e.target.value)} disabled={!canManageLoyalty} />
              </div>
              <div>
                <label className="text-xs text-muted-foreground">Nilai Tukar 1 Poin (Rp)</label>
                <Input type="number" value={redeemVal} onChange={(e) => setRedeemVal(e.target.value)} disabled={!canManageLoyalty} />
              </div>
              {canManageLoyalty && (
                <div className="flex items-end">
                  <Button onClick={() => saveLoyaltyMut.mutate()} disabled={saveLoyaltyMut.isPending}>
                    Simpan Aturan Poin
                  </Button>
                </div>
              )}
            </CardContent>
          </Card>

          <Card>
            <CardHeader>
              <CardTitle className="text-base">Peringkat Poin &amp; Tier Pelanggan</CardTitle>
            </CardHeader>
            <CardContent className="overflow-x-auto">
              <table className="w-full text-sm">
                <thead>
                  <tr className="border-b text-left text-muted-foreground">
                    <th className="py-2 pr-3">Pelanggan</th>
                    <th className="py-2 pr-3">Telepon</th>
                    <th className="py-2 pr-3">Tier</th>
                    <th className="py-2 pr-3 text-right">Poin Aktif</th>
                    <th className="py-2 text-right">Lifetime Poin</th>
                  </tr>
                </thead>
                <tbody>
                  {(loyaltyMembersQuery.data || []).map((m) => (
                    <tr key={m.customer_id} className="border-b last:border-0">
                      <td className="py-2.5 pr-3 font-medium">{m.customer_name}</td>
                      <td className="py-2.5 pr-3">{m.phone || '-'}</td>
                      <td className="py-2.5 pr-3">
                        <span className="rounded bg-amber-100 text-amber-800 px-2 py-0.5 text-xs font-semibold">{m.loyalty_tier}</span>
                      </td>
                      <td className="py-2.5 pr-3 text-right font-bold">{m.loyalty_points} pts</td>
                      <td className="py-2.5 text-right text-muted-foreground">{m.lifetime_points} pts</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </CardContent>
          </Card>
        </div>
      )}
    </div>
  );
}
