package service

import (
	"blok/pkg/utilities"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashPasswordIntegration(t *testing.T) {
	password := "test123"

	hashed, err := utilities.HashPassword(password)
	assert.NoError(t, err)
	assert.NotEqual(t, password, hashed)

	verified := utilities.VerifyPassword(hashed, password)
	assert.True(t, verified)

	// Ýalňyş password bilen
	verified = utilities.VerifyPassword(hashed, "wrong")
	assert.False(t, verified)
}
