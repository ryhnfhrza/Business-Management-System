import { useEffect, useState } from 'react';
import { Link, Outlet, useLocation, useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import {
  ArrowDownCircle,
  ArrowLeftRight,
  ArrowUpCircle,
  BarChart3,
  Boxes,
  Building2,
  CalendarClock,
  CalendarDays,
  ChevronDown,
  ChevronRight,
  ClipboardList,
  Clock,
  Folder,
  FolderOpen,
  History,
  Landmark,
  LayoutDashboard,
  LogOut,
  Menu,
  Moon,
  Package,
  PackageCheck,
  PackagePlus,
  Receipt,
  ShoppingCart,
  Store,
  Sun,
  Tag,
  Tags,
  Target,
  Truck,
  User,
  UserCheck,
  Users,
  X,
  type LucideIcon,
} from 'lucide-react';
import { Button } from '@/components/ui/button';
import { useAppStore } from '@/stores/app-store';
import { useBusinessStore } from '@/stores/business-store';
import { useLogout, useMe } from '@/features/auth/hooks/use-auth';
import { useStores } from '@/features/stores/hooks/use-stores';
import { getStoreAccent } from '@/lib/store-theme';
import { useT } from '@/lib/i18n';
import { cn } from '@/lib/utils';

interface NavItem {
  to: string;
  label: string;
  icon: LucideIcon;
  permission?: string;
  requiresConsignment?: boolean;
  requiresBatchExpiry?: boolean;
}

interface NavGroup {
  title: string;
  items: NavItem[];
}

const navGroups: NavGroup[] = [
  {
    title: 'Utama',
    items: [
      { to: '/app/dashboard', label: 'Dashboard', icon: LayoutDashboard, permission: 'dashboard.view' },
      { to: '/app/pos', label: 'POS (Kasir)', icon: ShoppingCart, permission: 'pos.create' },
      { to: '/app/shifts', label: 'Shift & Setoran', icon: Clock, permission: 'shift.manage' },
      { to: '/app/transactions', label: 'Transaksi', icon: Receipt, permission: 'transaction.view_own' },
    ],
  },
  {
    title: 'Katalog & Stok',
    items: [
      { to: '/app/products', label: 'Produk', icon: Package, permission: 'product.view' },
      { to: '/app/categories', label: 'Kategori', icon: Tags, permission: 'product.view' },
      { to: '/app/inventory', label: 'Inventori', icon: Boxes, permission: 'inventory.stock_in' },
      { to: '/app/inventory/batches', label: 'Batch & Expired', icon: CalendarClock, permission: 'batch.view', requiresBatchExpiry: true },
      { to: '/app/inventory/movements', label: 'Riwayat Stok', icon: History, permission: 'inventory.stock_in' },
      { to: '/app/stock-transfers', label: 'Transfer Stok', icon: ArrowLeftRight, permission: 'transfer.view' },
    ],
  },
  {
    title: 'Pembelian & Relasi',
    items: [
      { to: '/app/purchases', label: 'Pembelian', icon: PackagePlus, permission: 'purchase.view' },
      { to: '/app/consignments', label: 'Konsinyasi', icon: PackageCheck, permission: 'consignment.view', requiresConsignment: true },
      { to: '/app/suppliers', label: 'Pemasok', icon: Truck, permission: 'supplier.view' },
      { to: '/app/customers', label: 'Pelanggan', icon: UserCheck, permission: 'customer.view' },
      { to: '/app/promos', label: 'Promo & Poin', icon: Tag, permission: 'promo.view' },
    ],
  },
  {
    title: 'Keuangan & Analitik',
    items: [
      { to: '/app/cash-accounts', label: 'Saldo Kas & Bank', icon: Landmark, permission: 'account.view' },
      { to: '/app/incomes', label: 'Pemasukan Lain', icon: ArrowDownCircle, permission: 'finance.view' },
      { to: '/app/expenses', label: 'Pengeluaran', icon: ArrowUpCircle, permission: 'finance.view' },
      { to: '/app/budgets', label: 'Target & Anggaran', icon: Target, permission: 'budget.view' },
      { to: '/app/reports', label: 'Laporan', icon: BarChart3, permission: 'report.view' },
    ],
  },
  {
    title: 'Pengaturan',
    items: [
      { to: '/app/branch-staff', label: 'Jadwal Kasir Cabang', icon: CalendarDays, permission: 'branch_staff.manage' },
      { to: '/app/stores', label: 'Toko & Cabang', icon: Store, permission: 'store.manage' },
      { to: '/app/settings/members', label: 'Anggota & Divisi', icon: Users, permission: 'member.view' },
      { to: '/app/settings/business', label: 'Bisnis & Toko', icon: Building2, permission: 'business.manage' },
      { to: '/app/audit-logs', label: 'Audit Log', icon: ClipboardList, permission: 'audit.view' },
      { to: '/app/profile', label: 'Profil Saya', icon: User },
    ],
  },
];

const STORE_SCOPED_PATHS = [
  '/app/pos',
  '/app/shifts',
  '/app/inventory',
  '/app/inventory/batches',
  '/app/inventory/movements',
  '/app/purchases',
  '/app/branch-staff',
];

export function AppLayout() {
  const location = useLocation();
  const navigate = useNavigate();
  const qc = useQueryClient();
  const { sidebarOpen, toggleSidebar, theme, toggleTheme } = useAppStore();
  const { locale, toggleLocale, t } = useT();
  const { activeBusinessId, activeStoreId, setActiveBusinessId, setActiveStoreId } = useBusinessStore();
  const { data: me } = useMe();
  const { data: stores = [] } = useStores();
  const logoutMutation = useLogout();
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);

  const permissions = me?.active_permissions || [];
  const activeBiz = me?.businesses.find((b) => b.id === (activeBusinessId || me?.active_business_id));
  const bizModel = activeBiz?.business_model || 'RETAIL';
  const bizModelLabel: Record<string, string> = {
    RETAIL: 'Retail',
    CAFE: 'Cafe / F&B',
    CLINIC: 'Klinik / Apotek',
    INGREDIENT_SHOP: 'Toko Bahan',
    SERVICE: 'Jasa',
  };

  const [openFolders, setOpenFolders] = useState<Record<string, boolean>>({
    Utama: true,
  });

  useEffect(() => {
    const activeGroup = navGroups.find((g) => g.items.some((i) => location.pathname === i.to));
    if (activeGroup) {
      setOpenFolders((prev) => ({ ...prev, [activeGroup.title]: true }));
    }
  }, [location.pathname]);

  const toggleFolder = (title: string) => {
    setOpenFolders((prev) => ({ ...prev, [title]: !prev[title] }));
  };
  const effectiveStoreId = activeStoreId || stores.find((s) => s.is_primary)?.id || stores[0]?.id || '';
  const effectiveStore = stores.find((s) => s.id === effectiveStoreId);
  const storeAccent = getStoreAccent(stores, effectiveStoreId);
  const isStoreScopedPage = STORE_SCOPED_PATHS.some((p) => location.pathname.startsWith(p));

  useEffect(() => {
    setMobileMenuOpen(false);
  }, [location.pathname]);

  useEffect(() => {
    if (!mobileMenuOpen) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMobileMenuOpen(false);
    };
    window.addEventListener('keydown', onKeyDown);
    return () => window.removeEventListener('keydown', onKeyDown);
  }, [mobileMenuOpen]);

  const handleBusinessChange = (bizId: string) => {
    setActiveBusinessId(bizId);
    void qc.invalidateQueries();
  };

  const handleStoreChange = (storeId: string) => {
    setActiveStoreId(storeId || null);
    void qc.invalidateQueries();
  };

  const handleLogout = async () => {
    await logoutMutation.mutateAsync();
    navigate('/login', { replace: true });
  };

  const renderNavContent = (expanded: boolean) => (
    <nav aria-label="Navigasi utama" className="flex-1 overflow-y-auto px-2.5 py-3 space-y-2">
      {navGroups.map((group) => {
        const visibleItems = group.items.filter((item) => {
          if (item.permission && !permissions.includes(item.permission)) return false;
          if (item.requiresConsignment && !activeBiz?.enable_consignment && location.pathname !== item.to) {
            return false;
          }
          if (
            item.requiresBatchExpiry &&
            !activeBiz?.enable_batch_expiry &&
            bizModel !== 'CLINIC' &&
            location.pathname !== item.to
          ) {
            return false;
          }
          return true;
        });
        if (visibleItems.length === 0) return null;

        const isOpen = !expanded || Boolean(openFolders[group.title]);

        return (
          <div key={group.title} className="space-y-1">
            {expanded ? (
              <button
                type="button"
                onClick={() => toggleFolder(group.title)}
                aria-expanded={isOpen}
                className="w-full flex items-center justify-between rounded-lg px-3 py-2 text-xs font-semibold uppercase tracking-wider text-muted-foreground hover:bg-muted/60 hover:text-foreground transition-colors"
              >
                <span className="flex items-center gap-2">
                  {isOpen ? (
                    <FolderOpen className="h-3.5 w-3.5" aria-hidden="true" />
                  ) : (
                    <Folder className="h-3.5 w-3.5" aria-hidden="true" />
                  )}
                  <span>{t.navGroups[group.title as keyof typeof t.navGroups] || group.title}</span>
                </span>
                {isOpen ? (
                  <ChevronDown className="h-3.5 w-3.5" aria-hidden="true" />
                ) : (
                  <ChevronRight className="h-3.5 w-3.5" aria-hidden="true" />
                )}
              </button>
            ) : (
              <div className="mx-2 my-1.5 border-t border-border/70" />
            )}
            {isOpen && (
              <div className={cn('space-y-1', expanded && 'pl-1')}>
                {visibleItems.map((item) => {
                  const Icon = item.icon;
                  const active = location.pathname === item.to;
                  const label = t.navItems[item.to as keyof typeof t.navItems] || item.label;
                  return (
                    <Link
                      key={item.to}
                      to={item.to}
                      aria-current={active ? 'page' : undefined}
                      title={!expanded ? label : undefined}
                      className={cn(
                        'flex items-center gap-3 rounded-full px-3.5 min-h-[40px] py-1.5 text-sm font-medium transition-colors',
                        !expanded && 'justify-center px-2',
                        active
                          ? 'bg-primary text-primary-foreground'
                          : 'text-muted-foreground hover:bg-muted hover:text-foreground',
                      )}
                    >
                      <Icon className="h-4 w-4 shrink-0" aria-hidden="true" />
                      {expanded && <span className="truncate">{label}</span>}
                    </Link>
                  );
                })}
              </div>
            )}
          </div>
        );
      })}
    </nav>
  );

  return (
    <div className="min-h-screen flex bg-background text-foreground overflow-x-hidden">
      {/* Desktop Sidebar */}
      <aside
        className={cn(
          'hidden lg:flex border-r bg-card transition-[width] duration-200 flex-col shrink-0 print:hidden',
          sidebarOpen ? 'w-64' : 'w-[72px]',
        )}
      >
        <div
          className={cn(
            'h-14 border-b flex items-center gap-2.5 px-4 font-bold tracking-tight shrink-0',
            !sidebarOpen && 'justify-center px-2',
          )}
        >
          <div className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-primary-foreground shrink-0">
            <Store className="h-4 w-4" aria-hidden="true" />
          </div>
          {sidebarOpen && (
            <span className="font-display text-[13px] font-semibold leading-tight tracking-tight">
              {t.appName}
            </span>
          )}
        </div>
        {renderNavContent(sidebarOpen)}
      </aside>

      {/* Mobile Drawer */}
      {mobileMenuOpen && (
        <div className="fixed inset-0 z-50 lg:hidden print:hidden" role="dialog" aria-modal="true" aria-label="Menu navigasi">
          <div
            className="fixed inset-0 bg-black/50 backdrop-blur-[1px]"
            onClick={() => setMobileMenuOpen(false)}
            aria-hidden="true"
          />
          <aside className="fixed inset-y-0 left-0 z-10 w-72 max-w-[85vw] bg-card border-r shadow-xl flex flex-col">
            <div className="h-14 border-b flex items-center justify-between px-4 shrink-0">
              <div className="flex items-center gap-2.5 font-bold tracking-tight">
                <div className="flex h-8 w-8 items-center justify-center rounded-full bg-primary text-primary-foreground">
                  <Store className="h-4 w-4" aria-hidden="true" />
                </div>
                <span className="font-display text-[13px] font-semibold leading-tight">{t.appName}</span>
              </div>
              <Button
                variant="ghost"
                size="icon"
                onClick={() => setMobileMenuOpen(false)}
                aria-label="Tutup menu"
                className="min-h-[44px] min-w-[44px]"
              >
                <X className="h-5 w-5" />
              </Button>
            </div>
            {renderNavContent(true)}
          </aside>
        </div>
      )}

      <div className="flex-1 flex flex-col min-w-0">
        {isStoreScopedPage && (
          <div className={cn('h-1 w-full print:hidden transition-colors', storeAccent.barClass)} />
        )}

        <header className="sticky top-0 z-30 min-h-14 border-b bg-card/95 backdrop-blur supports-[backdrop-filter]:bg-card/85 px-3 sm:px-5 py-2 flex flex-wrap items-center justify-between gap-2.5 print:hidden">
          <div className="flex items-center gap-2 sm:gap-3 min-w-0 flex-1">
            <Button
              variant="ghost"
              size="icon"
              onClick={() => setMobileMenuOpen(true)}
              aria-label="Buka menu navigasi"
              className="lg:hidden min-h-[44px] min-w-[44px] shrink-0"
            >
              <Menu className="h-5 w-5" />
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={toggleSidebar}
              aria-label={sidebarOpen ? 'Ciutkan sidebar' : 'Lebarkan sidebar'}
              aria-expanded={sidebarOpen}
              className="hidden lg:inline-flex shrink-0"
            >
              <Menu className="h-5 w-5" />
            </Button>

            {me && me.businesses.length > 0 && (
              <div className="flex items-center gap-2 min-w-0">
                <select
                  aria-label="Pilih bisnis"
                  value={activeBusinessId || me.active_business_id || ''}
                  onChange={(e) => handleBusinessChange(e.target.value)}
                  className="h-10 rounded-lg border border-input bg-card px-2.5 text-sm font-medium max-w-[160px] sm:max-w-[220px] truncate"
                >
                  {me.businesses.map((b) => (
                    <option key={b.id} value={b.id}>
                      {b.name} ({b.role})
                    </option>
                  ))}
                </select>
                <span className="hidden xl:inline-flex items-center rounded-full bg-aloe px-2.5 py-0.5 text-[11px] font-medium text-black shrink-0">
                  {bizModelLabel[bizModel] || bizModel}
                </span>
              </div>
            )}

            {isStoreScopedPage && stores.length > 1 && (
              <div className="flex items-center gap-2 min-w-0">
                <span className={cn('h-2.5 w-2.5 rounded-full shrink-0', storeAccent.dotClass)} aria-hidden="true" />
                <select
                  aria-label="Pilih cabang"
                  value={effectiveStoreId}
                  onChange={(e) => handleStoreChange(e.target.value)}
                  className="h-10 rounded-lg border border-input bg-card px-2.5 text-sm max-w-[160px] sm:max-w-[230px] truncate"
                >
                  {stores.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} ({s.code}){s.status !== 'ACTIVE' ? ' [Nonaktif]' : ''}
                    </option>
                  ))}
                </select>
              </div>
            )}
          </div>

          <div className="flex items-center gap-2 sm:gap-3 shrink-0">
            <Button
              variant="outline"
              size="sm"
              onClick={toggleLocale}
              aria-label={locale === 'id' ? 'Switch to English' : 'Ganti ke Bahasa Indonesia'}
              title={locale === 'id' ? 'Switch to English' : 'Ganti ke Bahasa Indonesia'}
              className="h-9 px-3 font-mono text-xs"
            >
              {locale.toUpperCase()}
            </Button>
            <Button
              variant="ghost"
              size="icon"
              onClick={toggleTheme}
              aria-label={theme === 'dark' ? 'Aktifkan Light Mode' : 'Aktifkan Dark Mode'}
              title={theme === 'dark' ? 'Light Mode' : 'Dark Mode'}
              className="min-h-[44px] min-w-[44px] sm:min-h-0 sm:min-w-0"
            >
              {theme === 'dark' ? <Sun className="h-4 w-4" /> : <Moon className="h-4 w-4" />}
            </Button>
            {me && (
              <div className="hidden md:flex items-center gap-2 rounded-full bg-muted px-3 py-1.5 text-xs">
                <span className="font-medium text-foreground">{me.user.name}</span>
                <span className="rounded-full bg-aloe px-2 py-0.5 font-mono text-[11px] font-medium text-black">
                  {me.active_role}
                </span>
              </div>
            )}
            <Button
              variant="outline"
              size="sm"
              onClick={handleLogout}
              disabled={logoutMutation.isPending}
              className="min-h-[40px]"
            >
              <LogOut className="h-4 w-4" aria-hidden="true" />
              <span className="hidden sm:inline">{t.logout}</span>
            </Button>
          </div>
        </header>

        <main className="flex-1 p-4 sm:p-6 space-y-5 max-w-[1600px] w-full mx-auto">
          {isStoreScopedPage && effectiveStore && (
            <div className="flex items-center justify-between gap-2 print:hidden">
              <div
                className={cn(
                  'inline-flex items-center gap-2 rounded-full border px-3 py-1 text-xs font-medium',
                  storeAccent.badgeClass,
                )}
              >
                <span className={cn('h-2 w-2 rounded-full', storeAccent.dotClass)} aria-hidden="true" />
                <span>
                  {t.activeBranch} <strong>{effectiveStore.name}</strong>{' '}
                  <span className="font-mono">({effectiveStore.code})</span>
                </span>
              </div>
            </div>
          )}
          <Outlet />
        </main>
      </div>
    </div>
  );
}
