package inventory

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePositiveQty(t *testing.T) {
	q, err := parsePositiveQty("2.500", "quantity")
	require.NoError(t, err)
	assert.Equal(t, "2.500", q.StringFixed(3))

	_, err = parsePositiveQty("0", "quantity")
	require.Error(t, err)

	_, err = parsePositiveQty("-1.5", "quantity")
	require.Error(t, err)

	_, err = parsePositiveQty("1.2345", "quantity")
	require.Error(t, err)

	_, err = parsePositiveQty("abc", "quantity")
	require.Error(t, err)
}

func TestParseNonNegativeQty(t *testing.T) {
	q, err := parseNonNegativeQty("0", "actual_quantity")
	require.NoError(t, err)
	assert.Equal(t, "0.000", q.StringFixed(3))

	q, err = parseNonNegativeQty("17.125", "actual_quantity")
	require.NoError(t, err)
	assert.Equal(t, "17.125", q.StringFixed(3))

	_, err = parseNonNegativeQty("-0.001", "actual_quantity")
	require.Error(t, err)
}
