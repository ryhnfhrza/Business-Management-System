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
