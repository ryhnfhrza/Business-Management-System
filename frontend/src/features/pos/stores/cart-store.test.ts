import { beforeEach, describe, expect, it } from 'vitest';
import { roundHalfUp, useCartStore } from './cart-store';
import type { POSProductDTO } from '../api/pos-api';

const makeProduct = (overrides: Partial<POSProductDTO> = {}): POSProductDTO => ({
  id: 'prod-1',
  business_id: 'biz-1',
  category_id: null,
  name: 'Kopi Susu',
  sku: 'KOP-001',
  barcode: null,
  image_url: null,
  unit: 'cup',
  selling_price: 22000,
  minimum_stock: '5.000',
  stock_quantity: '10.000',
  ...overrides,
});

describe('useCartStore', () => {
  beforeEach(() => {
    useCartStore.setState({
      items: [],
      discountType: 'NONE',
      discountValue: '0',
      notes: '',
      heldCarts: [],
    });
  });

  it('rejects adding out-of-stock product', () => {
    useCartStore.getState().addItem(makeProduct({ stock_quantity: '0.000' }));
    expect(useCartStore.getState().items).toHaveLength(0);
  });

  it('adds item and clamps quantity to available stock', () => {
    const product = makeProduct({ stock_quantity: '2.000' });
    useCartStore.getState().addItem(product);
    useCartStore.getState().addItem(product);
    useCartStore.getState().addItem(product);

    const items = useCartStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].quantity).toBe(2);
  });

  it('supports 3-decimal quantities and removes item when qty <= 0', () => {
    useCartStore.getState().addItem(makeProduct({ stock_quantity: '5.000' }));
    useCartStore.getState().updateQuantity('prod-1', 1.255);
    expect(useCartStore.getState().items[0].quantity).toBe(1.255);

    useCartStore.getState().updateQuantity('prod-1', 0);
    expect(useCartStore.getState().items).toHaveLength(0);
  });

  it('holds and resumes cart cleanly', () => {
    useCartStore.getState().addItem(makeProduct());
    useCartStore.getState().setDiscount('FIXED', '5000');
    useCartStore.getState().holdCurrentCart('Meja 3');

    expect(useCartStore.getState().items).toHaveLength(0);
    const held = useCartStore.getState().heldCarts;
    expect(held).toHaveLength(1);
    expect(held[0].label).toBe('Meja 3');

    useCartStore.getState().resumeHeldCart(held[0].id);
    expect(useCartStore.getState().items).toHaveLength(1);
    expect(useCartStore.getState().discountValue).toBe('5000');
    expect(useCartStore.getState().heldCarts).toHaveLength(0);
  });

  it('rounds half-up accurately', () => {
    expect(roundHalfUp(251.25)).toBe(251);
    expect(roundHalfUp(502.5)).toBe(503);
  });
});
