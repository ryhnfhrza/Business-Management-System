import { beforeEach, describe, expect, it } from 'vitest';
import { useBusinessStore } from './business-store';

describe('useBusinessStore', () => {
  beforeEach(() => {
    window.sessionStorage.clear();
    useBusinessStore.setState({ activeBusinessId: null, activeStoreId: null });
  });

  it('persists activeBusinessId in sessionStorage and resets activeStoreId on switch', () => {
    useBusinessStore.getState().setActiveBusinessId('biz-1');
    useBusinessStore.getState().setActiveStoreId('store-1');

    expect(useBusinessStore.getState().activeBusinessId).toBe('biz-1');
    expect(useBusinessStore.getState().activeStoreId).toBe('store-1');
    expect(window.sessionStorage.getItem('kasir_active_business_id')).toBe('biz-1');
    expect(window.sessionStorage.getItem('kasir_active_store_id')).toBe('store-1');

    // Switching business must clear previous store ID
    useBusinessStore.getState().setActiveBusinessId('biz-2');
    expect(useBusinessStore.getState().activeBusinessId).toBe('biz-2');
    expect(useBusinessStore.getState().activeStoreId).toBeNull();
    expect(window.sessionStorage.getItem('kasir_active_store_id')).toBeNull();
  });

  it('never stores sensitive session tokens or passwords in storage', () => {
    useBusinessStore.getState().setActiveBusinessId('biz-1');
    expect(window.localStorage.length).toBe(0);
    expect(window.sessionStorage.getItem('session_id')).toBeNull();
    expect(window.sessionStorage.getItem('password')).toBeNull();
  });
});
