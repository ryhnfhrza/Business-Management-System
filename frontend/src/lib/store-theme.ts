export interface StoreAccent {
  dotClass: string;
  barClass: string;
  badgeClass: string;
}

const STORE_ACCENTS: StoreAccent[] = [
  {
    dotClass: 'bg-blue-500',
    barClass: 'bg-blue-500',
    badgeClass: 'border-blue-500/30 bg-blue-500/10 text-blue-700 dark:text-blue-300',
  },
  {
    dotClass: 'bg-emerald-500',
    barClass: 'bg-emerald-500',
    badgeClass: 'border-emerald-500/30 bg-emerald-500/10 text-emerald-700 dark:text-emerald-300',
  },
  {
    dotClass: 'bg-violet-500',
    barClass: 'bg-violet-500',
    badgeClass: 'border-violet-500/30 bg-violet-500/10 text-violet-700 dark:text-violet-300',
  },
  {
    dotClass: 'bg-amber-500',
    barClass: 'bg-amber-500',
    badgeClass: 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300',
  },
  {
    dotClass: 'bg-teal-500',
    barClass: 'bg-teal-500',
    badgeClass: 'border-teal-500/30 bg-teal-500/10 text-teal-700 dark:text-teal-300',
  },
  {
    dotClass: 'bg-rose-500',
    barClass: 'bg-rose-500',
    badgeClass: 'border-rose-500/30 bg-rose-500/10 text-rose-700 dark:text-rose-300',
  },
];

export function getStoreAccent<T extends { id: string }>(stores: T[], storeId?: string | null): StoreAccent {
  if (!stores.length || !storeId) return STORE_ACCENTS[0];
  const idx = stores.findIndex((s) => s.id === storeId);
  if (idx < 0) return STORE_ACCENTS[0];
  return STORE_ACCENTS[idx % STORE_ACCENTS.length];
}
