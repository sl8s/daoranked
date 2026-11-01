package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTokenRepositoryFuncFromMap(t *testing.T) {
	// Success
	tR := &tokenRepository{}
	tq := tR.FromMap(map[string]any{"token": "id1"})
	assert.Equal(t,
		token{str: "id1"},
		tq,
	)
}

func TestTokenRepositoryFuncFromMaps(t *testing.T) {
	// Success
	tR := &tokenRepository{}
	ts := tR.FromMaps([]map[string]any{
		{
			"token": "id0",
		},
		{
			"token": "id1",
		},
	})
	assert.Equal(
		t,
		&tokens{
			array: []Token{
				token{str: "id0"},
				token{str: "id1"},
			},
		},
		ts,
	)
}

func TestTokenRepositoryFuncNewTokenRepository(t *testing.T) {
	// Success
	nTR := NewTokenRepository()
	assert.Equal(t, &tokenRepository{}, nTR)
}
