package security

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHashAndVerifyPassword_Argon2id(t *testing.T) {
	hash, err := HashPassword("SecretPass123!")
	require.NoError(t, err)
	assert.True(t, strings.HasPrefix(hash, "$argon2id$"))
	assert.NotContains(t, hash, "SecretPass123!")

	ok, err := VerifyPassword("SecretPass123!", hash)
	require.NoError(t, err)
	assert.True(t, ok)

	wrong, err := VerifyPassword("WrongPass123!", hash)
	require.NoError(t, err)
	assert.False(t, wrong)
}

func TestHashPassword_TooShort(t *testing.T) {
	_, err := HashPassword("1234567")
	require.Error(t, err)
}

func TestGenerateAndHashToken(t *testing.T) {
	tok, err := GenerateRandomToken(32)
	require.NoError(t, err)
	assert.NotEmpty(t, tok)

	h1 := HashToken(tok)
	h2 := HashToken(tok)
	assert.Equal(t, h1, h2)
	assert.NotEqual(t, tok, h1)
}
