package models

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestQuantityFuncId(t *testing.T) {
	// Success
	q := quantity{number: 1}
	assert.Equal(t, "1", q.Id())
}

func TestQuantityFuncNumber(t *testing.T) {
	// Success
	q := quantity{number: 1}
	assert.Equal(t, "1", q.Number())
}

func TestQuantityFuncClone(t *testing.T) {
	// Success
	q := quantity{number: 1}
	clonedQ := q.Clone()
	assert.True(t, q == clonedQ)
}

func TestQuantityFuncToMap(t *testing.T) {
	// Success
	q := quantity{number: 1}
	assert.Equal(t, map[string]any{"number": 1}, q.ToMap())
}

func TestQuantityFuncNewQuantity(t *testing.T) {
	// Success
	nQ := NewQuantity(1)
	assert.Equal(
		t,
		quantity{number: 1},
		nQ,
	)
}
