package utilities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"Dogry password", "mysecret123", false},
		{"Uzyn password", "verylongpasswordmorethan20chars", false},
		{"Boş password", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hashed, err := HashPassword(tt.password)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hashed)
				assert.NotEqual(t, tt.password, hashed)
			}
		})
	}
}

func TestVerifyPassword(t *testing.T) {
	password := "mysecret123"
	hashed, _ := HashPassword(password)

	tests := []struct {
		name     string
		hashed   string
		password string
		expected bool
	}{
		{"Dogry password", hashed, password, true},
		{"Ýalňyş password", hashed, "wrongpass", false},
		{"Boş hashed", "", password, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := VerifyPassword(tt.hashed, tt.password)
			assert.Equal(t, tt.expected, result)
		})
	}
}
