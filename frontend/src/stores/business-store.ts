import { create } from 'zustand';

interface BusinessState {
  activeBusinessId: string | null;
  activeStoreId: string | null;
  setActiveBusinessId: (id: string | null) => void;
  setActiveStoreId: (id: string | null) => void;
}

const BIZ_STORAGE_KEY = 'kasir_active_business_id';
const STORE_STORAGE_KEY = 'kasir_active_store_id';

export const useBusinessStore = create<BusinessState>((set) => ({
  activeBusinessId:
    typeof window !== 'undefined' ? window.sessionStorage.getItem(BIZ_STORAGE_KEY) : null,
  activeStoreId:
    typeof window !== 'undefined' ? window.sessionStorage.getItem(STORE_STORAGE_KEY) : null,
  setActiveBusinessId: (id) => {
    if (typeof window !== 'undefined') {
      if (id) {
        window.sessionStorage.setItem(BIZ_STORAGE_KEY, id);
      } else {
        window.sessionStorage.removeItem(BIZ_STORAGE_KEY);
      }
      window.sessionStorage.removeItem(STORE_STORAGE_KEY);
    }
    set({ activeBusinessId: id, activeStoreId: null });
  },
  setActiveStoreId: (id) => {
    if (typeof window !== 'undefined') {
      if (id) {
        window.sessionStorage.setItem(STORE_STORAGE_KEY, id);
      } else {
        window.sessionStorage.removeItem(STORE_STORAGE_KEY);
      }
    }
    set({ activeStoreId: id });
  },
}));
