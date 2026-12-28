import { describe, expect, it } from 'vitest';
import { formatDateTimeID, formatQty, formatRupiah, formatShortDate } from './format';

describe('format utilities', () => {
  it('formats Rupiah without decimal places', () => {
    const formatted = formatRupiah(150000);
    expect(formatted).toContain('150.000');
    expect(formatted).toContain('Rp');
    expect(formatRupiah(0)).toContain('0');
  });

  it('formats quantity cleanly without trailing .000 for whole numbers', () => {
    expect(formatQty('20.000')).toBe('20');
    expect(formatQty(5)).toBe('5');
    expect(formatQty('0.125')).toBe('0,125');
    expect(formatQty('')).toBe('0');
    expect(formatQty(null)).toBe('0');
  });

  it('formats dates safely for valid and empty inputs', () => {
    expect(formatShortDate('')).toBe('-');
    expect(formatDateTimeID('')).toBe('-');
    expect(formatShortDate('2026-12-22T10:00:00Z')).toContain('2026');
  });
});
