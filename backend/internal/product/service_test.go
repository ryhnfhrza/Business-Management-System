package product

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateProductInput(t *testing.T) {
	validURL := "https://example.com/coffee.png"
	invalidURL := "ftp://example.com/coffee.png"

	t.Run("valid product input", func(t *testing.T) {
		minStock, err := validateProductInput("Kopi Susu", "cup", 8000, 15000, "5", &validURL)
		require.NoError(t, err)
		assert.Equal(t, "5.000", minStock)
	})

	t.Run("empty name rejected", func(t *testing.T) {
		_, err := validateProductInput("   ", "pcs", 1000, 2000, "", nil)
		require.Error(t, err)
	})

	t.Run("negative purchase or selling price rejected", func(t *testing.T) {
		_, err := validateProductInput("Kopi", "pcs", -100, 2000, "", nil)
		require.Error(t, err)

		_, err = validateProductInput("Kopi", "pcs", 1000, -1, "", nil)
		require.Error(t, err)
	})

	t.Run("invalid image url rejected", func(t *testing.T) {
		_, err := validateProductInput("Kopi", "pcs", 1000, 2000, "", &invalidURL)
		require.Error(t, err)
	})
}
