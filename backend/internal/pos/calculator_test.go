package pos

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComputeItemSubtotal_HalfUp(t *testing.T) {
	// 0.250 * 1005 = 251.25 -> 251
	sub, err := ComputeItemSubtotal(decimal.RequireFromString("0.250"), 1005, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(251), sub)

	// 0.500 * 1005 = 502.5 -> Half-Up -> 503
	sub, err = ComputeItemSubtotal(decimal.RequireFromString("0.500"), 1005, 0)
	require.NoError(t, err)
	assert.Equal(t, int64(503), sub)

	// With item discount
	sub, err = ComputeItemSubtotal(decimal.RequireFromString("2.000"), 15000, 2000)
	require.NoError(t, err)
	assert.Equal(t, int64(28000), sub)

	// Item discount > gross rejected
	_, err = ComputeItemSubtotal(decimal.RequireFromString("1.000"), 10000, 15000)
	require.Error(t, err)
}

func TestComputeTransactionTotals(t *testing.T) {
	// Fixed discount + 11% tax after discount
	disc, tax, grand, err := ComputeTransactionTotals(
		100000,
		"FIXED",
		decimal.NewFromInt(10000),
		decimal.RequireFromString("11.00"),
	)
	require.NoError(t, err)
	assert.Equal(t, int64(10000), disc)
	assert.Equal(t, int64(9900), tax)    // (100000 - 10000) * 11% = 9900
	assert.Equal(t, int64(99900), grand) // 90000 + 9900

	// Percentage discount (15% of 10005 = 1500.75 -> 1501) + 10% tax (8504 * 10% = 850.4 -> 850)
	disc, tax, grand, err = ComputeTransactionTotals(
		10005,
		"PERCENTAGE",
		decimal.NewFromInt(15),
		decimal.RequireFromString("10.00"),
	)
	require.NoError(t, err)
	assert.Equal(t, int64(1501), disc)
	assert.Equal(t, int64(850), tax)
	assert.Equal(t, int64(9354), grand)

	// Discount > subtotal rejected
	_, _, _, err = ComputeTransactionTotals(10000, "FIXED", decimal.NewFromInt(15000), decimal.Zero)
	require.Error(t, err)

	// Percentage > 100 rejected
	_, _, _, err = ComputeTransactionTotals(10000, "PERCENTAGE", decimal.NewFromInt(101), decimal.Zero)
	require.Error(t, err)
}

func TestComputeTransactionTotals_BusinessRuleScenarios(t *testing.T) {
	t.Run("Scenario A: 2x Rp100.000, 0% discount, 0% tax", func(t *testing.T) {
		sub, err := ComputeItemSubtotal(decimal.NewFromInt(2), 100000, 0)
		require.NoError(t, err)
		assert.Equal(t, int64(200000), sub)

		disc, tax, grand, err := ComputeTransactionTotals(sub, "FIXED", decimal.Zero, decimal.Zero)
		require.NoError(t, err)
		assert.Equal(t, int64(0), disc)
		assert.Equal(t, int64(0), tax)
		assert.Equal(t, int64(200000), grand)
	})

	t.Run("Scenario B: 2x Rp100.000, Rp20.000 discount, 10% tax", func(t *testing.T) {
		sub, err := ComputeItemSubtotal(decimal.NewFromInt(2), 100000, 0)
		require.NoError(t, err)

		disc, tax, grand, err := ComputeTransactionTotals(sub, "FIXED", decimal.NewFromInt(20000), decimal.NewFromInt(10))
		require.NoError(t, err)
		assert.Equal(t, int64(20000), disc)
		assert.Equal(t, int64(18000), tax)
		assert.Equal(t, int64(198000), grand)
	})

	t.Run("Scenario C: 1x Rp150.000, 10% discount, 11% tax", func(t *testing.T) {
		sub, err := ComputeItemSubtotal(decimal.NewFromInt(1), 150000, 0)
		require.NoError(t, err)

		disc, tax, grand, err := ComputeTransactionTotals(sub, "PERCENTAGE", decimal.NewFromInt(10), decimal.NewFromInt(11))
		require.NoError(t, err)
		assert.Equal(t, int64(15000), disc)
		assert.Equal(t, int64(14850), tax)
		assert.Equal(t, int64(149850), grand)
	})

	t.Run("100% discount yields 0 tax and 0 grand total", func(t *testing.T) {
		disc, tax, grand, err := ComputeTransactionTotals(250000, "PERCENTAGE", decimal.NewFromInt(100), decimal.NewFromInt(11))
		require.NoError(t, err)
		assert.Equal(t, int64(250000), disc)
		assert.Equal(t, int64(0), tax)
		assert.Equal(t, int64(0), grand)
	})

	t.Run("Large Rupiah value exact arithmetic without float64 precision loss", func(t *testing.T) {
		// 100_000_000_001 * 11% = 11_000_000_000.11 -> 11_000_000_000
		disc, tax, grand, err := ComputeTransactionTotals(100000000001, "FIXED", decimal.Zero, decimal.NewFromInt(11))
		require.NoError(t, err)
		assert.Equal(t, int64(0), disc)
		assert.Equal(t, int64(11000000000), tax)
		assert.Equal(t, int64(111000000001), grand)
	})
}
