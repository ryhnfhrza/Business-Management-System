import { create } from 'zustand';
import type { POSProductDTO } from '../api/pos-api';

export interface CartItem {
  productId: string;
  name: string;
  unit: string;
  sellingPrice: number;
  maxStock: number;
  quantity: number;
  discountAmount: number;
}

export type DiscountType = 'NONE' | 'FIXED' | 'PERCENTAGE';

export interface HeldCart {
  id: string;
  label: string;
  heldAt: string;
  items: CartItem[];
  discountType: DiscountType;
  discountValue: string;
  notes: string;
}

interface CartState {
  items: CartItem[];
  discountType: DiscountType;
  discountValue: string;
  notes: string;
  heldCarts: HeldCart[];
  addItem: (product: POSProductDTO) => void;
  updateQuantity: (productId: string, qty: number) => void;
  updateItemDiscount: (productId: string, discount: number) => void;
  removeItem: (productId: string) => void;
  setDiscount: (type: DiscountType, value: string) => void;
  setNotes: (notes: string) => void;
  clearCart: () => void;
  holdCurrentCart: (label: string) => void;
  resumeHeldCart: (id: string) => void;
  removeHeldCart: (id: string) => void;
}

export function roundHalfUp(value: number): number {
  return Math.floor(value + 0.5);
}

export const useCartStore = create<CartState>((set) => ({
  items: [],
  discountType: 'NONE',
  discountValue: '0',
  notes: '',
  heldCarts: [],

  addItem: (product) =>
    set((state) => {
      const maxStock = Number(product.stock_quantity);
      if (maxStock <= 0) return state;

      const existing = state.items.find((i) => i.productId === product.id);
      if (existing) {
        const nextQty = Math.min(maxStock, existing.quantity + 1);
        return {
          items: state.items.map((i) =>
            i.productId === product.id ? { ...i, quantity: nextQty, maxStock } : i,
          ),
        };
      }

      return {
        items: [
          ...state.items,
          {
            productId: product.id,
            name: product.name,
            unit: product.unit,
            sellingPrice: product.selling_price,
            maxStock,
            quantity: Math.min(1, maxStock),
            discountAmount: 0,
          },
        ],
      };
    }),

  updateQuantity: (productId, qty) =>
    set((state) => ({
      items: state.items
        .map((i) => {
          if (i.productId !== productId) return i;
          if (qty <= 0) return null;
          const clamped = Math.min(i.maxStock, Math.round(qty * 1000) / 1000);
          return { ...i, quantity: clamped };
        })
        .filter((i): i is CartItem => i !== null),
    })),

  updateItemDiscount: (productId, discount) =>
    set((state) => ({
      items: state.items.map((i) =>
        i.productId === productId ? { ...i, discountAmount: Math.max(0, Math.floor(discount)) } : i,
      ),
    })),

  removeItem: (productId) =>
    set((state) => ({
      items: state.items.filter((i) => i.productId !== productId),
    })),

  setDiscount: (discountType, discountValue) => set({ discountType, discountValue }),

  setNotes: (notes) => set({ notes }),

  clearCart: () => set({ items: [], discountType: 'NONE', discountValue: '0', notes: '' }),

  holdCurrentCart: (label) =>
    set((state) => {
      if (state.items.length === 0) return state;
      const held: HeldCart = {
        id: `${Date.now()}-${Math.random().toString(36).slice(2, 6)}`,
        label: label.trim() || `Pesanan #${state.heldCarts.length + 1}`,
        heldAt: new Date().toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' }),
        items: state.items,
        discountType: state.discountType,
        discountValue: state.discountValue,
        notes: state.notes,
      };
      return {
        heldCarts: [held, ...state.heldCarts],
        items: [],
        discountType: 'NONE',
        discountValue: '0',
        notes: '',
      };
    }),

  resumeHeldCart: (id) =>
    set((state) => {
      const target = state.heldCarts.find((h) => h.id === id);
      if (!target) return state;
      return {
        items: target.items,
        discountType: target.discountType,
        discountValue: target.discountValue,
        notes: target.notes,
        heldCarts: state.heldCarts.filter((h) => h.id !== id),
      };
    }),

  removeHeldCart: (id) =>
    set((state) => ({
      heldCarts: state.heldCarts.filter((h) => h.id !== id),
    })),
}));
