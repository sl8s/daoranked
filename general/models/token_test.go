package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestTokenFuncId(t *testing.T) {
	// Success
	tq := token{str: "id1"}
	assert.Equal(t, "id1", tq.Id())
}

func TestTokenFuncStr(t *testing.T) {
	// Success
	tq := token{str: "id1"}
	assert.Equal(t, "id1", tq.Str())
}

func TestTokenFuncClone(t *testing.T) {
	// Success
	tq := token{str: "id1"}
	clonedTq := tq.Clone()
	assert.True(t, tq == clonedTq)
}

func TestTokenFuncToMap(t *testing.T) {
	// Success
	tq := token{str: "id1"}
	assert.Equal(t, map[string]any{"token": "id1"}, tq.ToMap())
}

func TestTokenFuncNewToken(t *testing.T) {
	// Success
	nT := NewToken("id1")
	assert.Equal(
		t,
		token{str: "id1"},
		nT,
	)
}
